package normalize

import (
	"net/url"
	"testing"
)

func TestNormalizeURLSortsQueryAndRemovesFragment(t *testing.T) {
	got, err := NormalizeURL("HTTPS://Example.COM/docs?a=2&b=1&a=1#section")
	if err != nil {
		t.Fatalf("NormalizeURL() error = %v", err)
	}
	want := "https://example.com/docs/?a=1&a=2&b=1"
	if got.String() != want {
		t.Fatalf("NormalizeURL() = %q, want %q", got.String(), want)
	}
}

func TestNormalizeURLKeepsFilePathWithoutTrailingSlash(t *testing.T) {
	got, err := NormalizeURL("https://example.com/docs/index.html")
	if err != nil {
		t.Fatalf("NormalizeURL() error = %v", err)
	}
	want := "/docs/index.html"
	if got.Path != want {
		t.Fatalf("Path = %q, want %q", got.Path, want)
	}
}

func TestResolveAndNormalize(t *testing.T) {
	base, _ := url.Parse("https://example.com/docs/")
	got, err := ResolveAndNormalize(base, "../api?z=2&z=1")
	if err != nil {
		t.Fatalf("ResolveAndNormalize() error = %v", err)
	}
	want := "https://example.com/api/?z=1&z=2"
	if got.String() != want {
		t.Fatalf("ResolveAndNormalize() = %q, want %q", got.String(), want)
	}
}

func TestIsCrawlableHref(t *testing.T) {
	cases := []struct {
		href string
		ok   bool
	}{
		{"", false},
		{"#x", false},
		{"mailto:test@example.com", false},
		{"tel:+123456", false},
		{"javascript:void(0)", false},
		{"/docs", true},
	}
	for _, tc := range cases {
		if got := IsCrawlableHref(tc.href); got != tc.ok {
			t.Fatalf("IsCrawlableHref(%q) = %v, want %v", tc.href, got, tc.ok)
		}
	}
}

func TestIsSameHost(t *testing.T) {
	a, _ := url.Parse("https://docs.example.com/x")
	b, _ := url.Parse("https://docs.example.com/y")
	c, _ := url.Parse("https://api.docs.example.com/y")
	if !IsSameHost(a, b) {
		t.Fatal("IsSameHost() expected true for same host")
	}
	if IsSameHost(a, c) {
		t.Fatal("IsSameHost() expected false for different host")
	}
}
