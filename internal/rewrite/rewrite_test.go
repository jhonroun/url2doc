package rewrite

import (
	"net/url"
	"strings"
	"testing"

	"git.lemtech.ru/rusernam/url2doc/internal/urlfilter"
)

func mustURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("url.Parse(%q) error = %v", raw, err)
	}
	return u
}

func TestRewriteHTMLLinks(t *testing.T) {
	raw := `
<html><body>
  <a href="/docs/getting-started#install">Start</a>
  <a href="https://external.example.org/x">External</a>
  <a href="mailto:test@example.com">Mail</a>
</body></html>`

	source := mustURL(t, "https://example.com/docs/")
	allowed := map[string]struct{}{
		"example.com": {},
	}
	res, err := RewriteHTMLLinks(raw, source, Options{
		OutDir:       "vault",
		AllowedHosts: allowed,
		Filter: urlfilter.Options{
			DropTrackingQuery: true,
		},
	})
	if err != nil {
		t.Fatalf("RewriteHTMLLinks() error = %v", err)
	}

	if !strings.Contains(res.HTML, `href="getting-started/index.md#install"`) {
		t.Fatalf("rewritten html missing internal md href: %q", res.HTML)
	}
	if !strings.Contains(res.HTML, `href="https://external.example.org/x"`) {
		t.Fatalf("external link should stay untouched: %q", res.HTML)
	}
	if len(res.InternalTargets) != 1 {
		t.Fatalf("InternalTargets len = %d, want 1", len(res.InternalTargets))
	}
	if len(res.Edges) != 1 {
		t.Fatalf("Edges len = %d, want 1", len(res.Edges))
	}
	if res.SkippedHost != 1 {
		t.Fatalf("SkippedHost = %d, want 1", res.SkippedHost)
	}
}
