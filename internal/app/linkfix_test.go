package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"git.lemtech.ru/rusernam/url2doc/internal/report"
)

// ── fixMDLinks ────────────────────────────────────────────────────────────────

func TestFixMDLinksRemovesBrokenLink(t *testing.T) {
	tmp := t.TempDir()
	absPath := filepath.Join(tmp, "index.md")
	savedAbs := map[string]bool{normPath(absPath): true}

	content := "See [missing page](./missing.md) for details."
	got := fixMDLinks(content, absPath, savedAbs)
	if strings.Contains(got, "(./missing.md)") {
		t.Fatalf("broken link href should be removed: %q", got)
	}
	if !strings.Contains(got, "missing page") {
		t.Fatalf("link text should be preserved: %q", got)
	}
}

func TestFixMDLinksKeepsValidLink(t *testing.T) {
	tmp := t.TempDir()
	absPath := filepath.Join(tmp, "index.md")
	targetPath := filepath.Join(tmp, "other.md")
	savedAbs := map[string]bool{
		normPath(absPath):   true,
		normPath(targetPath): true,
	}

	content := "See [other](./other.md) page."
	got := fixMDLinks(content, absPath, savedAbs)
	if got != content {
		t.Fatalf("valid link should be unchanged: got %q", got)
	}
}

func TestFixMDLinksPreservesExternalLinks(t *testing.T) {
	tmp := t.TempDir()
	absPath := filepath.Join(tmp, "index.md")
	savedAbs := map[string]bool{normPath(absPath): true}

	content := "See [external](https://example.com/page.md) link."
	got := fixMDLinks(content, absPath, savedAbs)
	if got != content {
		t.Fatalf("external link should be unchanged: %q", got)
	}
}

func TestFixMDLinksPreservesAnchorLinks(t *testing.T) {
	tmp := t.TempDir()
	absPath := filepath.Join(tmp, "index.md")
	savedAbs := map[string]bool{normPath(absPath): true}

	content := "Jump to [section](#heading)."
	got := fixMDLinks(content, absPath, savedAbs)
	if got != content {
		t.Fatalf("anchor link should be unchanged: %q", got)
	}
}

func TestFixMDLinksPreservesImageLinks(t *testing.T) {
	tmp := t.TempDir()
	absPath := filepath.Join(tmp, "index.md")
	savedAbs := map[string]bool{normPath(absPath): true}

	content := "![diagram](./missing.md)" // not a real image but tests the ! guard
	got := fixMDLinks(content, absPath, savedAbs)
	if got != content {
		t.Fatalf("image link preceded by '!' should be unchanged: %q", got)
	}
}

func TestFixMDLinksKeepsDiskFiles(t *testing.T) {
	tmp := t.TempDir()
	absPath := filepath.Join(tmp, "index.md")
	// sitemap.md exists on disk but is not in savedAbs (it's a tool artifact)
	sitemapPath := filepath.Join(tmp, "sitemap.md")
	if err := os.WriteFile(sitemapPath, []byte("# Sitemap\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	savedAbs := map[string]bool{normPath(absPath): true}

	content := "*[Sitemap](sitemap.md)*"
	got := fixMDLinks(content, absPath, savedAbs)
	if got != content {
		t.Fatalf("link to existing disk file should be preserved: %q", got)
	}
}

// ── addUpLink ─────────────────────────────────────────────────────────────────

func TestAddUpLinkAddsWhenParentExists(t *testing.T) {
	tmp := t.TempDir()
	// Structure: tmp/docs/api/index.md; parent is tmp/docs/index.md
	absPath := filepath.Join(tmp, "docs", "api", "index.md")
	parentIdx := filepath.Join(tmp, "docs", "index.md")
	savedAbs := map[string]bool{
		normPath(absPath):  true,
		normPath(parentIdx): true,
	}

	content := "Body\n\n---\n*[Sitemap](../../sitemap.md)*\n"
	got := addUpLink(content, absPath, tmp, savedAbs)
	if !strings.Contains(got, "← Up") {
		t.Fatalf("expected '← Up' link when parent exists: %q", got)
	}
	if !strings.Contains(got, "Sitemap") {
		t.Fatalf("Sitemap link must be preserved: %q", got)
	}
}

func TestAddUpLinkSkipsWhenParentMissing(t *testing.T) {
	tmp := t.TempDir()
	absPath := filepath.Join(tmp, "docs", "api", "index.md")
	savedAbs := map[string]bool{normPath(absPath): true}
	// docs/index.md not saved

	content := "Body\n\n---\n*[Sitemap](../../sitemap.md)*\n"
	got := addUpLink(content, absPath, tmp, savedAbs)
	if strings.Contains(got, "← Up") {
		t.Fatalf("'← Up' should not appear when parent was not saved: %q", got)
	}
}

func TestAddUpLinkSkipsRootPage(t *testing.T) {
	tmp := t.TempDir()
	absPath := filepath.Join(tmp, "docs", "index.md")
	savedAbs := map[string]bool{normPath(absPath): true}

	content := "Body\n\n---\n*[Sitemap](../sitemap.md)*\n"
	got := addUpLink(content, absPath, tmp, savedAbs)
	if strings.Contains(got, "← Up") {
		t.Fatalf("root-level page should not get '← Up': %q", got)
	}
}

// ── firstPagePath ─────────────────────────────────────────────────────────────

func TestFirstPagePathPicksShallowPage(t *testing.T) {
	pages := []report.Page{
		{Path: "example.com/docs/api/index.md"},
		{Path: "example.com/docs/index.md"},
		{Path: "example.com/index.md"},
	}
	got := firstPagePath(pages)
	if got != "example.com/index.md" {
		t.Fatalf("expected shallowest page, got %q", got)
	}
}

func TestFirstPagePathEmptySlice(t *testing.T) {
	if got := firstPagePath(nil); got != "" {
		t.Fatalf("expected empty string for nil pages, got %q", got)
	}
}
