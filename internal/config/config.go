package config

import (
	"errors"
	"flag"
	"fmt"
	"strings"
	"time"
)

type Config struct {
	Starts                []string
	OutDir                string
	RenderEndpoint        string
	Concurrency           int
	MaxPages              int
	MaxDepth              int
	MaxVariantsPerPath    int
	DenyPathPrefixes      []string
	DropTrackingQuery     bool
	TrackingParamPrefixes []string
	CleanerUseDefaults    bool
	CleanerDropTags       []string
	CleanerDropHints      []string
	CleanerDropSelectors  []string
	Overwrite             bool
	RenderTimeout         time.Duration
	RenderRetryMax        int
	RenderWaitMS          int
	RespectRobots         bool
	RobotsUserAgent       string
	WriteRunReport        bool
}

type stringSlice []string

func (s *stringSlice) String() string {
	return strings.Join(*s, ",")
}

func (s *stringSlice) Set(value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return errors.New("start URL cannot be empty")
	}
	*s = append(*s, value)
	return nil
}

func Parse(args []string) (Config, error) {
	fs := flag.NewFlagSet("url2doc", flag.ContinueOnError)

	var starts stringSlice
	var denyPathPrefixes stringSlice
	var trackingParamPrefixes stringSlice
	var cleanerDropTags stringSlice
	var cleanerDropHints stringSlice
	var cleanerDropSelectors stringSlice
	cfg := Config{}
	fs.Var(&starts, "start", "Start URL. Repeatable.")
	fs.Var(&denyPathPrefixes, "deny-path-prefix", "Skip URL if normalized path starts with prefix. Repeatable.")
	fs.Var(&trackingParamPrefixes, "tracking-param-prefix", "Query param prefix to drop when --drop-tracking-query=true. Repeatable.")
	fs.Var(&cleanerDropTags, "cleaner-drop-tag", "HTML tag to drop during content cleanup. Repeatable.")
	fs.Var(&cleanerDropHints, "cleaner-drop-hint", "Substring hint for class/id/role to drop during content cleanup. Repeatable.")
	fs.Var(&cleanerDropSelectors, "cleaner-drop-selector", "CSS selector to drop during content cleanup. Repeatable.")
	fs.StringVar(&cfg.OutDir, "out", "./vault", "Output directory.")
	fs.StringVar(&cfg.RenderEndpoint, "render-url", "http://127.0.0.1:8000/render", "Render service endpoint.")
	fs.IntVar(&cfg.Concurrency, "concurrency", 2, "Number of concurrent workers.")
	fs.IntVar(&cfg.MaxPages, "max-pages", 2000, "Maximum number of pages to save.")
	fs.IntVar(&cfg.MaxDepth, "max-depth", -1, "Maximum crawl depth (-1 means unlimited).")
	fs.IntVar(&cfg.MaxVariantsPerPath, "max-variants-per-path", 30, "Maximum URL query variants per normalized path.")
	fs.BoolVar(&cfg.DropTrackingQuery, "drop-tracking-query", true, "Drop known tracking query params.")
	fs.BoolVar(&cfg.CleanerUseDefaults, "cleaner-use-default-rules", true, "Use default HTML cleanup rules before conversion.")
	fs.BoolVar(&cfg.Overwrite, "overwrite", false, "Overwrite existing markdown files.")
	fs.DurationVar(&cfg.RenderTimeout, "render-timeout", 30*time.Second, "Render request timeout.")
	fs.IntVar(&cfg.RenderRetryMax, "render-retry-max", 2, "Render retries for timeout/5xx.")
	fs.IntVar(&cfg.RenderWaitMS, "render-wait-ms", 1500, "Render wait in milliseconds.")
	fs.BoolVar(&cfg.RespectRobots, "respect-robots", true, "Respect robots.txt directives.")
	fs.StringVar(&cfg.RobotsUserAgent, "robots-user-agent", "url2doc-bot", "User-Agent value for robots.txt checks.")
	fs.BoolVar(&cfg.WriteRunReport, "write-run-report", true, "Write run-report.json in output directory.")

	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}

	cfg.Starts = starts
	cfg.DenyPathPrefixes = denyPathPrefixes
	cfg.CleanerDropTags = cleanerDropTags
	cfg.CleanerDropHints = cleanerDropHints
	cfg.CleanerDropSelectors = cleanerDropSelectors
	if len(trackingParamPrefixes) == 0 {
		cfg.TrackingParamPrefixes = []string{
			"utm_",
			"fbclid",
			"gclid",
			"msclkid",
			"mc_cid",
			"mc_eid",
			"_hsenc",
			"_hsmi",
		}
	} else {
		cfg.TrackingParamPrefixes = trackingParamPrefixes
	}
	if len(cfg.Starts) == 0 {
		return Config{}, errors.New("at least one --start URL is required")
	}
	if cfg.Concurrency < 1 {
		return Config{}, fmt.Errorf("invalid --concurrency: %d", cfg.Concurrency)
	}
	if cfg.MaxPages < 1 {
		return Config{}, fmt.Errorf("invalid --max-pages: %d", cfg.MaxPages)
	}
	if cfg.MaxDepth < -1 {
		return Config{}, fmt.Errorf("invalid --max-depth: %d", cfg.MaxDepth)
	}
	if cfg.MaxVariantsPerPath < 1 {
		return Config{}, fmt.Errorf("invalid --max-variants-per-path: %d", cfg.MaxVariantsPerPath)
	}
	if cfg.RenderTimeout <= 0 {
		return Config{}, fmt.Errorf("invalid --render-timeout: %s", cfg.RenderTimeout)
	}
	if cfg.RenderRetryMax < 0 {
		return Config{}, fmt.Errorf("invalid --render-retry-max: %d", cfg.RenderRetryMax)
	}
	if cfg.RenderWaitMS < 0 {
		return Config{}, fmt.Errorf("invalid --render-wait-ms: %d", cfg.RenderWaitMS)
	}
	if strings.TrimSpace(cfg.RobotsUserAgent) == "" {
		return Config{}, errors.New("invalid --robots-user-agent: cannot be empty")
	}
	return cfg, nil
}
