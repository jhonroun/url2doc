# url2doc

`url2doc` - CLI-утилита на Go для обхода документации (same-host), рендера HTML через Python render service и сохранения контента в Markdown с локальной перелинковкой.

## Что делает

- обходит сайт в ширину (BFS), начиная с одного или нескольких URL;
- рендерит страницы через `POST /render` (FastAPI service в `python/render_service`);
- конвертирует HTML в Markdown;
- переписывает внутренние ссылки в относительные пути к локальным `.md`;
- пишет артефакты: `sitemap.md`, `graph.json`, `run-report.json`, `run-report.md`.

## Быстрый старт

1. Подготовить Python окружение render service (первый запуск):

```powershell
make setup
```

2. Собрать бинарник в `bin`:

```powershell
make build
```

3. Запустить краулер:

```powershell
./bin/url2doc https://example.com
```

Ожидаемое поведение по умолчанию:

- `--max-depth=50`;
- выходной каталог: `example.com` (для одного стартового URL);
- локальный render service на `127.0.0.1:8000` поднимается автоматически, если не запущен;
- для нескольких `--start` без `--out` используется `./vault`.

## CLI

Показать help:

```powershell
url2doc --help
```

Показать версию:

```powershell
url2doc --version
# или
url2doc -v
```

Примеры:

```powershell
url2doc https://example.com
url2doc https://example.com --max-pages 500 --max-depth 5
url2doc --start https://example.com/docs --start https://example.com/api --out ./vault
```

## Основные флаги

- `--start` (repeatable) - стартовые URL;
- позиционный `<start_url>` - альтернативный короткий формат старта;
- `--out` - выходной каталог;
- `--render-url` - endpoint render service (default: `http://127.0.0.1:8000/render`);
- `--auto-render-service` - автостарт локального render service (default: `true`);
- `--concurrency` - число параллельных workers;
- `--max-pages` - лимит сохраненных страниц;
- `--max-depth` - глубина обхода (`-1` = без лимита);
- `--max-variants-per-path` - лимит query-вариантов на путь;
- `--deny-path-prefix` (repeatable) - фильтрация path;
- `--drop-tracking-query`, `--tracking-param-prefix` (repeatable) - фильтрация tracking query;
- `--respect-robots`, `--robots-user-agent` - учет `robots.txt`;
- `--write-run-report` - запись run report артефактов.

Полный список всегда доступен через `url2doc --help`.

Примечание:

- если `--render-url` указывает не на localhost, автостарт не выполняется;
- ручной запуск по-прежнему доступен: `make run-render`.

## Проверки качества

```powershell
go fmt ./...
go test ./...
go vet ./...
python -m py_compile python/render_service/app.py
```

## Smoke для camoufox backend

```powershell
make smoke-render-camoufox
```
