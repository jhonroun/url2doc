package crawl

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

func TestFrontierDuplicate(t *testing.T) {
	f, err := NewFrontier(2)
	if err != nil {
		t.Fatalf("NewFrontier() error = %v", err)
	}
	u := mustURL(t, "https://example.com/docs/?a=1")
	if ok, reason := f.Enqueue(u, 0); !ok {
		t.Fatalf("Enqueue() first = false, reason=%s", reason)
	}
	if ok, reason := f.Enqueue(u, 0); ok || reason != "visited" {
		t.Fatalf("Enqueue() duplicate = %v, reason=%s", ok, reason)
	}
}

func TestFrontierMaxVariantsPerPath(t *testing.T) {
	f, err := NewFrontier(2)
	if err != nil {
		t.Fatalf("NewFrontier() error = %v", err)
	}

	u1 := mustURL(t, "https://example.com/docs/?a=1")
	u2 := mustURL(t, "https://example.com/docs/?a=2")
	u3 := mustURL(t, "https://example.com/docs/?a=3")

	if ok, _ := f.Enqueue(u1, 0); !ok {
		t.Fatal("expected u1 enqueue ok")
	}
	if ok, _ := f.Enqueue(u2, 0); !ok {
		t.Fatal("expected u2 enqueue ok")
	}
	if ok, reason := f.Enqueue(u3, 0); ok || reason != "max_variants_per_path" {
		t.Fatalf("expected max_variants_per_path, got ok=%v reason=%s", ok, reason)
	}
}

func TestFrontierQueueOrder(t *testing.T) {
	f, err := NewFrontier(3)
	if err != nil {
		t.Fatalf("NewFrontier() error = %v", err)
	}

	u1 := mustURL(t, "https://example.com/docs/")
	u2 := mustURL(t, "https://example.com/api/")

	f.Enqueue(u1, 0)
	f.Enqueue(u2, 1)

	i1, ok := f.Dequeue()
	if !ok || i1.URL.String() != u1.String() || i1.Depth != 0 {
		t.Fatalf("first dequeue mismatch: ok=%v url=%v depth=%d", ok, i1.URL, i1.Depth)
	}

	i2, ok := f.Dequeue()
	if !ok || i2.URL.String() != u2.String() || i2.Depth != 1 {
		t.Fatalf("second dequeue mismatch: ok=%v url=%v depth=%d", ok, i2.URL, i2.Depth)
	}

	if _, ok := f.Dequeue(); ok {
		t.Fatal("expected empty queue")
	}
}
