package rewrite

import (
	"net/url"
	"path/filepath"
	"strings"

	"golang.org/x/net/html"

	"git.lemtech.ru/rusernam/url2doc/internal/mapurl"
	"git.lemtech.ru/rusernam/url2doc/internal/normalize"
)

type Edge struct {
	FromURL  string
	ToURL    string
	FromPath string
	ToPath   string
}

type Result struct {
	HTML            string
	SourcePath      string
	InternalTargets []*url.URL
	Edges           []Edge
}

func RewriteHTMLLinks(raw string, sourceURL *url.URL, outDir string, allowedHosts map[string]struct{}) (Result, error) {
	doc, err := html.Parse(strings.NewReader(raw))
	if err != nil {
		return Result{}, err
	}

	sourcePath, err := mapurl.ToFilePath(outDir, sourceURL)
	if err != nil {
		return Result{}, err
	}

	internal := make([]*url.URL, 0, 16)
	edges := make([]Edge, 0, 16)
	seenTargets := make(map[string]struct{})
	seenEdges := make(map[string]struct{})
	sourceStorageKey := normalize.StorageKey(sourceURL)

	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && strings.EqualFold(n.Data, "a") {
			for i := range n.Attr {
				if !strings.EqualFold(n.Attr[i].Key, "href") {
					continue
				}
				href := strings.TrimSpace(n.Attr[i].Val)
				if !normalize.IsCrawlableHref(href) {
					continue
				}

				target, frag, err := resolveNormalized(sourceURL, href)
				if err != nil {
					continue
				}
				if _, ok := allowedHosts[strings.ToLower(target.Hostname())]; !ok {
					continue
				}

				targetPath, err := mapurl.ToFilePath(outDir, target)
				if err != nil {
					continue
				}

				rel, err := filepath.Rel(filepath.Dir(sourcePath), targetPath)
				if err != nil {
					continue
				}
				rel = filepath.ToSlash(rel)

				if samePath(sourcePath, targetPath) {
					if frag != "" {
						rel = "#" + frag
					} else {
						rel = filepath.ToSlash(filepath.Base(targetPath))
					}
				} else if frag != "" {
					rel = rel + "#" + frag
				}

				n.Attr[i].Val = rel

				targetKey := normalize.StorageKey(target)
				if _, exists := seenTargets[targetKey]; !exists {
					seenTargets[targetKey] = struct{}{}
					internal = append(internal, target)
				}
				edgeKey := sourceStorageKey + "->" + targetKey
				if _, exists := seenEdges[edgeKey]; !exists {
					seenEdges[edgeKey] = struct{}{}
					edges = append(edges, Edge{
						FromURL:  sourceStorageKey,
						ToURL:    targetKey,
						FromPath: sourcePath,
						ToPath:   targetPath,
					})
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)

	var b strings.Builder
	if err := html.Render(&b, doc); err != nil {
		return Result{}, err
	}
	return Result{
		HTML:            b.String(),
		SourcePath:      sourcePath,
		InternalTargets: internal,
		Edges:           edges,
	}, nil
}

func resolveNormalized(base *url.URL, href string) (*url.URL, string, error) {
	abs, err := base.Parse(href)
	if err != nil {
		return nil, "", err
	}
	fragment := abs.EscapedFragment()
	abs.Fragment = ""
	norm, err := normalize.NormalizeParsedURL(abs)
	if err != nil {
		return nil, "", err
	}
	return norm, fragment, nil
}

func samePath(a, b string) bool {
	a = filepath.Clean(a)
	b = filepath.Clean(b)
	return strings.EqualFold(a, b)
}
