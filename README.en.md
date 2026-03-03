# url2doc

[**English**](README.en.md) | [Русский](README.md)

[![CI](https://github.com/jhonroun/url2doc/actions/workflows/ci.yml/badge.svg)](https://github.com/jhonroun/url2doc/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/jhonroun/url2doc)](https://github.com/jhonroun/url2doc/releases/latest)
[![Go Version](https://img.shields.io/github/go-mod/go-version/jhonroun/url2doc)](go.mod)

Go CLI that crawls documentation websites and saves them as local Markdown files.

BFS-crawls a site and converts HTML to Markdown with correct headings, links, and images.

**Two fetch modes:**
- **Default** — native Go HTTP client: fast, zero Python dependency, ideal for SSR / static sites
- **`--browser`** — browser backend (camoufox / playwright) for CSR / SPA sites with heavy JavaScript

> Built entirely with AI. Inspired by [markdowner](https://github.com/supermemoryai/markdowner).

---

## Table of Contents

- [Quick Start](#quick-start)
- [Installation](#installation)
- [Usage](#usage)
- [CLI Flags](#cli-flags)
- [Output Artifacts](#output-artifacts)
- [Architecture](#architecture)
- [Render Service (Python)](#render-service-python)
- [Development](#development)

---

## Quick Start

```bash
# 1. Build
make build

# 2. Crawl an SSR / static site (no Python needed)
./bin/url2doc https://docs.example.com

# 3. For JS-heavy (CSR / SPA) sites — set up render service and use --browser
make setup
./bin/url2doc --browser https://app.example.com
```

Output is saved to `docs.example.com/` (defaults to the start URL's hostname).

---

## Installation

### Requirements

| Component   | Minimum version |
|-------------|-----------------|
| Go          | 1.22+           |
| Python      | 3.9+ (only required for `--browser` mode) |
| PowerShell  | 5.1+ (Windows, bootstrap only) |

### Via eget (pre-built binary)

Install the Go binary with [eget](https://github.com/zyedidia/eget):

```bash
# Linux / macOS
eget jhonroun/url2doc --to /usr/local/bin

# Windows (PowerShell)
eget jhonroun/url2doc --to C:\tools
```

To use `--browser` mode, set up the Python render service:

**Linux / macOS:**
```bash
# Download the render service bundle from the latest release
curl -LO https://github.com/jhonroun/url2doc/releases/latest/download/render-service.tar.gz
tar xzf render-service.tar.gz
cd render-service
bash setup.sh
# Render service is now in ./render-service/.venv/
```

**Windows (PowerShell):**
```powershell
Invoke-WebRequest `
  https://github.com/jhonroun/url2doc/releases/latest/download/render-service.zip `
  -OutFile render-service.zip
Expand-Archive render-service.zip
cd render-service
powershell -ExecutionPolicy Bypass -File scripts/bootstrap_render.ps1
```

After setup, `url2doc --browser` starts the render service automatically on first use
(`--auto-render-service=true` by default).

### From source

```bash
git clone https://github.com/jhonroun/url2doc
cd url2doc

# Set up Python render service
make setup          # Windows
# Linux/macOS:
python3 -m venv python/.venv
python/.venv/bin/pip install -r python/render_service/requirements.txt
python/.venv/bin/python -m playwright install firefox

# Build
make build
# → bin/url2doc (Linux/macOS) or bin/url2doc.exe (Windows)
```

### Verify

```bash
./bin/url2doc --version
# url2doc v1.0.1
```

---

## Usage

### Basic examples

```bash
# Save an entire documentation site
url2doc https://docs.example.com

# Limit depth and page count
url2doc --max-pages 200 --max-depth 5 https://docs.example.com

# Custom output directory
url2doc --out ./vault https://docs.example.com

# Multiple start URLs
url2doc --start https://docs.example.com --start https://api.example.com --out ./docs

# Crawl a specific section (path prefix is auto-constrained)
url2doc https://docs.example.com/guides/getting-started

# Exclude paths
url2doc --deny-path-prefix /blog --deny-path-prefix /changelog https://docs.example.com

# Overwrite existing files
url2doc --overwrite https://docs.example.com
```

### Default behaviour

- Start URL path is used as an automatic crawl constraint:
  `https://example.com/docs/api` → only pages under `/docs/api/...`
- Native Go HTTP client is used by default (no Python). Add `--browser` for JS-heavy sites
- Images are downloaded and embedded as local relative paths (`_assets/`)
- Every `.md` file gets a navigation footer with a link to the sitemap
- `robots.txt` rules are respected
- With `--browser`: the render service is started automatically on first run

---

## CLI Flags

### Core flags

| Flag | Default | Description |
|------|---------|-------------|
| `<url>` / `--start` | — | Start URL. `--start` is repeatable |
| `--out` | `<hostname>` | Output directory |
| `--browser` | `false` | Use browser backend (camoufox/playwright) for CSR/SPA sites |
| `--max-pages` | `2000` | Max pages to save |
| `--max-depth`, `--depth` | `50` | Max crawl depth (`-1` = unlimited) |
| `--overwrite` | `false` | Overwrite existing `.md` files |
| `--concurrency` | `2` | Number of parallel workers |
| `--allow-path-prefix` | auto from URL | Crawl only paths with this prefix. Repeatable |
| `--deny-path-prefix` | — | Skip paths with this prefix. Repeatable |
| `--save-images` | `true` | Download images and embed locally |
| `--version`, `-v` | — | Print version and exit |

### Content filtering

| Flag | Description |
|------|-------------|
| `--cleaner-drop-tag` | HTML tag to remove during cleaning. Repeatable |
| `--cleaner-drop-hint` | class/id/role token that triggers element removal. Repeatable |
| `--cleaner-drop-selector` | CSS selector to remove. Repeatable |

### Advanced flags (render, robots, tracking)

```bash
url2doc --help-advanced
```

| Flag | Default | Description |
|------|---------|-------------|
| `--render-url` | `http://127.0.0.1:8000/render` | Render service endpoint |
| `--auto-render-service` | `true` | Auto-start local render service |
| `--render-timeout` | `60s` | Render request timeout |
| `--render-retry-max` | `2` | Retries on timeout/5xx |
| `--render-wait-ms` | `3000` | Post-load wait (ms) |
| `--respect-robots` | `true` | Honour `robots.txt` |
| `--robots-user-agent` | `url2doc-bot` | User-Agent for robots.txt checks |
| `--write-run-report` | `true` | Write `run-report.json` / `.md` |
| `--drop-tracking-query` | `true` | Strip tracking query parameters |
| `--tracking-param-prefix` | utm_, fbclid, … | Extra tracking prefixes. Repeatable |
| `--max-variants-per-path` | `30` | Max query variants per path |
| `--cleaner-use-default-rules` | `true` | Apply default HTML cleaning rules |

---

## Output Artifacts

After a crawl, the output directory (`--out`) contains:

```
<out-dir>/
├── <path/to/page>.md       # Pages mirroring URL structure
├── _assets/                # Downloaded images
│   ├── abc123def456.png
│   └── ...
├── sitemap.md              # List of all saved pages
├── graph.json              # Link graph (fromURL → toURL)
├── run-report.json         # Detailed run report (JSON)
└── run-report.md           # Human-readable run summary
```

### `.md` file structure

Each file contains:
- YAML frontmatter with metadata (`source_url`, `final_url`, `title`, `fetched_at`)
- Page body in Markdown (headings, text, links, images)
- Navigation footer with a link to `sitemap.md` (and `← Up` for nested pages)

---

## Architecture

```
cmd/url2doc/main.go
  └── config.Parse()               — CLI flag parsing
  └── renderservice.EnsureLocal()  — auto-start Python render service
  └── app.Run()                    — BFS crawl

app.Run():
  ├── urlfilter                    — URL filtering (allow/deny path, tracking)
  ├── robots.Checker               — robots.txt enforcement
  ├── Worker pool (goroutines)     — parallel fetch
  │     ├── httpclient             — native Go HTTP (default, no Python)
  │     └── renderclient           — POST /render → Python FastAPI (only with --browser)
  ├── convert.CleanHTMLWithOptions — HTML noise removal (nav/sidebar/…)
  ├── imgcache.RewriteHTMLImages   — image download & rewrite
  ├── convert.HTMLToMarkdownWithOptions — HTML → Markdown
  ├── rewrite.RewriteHTMLLinks     — internal links → .md paths
  ├── writeout.WriteMarkdown       — write file with frontmatter
  └── report.Write*                — sitemap, graph, run-report
```

### Key packages

| Package | File | Purpose |
|---------|------|---------|
| `internal/app` | [app.go](internal/app/app.go) | BFS orchestration |
| `internal/config` | [config.go](internal/config/config.go) | CLI flags |
| `internal/httpclient` | [httpclient.go](internal/httpclient/httpclient.go) | Native Go HTTP client (default backend) |
| `internal/renderservice` | [manager.go](internal/renderservice/manager.go) | Auto-start Python uvicorn |
| `internal/renderclient` | [client.go](internal/renderclient/client.go) | Render service HTTP client (`--browser`) |
| `internal/crawl` | [frontier.go](internal/crawl/frontier.go) | BFS queue |
| `internal/urlfilter` | [urlfilter.go](internal/urlfilter/urlfilter.go) | URL filtering |
| `internal/normalize` | [normalize.go](internal/normalize/normalize.go) | URL normalisation |
| `internal/convert` | [convert.go](internal/convert/convert.go), [clean.go](internal/convert/clean.go) | HTML → Markdown, cleaning |
| `internal/rewrite` | [rewrite.go](internal/rewrite/rewrite.go) | Link rewriting |
| `internal/imgcache` | [imgcache.go](internal/imgcache/imgcache.go) | Image download & cache |
| `internal/mapurl` | [mapurl.go](internal/mapurl/mapurl.go) | URL → file path |
| `internal/report` | [report.go](internal/report/report.go) | Sitemap, graph, run-report |
| `internal/robots` | [robots.go](internal/robots/robots.go) | robots.txt cache |
| `internal/version` | [version.go](internal/version/version.go) | Binary version |

---

## Render Service (Python)

Browser backend for rendering JavaScript pages. Located in `python/render_service/`.

### Starting

```bash
# Automatic (from url2doc when --browser --auto-render-service=true)
url2doc --browser https://example.com

# Manual
make run-render
# or:
python/.venv/bin/uvicorn render_service.app:app --host 127.0.0.1 --port 8000
```

### Configuration (env vars)

| Variable | Default | Description |
|----------|---------|-------------|
| `URL2DOC_RENDER_BACKEND` | `auto` | Backend: `auto`, `camoufox`, `playwright`, `httpx` |
| `URL2DOC_RENDER_TIMEOUT_MS` | 80 % of `--render-timeout` | Per-render timeout (ms) |
| `URL2DOC_RENDER_CONCURRENCY` | `2` | Parallel renders |
| `URL2DOC_BROWSER_HEADLESS` | `true` | Run browser without GUI |
| `URL2DOC_CAMOUFOX_EXECUTABLE_PATH` | — | Path to camoufox executable |

### Fallback chain

```
camoufox (singleton) → playwright Firefox (singleton) → httpx
```

The browser is started **once** at service startup (FastAPI lifespan) and reused for all requests.

### API

**POST /render**

```json
{
  "url": "https://example.com/page",
  "wait_ms": 3000,
  "scroll": false
}
```

Response:
```json
{
  "request_url": "https://example.com/page",
  "final_url":   "https://example.com/page",
  "status": 200,
  "content_type": "text/html; charset=utf-8",
  "title": "Page Title",
  "html": "..."
}
```

**GET /health** — service status and active backend.

### Bootstrap (first-time setup)

**Windows:**
```powershell
make setup
# Installs Python venv, dependencies, camoufox, Firefox browser binaries
```

**Linux / macOS:**
```bash
python3 -m venv python/.venv
python/.venv/bin/pip install -r python/render_service/requirements.txt
python/.venv/bin/python -m playwright install firefox
```

---

## Development

### Make targets

```bash
make build                  # Build binary → bin/url2doc(.exe)
make test                   # go test ./...
make vet                    # go vet ./...
make fmt                    # go fmt ./...
make setup                  # Bootstrap Python render service (Windows)
make run-render             # Start render service manually
make smoke-render-camoufox  # Smoke-test render service
```

### Pre-commit checks

```bash
go fmt ./...
go vet ./...
go test ./...
python -m py_compile python/render_service/app.py
```

### Versioning

The version is injected at build time from the git tag via ldflags:

```bash
make build
./bin/url2doc --version
# url2doc v1.0.1
```

To publish a release:

```bash
git tag v1.1.0
git push --tags          # triggers GitHub Actions release workflow
```

GitHub Actions builds 4 binaries and publishes them automatically:
- `url2doc_linux_amd64.tar.gz`
- `url2doc_linux_arm64.tar.gz`
- `url2doc_windows_amd64.zip`
- `url2doc_windows_arm64.zip`
- `render-service.tar.gz` / `.zip` — Python render service bundle
- `checksums.txt`

### Project structure

```
url2doc/
├── .github/workflows/ci.yml    # CI + release workflow
├── cmd/url2doc/main.go         # Entry point
├── internal/
│   ├── app/                    # BFS orchestration
│   ├── config/                 # CLI flags
│   ├── convert/                # HTML → Markdown, cleaning
│   ├── crawl/                  # BFS queue (frontier)
│   ├── extract/                # Link extraction from HTML
│   ├── imgcache/               # Image download & cache
│   ├── mapurl/                 # URL → file path
│   ├── normalize/              # URL normalisation
│   ├── httpclient/             # Native Go HTTP client (default backend)
│   ├── renderclient/           # HTTP client for render service (--browser)
│   ├── renderservice/          # Auto-start Python uvicorn
│   ├── report/                 # Report generation
│   ├── rewrite/                # Link rewriting
│   ├── robots/                 # robots.txt
│   ├── urlfilter/              # URL filtering
│   ├── version/                # Version constant
│   └── writeout/               # Write .md files
├── python/
│   └── render_service/
│       ├── app.py              # FastAPI render service
│       └── requirements.txt
├── scripts/
│   ├── bootstrap_render.ps1    # Windows bootstrap
│   ├── run_render.ps1          # Manual render service start
│   └── smoke_render_camoufox.ps1
├── Makefile
├── go.mod
├── README.md                   # Russian
└── README.en.md                # English (this file)
```
