package urlfilter

import (
	"net/url"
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

func TestApplyDropsTrackingQuery(t *testing.T) {
	in := mustURL(t, "https://example.com/docs/?utm_source=x&a=1&gclid=abc")
	res := Apply(in, Options{
		DropTrackingQuery: true,
	})
	if !res.Kept {
		t.Fatalf("expected kept=true, reason=%s", res.SkipReason)
	}
	if !res.Changed {
		t.Fatal("expected changed=true after dropping tracking params")
	}
	if got, want := res.URL.String(), "https://example.com/docs/?a=1"; got != want {
		t.Fatalf("URL = %q, want %q", got, want)
	}
}

func TestApplyDeniedPath(t *testing.T) {
	in := mustURL(t, "https://example.com/search/?q=abc")
	res := Apply(in, Options{
		DenyPathPrefixes: []string{"/search", "/tags"},
	})
	if res.Kept {
		t.Fatal("expected denied path to be skipped")
	}
	if res.SkipReason != "denied_path" {
		t.Fatalf("SkipReason = %q, want denied_path", res.SkipReason)
	}
}

func TestApplyKeepsNonDeniedPath(t *testing.T) {
	in := mustURL(t, "https://example.com/docs/search-guide/")
	res := Apply(in, Options{
		DenyPathPrefixes: []string{"/search"},
	})
	if !res.Kept {
		t.Fatalf("expected kept=true, reason=%s", res.SkipReason)
	}
	if got, want := res.URL.String(), "https://example.com/docs/search-guide/"; got != want {
		t.Fatalf("URL = %q, want %q", got, want)
	}
}
