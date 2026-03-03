# url2doc

[Русский](README.md) | [English](README.en.md)

[![CI](https://github.com/jhonroun/url2doc/actions/workflows/ci.yml/badge.svg)](https://github.com/jhonroun/url2doc/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/jhonroun/url2doc)](https://github.com/jhonroun/url2doc/releases/latest)
[![Go Version](https://img.shields.io/github/go-mod/go-version/jhonroun/url2doc)](go.mod)

CLI-утилита на Go для автоматического сохранения документации с веб-сайтов в Markdown.

Обходит сайт в ширину (BFS), конвертирует HTML в Markdown с правильной разметкой заголовков, ссылок и изображений.

**Два режима загрузки:**
- **По умолчанию** — нативный Go HTTP-клиент: быстрый, без зависимостей, подходит для SSR/статических сайтов
- **`--browser`** — браузерный backend (camoufox/playwright) для CSR/SPA-сайтов с тяжёлым JavaScript

Данный инструмент полностью построен с помощью ИИ.
Надобность возникла, когда наткнулся на [markdowner](https://github.com/supermemoryai/markdowner)

---

## Содержание

- [Быстрый старт](#быстрый-старт)
- [Установка](#установка)
- [Использование](#использование)
- [Флаги CLI](#флаги-cli)
- [Артефакты вывода](#артефакты-вывода)
- [Архитектура](#архитектура)
- [Render Service (Python)](#render-service-python)
- [Разработка](#разработка)

---

## Быстрый старт

```powershell
# 1. Собрать бинарник
make build

# 2. Сохранить документацию (SSR/статический сайт — Python не нужен)
./bin/url2doc https://docs.example.com

# 3. Для JavaScript-heavy (CSR/SPA) сайтов — установить render service и использовать --browser
make setup
./bin/url2doc --browser https://app.example.com
```

Результат сохраняется в директорию `docs.example.com/` (по умолчанию — hostname стартового URL).

---

## Установка

### Требования

| Компонент | Минимальная версия |
|-----------|-------------------|
| Go | 1.22+ |
| Python | 3.9+ |
| PowerShell | 5.1+ (только Windows, для bootstrap) |

### Готовый бинарник через eget

Установите Go-бинарник с помощью [eget](https://github.com/zyedidia/eget):

```bash
# Linux / macOS
eget jhonroun/url2doc --to /usr/local/bin

# Windows (PowerShell)
eget jhonroun/url2doc --to C:\tools
```

После этого нужно развернуть Python render service (нужен для рендера JS-страниц):

**Linux / macOS:**
```bash
curl -LO https://github.com/jhonroun/url2doc/releases/latest/download/render-service.tar.gz
tar xzf render-service.tar.gz && cd render-service
bash setup.sh
```

**Windows (PowerShell):**
```powershell
Invoke-WebRequest `
  https://github.com/jhonroun/url2doc/releases/latest/download/render-service.zip `
  -OutFile render-service.zip
Expand-Archive render-service.zip; cd render-service
powershell -ExecutionPolicy Bypass -File scripts/bootstrap_render.ps1
```

При запуске с `--browser --auto-render-service=true` url2doc поднимет render service автоматически.

### Сборка из исходников

```powershell
# Клонировать репозиторий
git clone https://github.com/jhonroun/url2doc
cd url2doc

# Установить зависимости Python render service
make setup

# Собрать бинарник
make build
# → bin/url2doc.exe (Windows) / bin/url2doc (Linux/macOS)
```

### Проверка версии

```powershell
./bin/url2doc --version
# url2doc v1.0.0
```

---

## Использование

### Базовые примеры

```powershell
# Сохранить всю документацию сайта
url2doc https://docs.example.com

# Ограничить глубину и количество страниц
url2doc --max-pages 200 --max-depth 5 https://docs.example.com

# Указать выходной каталог
url2doc --out ./vault https://docs.example.com

# Несколько стартовых URL
url2doc --start https://docs.example.com --start https://api.example.com --out ./docs

# Сохранить конкретный раздел (автоматически ограничивает обход этой веткой)
url2doc https://docs.example.com/guides/getting-started

# Исключить отдельные пути
url2doc --deny-path-prefix /blog --deny-path-prefix /changelog https://docs.example.com

# Перезаписать существующие файлы
url2doc --overwrite https://docs.example.com
```

### Поведение по умолчанию

- Стартовый URL обходится с учётом пути: `https://example.com/docs/api` → только `/docs/api/...`
- Используется нативный Go HTTP-клиент (без Python). Для JS-heavy сайтов добавьте `--browser`
- Изображения скачиваются и встраиваются как локальные относительные пути (`_assets/`)
- Все `.md` файлы содержат навигационный футер с ссылкой на sitemap
- Учитываются правила `robots.txt`
- При `--browser`: render service поднимается автоматически при первом запуске

---

## Флаги CLI

### Основные

| Флаг | По умолчанию | Описание |
|------|-------------|----------|
| `<url>` / `--start` | — | Стартовый URL. `--start` повторяем |
| `--out` | `<hostname>` | Выходной каталог |
| `--browser` | `false` | Использовать браузерный backend (camoufox/playwright) для CSR/SPA-сайтов |
| `--max-pages` | `2000` | Максимум сохранённых страниц |
| `--max-depth`, `--depth` | `50` | Максимальная глубина обхода (`-1` = без лимита) |
| `--overwrite` | `false` | Перезаписывать существующие `.md` файлы |
| `--concurrency` | `2` | Число параллельных workers |
| `--allow-path-prefix` | авто из URL | Обходить только пути с этим префиксом. Повторяем |
| `--deny-path-prefix` | — | Пропускать пути с этим префиксом. Повторяем |
| `--save-images` | `true` | Скачивать изображения и встраивать локально |

### Фильтрация контента

| Флаг | Описание |
|------|----------|
| `--cleaner-drop-tag` | HTML-тег для удаления при очистке. Повторяем |
| `--cleaner-drop-hint` | Подстрока class/id/role для удаления. Повторяем |
| `--cleaner-drop-selector` | CSS-селектор для удаления. Повторяем |

### Расширенные (render, robots, tracking)

```powershell
url2doc --help-advanced
```

| Флаг | По умолчанию | Описание |
|------|-------------|----------|
| `--render-url` | `http://127.0.0.1:8000/render` | Endpoint render service |
| `--auto-render-service` | `true` | Автостарт локального render service |
| `--render-timeout` | `60s` | Таймаут запроса к render service |
| `--render-retry-max` | `2` | Число повторов при timeout/5xx |
| `--render-wait-ms` | `3000` | Ожидание после загрузки страницы (мс) |
| `--respect-robots` | `true` | Соблюдать `robots.txt` |
| `--robots-user-agent` | `url2doc-bot` | User-Agent для проверок `robots.txt` |
| `--write-run-report` | `true` | Записывать `run-report.json` / `.md` |
| `--drop-tracking-query` | `true` | Удалять tracking query-параметры |
| `--tracking-param-prefix` | utm_, fbclid, ... | Дополнительные tracking-префиксы. Повторяем |
| `--max-variants-per-path` | `30` | Лимит query-вариантов на один path |
| `--cleaner-use-default-rules` | `true` | Применять дефолтные HTML-правила очистки |

---

## Артефакты вывода

После завершения обхода в выходном каталоге (`--out`) создаётся:

```
<out-dir>/
├── <path/to/page>.md       # Страницы в структуре по URL-путям
├── _assets/                # Скачанные изображения
│   ├── abc123def456.png
│   └── ...
├── sitemap.md              # Список всех сохранённых страниц
├── graph.json              # Граф ссылок (fromURL → toURL)
├── run-report.json         # Детальный отчёт прогона (JSON)
└── run-report.md           # Краткий отчёт прогона (Markdown)
```

### Структура `.md` файла

Каждый файл содержит:
- YAML frontmatter с метаданными (`source_url`, `final_url`, `title`, `fetched_at`)
- Тело страницы в Markdown (заголовки, текст, ссылки, изображения)
- Навигационный футер со ссылкой на `sitemap.md` (и `← Up` для вложенных страниц)

---

## Архитектура

```
cmd/url2doc/main.go
  └── config.Parse()           -- разбор CLI флагов
  └── renderservice.EnsureLocal()  -- автостарт Python render service
  └── app.Run()                -- BFS-обход

app.Run():
  ├── urlfilter                -- фильтрация URL (allow/deny path, tracking)
  ├── robots.Checker           -- проверки robots.txt
  ├── Worker pool (goroutines) -- параллельный fetch
  │     ├── httpclient         -- нативный Go HTTP (default, без Python)
  │     └── renderclient       -- POST /render → Python FastAPI (только при --browser)
  ├── convert.CleanHTMLWithOptions  -- очистка HTML (nav/sidebar/...)
  ├── imgcache.RewriteHTMLImages    -- скачивание и встраивание изображений
  ├── convert.HTMLToMarkdownWithOptions  -- HTML → Markdown
  ├── rewrite.RewriteHTMLLinks      -- внутренние ссылки → .md пути
  ├── writeout.WriteMarkdown         -- запись файла с frontmatter
  └── report.Write*                  -- sitemap, graph, run-report
```

### Ключевые пакеты

| Пакет | Файл | Назначение |
|-------|------|-----------|
| `internal/app` | [app.go](internal/app/app.go) | BFS-оркестрация |
| `internal/config` | [config.go](internal/config/config.go) | CLI флаги |
| `internal/httpclient` | [httpclient.go](internal/httpclient/httpclient.go) | Нативный Go HTTP-клиент (default backend) |
| `internal/renderservice` | [manager.go](internal/renderservice/manager.go) | Автостарт Python uvicorn |
| `internal/renderclient` | [client.go](internal/renderclient/client.go) | HTTP-клиент render service (--browser) |
| `internal/crawl` | [frontier.go](internal/crawl/frontier.go) | BFS-очередь |
| `internal/urlfilter` | [urlfilter.go](internal/urlfilter/urlfilter.go) | Фильтрация URL |
| `internal/normalize` | [normalize.go](internal/normalize/normalize.go) | Нормализация URL |
| `internal/convert` | [convert.go](internal/convert/convert.go), [clean.go](internal/convert/clean.go) | HTML → Markdown, очистка |
| `internal/rewrite` | [rewrite.go](internal/rewrite/rewrite.go) | Переписывание ссылок |
| `internal/imgcache` | [imgcache.go](internal/imgcache/imgcache.go) | Скачивание изображений |
| `internal/mapurl` | [mapurl.go](internal/mapurl/mapurl.go) | URL → путь к файлу |
| `internal/report` | [report.go](internal/report/report.go) | Sitemap, graph, run-report |
| `internal/robots` | [robots.go](internal/robots/robots.go) | Кэш robots.txt |
| `internal/version` | [version.go](internal/version/version.go) | Версия бинарника |

---

## Render Service (Python)

Браузерный бэкенд для рендера JavaScript-страниц. Расположен в `python/render_service/`.

### Запуск

```powershell
# Автоматически (из url2doc при --auto-render-service=true)
url2doc https://example.com

# Вручную
make run-render
# или
powershell -ExecutionPolicy Bypass -File scripts/run_render.ps1
```

### Конфигурация (env vars)

| Переменная | По умолчанию | Описание |
|-----------|-------------|----------|
| `URL2DOC_RENDER_BACKEND` | `auto` | Backend: `auto`, `camoufox`, `playwright`, `httpx` |
| `URL2DOC_RENDER_TIMEOUT_MS` | 80% от `--render-timeout` | Таймаут рендера в мс |
| `URL2DOC_RENDER_CONCURRENCY` | `2` | Параллельных рендеров |
| `URL2DOC_BROWSER_HEADLESS` | `true` | Запускать браузер без GUI |
| `URL2DOC_CAMOUFOX_EXECUTABLE_PATH` | — | Путь к camoufox executable |

### Цепочка fallback

```
camoufox (singleton) → playwright (singleton) → httpx
```

Браузер запускается **один раз** при старте сервиса (FastAPI lifespan) и переиспользуется для всех запросов.

### API

**POST /render**

```json
{
  "url": "https://example.com/page",
  "wait_ms": 3000,
  "scroll": false
}
```

Ответ:
```json
{
  "request_url": "https://example.com/page",
  "final_url": "https://example.com/page",
  "status": 200,
  "content_type": "text/html; charset=utf-8",
  "title": "Page Title",
  "html": "..."
}
```

**GET /health** — статус сервиса и активный backend.

### Bootstrap (первая настройка)

```powershell
# Windows (устанавливает Python venv, зависимости, camoufox, Firefox browser)
make setup

# Linux/macOS
python3 -m venv python/.venv
python/.venv/bin/pip install -r python/render_service/requirements.txt
python/.venv/bin/python -m playwright install firefox
```

---

## Разработка

### Make-цели

```powershell
make build              # Собрать бинарник в bin/url2doc(.exe)
make test               # go test ./...
make vet                # go vet ./...
make fmt                # go fmt ./...
make setup              # Bootstrap Python render service (Windows)
make run-render         # Запустить render service вручную
make smoke-render-camoufox  # Smoke-тест render service
```

### Проверки перед коммитом

```powershell
go fmt ./...
go vet ./...
go test ./...
python -m py_compile python/render_service/app.py
```

### Версионирование

Версия инжектируется при сборке через ldflags из git tag:

```powershell
make build
./bin/url2doc --version
# url2doc v1.2.0
```

Для релиза:

```bash
git tag v1.2.0
git push --tags   # запускает GitHub Actions, собирает 4 бинарника и публикует Release
```

GitHub Actions автоматически публикует:
- `url2doc_linux_amd64.tar.gz`, `url2doc_linux_arm64.tar.gz`
- `url2doc_windows_amd64.zip`, `url2doc_windows_arm64.zip`
- `render-service.tar.gz` / `.zip` — Python render service
- `checksums.txt`

### Структура проекта

```
url2doc/
├── cmd/url2doc/main.go          # Точка входа
├── internal/
│   ├── app/                     # BFS-оркестрация
│   ├── config/                  # CLI флаги
│   ├── convert/                 # HTML → Markdown, очистка
│   ├── crawl/                   # BFS-очередь (frontier)
│   ├── extract/                 # Извлечение ссылок из HTML
│   ├── imgcache/                # Скачивание и кэш изображений
│   ├── mapurl/                  # URL → путь к файлу
│   ├── normalize/               # Нормализация URL
│   ├── renderclient/            # HTTP-клиент для render service
│   ├── renderservice/           # Автостарт Python uvicorn
│   ├── report/                  # Генерация отчётов
│   ├── rewrite/                 # Переписывание ссылок
│   ├── robots/                  # robots.txt
│   ├── urlfilter/               # Фильтрация URL
│   ├── version/                 # Версия
│   └── writeout/                # Запись .md файлов
├── python/
│   └── render_service/
│       ├── app.py               # FastAPI render service
│       └── requirements.txt     # Python зависимости
├── scripts/
│   ├── bootstrap_render.ps1     # Bootstrap на Windows
│   ├── run_render.ps1           # Ручной запуск render service
│   └── smoke_render_camoufox.ps1
├── Makefile
├── go.mod
└── README.md
```
