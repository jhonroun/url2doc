package extract

import "testing"

func TestHrefsFromHTML(t *testing.T) {
	raw := `
<html><body>
  <a href="/docs">Docs</a>
  <a href="https://example.com/api">API</a>
  <a href="/docs">Dup</a>
  <a>Missing href</a>
</body></html>`

	got, err := HrefsFromHTML(raw)
	if err != nil {
		t.Fatalf("HrefsFromHTML() error = %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len(hrefs) = %d, want 2", len(got))
	}
	if got[0] != "/docs" || got[1] != "https://example.com/api" {
		t.Fatalf("unexpected hrefs: %#v", got)
	}
}
