package report

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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

func TestWriteRunReport(t *testing.T) {
	tmp := t.TempDir()
	run := RunReport{
		StartedAt:  time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC),
		FinishedAt: time.Date(2026, 3, 2, 12, 0, 1, 0, time.UTC),
		DurationMS: 1000,
		Config: RunConfig{
			Starts:               []string{"https://example.com/docs"},
			OutDir:               tmp,
			RenderEndpoint:       "http://127.0.0.1:8000/render",
			CleanerUseDefaults:   true,
			CleanerDropSelectors: []string{".cookie-banner"},
		},
		Stats: RunStats{
			Rendered: 1,
			Saved:    1,
			Skipped:  map[string]int{"visited": 2},
			Errors:   map[string]int{"render": 0, "robots_fetch": 0},
			Filtered: map[string]int{"tracking_query": 1},
		},
		Pages: 1,
		Edges: 0,
		Artifacts: Artifacts{
			SitemapPath:     filepath.ToSlash(filepath.Join(tmp, "sitemap.md")),
			GraphPath:       filepath.ToSlash(filepath.Join(tmp, "graph.json")),
			RunReportPath:   filepath.ToSlash(filepath.Join(tmp, "run-report.json")),
			RunReportMDPath: filepath.ToSlash(filepath.Join(tmp, "run-report.md")),
		},
	}
	if err := WriteRunReport(tmp, run); err != nil {
		t.Fatalf("WriteRunReport() error = %v", err)
	}
	if err := WriteRunReportMarkdown(tmp, run); err != nil {
		t.Fatalf("WriteRunReportMarkdown() error = %v", err)
	}

	data, err := os.ReadFile(filepath.Join(tmp, "run-report.json"))
	if err != nil {
		t.Fatalf("ReadFile(run-report) error = %v", err)
	}
	content := string(data)
	if !strings.Contains(content, `"duration_ms": 1000`) {
		t.Fatalf("unexpected run-report content: %q", content)
	}

	mdData, err := os.ReadFile(filepath.Join(tmp, "run-report.md"))
	if err != nil {
		t.Fatalf("ReadFile(run-report.md) error = %v", err)
	}
	mdContent := string(mdData)
	if !strings.Contains(mdContent, "# Run Report") {
		t.Fatalf("unexpected run-report.md content: %q", mdContent)
	}
	if !strings.Contains(mdContent, "robots_fetch") {
		t.Fatalf("run-report.md missing error details: %q", mdContent)
	}
}
