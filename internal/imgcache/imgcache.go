// Package imgcache downloads remote images and rewrites HTML <img> src
// attributes to local relative paths, enabling offline-readable markdown.
package imgcache

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/html"
)

const assetsDir = "_assets"

// Cache downloads images once and returns consistent local paths.
// It is safe for concurrent use.
type Cache struct {
	outDir  string
	client  *http.Client
	mu      sync.Mutex
	seen    map[string]string // remote URL → local path
}

func New(outDir string, timeout time.Duration) *Cache {
	return &Cache{
		outDir: outDir,
		client: &http.Client{
			Timeout: timeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) > 5 {
					return fmt.Errorf("too many redirects")
				}
				return nil
			},
		},
		seen: make(map[string]string),
	}
}

// RewriteHTMLImages walks the HTML, downloads each <img src> / <source srcset>
// relative to baseURL, saves images to <outDir>/_assets/, and rewrites the
// attributes to relative local paths.  Returns the modified HTML.
func (c *Cache) RewriteHTMLImages(ctx context.Context, raw string, baseURL *url.URL, pageFilePath string) string {
	doc, err := html.Parse(strings.NewReader(raw))
	if err != nil {
		return raw
	}

	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch strings.ToLower(n.Data) {
			case "img":
				rewriteAttr(ctx, c, n, "src", baseURL, pageFilePath)
			case "source":
				rewriteSrcset(ctx, c, n, baseURL, pageFilePath)
			}
		}
		for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
			walk(ch)
		}
	}
	walk(doc)

	var b strings.Builder
	_ = html.Render(&b, doc)
	return b.String()
}

func rewriteAttr(ctx context.Context, c *Cache, n *html.Node, attrKey string, base *url.URL, pageFile string) {
	for i, a := range n.Attr {
		if !strings.EqualFold(a.Key, attrKey) {
			continue
		}
		src := strings.TrimSpace(a.Val)
		if src == "" || strings.HasPrefix(src, "data:") {
			continue
		}
		local := c.download(ctx, src, base)
		if local == "" {
			continue
		}
		rel := relPath(filepath.Dir(pageFile), local)
		n.Attr[i].Val = rel
	}
}

func rewriteSrcset(ctx context.Context, c *Cache, n *html.Node, base *url.URL, pageFile string) {
	for i, a := range n.Attr {
		if !strings.EqualFold(a.Key, "srcset") {
			continue
		}
		n.Attr[i].Val = rewriteSrcsetValue(ctx, c, a.Val, base, pageFile)
	}
}

func rewriteSrcsetValue(ctx context.Context, c *Cache, srcset string, base *url.URL, pageFile string) string {
	// srcset = "url1 2x, url2 1x"
	parts := strings.Split(srcset, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		fields := strings.Fields(part)
		if len(fields) == 0 {
			continue
		}
		src := fields[0]
		local := c.download(ctx, src, base)
		if local != "" {
			fields[0] = relPath(filepath.Dir(pageFile), local)
		}
		out = append(out, strings.Join(fields, " "))
	}
	return strings.Join(out, ", ")
}

// download fetches src (resolved against base) and saves it under outDir/_assets/.
// Returns the local absolute file path on success, "" on failure.
func (c *Cache) download(ctx context.Context, src string, base *url.URL) string {
	abs, err := base.Parse(src)
	if err != nil {
		return ""
	}
	if abs.Scheme != "http" && abs.Scheme != "https" {
		return ""
	}
	key := abs.String()

	c.mu.Lock()
	if local, ok := c.seen[key]; ok {
		c.mu.Unlock()
		return local
	}
	c.mu.Unlock()

	local, err := c.fetch(ctx, abs)
	if err != nil {
		log.Printf("[img_skip] url=%s err=%v", key, err)
		return ""
	}

	c.mu.Lock()
	c.seen[key] = local
	c.mu.Unlock()
	return local
}

func (c *Cache) fetch(ctx context.Context, u *url.URL) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	ext := guessExt(u.Path, resp.Header.Get("Content-Type"))
	localName := urlHash(u.String()) + ext
	dir := filepath.Join(c.outDir, assetsDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	localPath := filepath.Join(dir, localName)

	// Skip if already on disk (concurrent writes race)
	if _, err := os.Stat(localPath); err == nil {
		return localPath, nil
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, 20<<20)) // 20 MB cap
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(localPath, data, 0o644); err != nil {
		return "", err
	}
	return localPath, nil
}

func urlHash(s string) string {
	sum := sha1.Sum([]byte(s))
	return hex.EncodeToString(sum[:])[:12]
}

func guessExt(urlPath, contentType string) string {
	// Try from URL path first
	if e := path.Ext(urlPath); e != "" && len(e) <= 5 {
		return strings.ToLower(e)
	}
	// Try from Content-Type
	if contentType != "" {
		mt, _, err := mime.ParseMediaType(contentType)
		if err == nil {
			switch mt {
			case "image/jpeg":
				return ".jpg"
			case "image/png":
				return ".png"
			case "image/gif":
				return ".gif"
			case "image/webp":
				return ".webp"
			case "image/svg+xml":
				return ".svg"
			case "image/avif":
				return ".avif"
			}
		}
	}
	return ".img"
}

func relPath(fromDir, toPath string) string {
	rel, err := filepath.Rel(fromDir, toPath)
	if err != nil {
		return filepath.ToSlash(toPath)
	}
	return filepath.ToSlash(rel)
}
