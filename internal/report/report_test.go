package report

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteSitemapAndGraph(t *testing.T) {
	tmp := t.TempDir()
	pages := []Page{
		{URL: "https://example.com/docs/", Title: "Docs", Path: "example.com/docs/index.md"},
		{URL: "https://example.com/docs/start/", Title: "Start", Path: "example.com/docs/start/index.md"},
	}
	edges := []Edge{
		{
			FromURL:  "https://example.com/docs/",
			ToURL:    "https://example.com/docs/start/",
			FromPath: "example.com/docs/index.md",
			ToPath:   "example.com/docs/start/index.md",
		},
	}

	if err := WriteSitemap(tmp, pages); err != nil {
		t.Fatalf("WriteSitemap() error = %v", err)
	}
	if err := WriteGraph(tmp, pages, edges); err != nil {
		t.Fatalf("WriteGraph() error = %v", err)
	}

	sitemapData, err := os.ReadFile(filepath.Join(tmp, "sitemap.md"))
	if err != nil {
		t.Fatalf("ReadFile(sitemap) error = %v", err)
	}
	if !strings.Contains(string(sitemapData), "[Docs](example.com/docs/index.md)") {
		t.Fatalf("unexpected sitemap content: %q", string(sitemapData))
	}

	graphData, err := os.ReadFile(filepath.Join(tmp, "graph.json"))
	if err != nil {
		t.Fatalf("ReadFile(graph) error = %v", err)
	}
	if !strings.Contains(string(graphData), `"from_url": "https://example.com/docs/"`) {
		t.Fatalf("unexpected graph content: %q", string(graphData))
	}
}
