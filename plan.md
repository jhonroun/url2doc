# Детальный план реализации `url2doc`

## 1. Цель и результат

Собрать CLI-инструмент на Go, который:

1. Принимает стартовые URL документации.
2. Рендерит страницы через локальный Python proxy (Camoufox).
3. Обходит только same-host ссылки.
4. Сохраняет контент в локальный markdown vault с корректной перелинковкой.
5. Контролирует рост количества страниц и query-вариантов.

Целевой артефакт: `vault/<host>/...` + опциональные `sitemap.md` и `graph.json`.

## 2. Анализ текущего ТЗ: где не хватает определенности

Ниже вопросы, без которых велик риск переделок. Разделены на блокирующие и неблокирующие.

### 2.1 Блокирующие уточнения (нужны до активной разработки)

| ID | Вопрос | Почему важно | Предлагаемое значение по умолчанию |
|---|---|---|---|
| B1 | `same-host` включает поддомены (`docs.example.com` и `api.docs.example.com`) или только точное совпадение `host`? | Влияет на объем обхода и безопасность границ | Только точное совпадение `host` |
| B2 | Политика `robots.txt`: соблюдать или игнорировать? | Юридический/этический риск и полнота обхода | Соблюдать `robots.txt`, с флагом `--ignore-robots=false` |
| B3 | Что считать канонической нормализацией URL path: сохранять завершающий `/` как отдельный вариант или сводить к единому виду? | Иначе возможны дубли/коллизии файлов | Сводить к единому виду: `/a` и `/a/` -> `/a/` + `index.md` |
| B4 | Какая стратегия по query-параметрам: разрешить все, либо denylist (`utm_*`, `fbclid`, и т.д.)? | Сильно влияет на число страниц | По умолчанию удалять только явный tracking denylist, остальное сохранять |
| B5 | Что делать с не-HTML ответами (PDF, JSON, файлы)? | Иначе неконсистентная логика записи | По умолчанию не сохранять, логировать как skipped |
| B6 | Обрабатываем ли логин/куки/закрытые доки на первом этапе? | Влияет на контракт рендера и конфиг | Нет, только публичные страницы без auth |
| B7 | Политика перезаписи: существующий `.md` всегда пропускать или поддержать `--overwrite`? | Влияет на идемпотентность и UX | Пропускать по умолчанию, добавить `--overwrite` |
| B8 | Поддержка нескольких стартовых URL в одном запуске обязательна в MVP? | Влияет на CLI и очередь | Да, `--start` можно указывать несколько раз |

### 2.2 Неблокирующие уточнения (можно принять временные допущения)

| ID | Вопрос | Временное допущение |
|---|---|---|
| N1 | Нужен ли экспорт изображений локально? | Пока не скачиваем, оставляем абсолютные URL |
| N2 | Нужен ли отдельный JSON-отчет о прогоне? | Да, `run-report.json` в корне vault |
| N3 | Требования к логам (json/plain)? | plain по умолчанию, `--log-format=json` опционально |
| N4 | Нужен ли режим `dry-run`? | Добавить позже, не в Этап 0-1 |
| N5 | Нужна ли локализация интерфейса CLI? | Сообщения на английском, README на русском |

## 3. Проектная структура (целевая)

```text
url2doc/
  cmd/
    url2doc/               # main.go
  internal/
    app/                   # orchestration
    config/                # CLI flags -> config
    crawl/                 # frontier, visited, limits
    normalize/             # URL normalization
    renderclient/          # Go client for Python /render
    extract/               # content extraction
    convert/               # html -> markdown
    rewrite/               # internal link rewriting
    mapurl/                # url -> filepath mapping
    writeout/              # filesystem writer
    report/                # sitemap, graph, run report
  python/
    render_service/
      app.py
      requirements.txt
  scripts/
    bootstrap_render.ps1   # env setup for python service
    run_render.ps1         # local run helper
  tests/
    fixtures/
  Makefile
  README.md
  plan.md
  changelog.md
```

## 4. Детальный пошаговый план

### Этап 0. Базовый каркас и контракт

1. Создать структуру каталогов и минимальные entrypoint-ы (`Go main`, `Python app`).
2. Зафиксировать контракт `POST /render` в README (request/response + коды ошибок).
3. Добавить `Makefile` цели:
   `make setup`, `make run-render`, `make test`, `make vet`, `make build`.
4. Добавить smoke test связи Go -> Python (mock/real локально).

DoD:
- проект собирается и запускается локально;
- Go успешно получает тестовый HTML от Python endpoint;
- команды `make test` и `go vet ./...` проходят.

### Этап 1. Нормализация URL и ограничения обхода

1. Реализовать `normalize.URL()`:
   - lower-case host, удаление default port, стабильная сортировка query.
2. Реализовать `same-host` фильтр и игнор схем (`mailto`, `tel`, `javascript`, fragment-only).
3. Реализовать `frontier` (BFS), `visited`, `variantsPerPath`.
4. Добавить guard-ы: `maxPages`, `maxVariantsPerPath`, `maxDepth`.

DoD:
- unit-тесты нормализации и guard-ов закрывают типовые URL и edge cases;
- обход не уходит в бесконечность на synthetic fixtures.

### Этап 2. Python render service (MVP)

1. FastAPI endpoint `POST /render`.
2. Таймаут страницы и общий таймаут запроса.
3. Ограничение параллелизма через semaphore.
4. Возврат `request_url`, `final_url`, `status`, `content_type`, `title`, `html`.

DoD:
- endpoint стабильно отвечает на 10 последовательных запросов;
- таймаут/ошибки возвращают предсказуемые коды и тело ошибки.

### Этап 3. Интеграция Go с render service

1. HTTP client + retry policy:
   - retry только на timeout/5xx;
   - no retry на 4xx.
2. Worker pool с ограничением `--concurrency`.
3. Протоколирование причин skip/error.

DoD:
- e2e: Go получает рендер и продолжает обход;
- есть тесты на retry/backoff.

### Этап 4. Извлечение ссылок и графа

1. Парсинг HTML (`a[href]`) относительно `final_url`.
2. Фильтрация same-host + применить guard-ы.
3. Сбор ребер для `graph.json`.

DoD:
- корректная резолюция относительных и абсолютных ссылок;
- формируется валидный `graph.json`.

### Этап 5. Extractor + HTML -> Markdown

1. Подключить extractor (Readability/cleaner через интерфейс).
2. Подключить converter HTML -> MD.
3. Нормализовать code fences/table/headings.

DoD:
- golden tests на 8-10 HTML fixture-ов;
- markdown читаемый и стабильный при повторном прогоне.

### Этап 6. URL -> filepath и rewrite ссылок

1. Реализовать `mapurl`:
   - path без query: deterministic path;
   - path с query: `.q-<hash8>.md`.
2. Переписывание внутренних ссылок на относительные md-path.
3. Сохранение fragment (`#...`) в ссылках.

DoD:
- unit-тесты на коллизии путей и rewrite;
- локальная навигация между md-файлами работает.

### Этап 7. Writer и метаданные

1. Запись markdown в `vault/<host>/...`.
2. Добавление frontmatter-комментария.
3. Поведение `skip if exists` + `--overwrite`.

DoD:
- повторный запуск идемпотентен;
- в каждом `.md` присутствуют `source`, `final_url`, `fetched_at`.

### Этап 8. Индексация и отчетность

1. Генерация `sitemap.md`.
2. Генерация `graph.json`.
3. Генерация `run-report.json` (saved/skipped/errors + причины).

DoD:
- итоговые артефакты создаются и валидны JSON/Markdown.

### Этап 9. Полировка

1. Опциональный denylist path (`/search`, `/tags`, `/blog`).
2. Улучшение очистки контента для популярных doc-layout.
3. Профилирование и оптимизация горячих участков.

DoD:
- меньше шумовых страниц;
- стабильный прогон на реальном docs-сайте в заданных лимитах.

## 5. Стратегия тестирования

1. Unit: normalizer, guard-ы, mapurl, rewrite, retry policy.
2. Integration: Go client <-> Python render service.
3. E2E: тестовый мини-сайт (фикстуры) -> проверка структуры vault.
4. Regression: golden markdown snapshots.

Минимальные quality gates:
- `go test ./...`
- `go vet ./...`
- smoke test Python сервиса

## 6. Политика коммитов

1. Атомарно: 1 коммит = 1 логический шаг.
2. Сообщение: что сделано, без объяснения "почему".
3. Перед коммитом: тесты соответствующего этапа.

## 7. Правило ведения `changelog.md`

На каждую заметную правку добавляется запись:

1. Дата (`YYYY-MM-DD`).
2. Краткий список изменений.
3. Статус этапа (если применимо).

## 8. Запрос уточнений (к пользователю)

Просьба ответить по пунктам `B1..B8` (достаточно формата: `B1=...`, `B2=...` и т.д.).
После этого можно без риска переделок запускать Этап 0 и сразу закладывать правильные интерфейсы.
