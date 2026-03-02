package writeout

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWriteMarkdown(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "vault", "example.com", "docs", "index.md")

	doc := Document{
		SourceURL:   "https://example.com/docs",
		FinalURL:    "https://example.com/docs",
		FetchedAt:   time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC),
		Title:       "Docs",
		ContentType: "text/html",
		Body:        "# Docs\n",
	}
	if err := WriteMarkdown(path, doc, false); err != nil {
		t.Fatalf("WriteMarkdown() error = %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "source: https://example.com/docs") {
		t.Fatalf("missing source metadata: %q", content)
	}
	if !strings.Contains(content, "# Docs") {
		t.Fatalf("missing body content: %q", content)
	}
}

func TestWriteMarkdownErrExists(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "doc.md")
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatalf("seed file error = %v", err)
	}
	err := WriteMarkdown(path, Document{Body: "test"}, false)
	if !errors.Is(err, ErrExists) {
		t.Fatalf("expected ErrExists, got %v", err)
	}
}
