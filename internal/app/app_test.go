package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"git.lemtech.ru/rusernam/url2doc/internal/config"
	"git.lemtech.ru/rusernam/url2doc/internal/mapurl"
	"git.lemtech.ru/rusernam/url2doc/internal/normalize"
	"git.lemtech.ru/rusernam/url2doc/internal/renderclient"
)

func TestRunCrawlsAndWritesMarkdown(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/render" {
			http.NotFound(w, r)
			return
		}
		var req renderclient.RenderRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		u, err := url.Parse(req.URL)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		html := `<html><body><h1>Root</h1></body></html>`
		switch u.Path {
		case "/docs/":
			html = `<html><body><h1>Docs</h1><a href="/docs/getting-started">Start</a><a href="https://external.example.org/x">Out</a></body></html>`
		case "/docs/getting-started/":
			html = `<html><body><h1>Getting Started</h1></body></html>`
		}

		resp := renderclient.RenderResponse{
			RequestURL:  req.URL,
			FinalURL:    u.String(),
			Status:      200,
			ContentType: "text/html; charset=utf-8",
			Title:       strings.TrimPrefix(u.Path, "/"),
			HTML:        html,
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	out := t.TempDir()
	cfg := config.Config{
		Starts:               []string{"https://example.com/docs"},
		OutDir:               out,
		Browser:              true,
		RenderEndpoint:       server.URL + "/render",
		Concurrency:          1,
		MaxPages:             10,
		MaxDepth:             -1,
		MaxVariantsPerPath:   30,
		CleanerUseDefaults:   true,
		CleanerDropSelectors: []string{".cookie-banner"},
		Overwrite:            true,
		RenderTimeout:        5 * time.Second,
		RenderRetryMax:       0,
		RenderWaitMS:         0,
		RespectRobots:        false,
		WriteRunReport:       true,
	}

	if err := Run(context.Background(), cfg); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	rootURL, err := normalize.NormalizeURL("https://example.com/docs/")
	if err != nil {
		t.Fatalf("normalize root error = %v", err)
	}
	rootPath, err := mapurl.ToFilePath(out, rootURL)
	if err != nil {
		t.Fatalf("map root path error = %v", err)
	}

	data, err := os.ReadFile(rootPath)
	if err != nil {
		t.Fatalf("ReadFile(root) error = %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "source: https://example.com/docs/") {
		t.Fatalf("root markdown missing source metadata: %q", content)
	}
	if !strings.Contains(content, "# Docs") {
		t.Fatalf("root markdown missing converted heading: %q", content)
	}
	if !strings.Contains(content, "[Start](getting-started/index.md)") {
		t.Fatalf("root markdown missing rewritten internal link: %q", content)
	}

	childURL, err := normalize.NormalizeURL("https://example.com/docs/getting-started/")
	if err != nil {
		t.Fatalf("normalize child error = %v", err)
	}
	childPath, err := mapurl.ToFilePath(out, childURL)
	if err != nil {
		t.Fatalf("map child path error = %v", err)
	}
	if _, err := os.Stat(childPath); err != nil {
		t.Fatalf("expected child markdown file, stat error = %v", err)
	}

	if _, err := os.Stat(filepath.Join(out, "sitemap.md")); err != nil {
		t.Fatalf("expected sitemap.md, stat error = %v", err)
	}
	graphPath := filepath.Join(out, "graph.json")
	graphData, err := os.ReadFile(graphPath)
	if err != nil {
		t.Fatalf("expected graph.json, read error = %v", err)
	}
	if !strings.Contains(string(graphData), `"from_url": "https://example.com/docs/"`) {
		t.Fatalf("graph.json missing edge source: %q", string(graphData))
	}

	reportPath := filepath.Join(out, "run-report.json")
	reportData, err := os.ReadFile(reportPath)
	if err != nil {
		t.Fatalf("expected run-report.json, read error = %v", err)
	}
	if !strings.Contains(string(reportData), `"saved": 2`) {
		t.Fatalf("run-report.json missing saved count: %q", string(reportData))
	}
	if _, err := os.Stat(filepath.Join(out, "run-report.md")); err != nil {
		t.Fatalf("expected run-report.md, stat error = %v", err)
	}
}

func TestRunRespectsRobotsAndReportsCounters(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte(`
User-agent: *
Disallow: /private/
Allow: /public/
`))
			return
		case "/render":
			var req renderclient.RenderRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			u, err := url.Parse(req.URL)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			html := `<html><body><h1>Root</h1></body></html>`
			switch u.Path {
			case "/docs/":
				html = `<html><body><h1>Docs</h1><a href="/public/page">Public</a><a href="/private/secret">Private</a></body></html>`
			case "/public/page/":
				html = `<html><body><h1>Public</h1></body></html>`
			case "/private/secret/":
				html = `<html><body><h1>Private</h1></body></html>`
			}

			resp := renderclient.RenderResponse{
				RequestURL:  req.URL,
				FinalURL:    u.String(),
				Status:      200,
				ContentType: "text/html; charset=utf-8",
				Title:       strings.TrimPrefix(u.Path, "/"),
				HTML:        html,
			}
			_ = json.NewEncoder(w).Encode(resp)
			return
		default:
			w.WriteHeader(http.StatusNotFound)
			return
		}
	}))
	defer server.Close()

	out := t.TempDir()
	cfg := config.Config{
		Starts:                []string{server.URL + "/docs"},
		OutDir:                out,
		Browser:               true,
		RenderEndpoint:        server.URL + "/render",
		Concurrency:           1,
		MaxPages:              10,
		MaxDepth:              -1,
		MaxVariantsPerPath:    30,
		DenyPathPrefixes:      nil,
		DropTrackingQuery:     true,
		TrackingParamPrefixes: nil,
		CleanerUseDefaults:    true,
		CleanerDropSelectors:  []string{".cookie-banner"},
		Overwrite:             true,
		RenderTimeout:         5 * time.Second,
		RenderRetryMax:        0,
		RenderWaitMS:          0,
		RespectRobots:         true,
		RobotsUserAgent:       "url2doc-bot",
		WriteRunReport:        true,
	}

	if err := Run(context.Background(), cfg); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	rootURL, err := normalize.NormalizeURL(server.URL + "/docs/")
	if err != nil {
		t.Fatalf("normalize root error = %v", err)
	}
	rootPath, err := mapurl.ToFilePath(out, rootURL)
	if err != nil {
		t.Fatalf("map root path error = %v", err)
	}
	if _, err := os.Stat(rootPath); err != nil {
		t.Fatalf("expected root markdown file, stat error = %v", err)
	}

	publicURL, err := normalize.NormalizeURL(server.URL + "/public/page/")
	if err != nil {
		t.Fatalf("normalize public error = %v", err)
	}
	publicPath, err := mapurl.ToFilePath(out, publicURL)
	if err != nil {
		t.Fatalf("map public path error = %v", err)
	}
	if _, err := os.Stat(publicPath); err != nil {
		t.Fatalf("expected public markdown file, stat error = %v", err)
	}

	privateURL, err := normalize.NormalizeURL(server.URL + "/private/secret/")
	if err != nil {
		t.Fatalf("normalize private error = %v", err)
	}
	privatePath, err := mapurl.ToFilePath(out, privateURL)
	if err != nil {
		t.Fatalf("map private path error = %v", err)
	}
	if _, err := os.Stat(privatePath); err == nil {
		t.Fatalf("private markdown should be blocked by robots, path=%s", privatePath)
	}

	reportData, err := os.ReadFile(filepath.Join(out, "run-report.json"))
	if err != nil {
		t.Fatalf("expected run-report.json, read error = %v", err)
	}
	var run map[string]any
	if err := json.Unmarshal(reportData, &run); err != nil {
		t.Fatalf("unmarshal run-report error = %v", err)
	}
	statsRaw, ok := run["stats"].(map[string]any)
	if !ok {
		t.Fatalf("run-report missing stats: %q", string(reportData))
	}
	skippedRaw, ok := statsRaw["skipped"].(map[string]any)
	if !ok {
		t.Fatalf("run-report missing skipped stats: %q", string(reportData))
	}
	robotsSkipped, ok := skippedRaw["robots_txt"].(float64)
	if !ok {
		t.Fatalf("run-report missing robots_txt skipped counter: %q", string(reportData))
	}
	if robotsSkipped < 1 {
		t.Fatalf("expected robots_txt skipped >= 1, got %v", robotsSkipped)
	}
	if _, err := os.Stat(filepath.Join(out, "run-report.md")); err != nil {
		t.Fatalf("expected run-report.md, stat error = %v", err)
	}
}

func TestRunReturnsHelpfulErrorWhenRenderServiceUnavailable(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	renderURL := server.URL
	server.Close()

	cfg := config.Config{
		Starts:             []string{"https://example.com/docs"},
		OutDir:             t.TempDir(),
		Browser:            true,
		RenderEndpoint:     renderURL,
		Concurrency:        1,
		MaxPages:           1,
		MaxDepth:           1,
		MaxVariantsPerPath: 30,
		DropTrackingQuery:  true,
		CleanerUseDefaults: true,
		RenderTimeout:      2 * time.Second,
		RenderRetryMax:     0,
		RenderWaitMS:       0,
		RespectRobots:      false,
		WriteRunReport:     false,
	}

	err := Run(context.Background(), cfg)
	if err == nil {
		t.Fatal("Run() expected error")
	}
	if !strings.Contains(err.Error(), "render service unavailable at") {
		t.Fatalf("unexpected error: %v", err)
	}
}

// TestRunGoHTTPClientCrawl verifies that the native Go HTTP client backend
// (Browser=false) crawls an httptest server and writes the expected Markdown.
func TestRunGoHTTPClientCrawl(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/docs/", "/docs":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<html><head><title>Docs</title></head><body><h1>Docs</h1><a href="/docs/guide/">Guide</a></body></html>`))
		case "/docs/guide/", "/docs/guide":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<html><head><title>Guide</title></head><body><h1>Guide</h1></body></html>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	out := t.TempDir()
	cfg := config.Config{
		Starts:             []string{server.URL + "/docs/"},
		OutDir:             out,
		Browser:            false, // native Go HTTP client
		Concurrency:        1,
		MaxPages:           10,
		MaxDepth:           -1,
		MaxVariantsPerPath: 30,
		CleanerUseDefaults: true,
		Overwrite:          true,
		RenderTimeout:      5 * time.Second,
		RenderRetryMax:     0,
		RespectRobots:      false,
		WriteRunReport:     true,
	}

	if err := Run(context.Background(), cfg); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	rootURL, err := normalize.NormalizeURL(server.URL + "/docs/")
	if err != nil {
		t.Fatalf("normalize root error = %v", err)
	}
	rootPath, err := mapurl.ToFilePath(out, rootURL)
	if err != nil {
		t.Fatalf("map root path error = %v", err)
	}

	data, err := os.ReadFile(rootPath)
	if err != nil {
		t.Fatalf("ReadFile(root) error = %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "# Docs") {
		t.Fatalf("root markdown missing heading: %q", content)
	}
	if !strings.Contains(content, "[Guide](guide/index.md)") {
		t.Fatalf("root markdown missing internal link: %q", content)
	}

	if _, err := os.Stat(filepath.Join(out, "run-report.json")); err != nil {
		t.Fatalf("expected run-report.json, stat error = %v", err)
	}
}
