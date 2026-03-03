# Changelog

## v1.2.0 (2026-03-03)

### Новые возможности

- **Нативный Go HTTP-клиент** как бэкенд по умолчанию: url2doc больше не требует Python для SSR/статических сайтов. Значительно быстрее браузерного рендера.
- **Флаг `--browser`** (default `false`): включает браузерный backend (camoufox/playwright) только для CSR/SPA-сайтов с тяжёлым JavaScript.
- Отслеживание прогресса загрузки в Go HTTP-клиенте: логируются milestones 25%/50%/75%/100% при известном `Content-Length`, или каждые 100 KB при неизвестном размере.
- Автоматическое обнаружение кодировки (charset detection) через `golang.org/x/net/html/charset` — корректная конвертация ISO-8859-1 и других кодировок в UTF-8.
- Python render service (camoufox) теперь запускается только при `--browser` — устранён лишний старт Python при обходе статических сайтов.

## v1.1.0 (2026-03-03)

### Исправления

- Таблицы теперь корректно конвертируются в GFM-таблицы (`| col | col |`). Ранее `<table>` преобразовывался в сплошной текст из-за отсутствия `plugin.GitHubFlavored()` в конвертере.
- Лишние пустые строки (3+ подряд) схлопываются в одну — устранены «дыры» между блоками в выводимом Markdown.
- Code-блоки переведены на «fenced»-стиль (` ``` `) вместо «indented»: корректно сохраняет отступы при вложении в списки.
- `run-report.md` теперь содержит кликабельную ссылку «Start reading» на первую сохранённую страницу, а артефакты (sitemap.md, graph.json, run-report.json) отображаются как кликабельные ссылки.
- Ссылка «← Up» в навигационном футере создаётся только если `../index.md` родительской директории был реально сохранён — устранены нерабочие обратные ссылки.
- Внутренние ссылки в `.md`-файлах, ведущие на страницы, которые не были сохранены (ошибка рендера, фильтрация, robots.txt), автоматически очищаются после обхода: `[текст](broken.md)` → `текст`.

### Новые возможности

- GFM: поддержка зачёркивания (`~~text~~`) и task-list items (`- [x] done`).

## v1.0.1 (2026-03-03)

### Исправления

- HTML-cleaner: сопоставление hint-правил (`--cleaner-drop-hint`, `DefaultDropHints`) изменено с подстроки на токен — предотвращены ложные срабатывания, уничтожавшие весь контент страницы. Например, hint `"nav"` больше не удаляет элементы с `class="navigation-with-keyboard"` или `class="anchorwithstickynavbar_x"`, но по-прежнему правильно удаляет `class="top-nav"`.
- Python render service: `wait_until` возвращён к `domcontentloaded` — значение `"load"` вызывало таймауты на сайтах с CDN-ресурсами (Docusaurus, tbank.ru), где страница никогда не завершает загрузку внешних ресурсов; контент SSR-сайтов доступен сразу после `domcontentloaded`.
- Добавлен regression-тест `TestCleanHTMLHintTokenMatching` для проверки корректности токен-матчинга.

## v1.0.0 (2026-03-03)

### Исправления

- Python render service: браузер (camoufox/playwright) запускается один раз через FastAPI lifespan singleton — устранены таймауты 504 из-за перезапуска браузера на каждый запрос (~3-8с).
- Таймаут Python render service теперь принимает 80% от Go-флага `--render-timeout`, устраняя рассинхронизацию с Python-хардкодом.
- Дефолтный `--render-timeout` увеличен с 30s до 60s.
- Дефолтный `--render-wait-ms` увеличен с 1500 до 3000.
- `DefaultDropHints` в HTML-cleaner: удалены `header` и `footer` — они избыточны (HTML-теги уже в `DefaultDropTags`) и некорректно удаляли элементы контента с подобными class/id.
- `make build` исправлен для Git Bash: заменена CMD-синтаксис `if not exist "bin" mkdir "bin"` на `mkdir -p $(BIN_DIR)`.

### Новые возможности

- Скачивание и локальное встраивание изображений (`--save-images`, default `true`): изображения сохраняются в `_assets/` с хэш-именами, `src`/`srcset` переписываются в относительные пути.
- Ограничение обхода по пути (`--allow-path-prefix`, повторяем): при одном стартовом URL с непустым путём автоматически устанавливается ограничение на этот поддерево.
- Навигационный футер во всех `.md` файлах: ссылка на `sitemap.md` и `← Up` для вложенных страниц.
- SIGINT/SIGTERM: корректное завершение через `signal.NotifyContext`.
- `--version`/`-v`: версия из git tag инжектируется через ldflags.
- `--help` показывает только основные флаги; `--help-advanced` — все.
- `--depth` alias для `--max-depth`.
- Улучшенные ошибки рантайма: отсутствие Python, не настроенный venv, таймауты рендера.
- Подробный README с архитектурой, справкой по флагам и структурой артефактов.

## 2026-03-03

- CLI: добавлены `--version`/`-v`, позиционный стартовый URL и расширенный `--help` с примерами.
- CLI-парсер обновлен: флаги корректно обрабатываются даже после позиционного URL (например `url2doc https://example.com --out ./docs`).
- Дефолт `--max-depth` установлен в `50`.
- Дефолтный `--out` для одного стартового URL теперь формируется как `<host>` (например `example.com`), для нескольких стартов остается `./vault`.
- `internal/mapurl` обновлен: устранено дублирование host в путях (`example.com/example.com/...`), если `--out` уже равен host.
- `Makefile` обновлен: цель `build` кроссплатформенная (Windows/POSIX) и собирает бинарник в каталог `bin`.
- Обновлен `.gitignore`: добавлены корневые build-артефакты `url2doc` и `url2doc.exe`.
- README полностью обновлен под фактический рабочий сценарий запуска и текущие значения по умолчанию.
- Улучшена диагностика недоступного render service: при `dial tcp ... refused` возвращается явная ошибка с endpoint и инструкцией запуска `make run-render`/`scripts/run_render.ps1`.
- Добавлены тесты на классификацию `render service unavailable` в `internal/renderclient` и на человекочитаемую ошибку верхнего уровня в `internal/app`.
- Добавлен автоподъем локального render service из Go CLI (`internal/renderservice`): при недоступном localhost endpoint утилита сама поднимает `uvicorn` и ожидает `/health`.
- При первом запуске auto-start выполняет bootstrap окружения (`scripts/bootstrap_render.ps1` на Windows).
- Добавлен флаг `--auto-render-service` (default `true`) для явного отключения автостарта.
- `run-report.json` расширен полем `config.auto_render_service`.

- Добавлен модуль `internal/robots` с кэшем `robots.txt`-правил и поддержкой `Allow/Disallow` для user-agent.
- `internal/app` интегрирован с `robots.txt`: проверки выполняются для start URL, dequeued URL, final URL после redirect и внутренних ссылок перед enqueue.
- Расширены метрики и `run-report.json`: добавлены `skipped.robots_txt` и `errors.robots_fetch`.
- `internal/config` расширен флагом `--robots-user-agent`; добавлена валидация и тесты парсинга.
- Python render service обновлен: режимы backend `auto|httpx|playwright|camoufox`, health сообщает активный backend.
- Для browser backend добавлен Playwright-рендер (Firefox), поддержка `URL2DOC_CAMOUFOX_EXECUTABLE_PATH`, `URL2DOC_BROWSER_HEADLESS`, `URL2DOC_RENDER_BACKEND`.
- Для режима `auto` добавлена цепочка fallback backend-ов: `camoufox -> playwright -> httpx` с агрегированной диагностикой ошибок.
- В `python/render_service/requirements.txt` добавлен `playwright`; `scripts/bootstrap_render.ps1` теперь устанавливает Firefox browser binaries.
- README обновлен под новый backend-режим render service и robots-флаги.
- Добавлен интеграционный тест `internal/app/app_test.go` на соблюдение `robots.txt` и проверку counters в `run-report.json`.
- Исправлен `mapurl` для Windows/портов: компонент `host:port` теперь санитизируется в имя каталога (`:` -> `_`), добавлен тест.
- `internal/report` расширен: добавлена генерация `run-report.md` (человекочитаемая сводка запуска) рядом с `run-report.json`.
- `internal/app` обновлен: в артефакты `run-report` добавлен путь `run_report_md_path`, добавлена запись markdown-отчета.
- `internal/convert` расширен cleaner-ом HTML: удаление шумовых docs-layout блоков (`nav/aside/header/footer/script/style/...`) перед HTML -> Markdown.
- Добавлены тесты cleaner-а (`internal/convert/clean_test.go`) и тесты на `run-report.md` в `internal/report/report_test.go`.
- Cleaner сделан настраиваемым через CLI: добавлены флаги `--cleaner-use-default-rules`, `--cleaner-drop-tag`, `--cleaner-drop-hint`.
- `internal/convert` расширен `Options`/`HTMLToMarkdownWithOptions`, добавлена поддержка кастомных правил очистки и тесты.
- `internal/app` передает cleaner-настройки в конвертер и сохраняет их в `run-report.json` (`config.cleaner_*`).
- Добавлена поддержка CSS-селекторов для cleaner-а: флаг `--cleaner-drop-selector` (repeatable).
- `internal/convert` теперь удаляет узлы по selector-правилам через `cascadia`, добавлены тесты на валидные/невалидные селекторы.
- `run-report.json` расширен полем `config.cleaner_drop_selectors`.
- Python render service обновлен для прямой интеграции `camoufox.AsyncCamoufox` (нативный camoufox backend).
- Для `camoufox` backend добавлен fallback через `playwright.firefox.launch(executable_path=...)`, если пакет `camoufox` недоступен, но path задан.
- В `python/render_service/requirements.txt` добавлен `camoufox==0.4.11`.
- Добавлен smoke-скрипт `scripts/smoke_render_camoufox.ps1` (поднимает render service и валидирует `POST /render` в режиме `URL2DOC_RENDER_BACKEND=camoufox`).
- В `Makefile` добавлена цель `smoke-render-camoufox`.
- Smoke-прогон выполнен локально: backend `camoufox`, status `200`, `final_url=https://example.com/`.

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
