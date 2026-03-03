package app

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"git.lemtech.ru/rusernam/url2doc/internal/report"
)

// postProcessPages is a post-crawl pass over every saved page that:
//  1. Strips markdown links to .md files that were not actually saved (broken
//     internal links caused by render errors, filters, robots, etc.).
//  2. Inserts a "← Up" nav link into each page's footer when the parent
//     directory's index.md was saved — instead of blindly adding it during
//     the crawl before knowing what will exist on disk.
func postProcessPages(outDir string, pages []report.Page) {
	if len(pages) == 0 {
		return
	}
	savedAbs := buildSavedSet(outDir, pages)
	for _, p := range pages {
		abs := filepath.Join(outDir, filepath.FromSlash(p.Path))
		data, err := os.ReadFile(abs)
		if err != nil {
			continue
		}
		content := string(data)
		content = addUpLink(content, abs, outDir, savedAbs)
		content = fixMDLinks(content, abs, savedAbs)
		if content != string(data) {
			_ = os.WriteFile(abs, []byte(content), 0o644)
		}
	}
}

// buildSavedSet returns a set of normalised absolute paths for all saved pages.
func buildSavedSet(outDir string, pages []report.Page) map[string]bool {
	set := make(map[string]bool, len(pages))
	for _, p := range pages {
		abs := normPath(filepath.Join(outDir, filepath.FromSlash(p.Path)))
		set[abs] = true
	}
	return set
}

// reFooterSitemap matches the sitemap-only footer line produced by appendNavFooter.
var reFooterSitemap = regexp.MustCompile(`\*\[Sitemap\]\(([^)]+)\)\*(\n?)$`)

// addUpLink rewrites the footer of a page to include a "← Up" link when the
// parent directory's index.md was actually saved during the crawl.
func addUpLink(content, absPath, outDir string, savedAbs map[string]bool) string {
	rel, err := filepath.Rel(outDir, absPath)
	if err != nil {
		return content
	}
	if strings.Count(filepath.ToSlash(rel), "/") <= 1 {
		return content // root-level page — no parent directory
	}

	// Parent index: one directory level up from the file's directory.
	parentIdx := filepath.Join(filepath.Dir(filepath.Dir(absPath)), "index.md")
	if !savedAbs[normPath(parentIdx)] {
		return content // parent was not saved — do not add broken link
	}

	relUp, err := filepath.Rel(filepath.Dir(absPath), parentIdx)
	if err != nil {
		return content
	}
	relUp = filepath.ToSlash(relUp)

	return reFooterSitemap.ReplaceAllStringFunc(content, func(match string) string {
		sub := reFooterSitemap.FindStringSubmatch(match)
		if len(sub) < 3 {
			return match
		}
		return fmt.Sprintf("*[← Up](%s) · [Sitemap](%s)*%s", relUp, sub[1], sub[2])
	})
}

// reMDLink matches markdown link syntax [text](href).
// Image links ![alt](src) are excluded by checking the preceding character.
var reMDLink = regexp.MustCompile(`\[([^\[\]]+)\]\(([^()]+)\)`)

// fixMDLinks strips relative .md links whose target file does not exist on disk
// (replacing [text](broken.md) with just "text").
func fixMDLinks(content, absPath string, savedAbs map[string]bool) string {
	dir := filepath.Dir(absPath)
	locs := reMDLink.FindAllStringIndex(content, -1)
	if len(locs) == 0 {
		return content
	}

	var b strings.Builder
	last := 0
	for _, loc := range locs {
		start, end := loc[0], loc[1]
		b.WriteString(content[last:start])
		match := content[start:end]

		// Preserve image links: ![alt](src)
		if start > 0 && content[start-1] == '!' {
			b.WriteString(match)
			last = end
			continue
		}

		sub := reMDLink.FindStringSubmatch(match)
		text, href := sub[1], sub[2]

		// Skip external links and pure anchor links.
		if isExternalOrAnchor(href) {
			b.WriteString(match)
			last = end
			continue
		}

		// Only validate links to .md files; leave images, json, etc. alone.
		hrefPath := stripFragment(href)
		if !strings.HasSuffix(strings.ToLower(hrefPath), ".md") {
			b.WriteString(match)
			last = end
			continue
		}

		// Resolve and check existence.
		target := normPath(filepath.Join(dir, filepath.FromSlash(hrefPath)))
		if savedAbs[target] {
			b.WriteString(match) // valid internal link
			last = end
			continue
		}
		// Also accept files that exist on disk but aren't tracked as pages
		// (e.g. sitemap.md, run-report.md written by the tool itself).
		if fileExists(filepath.Join(dir, filepath.FromSlash(hrefPath))) {
			b.WriteString(match)
			last = end
			continue
		}

		// Broken link — keep display text, drop the href.
		b.WriteString(text)
		last = end
	}
	b.WriteString(content[last:])
	return b.String()
}

func isExternalOrAnchor(href string) bool {
	return strings.HasPrefix(href, "http://") ||
		strings.HasPrefix(href, "https://") ||
		strings.HasPrefix(href, "#") ||
		strings.HasPrefix(href, "mailto:")
}

func stripFragment(href string) string {
	if i := strings.Index(href, "#"); i >= 0 {
		return href[:i]
	}
	return href
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func normPath(p string) string {
	return strings.ToLower(filepath.Clean(p))
}

// firstPagePath returns the relative path (from outDir) of the "entry" page —
// the saved page with the fewest directory levels, i.e. closest to the root.
// On a tie, lexicographic order picks the winner.
func firstPagePath(pages []report.Page) string {
	if len(pages) == 0 {
		return ""
	}
	best := pages[0]
	for _, p := range pages[1:] {
		di := strings.Count(best.Path, "/")
		dj := strings.Count(p.Path, "/")
		if dj < di || (dj == di && p.Path < best.Path) {
			best = p
		}
	}
	return best.Path
}
