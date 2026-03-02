package config

import (
	"errors"
	"flag"
	"testing"
)

func TestParseWithPositionalStartDefaults(t *testing.T) {
	cfg, err := Parse([]string{"https://example.com/docs"})
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if got, want := len(cfg.Starts), 1; got != want {
		t.Fatalf("len(Starts) = %d, want %d", got, want)
	}
	if got, want := cfg.OutDir, "example.com"; got != want {
		t.Fatalf("OutDir = %q, want %q", got, want)
	}
	if got, want := cfg.MaxDepth, 50; got != want {
		t.Fatalf("MaxDepth = %d, want %d", got, want)
	}
}

func TestParseWithMultipleStartsDefaultsToVault(t *testing.T) {
	cfg, err := Parse([]string{"--start", "https://example.com/docs", "--start", "https://example.com/api"})
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if got, want := cfg.OutDir, "./vault"; got != want {
		t.Fatalf("OutDir = %q, want %q", got, want)
	}
}

func TestParseWithExplicitOut(t *testing.T) {
	cfg, err := Parse([]string{"https://example.com", "--out", "./out"})
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if got, want := cfg.OutDir, "./out"; got != want {
		t.Fatalf("OutDir = %q, want %q", got, want)
	}
}

func TestParseAllowsFlagsAfterPositionalStart(t *testing.T) {
	cfg, err := Parse([]string{"https://example.com", "--max-depth", "3", "--out", "./docs"})
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if got, want := cfg.MaxDepth, 3; got != want {
		t.Fatalf("MaxDepth = %d, want %d", got, want)
	}
	if got, want := cfg.OutDir, "./docs"; got != want {
		t.Fatalf("OutDir = %q, want %q", got, want)
	}
}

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
	if !cfg.CleanerUseDefaults {
		t.Fatal("CleanerUseDefaults = false, want true by default")
	}
	if !cfg.AutoRenderService {
		t.Fatal("AutoRenderService = false, want true by default")
	}
}

func TestParseRequiresStart(t *testing.T) {
	if _, err := Parse([]string{}); err == nil {
		t.Fatal("Parse() expected error for missing start URL")
	}
}

func TestParseRejectsInvalidConcurrency(t *testing.T) {
	if _, err := Parse([]string{"https://example.com", "--concurrency", "0"}); err == nil {
		t.Fatal("Parse() expected error for invalid --concurrency")
	}
}

func TestParseRejectsInvalidMaxDepth(t *testing.T) {
	if _, err := Parse([]string{"https://example.com", "--max-depth", "-2"}); err == nil {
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

func TestParseCleanerFlags(t *testing.T) {
	cfg, err := Parse([]string{
		"--start", "https://example.com",
		"--cleaner-use-default-rules=false",
		"--cleaner-drop-tag", "article-nav",
		"--cleaner-drop-tag", "menu",
		"--cleaner-drop-hint", "promo",
		"--cleaner-drop-selector", ".cookie-banner",
	})
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if cfg.CleanerUseDefaults {
		t.Fatal("CleanerUseDefaults expected false")
	}
	if got, want := len(cfg.CleanerDropTags), 2; got != want {
		t.Fatalf("len(CleanerDropTags) = %d, want %d", got, want)
	}
	if got, want := len(cfg.CleanerDropHints), 1; got != want {
		t.Fatalf("len(CleanerDropHints) = %d, want %d", got, want)
	}
	if got, want := len(cfg.CleanerDropSelectors), 1; got != want {
		t.Fatalf("len(CleanerDropSelectors) = %d, want %d", got, want)
	}
}

func TestParseVersionWithoutStart(t *testing.T) {
	cfg, err := Parse([]string{"--version"})
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if !cfg.ShowVersion {
		t.Fatal("ShowVersion expected true")
	}
}

func TestParseHelpReturnsErrHelp(t *testing.T) {
	_, err := Parse([]string{"--help"})
	if !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("expected flag.ErrHelp, got %v", err)
	}
}

func TestParseAutoRenderServiceFlag(t *testing.T) {
	cfg, err := Parse([]string{"https://example.com", "--auto-render-service=false"})
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if cfg.AutoRenderService {
		t.Fatal("AutoRenderService expected false")
	}
}
