package robots

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func mustURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("url.Parse(%q) error = %v", raw, err)
	}
	return u
}

func TestAllowedByRobots(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte(`
User-agent: *
Disallow: /private/
Allow: /private/public/
`))
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer server.Close()

	c := NewChecker("url2doc-bot", 5*time.Second)
	allowed, err := c.Allowed(context.Background(), mustURL(t, server.URL+"/docs/"))
	if err != nil {
		t.Fatalf("Allowed() unexpected error = %v", err)
	}
	if !allowed {
		t.Fatal("expected /docs/ to be allowed")
	}

	allowed, err = c.Allowed(context.Background(), mustURL(t, server.URL+"/private/secret/"))
	if err != nil {
		t.Fatalf("Allowed() unexpected error = %v", err)
	}
	if allowed {
		t.Fatal("expected /private/secret/ to be disallowed")
	}

	allowed, err = c.Allowed(context.Background(), mustURL(t, server.URL+"/private/public/index.html"))
	if err != nil {
		t.Fatalf("Allowed() unexpected error = %v", err)
	}
	if !allowed {
		t.Fatal("expected /private/public/index.html to be allowed")
	}
}

func TestAllowedFallback404(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	c := NewChecker("url2doc-bot", 5*time.Second)
	allowed, err := c.Allowed(context.Background(), mustURL(t, server.URL+"/anything"))
	if err != nil {
		t.Fatalf("Allowed() unexpected error = %v", err)
	}
	if !allowed {
		t.Fatal("expected allow on robots 404")
	}
}

func TestAllowedUnauthorizedDenyAll(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer server.Close()

	c := NewChecker("url2doc-bot", 5*time.Second)
	allowed, err := c.Allowed(context.Background(), mustURL(t, server.URL+"/docs/"))
	if err != nil {
		t.Fatalf("Allowed() unexpected error = %v", err)
	}
	if allowed {
		t.Fatal("expected deny on robots 403")
	}
}
