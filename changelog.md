# Changelog

## 2026-03-02

- Исправлена опечатка в [README.md](C:/Projects/GO/url2doc/README.md): `srcipts` -> `scripts`.
- Добавлен детальный план реализации в [plan.md](C:/Projects/GO/url2doc/plan.md).
- Добавлен список блокирующих и неблокирующих уточнений для старта разработки.
- Инициализировано ведение истории изменений в `changelog.md`.
- Добавлен Go-каркас проекта: `go.mod`, `cmd/url2doc`, `internal/config`, `internal/normalize`, `internal/renderclient`, `internal/app`, `internal/crawl`, `internal/mapurl`.
- Добавлены unit-тесты для парсинга конфигурации, URL normalizer и render client retry-политики.
- Добавлен Python render service (`FastAPI`) в `python/render_service/app.py` и `requirements.txt`.
- Добавлены служебные скрипты `scripts/bootstrap_render.ps1`, `scripts/run_render.ps1` и `Makefile`.
- Добавлен `.gitignore` для служебных артефактов (`python/.venv`, `vault` и т.д.).
- Уточнен `.gitignore`: добавлены `**/__pycache__/` и `*.pyc`; удален случайно попавший `pyc`-артефакт.
- README обновлен: зафиксирован текущий MVP-статус, контракт `/render` и команды быстрого запуска.
- Пройдены проверки: `go test ./...`, `go vet ./...`, `python -m py_compile python/render_service/app.py`.
- Реализован базовый BFS-обход в `internal/app` с same-host фильтром, `visited` и лимитами `max-pages/max-depth/max-variants-per-path`.
- Добавлены модули `internal/extract` (извлечение ссылок), `internal/convert` (HTML -> Markdown), `internal/writeout` (frontmatter + запись `.md`).
- Добавлен интеграционный тест `internal/app/app_test.go` на полный цикл обхода и записи в `vault`.
- Расширены CLI-флаги: добавлен `--max-depth`.
- Добавлен модуль `internal/rewrite`: переписывание внутренних `href` в относительные `.md` с сохранением `#anchor`.
- Добавлен модуль `internal/report`: генерация `sitemap.md` и `graph.json`.
- `internal/app` интегрирован с rewrite/report: сбор графа ссылок и запись отчетных артефактов после обхода.
- Добавлен модуль `internal/urlfilter`: denylist по path (`--deny-path-prefix`) и удаление tracking query-параметров (`--drop-tracking-query`, `--tracking-param-prefix`).
- `internal/rewrite` обновлен: URL-фильтры применяются при переписывании ссылок, добавлены метрики фильтрации.
- `internal/report` расширен: добавлена запись `run-report.json` (конфиг прогона, длительность, статистика, артефакты).
- `internal/app` обновлен: единые фильтры для start/final/internal URL и генерация `run-report.json`.
- `internal/config` расширен новыми флагами, добавлены тесты на их парсинг.
- README обновлен: документированы новые флаги и артефакт `run-report.json`.
