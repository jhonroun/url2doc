package report

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Page struct {
	URL   string `json:"url"`
	Title string `json:"title"`
	Path  string `json:"path"`
}

type Edge struct {
	FromURL  string `json:"from_url"`
	ToURL    string `json:"to_url"`
	FromPath string `json:"from_path"`
	ToPath   string `json:"to_path"`
}

type Graph struct {
	Nodes []Page `json:"nodes"`
	Edges []Edge `json:"edges"`
}

func WriteSitemap(outDir string, pages []Page) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	sort.Slice(pages, func(i, j int) bool {
		return pages[i].Path < pages[j].Path
	})

	var b strings.Builder
	b.WriteString("# Sitemap\n\n")
	for _, p := range pages {
		title := strings.TrimSpace(p.Title)
		if title == "" {
			title = p.URL
		}
		b.WriteString(fmt.Sprintf("- [%s](%s) - `%s`\n", title, filepath.ToSlash(p.Path), p.URL))
	}

	return os.WriteFile(filepath.Join(outDir, "sitemap.md"), []byte(b.String()), 0o644)
}

func WriteGraph(outDir string, pages []Page, edges []Edge) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	sort.Slice(pages, func(i, j int) bool {
		return pages[i].URL < pages[j].URL
	})
	sort.Slice(edges, func(i, j int) bool {
		if edges[i].FromURL == edges[j].FromURL {
			return edges[i].ToURL < edges[j].ToURL
		}
		return edges[i].FromURL < edges[j].FromURL
	})

	graph := Graph{
		Nodes: pages,
		Edges: edges,
	}
	data, err := json.MarshalIndent(graph, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(filepath.Join(outDir, "graph.json"), data, 0o644)
}
