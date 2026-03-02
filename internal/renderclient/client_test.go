package renderclient

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestRenderSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method = %s, want POST", r.Method)
		}
		resp := RenderResponse{
			RequestURL:  "https://example.com/docs",
			FinalURL:    "https://example.com/docs",
			Status:      200,
			ContentType: "text/html",
			Title:       "Docs",
			HTML:        "<html><title>Docs</title></html>",
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	c := New(server.URL, 2*time.Second, 1)
	got, err := c.Render(context.Background(), RenderRequest{URL: "https://example.com/docs"})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got.FinalURL != "https://example.com/docs" {
		t.Fatalf("FinalURL = %q, want %q", got.FinalURL, "https://example.com/docs")
	}
}

func TestRenderRetryOn5xx(t *testing.T) {
	var calls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&calls, 1)
		if n == 1 {
			http.Error(w, "temporary", http.StatusBadGateway)
			return
		}
		resp := RenderResponse{
			RequestURL:  "https://example.com/docs",
			FinalURL:    "https://example.com/docs",
			Status:      200,
			ContentType: "text/html",
			Title:       "Docs",
			HTML:        "<html></html>",
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	c := New(server.URL, 2*time.Second, 2)
	if _, err := c.Render(context.Background(), RenderRequest{URL: "https://example.com/docs"}); err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got, want := atomic.LoadInt32(&calls), int32(2); got != want {
		t.Fatalf("calls = %d, want %d", got, want)
	}
}

func TestRenderNoRetryOn4xx(t *testing.T) {
	var calls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		http.Error(w, "bad request", http.StatusBadRequest)
	}))
	defer server.Close()

	c := New(server.URL, 2*time.Second, 2)
	if _, err := c.Render(context.Background(), RenderRequest{URL: "https://example.com/docs"}); err == nil {
		t.Fatal("Render() expected error")
	}
	if got, want := atomic.LoadInt32(&calls), int32(1); got != want {
		t.Fatalf("calls = %d, want %d", got, want)
	}
}

func TestRenderMarksUnavailableService(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	url := server.URL
	server.Close()

	c := New(url, time.Second, 0)
	_, err := c.Render(context.Background(), RenderRequest{URL: "https://example.com/docs"})
	if err == nil {
		t.Fatal("Render() expected error")
	}
	if !errors.Is(err, ErrServiceUnavailable) {
		t.Fatalf("expected ErrServiceUnavailable, got %v", err)
	}
}
