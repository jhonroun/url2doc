package httpclient

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFetchReturnsHTMLContent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<html><head><title>Hello World</title></head><body><h1>Hello</h1></body></html>`))
	}))
	defer server.Close()

	c := New(5 * time.Second)
	resp, err := c.Fetch(context.Background(), server.URL)
	if err != nil {
		t.Fatalf("Fetch error = %v", err)
	}
	if resp.Status != 200 {
		t.Fatalf("expected status 200, got %d", resp.Status)
	}
	if resp.Title != "Hello World" {
		t.Fatalf("expected title %q, got %q", "Hello World", resp.Title)
	}
	if !strings.Contains(resp.HTML, "<h1>Hello</h1>") {
		t.Fatalf("response HTML missing expected content: %q", resp.HTML)
	}
	if resp.FinalURL == "" {
		t.Fatal("FinalURL should not be empty")
	}
}

func TestFetchFollowsRedirect(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/old":
			http.Redirect(w, r, "/new", http.StatusMovedPermanently)
		case "/new":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<html><head><title>New</title></head><body>new</body></html>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	c := New(5 * time.Second)
	resp, err := c.Fetch(context.Background(), server.URL+"/old")
	if err != nil {
		t.Fatalf("Fetch error = %v", err)
	}
	if !strings.HasSuffix(resp.FinalURL, "/new") {
		t.Fatalf("expected FinalURL to end with /new, got %q", resp.FinalURL)
	}
}

func TestFetchReturnsErrorOn404(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()

	c := New(5 * time.Second)
	_, err := c.Fetch(context.Background(), server.URL+"/missing")
	if err == nil {
		t.Fatal("expected error for 404 response")
	}
}

func TestFetchReturnsErrorForNonHTML(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"key":"value"}`))
	}))
	defer server.Close()

	c := New(5 * time.Second)
	_, err := c.Fetch(context.Background(), server.URL)
	if err == nil {
		t.Fatal("expected error for non-HTML response")
	}
	if !strings.Contains(err.Error(), "non-HTML") {
		t.Fatalf("unexpected error message: %v", err)
	}
}

func TestExtractTitle(t *testing.T) {
	cases := []struct {
		html  string
		title string
	}{
		{`<html><head><title>Simple Title</title></head></html>`, "Simple Title"},
		{`<html><head><title>  Whitespace  Title  </title></head></html>`, "Whitespace Title"},
		{`<html><head></head><body>no title</body></html>`, ""},
		{`<html><head><TITLE>Upper Case</TITLE></head></html>`, "Upper Case"},
	}
	for _, tc := range cases {
		got := extractTitle(tc.html)
		if got != tc.title {
			t.Errorf("extractTitle(%q) = %q, want %q", tc.html, got, tc.title)
		}
	}
}

func TestHumanSize(t *testing.T) {
	cases := []struct {
		n    int64
		want string
	}{
		{-1, "unknown"},
		{0, "0B"},
		{512, "512B"},
		{1024, "1.0KB"},
		{1536, "1.5KB"},
		{1024 * 1024, "1.0MB"},
	}
	for _, tc := range cases {
		got := humanSize(tc.n)
		if got != tc.want {
			t.Errorf("humanSize(%d) = %q, want %q", tc.n, got, tc.want)
		}
	}
}
