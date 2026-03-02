package renderservice

import (
	"strings"
	"testing"
	"time"
)

func TestParseEndpointLocalhost(t *testing.T) {
	info, err := parseEndpoint("http://127.0.0.1:8000/render")
	if err != nil {
		t.Fatalf("parseEndpoint() error = %v", err)
	}
	if !info.Local {
		t.Fatal("Local expected true")
	}
	if got, want := info.HealthURL, "http://127.0.0.1:8000/health"; got != want {
		t.Fatalf("HealthURL = %q, want %q", got, want)
	}
}

func TestParseEndpointRemote(t *testing.T) {
	info, err := parseEndpoint("https://example.com/render")
	if err != nil {
		t.Fatalf("parseEndpoint() error = %v", err)
	}
	if info.Local {
		t.Fatal("Local expected false")
	}
	if got, want := info.HealthURL, "https://example.com:443/health"; got != want {
		t.Fatalf("HealthURL = %q, want %q", got, want)
	}
}

func TestParseEndpointInvalid(t *testing.T) {
	_, err := parseEndpoint("://broken")
	if err == nil {
		t.Fatal("expected parse error")
	}
}

func TestWithDefaultRenderEnvSetsCamoufox(t *testing.T) {
	env := withDefaultRenderEnv([]string{"FOO=bar"}, "127.0.0.1", "8000", 60*time.Second)
	all := strings.Join(env, "\n")
	if !strings.Contains(all, "URL2DOC_RENDER_BACKEND=camoufox") {
		t.Fatalf("expected camoufox backend in env: %q", all)
	}
	if !strings.Contains(all, "URL2DOC_RENDER_HOST=127.0.0.1") {
		t.Fatalf("expected host in env: %q", all)
	}
	if !strings.Contains(all, "URL2DOC_RENDER_PORT=8000") {
		t.Fatalf("expected port in env: %q", all)
	}
}

func TestWithDefaultRenderEnvKeepsExistingBackend(t *testing.T) {
	env := withDefaultRenderEnv([]string{"URL2DOC_RENDER_BACKEND=httpx"}, "127.0.0.1", "8000", 60*time.Second)
	all := strings.Join(env, "\n")
	if !strings.Contains(all, "URL2DOC_RENDER_BACKEND=httpx") {
		t.Fatalf("expected existing backend to be preserved: %q", all)
	}
}
