package convert

import (
	"strings"
	"testing"
)

func TestHTMLToMarkdown(t *testing.T) {
	raw := `<html><body><h1>Title</h1><p>Hello <a href="https://example.com">world</a></p></body></html>`
	got, err := HTMLToMarkdown(raw)
	if err != nil {
		t.Fatalf("HTMLToMarkdown() error = %v", err)
	}
	if !strings.Contains(got, "# Title") {
		t.Fatalf("markdown missing heading: %q", got)
	}
	if !strings.Contains(got, "[world](https://example.com)") {
		t.Fatalf("markdown missing link: %q", got)
	}
}
