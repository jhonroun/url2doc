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
