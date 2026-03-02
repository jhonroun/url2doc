package mapurl

import (
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

func mustURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("url.Parse(%q) error = %v", raw, err)
	}
	return u
}

func TestToFilePathRoot(t *testing.T) {
	u := mustURL(t, "https://example.com/")
	got, err := ToFilePath("vault", u)
	if err != nil {
		t.Fatalf("ToFilePath() error = %v", err)
	}
	want := filepath.Join("vault", "example.com", "index.md")
	if got != want {
		t.Fatalf("ToFilePath() = %q, want %q", got, want)
	}
}

func TestToFilePathDirectory(t *testing.T) {
	u := mustURL(t, "https://example.com/docs/api/")
	got, err := ToFilePath("vault", u)
	if err != nil {
		t.Fatalf("ToFilePath() error = %v", err)
	}
	want := filepath.Join("vault", "example.com", "docs", "api", "index.md")
	if got != want {
		t.Fatalf("ToFilePath() = %q, want %q", got, want)
	}
}

func TestToFilePathLeafWithQuery(t *testing.T) {
	u := mustURL(t, "https://example.com/docs/page?tab=api&lang=en")
	got, err := ToFilePath("vault", u)
	if err != nil {
		t.Fatalf("ToFilePath() error = %v", err)
	}
	wantPrefix := filepath.Join("vault", "example.com", "docs") + string(filepath.Separator) + "page.q-"
	if !strings.HasPrefix(got, wantPrefix) || !strings.HasSuffix(got, ".md") {
		t.Fatalf("ToFilePath() = %q, expected prefix %q and .md suffix", got, wantPrefix)
	}
}

func TestToFilePathSanitizeHostPort(t *testing.T) {
	u := mustURL(t, "http://127.0.0.1:8080/docs/")
	got, err := ToFilePath("vault", u)
	if err != nil {
		t.Fatalf("ToFilePath() error = %v", err)
	}
	wantPart := filepath.Join("vault", "127.0.0.1_8080")
	if !strings.HasPrefix(got, wantPart) {
		t.Fatalf("ToFilePath() = %q, expected prefix %q", got, wantPart)
	}
}

func TestToFilePathNoDuplicateHostWhenOutDirMatchesHost(t *testing.T) {
	u := mustURL(t, "https://example.com/docs/")
	got, err := ToFilePath("example.com", u)
	if err != nil {
		t.Fatalf("ToFilePath() error = %v", err)
	}
	want := filepath.Join("example.com", "docs", "index.md")
	if got != want {
		t.Fatalf("ToFilePath() = %q, want %q", got, want)
	}
}
