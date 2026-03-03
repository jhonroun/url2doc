package report

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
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

type RunConfig struct {
	Starts                []string `json:"starts"`
	OutDir                string   `json:"out_dir"`
	RenderEndpoint        string   `json:"render_endpoint"`
	AutoRenderService     bool     `json:"auto_render_service"`
	Browser               bool     `json:"browser"`
	Concurrency           int      `json:"concurrency"`
	MaxPages              int      `json:"max_pages"`
	MaxDepth              int      `json:"max_depth"`
	MaxVariantsPerPath    int      `json:"max_variants_per_path"`
	DenyPathPrefixes      []string `json:"deny_path_prefixes"`
	DropTrackingQuery     bool     `json:"drop_tracking_query"`
	TrackingParamPrefixes []string `json:"tracking_param_prefixes"`
	CleanerUseDefaults    bool     `json:"cleaner_use_default_rules"`
	CleanerDropTags       []string `json:"cleaner_drop_tags"`
	CleanerDropHints      []string `json:"cleaner_drop_hints"`
	CleanerDropSelectors  []string `json:"cleaner_drop_selectors"`
	Overwrite             bool     `json:"overwrite"`
	RenderTimeout         string   `json:"render_timeout"`
	RenderRetryMax        int      `json:"render_retry_max"`
	RenderWaitMS          int      `json:"render_wait_ms"`
	RespectRobots         bool     `json:"respect_robots"`
	RobotsUserAgent       string   `json:"robots_user_agent"`
}

type RunStats struct {
	Rendered int            `json:"rendered"`
	Saved    int            `json:"saved"`
	Skipped  map[string]int `json:"skipped"`
	Errors   map[string]int `json:"errors"`
	Filtered map[string]int `json:"filtered"`
}

type Artifacts struct {
	FirstPagePath   string `json:"first_page_path,omitempty"`
	SitemapPath     string `json:"sitemap_path"`
	GraphPath       string `json:"graph_path"`
	RunReportPath   string `json:"run_report_path"`
	RunReportMDPath string `json:"run_report_md_path"`
}

type RunReport struct {
	StartedAt  time.Time `json:"started_at"`
	FinishedAt time.Time `json:"finished_at"`
	DurationMS int64     `json:"duration_ms"`
	Config     RunConfig `json:"config"`
	Stats      RunStats  `json:"stats"`
	Pages      int       `json:"pages"`
	Edges      int       `json:"edges"`
	Artifacts  Artifacts `json:"artifacts"`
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

func WriteRunReport(outDir string, run RunReport) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(run, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(filepath.Join(outDir, "run-report.json"), data, 0o644)
}

func WriteRunReportMarkdown(outDir string, run RunReport) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	var b strings.Builder
	b.WriteString("# Run Report\n\n")
	b.WriteString(fmt.Sprintf("- Started: `%s`\n", run.StartedAt.Format(time.RFC3339)))
	b.WriteString(fmt.Sprintf("- Finished: `%s`\n", run.FinishedAt.Format(time.RFC3339)))
	b.WriteString(fmt.Sprintf("- Duration: `%d ms`\n", run.DurationMS))
	b.WriteString(fmt.Sprintf("- Pages: `%d`\n", run.Pages))
	b.WriteString(fmt.Sprintf("- Edges: `%d`\n", run.Edges))
	b.WriteString("\n## Totals\n\n")
	b.WriteString(fmt.Sprintf("- Rendered: `%d`\n", run.Stats.Rendered))
	b.WriteString(fmt.Sprintf("- Saved: `%d`\n", run.Stats.Saved))

	b.WriteString("\n## Skipped\n\n")
	writeMapSection(&b, run.Stats.Skipped)

	b.WriteString("\n## Errors\n\n")
	writeMapSection(&b, run.Stats.Errors)

	b.WriteString("\n## Filtered\n\n")
	writeMapSection(&b, run.Stats.Filtered)

	b.WriteString("\n## Artifacts\n\n")
	if run.Artifacts.FirstPagePath != "" {
		b.WriteString(fmt.Sprintf("- Start reading: [%s](%s)\n",
			run.Artifacts.FirstPagePath, run.Artifacts.FirstPagePath))
	}
	if run.Artifacts.SitemapPath != "" {
		b.WriteString("- Sitemap: [sitemap.md](sitemap.md)\n")
	}
	if run.Artifacts.GraphPath != "" {
		b.WriteString("- Graph: [graph.json](graph.json)\n")
	}
	if run.Artifacts.RunReportPath != "" {
		b.WriteString("- Run report JSON: [run-report.json](run-report.json)\n")
	}

	data := []byte(b.String())
	return os.WriteFile(filepath.Join(outDir, "run-report.md"), data, 0o644)
}

func writeMapSection(b *strings.Builder, values map[string]int) {
	if len(values) == 0 {
		b.WriteString("- (none)\n")
		return
	}
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		b.WriteString(fmt.Sprintf("- %s: `%d`\n", k, values[k]))
	}
}
