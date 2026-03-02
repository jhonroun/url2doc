package config

import "testing"

func TestParseOK(t *testing.T) {
	cfg, err := Parse([]string{
		"--start", "https://example.com/docs",
		"--start", "https://example.com/api",
		"--concurrency", "4",
	})
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if got, want := len(cfg.Starts), 2; got != want {
		t.Fatalf("len(Starts) = %d, want %d", got, want)
	}
	if got, want := cfg.Concurrency, 4; got != want {
		t.Fatalf("Concurrency = %d, want %d", got, want)
	}
}

func TestParseRequiresStart(t *testing.T) {
	if _, err := Parse([]string{}); err == nil {
		t.Fatal("Parse() expected error for missing --start")
	}
}

func TestParseRejectsInvalidConcurrency(t *testing.T) {
	if _, err := Parse([]string{"--start", "https://example.com", "--concurrency", "0"}); err == nil {
		t.Fatal("Parse() expected error for invalid --concurrency")
	}
}

func TestParseRejectsInvalidMaxDepth(t *testing.T) {
	if _, err := Parse([]string{"--start", "https://example.com", "--max-depth", "-2"}); err == nil {
		t.Fatal("Parse() expected error for invalid --max-depth")
	}
}
