package convert

import (
	"strings"
	"testing"
)

func TestCleanHTMLRemovesLayoutNoise(t *testing.T) {
	raw := `
<html><body>
  <header>Global header</header>
  <nav class="top-nav">Menu</nav>
  <aside id="sidebar">Sidebar links</aside>
  <main>
    <h1>Docs</h1>
    <p>Core content</p>
  </main>
  <footer>Footer info</footer>
</body></html>`

	clean, err := CleanHTML(raw)
	if err != nil {
		t.Fatalf("CleanHTML() error = %v", err)
	}
	if strings.Contains(clean, "Global header") {
		t.Fatalf("clean html should not contain header: %q", clean)
	}
	if strings.Contains(clean, "Sidebar links") {
		t.Fatalf("clean html should not contain sidebar: %q", clean)
	}
	if !strings.Contains(clean, "Core content") {
		t.Fatalf("clean html should keep main content: %q", clean)
	}
}

func TestHTMLToMarkdownUsesCleanHTML(t *testing.T) {
	raw := `
<html><body>
  <nav>Menu</nav>
  <main><h1>Title</h1><p>Body</p></main>
</body></html>`

	md, err := HTMLToMarkdown(raw)
	if err != nil {
		t.Fatalf("HTMLToMarkdown() error = %v", err)
	}
	if strings.Contains(md, "Menu") {
		t.Fatalf("markdown should not contain nav content: %q", md)
	}
	if !strings.Contains(md, "# Title") {
		t.Fatalf("markdown missing heading: %q", md)
	}
}

func TestCleanHTMLWithCustomRulesOnly(t *testing.T) {
	raw := `
<html><body>
  <nav>Menu</nav>
  <div class="promo-banner">Promo</div>
  <main><h1>Body</h1></main>
</body></html>`

	clean, err := CleanHTMLWithOptions(raw, Options{
		UseDefaultRules: false,
		DropTags:        []string{"nav"},
		DropHints:       []string{"promo"},
		DropAriaHidden:  false,
	})
	if err != nil {
		t.Fatalf("CleanHTMLWithOptions() error = %v", err)
	}
	if strings.Contains(clean, "Menu") {
		t.Fatalf("clean html should drop custom tag rule: %q", clean)
	}
	if strings.Contains(clean, "Promo") {
		t.Fatalf("clean html should drop custom hint rule: %q", clean)
	}
	if !strings.Contains(clean, "Body") {
		t.Fatalf("clean html should keep main content: %q", clean)
	}
}

func TestHTMLToMarkdownWithOptionsCanDisableDefaultRules(t *testing.T) {
	raw := `
<html><body>
  <nav>Menu</nav>
  <main><h1>Title</h1></main>
</body></html>`

	md, err := HTMLToMarkdownWithOptions(raw, Options{
		UseDefaultRules: false,
		DropTags:        nil,
		DropHints:       nil,
		DropAriaHidden:  false,
	})
	if err != nil {
		t.Fatalf("HTMLToMarkdownWithOptions() error = %v", err)
	}
	if !strings.Contains(md, "Menu") {
		t.Fatalf("markdown should contain nav when defaults disabled: %q", md)
	}
}

func TestCleanHTMLWithSelectorRules(t *testing.T) {
	raw := `
<html><body>
  <div class="cookie-banner">Cookie</div>
  <main><h1>Title</h1></main>
</body></html>`

	clean, err := CleanHTMLWithOptions(raw, Options{
		UseDefaultRules: false,
		DropSelectors:   []string{".cookie-banner"},
		DropAriaHidden:  false,
	})
	if err != nil {
		t.Fatalf("CleanHTMLWithOptions() error = %v", err)
	}
	if strings.Contains(clean, "Cookie") {
		t.Fatalf("clean html should drop selector match: %q", clean)
	}
	if !strings.Contains(clean, "Title") {
		t.Fatalf("clean html should keep title: %q", clean)
	}
}

// TestCleanHTMLHintTokenMatching verifies that hint matching uses token-level
// (not substring) comparison so that, e.g., "nav" does not match the body
// class "navigation-with-keyboard" and wipe out the entire page body, while
// still correctly removing "top-nav" sidebars and TOC sections.
func TestCleanHTMLHintTokenMatching(t *testing.T) {
	raw := `
<html><body class="navigation-with-keyboard">
  <h2 class="anchor anchorwithstickynavbar_x">Content heading</h2>
  <div class="top-nav">Side nav</div>
  <div class="theme-doc-toc-mobile">TOC mobile</div>
  <main><p>Main content</p></main>
</body></html>`

	clean, err := CleanHTML(raw)
	if err != nil {
		t.Fatalf("CleanHTML() error = %v", err)
	}
	if !strings.Contains(clean, "Content heading") {
		t.Errorf("body class 'navigation-with-keyboard' must not trigger 'nav' hint removal: %q", clean)
	}
	if !strings.Contains(clean, "Content heading") {
		t.Errorf("class 'anchorwithstickynavbar_x' must not match 'navbar' hint: %q", clean)
	}
	if !strings.Contains(clean, "Main content") {
		t.Errorf("main content must survive cleaning: %q", clean)
	}
	if strings.Contains(clean, "Side nav") {
		t.Errorf("class 'top-nav' should be removed by 'nav' hint: %q", clean)
	}
	if strings.Contains(clean, "TOC mobile") {
		t.Errorf("class 'theme-doc-toc-mobile' should be removed by 'toc' hint: %q", clean)
	}
}

func TestCleanHTMLWithInvalidSelector(t *testing.T) {
	raw := `<html><body><div>Body</div></body></html>`
	_, err := CleanHTMLWithOptions(raw, Options{
		UseDefaultRules: false,
		DropSelectors:   []string{"div["},
		DropAriaHidden:  false,
	})
	if err == nil {
		t.Fatal("expected error for invalid selector")
	}
}

func TestHTMLToMarkdownRendersTable(t *testing.T) {
	raw := `<html><body>
<table>
  <thead><tr><th>Name</th><th>Value</th></tr></thead>
  <tbody>
    <tr><td>foo</td><td>bar</td></tr>
    <tr><td>baz</td><td>qux</td></tr>
  </tbody>
</table>
</body></html>`

	md, err := HTMLToMarkdown(raw)
	if err != nil {
		t.Fatalf("HTMLToMarkdown() error = %v", err)
	}
	// GFM table plugin must produce pipe-separated rows, not flat text.
	if !strings.Contains(md, "|") {
		t.Fatalf("markdown should contain pipe characters for GFM table: %q", md)
	}
	if !strings.Contains(md, "foo") || !strings.Contains(md, "bar") {
		t.Fatalf("table cell content missing from markdown: %q", md)
	}
}

func TestHTMLToMarkdownCollapsesExcessiveBlankLines(t *testing.T) {
	// Multiple adjacent block elements should not produce 3+ blank lines.
	raw := `<html><body><p>A</p><p>B</p><p>C</p></body></html>`
	out, err := HTMLToMarkdown(raw)
	if err != nil {
		t.Fatalf("HTMLToMarkdown() error = %v", err)
	}
	if strings.Contains(out, "\n\n\n") {
		t.Fatalf("output should not have 3+ consecutive newlines: %q", out)
	}
}
