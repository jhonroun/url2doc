package config

import "testing"

func TestParseOK(t *testing.T) {
	cfg, err := Parse([]string{
		"--start", "https://example.com/docs",
		"--start", "https://example.com/api",
		"--concurrency", "4",
		"--deny-path-prefix", "/search",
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
	if got, want := len(cfg.DenyPathPrefixes), 1; got != want {
		t.Fatalf("len(DenyPathPrefixes) = %d, want %d", got, want)
	}
	if !cfg.DropTrackingQuery {
		t.Fatal("DropTrackingQuery = false, want true by default")
	}
	if got := len(cfg.TrackingParamPrefixes); got == 0 {
		t.Fatal("TrackingParamPrefixes should have defaults")
	}
	if cfg.RobotsUserAgent == "" {
		t.Fatal("RobotsUserAgent should have default value")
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

func TestParseCustomTrackingPrefixes(t *testing.T) {
	cfg, err := Parse([]string{
		"--start", "https://example.com",
		"--tracking-param-prefix", "utm_",
		"--tracking-param-prefix", "ref_",
	})
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if got, want := len(cfg.TrackingParamPrefixes), 2; got != want {
		t.Fatalf("len(TrackingParamPrefixes) = %d, want %d", got, want)
	}
}

func TestParseRejectsEmptyRobotsUserAgent(t *testing.T) {
	if _, err := Parse([]string{"--start", "https://example.com", "--robots-user-agent", "   "}); err == nil {
		t.Fatal("Parse() expected error for empty --robots-user-agent")
	}
}
