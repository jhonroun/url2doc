package config

import (
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"path"
	"strings"
	"time"
)

type Config struct {
	Starts                []string
	OutDir                string
	RenderEndpoint        string
	AutoRenderService     bool
	Browser               bool // use Python browser render service (camoufox); default false = Go HTTP client
	Concurrency           int
	MaxPages              int
	MaxDepth              int
	MaxVariantsPerPath    int
	AllowPathPrefixes     []string
	DenyPathPrefixes      []string
	DropTrackingQuery     bool
	TrackingParamPrefixes []string
	CleanerUseDefaults    bool
	CleanerDropTags       []string
	CleanerDropHints      []string
	CleanerDropSelectors  []string
	SaveImages            bool
	Overwrite             bool
	RenderTimeout         time.Duration
	RenderRetryMax        int
	RenderWaitMS          int
	RespectRobots         bool
	RobotsUserAgent       string
	WriteRunReport        bool
	ShowVersion           bool
}

type stringSlice []string

func (s *stringSlice) String() string {
	return strings.Join(*s, ",")
}

func (s *stringSlice) Set(value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return errors.New("value cannot be empty")
	}
	*s = append(*s, value)
	return nil
}

type trackedString struct {
	value string
	set   bool
}

func (s *trackedString) String() string {
	return s.value
}

func (s *trackedString) Set(value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return errors.New("value cannot be empty")
	}
	s.value = value
	s.set = true
	return nil
}

func Parse(args []string) (Config, error) {
	fs := flag.NewFlagSet("url2doc", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	var starts stringSlice
	var allowPathPrefixes stringSlice
	var denyPathPrefixes stringSlice
	var trackingParamPrefixes stringSlice
	var cleanerDropTags stringSlice
	var cleanerDropHints stringSlice
	var cleanerDropSelectors stringSlice
	var outArg trackedString
	var showVersion bool
	var showAdvancedHelp bool

	fs.Var(&starts, "start", "Start URL. Repeatable.")
	fs.Var(&allowPathPrefixes, "allow-path-prefix", "Only crawl URLs whose path starts with prefix. Auto-derived from start URL path if single start. Repeatable.")
	fs.Var(&denyPathPrefixes, "deny-path-prefix", "Skip URL if normalized path starts with prefix. Repeatable.")
	fs.Var(&trackingParamPrefixes, "tracking-param-prefix", "Query param prefix to drop when --drop-tracking-query=true. Repeatable.")
	fs.Var(&cleanerDropTags, "cleaner-drop-tag", "HTML tag to drop during content cleanup. Repeatable.")
	fs.Var(&cleanerDropHints, "cleaner-drop-hint", "Substring hint for class/id/role to drop during content cleanup. Repeatable.")
	fs.Var(&cleanerDropSelectors, "cleaner-drop-selector", "CSS selector to drop during content cleanup. Repeatable.")
	fs.Var(&outArg, "out", "Output directory. Default: <host> for single start URL, otherwise ./vault.")

	cfg := Config{}
	fs.StringVar(&cfg.RenderEndpoint, "render-url", "http://127.0.0.1:8000/render", "Render service endpoint (used only with --browser).")
	fs.BoolVar(&cfg.Browser, "browser", false, "Use browser render service (camoufox/playwright) for JS-heavy sites (CSR). Without this flag url2doc uses a fast native Go HTTP client.")
	fs.BoolVar(&cfg.AutoRenderService, "auto-render-service", true, "Auto-start local render service when --browser is set and --render-url points to localhost.")
	fs.IntVar(&cfg.Concurrency, "concurrency", 2, "Number of concurrent workers.")
	fs.IntVar(&cfg.MaxPages, "max-pages", 2000, "Maximum number of pages to save.")
	fs.IntVar(&cfg.MaxDepth, "max-depth", 50, "Maximum crawl depth (-1 means unlimited).")
	fs.IntVar(&cfg.MaxDepth, "depth", 50, "Alias for --max-depth.")
	fs.IntVar(&cfg.MaxVariantsPerPath, "max-variants-per-path", 30, "Maximum URL query variants per normalized path.")
	fs.BoolVar(&cfg.DropTrackingQuery, "drop-tracking-query", true, "Drop known tracking query params.")
	fs.BoolVar(&cfg.CleanerUseDefaults, "cleaner-use-default-rules", true, "Use default HTML cleanup rules before conversion.")
	fs.BoolVar(&cfg.SaveImages, "save-images", true, "Download images and embed them with local relative paths.")
	fs.BoolVar(&cfg.Overwrite, "overwrite", false, "Overwrite existing markdown files.")
	fs.DurationVar(&cfg.RenderTimeout, "render-timeout", 60*time.Second, "Render request timeout.")
	fs.IntVar(&cfg.RenderRetryMax, "render-retry-max", 2, "Render retries for timeout/5xx.")
	fs.IntVar(&cfg.RenderWaitMS, "render-wait-ms", 3000, "Milliseconds to wait after page load before capturing HTML.")
	fs.BoolVar(&cfg.RespectRobots, "respect-robots", true, "Respect robots.txt directives.")
	fs.StringVar(&cfg.RobotsUserAgent, "robots-user-agent", "url2doc-bot", "User-Agent value for robots.txt checks.")
	fs.BoolVar(&cfg.WriteRunReport, "write-run-report", true, "Write run-report.json and run-report.md in output directory.")
	fs.BoolVar(&showVersion, "version", false, "Show version and exit.")
	fs.BoolVar(&showVersion, "v", false, "Show version and exit.")
	fs.BoolVar(&showAdvancedHelp, "help-advanced", false, "Show all flags including advanced options.")

	fs.Usage = func() {
		out := fs.Output()
		if showAdvancedHelp {
			fmt.Fprintln(out, "Usage:")
			fmt.Fprintln(out, "  url2doc [flags] <start_url>")
			fmt.Fprintln(out, "  url2doc [flags] --start <url> [--start <url> ...]")
			fmt.Fprintln(out)
			fmt.Fprintln(out, "All flags:")
			fs.PrintDefaults()
			return
		}
		fmt.Fprintln(out, "Usage:")
		fmt.Fprintln(out, "  url2doc [flags] <start_url>")
		fmt.Fprintln(out, "  url2doc [flags] --start <url> [--start <url> ...]")
		fmt.Fprintln(out)
		fmt.Fprintln(out, "Examples:")
		fmt.Fprintln(out, "  url2doc https://docs.example.com")
		fmt.Fprintln(out, "  url2doc --max-pages 500 --depth 10 https://example.com/docs/api")
		fmt.Fprintln(out, "  url2doc --start https://example.com/docs --start https://example.com/api --out ./vault")
		fmt.Fprintln(out)
		fmt.Fprintln(out, "Flags:")
		for _, name := range []string{"start", "out", "browser", "max-pages", "max-depth", "depth", "overwrite", "concurrency", "deny-path-prefix", "allow-path-prefix", "save-images"} {
			f := fs.Lookup(name)
			if f == nil {
				continue
			}
			fmt.Fprintf(out, "  --%s\n    \t%s\n", f.Name, f.Usage)
		}
		fmt.Fprintln(out)
		fmt.Fprintln(out, "Content filtering:")
		for _, name := range []string{"cleaner-drop-tag", "cleaner-drop-hint", "cleaner-drop-selector"} {
			f := fs.Lookup(name)
			if f == nil {
				continue
			}
			fmt.Fprintf(out, "  --%s\n    \t%s\n", f.Name, f.Usage)
		}
		fmt.Fprintln(out)
		fmt.Fprintf(out, "  --version, -v\n    \tShow version and exit.\n")
		fmt.Fprintln(out)
		fmt.Fprintln(out, "Run --help-advanced to see all flags (render tuning, robots.txt, tracking params).")
	}

	// Show help on empty invocation
	if len(args) == 0 {
		fs.Usage()
		return Config{}, flag.ErrHelp
	}

	if err := fs.Parse(reorderArgsForFlagParsing(args, fs)); err != nil {
		return Config{}, err
	}

	cfg.ShowVersion = showVersion
	if cfg.ShowVersion {
		return cfg, nil
	}

	cfg.Starts = append(cfg.Starts, starts...)
	for _, arg := range fs.Args() {
		arg = strings.TrimSpace(arg)
		if arg == "" {
			continue
		}
		cfg.Starts = append(cfg.Starts, arg)
	}
	if len(cfg.Starts) == 0 {
		return Config{}, errors.New("at least one start URL is required (positional argument or --start)")
	}
	for _, s := range cfg.Starts {
		if !strings.HasPrefix(s, "http://") && !strings.HasPrefix(s, "https://") {
			return Config{}, fmt.Errorf("start URL must include scheme (e.g. https://%s)", s)
		}
	}

	cfg.AllowPathPrefixes = allowPathPrefixes
	// Auto-derive path constraint: single start with non-root path → limit crawl to that subtree
	if len(cfg.AllowPathPrefixes) == 0 && len(cfg.Starts) == 1 {
		if prefix := startPathPrefix(cfg.Starts[0]); prefix != "" {
			cfg.AllowPathPrefixes = []string{prefix}
		}
	}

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

	if outArg.set {
		cfg.OutDir = outArg.value
	} else {
		cfg.OutDir = inferOutputDir(cfg.Starts)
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
	if strings.TrimSpace(cfg.OutDir) == "" {
		return Config{}, errors.New("output directory cannot be empty")
	}

	return cfg, nil
}

// startPathPrefix returns the parent directory of the start URL path if it is
// non-root (e.g. /docs/api/ → /docs/api, /invest/intro/ → /invest/intro).
// Returns "" for root paths so that no restriction is applied.
func startPathPrefix(rawURL string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return ""
	}
	p := path.Clean("/" + u.Path)
	if p == "/" || p == "" || p == "." {
		return ""
	}
	// Strip trailing slash for the prefix check, but keep the path segment
	return strings.TrimRight(p, "/")
}

func inferOutputDir(starts []string) string {
	if len(starts) != 1 {
		return "./vault"
	}
	start := strings.TrimSpace(starts[0])
	if start == "" {
		return "./vault"
	}

	u, err := url.Parse(start)
	if err != nil {
		return "./vault"
	}
	host := strings.TrimSpace(u.Hostname())
	if host == "" {
		host = strings.TrimSpace(u.Host)
	}
	if host == "" {
		return "./vault"
	}
	return sanitizePathSegment(host)
}

func sanitizePathSegment(value string) string {
	replacer := strings.NewReplacer(
		"<", "_",
		">", "_",
		":", "_",
		"\"", "_",
		"/", "_",
		"\\", "_",
		"|", "_",
		"?", "_",
		"*", "_",
	)
	return replacer.Replace(value)
}

func reorderArgsForFlagParsing(args []string, fs *flag.FlagSet) []string {
	if len(args) == 0 {
		return args
	}

	flagArgs := make([]string, 0, len(args))
	positionalArgs := make([]string, 0, len(args))

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			positionalArgs = append(positionalArgs, args[i+1:]...)
			break
		}
		if !isFlagToken(arg) {
			positionalArgs = append(positionalArgs, arg)
			continue
		}

		name, hasInlineValue := parseFlagName(arg)
		if name == "" {
			positionalArgs = append(positionalArgs, arg)
			continue
		}

		flagArgs = append(flagArgs, arg)
		f := fs.Lookup(name)
		if f == nil || hasInlineValue || isBoolFlag(f) {
			continue
		}
		if i+1 >= len(args) {
			continue
		}
		i++
		flagArgs = append(flagArgs, args[i])
	}

	return append(flagArgs, positionalArgs...)
}

func isFlagToken(arg string) bool {
	return strings.HasPrefix(arg, "-") && arg != "-"
}

func parseFlagName(arg string) (string, bool) {
	name := strings.TrimLeft(arg, "-")
	if name == "" {
		return "", false
	}
	if idx := strings.IndexByte(name, '='); idx >= 0 {
		return name[:idx], true
	}
	return name, false
}

func isBoolFlag(f *flag.Flag) bool {
	if f == nil {
		return false
	}
	if bf, ok := f.Value.(interface{ IsBoolFlag() bool }); ok {
		return bf.IsBoolFlag()
	}
	return false
}
