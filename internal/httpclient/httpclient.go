// Package httpclient provides a native Go HTTP fetcher used as the default
// rendering backend when --browser is not set.  It is significantly faster
// than the browser-based backend for SSR and static documentation sites.
package httpclient

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"git.lemtech.ru/rusernam/url2doc/internal/renderclient"
	"git.lemtech.ru/rusernam/url2doc/internal/version"
	"golang.org/x/net/html/charset"
)

// progressReader wraps an io.Reader and logs download milestones.
type progressReader struct {
	r           io.Reader
	url         string
	total       int64 // Content-Length, 0 if unknown
	read        int64
	lastLoggedN int64 // last byte count at which we logged
}

const logChunkBytes = 100 * 1024 // log every 100 KB when size is unknown

func (pr *progressReader) Read(p []byte) (n int, err error) {
	n, err = pr.r.Read(p)
	pr.read += int64(n)

	if pr.total > 0 {
		// Percentage-based: log at each 25 % milestone
		pct := pr.read * 100 / pr.total
		lastPct := pr.lastLoggedN * 100 / pr.total
		if pct/25 > lastPct/25 {
			log.Printf("[fetch] url=%s progress=%d%% (%s / %s)",
				pr.url, pct, humanSize(pr.read), humanSize(pr.total))
			pr.lastLoggedN = pr.read
		}
	} else if pr.read-pr.lastLoggedN >= logChunkBytes {
		// Size-based: log every 100 KB when Content-Length is unknown
		log.Printf("[fetch] url=%s downloaded=%s", pr.url, humanSize(pr.read))
		pr.lastLoggedN = pr.read
	}
	return
}

// Client is a lightweight HTTP client that fetches HTML pages.
type Client struct {
	hc *http.Client
}

// New creates a Client with the given request timeout.
func New(timeout time.Duration) *Client {
	return &Client{
		hc: &http.Client{
			Timeout: timeout,
			// net/http follows redirects by default; keep that behaviour but
			// cap at 10 to avoid infinite loops.
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 10 {
					return fmt.Errorf("stopped after 10 redirects")
				}
				return nil
			},
		},
	}
}

// Fetch retrieves rawURL and returns a RenderResponse compatible with the
// browser render client so that app.go can treat both backends uniformly.
//
// Encoding: charset detection is done from the Content-Type header and from
// the HTML meta tags (via golang.org/x/net/html/charset).  The response body
// is always returned as UTF-8.
//
// Compression: the standard net/http transport transparently handles gzip when
// Accept-Encoding is not set explicitly, so no manual decompression is needed.
func (c *Client) Fetch(ctx context.Context, rawURL string) (renderclient.RenderResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return renderclient.RenderResponse{}, fmt.Errorf("build request: %w", err)
	}

	ua := "url2doc-bot/" + version.Version + " (+https://github.com/jhonroun/url2doc)"
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9,ru;q=0.8")

	resp, err := c.hc.Do(req)
	if err != nil {
		return renderclient.RenderResponse{}, fmt.Errorf("http get %s: %w", rawURL, err)
	}
	defer resp.Body.Close()

	finalURL := resp.Request.URL.String()
	contentType := resp.Header.Get("Content-Type")

	log.Printf("[fetch] url=%s status=%d content-type=%q size=%s final=%s",
		rawURL, resp.StatusCode, contentType, humanSize(resp.ContentLength), finalURL)

	if resp.StatusCode >= 400 {
		return renderclient.RenderResponse{}, fmt.Errorf("fetch %s: HTTP %d", rawURL, resp.StatusCode)
	}

	// Only read HTML responses; skip binary content.
	if !isHTML(contentType) {
		return renderclient.RenderResponse{}, fmt.Errorf("fetch %s: non-HTML content-type %q", rawURL, contentType)
	}

	pr := &progressReader{r: resp.Body, url: rawURL, total: resp.ContentLength}

	// charset.NewReader converts arbitrary encodings to UTF-8.
	// It peeks at the first 1024 bytes for BOM / <meta charset> detection.
	utf8Reader, err := charset.NewReader(pr, contentType)
	if err != nil {
		return renderclient.RenderResponse{}, fmt.Errorf("charset detection %s: %w", rawURL, err)
	}

	body, err := io.ReadAll(utf8Reader)
	if err != nil {
		return renderclient.RenderResponse{}, fmt.Errorf("read body %s: %w", rawURL, err)
	}

	log.Printf("[fetch_done] url=%s bytes=%s", rawURL, humanSize(int64(len(body))))

	htmlStr := string(body)
	return renderclient.RenderResponse{
		RequestURL:  rawURL,
		FinalURL:    finalURL,
		Status:      resp.StatusCode,
		ContentType: contentType,
		Title:       extractTitle(htmlStr),
		HTML:        htmlStr,
	}, nil
}

// isHTML returns true when the Content-Type indicates an HTML document.
func isHTML(ct string) bool {
	ct = strings.ToLower(ct)
	return strings.Contains(ct, "text/html") || strings.Contains(ct, "application/xhtml")
}

// extractTitle finds the <title> text from raw HTML without a full parse.
func extractTitle(html string) string {
	lower := strings.ToLower(html)
	start := strings.Index(lower, "<title")
	if start < 0 {
		return ""
	}
	gt := strings.Index(lower[start:], ">")
	if gt < 0 {
		return ""
	}
	contentStart := start + gt + 1
	end := strings.Index(lower[contentStart:], "</title>")
	if end < 0 {
		return ""
	}
	raw := html[contentStart : contentStart+end]
	// Collapse whitespace in the title the same way browsers do.
	return strings.Join(strings.Fields(raw), " ")
}

// humanSize formats a byte count as a human-readable string (KB / MB).
func humanSize(n int64) string {
	switch {
	case n < 0:
		return "unknown"
	case n < 1024:
		return fmt.Sprintf("%dB", n)
	case n < 1024*1024:
		return fmt.Sprintf("%.1fKB", float64(n)/1024)
	default:
		return fmt.Sprintf("%.1fMB", float64(n)/(1024*1024))
	}
}
