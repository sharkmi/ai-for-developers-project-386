# AGENTS.md

Учебный проект Хекслета: сервис бронирования календаря (по мотивам Cal.com).
Бэкенд — Go (`net/http` + SQLite через `modernc.org/sqlite`, без CGO),
фронтенд — React 19 + Vite + TypeScript, встроенный в бинарник через `go:embed`.

## Сборка

- На свежем чекауте первым делом `make build`. Без собранного `web/dist` падают
  `go build`, `go run ./cmd/server` и `go test ./...`: `web/embed.go` встраивает
  этот каталог через `//go:embed all:dist`.
- `web/dist` хранится в репозитории намеренно (комментарий в `web/.gitignore`) —
  не добавляйте его в игнор.
- Сервер настраивается только флагами `-addr`/`-db`; переменные окружения не используются.
- Быстрая проверка типов фронтенда — `cd web && npm run typecheck` (`tsc -b`);
  в `npm run build` типы проверяются автоматически перед сборкой.

## Проверки

- `make check` — все проверки проекта (то же, что запускает CI): golangci-lint,
  oxlint `--deny-warnings`, `tsc -b`, vitest (фронтенд-тесты), `go test ./...`,
  typos, betterleaks (история коммитов) и govulncheck.
- Инструменты и их версии закреплены в `mise.toml` (`mise install`); задачи
  `check` и `fix` — там же. `make fix` — безопасные автофиксы.
- `make vuln` — govulncheck отдельно (нужен интернет).
- `make hooks` — установить git-хуки (hk): pre-commit проверяет изменённые
  файлы, pre-push запускает `make check`.
- `make lint` — gofmt + oxlint (оставлена для совместимости).
- Линтер фронтенда — oxlint (не ESLint), конфиг `web/.oxlintrc.json`;
  предупреждения считаются ошибками (`--deny-warnings`).
- CI — `.github/workflows/quality-gates.yml`: `make check` на push в `main`
  и на PR, еженедельно — govulncheck. Файл `hexlet-check.yml` не трогать.

## Правила

- Изменение считается законченным, только если `make check` проходит.
- `web/dist` — генерируемый каталог сборки фронтенда: руками не редактируется.
- Не отключать правила линтеров, чтобы «протащить» изменение: исключение
  должно быть узким (один путь и одно правило), с обоснованием и решением
  человека.

## Архитектура

- `cmd/server` — точка входа: флаги → storage → API → статика.
- `internal/domain` — чистая логика: сетка слотов 09:00–18:00 с шагом 30 минут
  (константы в `slot.go`), валидация, демо-пользователь. Текущая модель времени —
  `time.Local`; целевая — UTC (ADR 0001), инструкция «не переводите на UTC»
  отменена: при реализации роадмапа следуйте ADR, а не старой конвенции.
- `internal/storage` — схема создаётся в `Open()`, миграций нет; двойная бронь
  невозможна благодаря `UNIQUE(slot_date, slot_time)`; одно соединение
  (`MaxOpenConns(1)`).
- `internal/api` — `net/http` с маршрутизацией по шаблону метода (`"GET /api/slots"`);
  в тестах `Server.now` подменяется фиксированным временем. Слой `internal/domain`
  не импортирует `internal/api` и `internal/storage` (проверяет depguard
  в `.golangci.yml`).
- `web/` — React без роутера: страницы переключаются через `useState` в `App.tsx`.
  `web/embed.go` — отдельный пакет `web` (встраивание + SPA-фолбэк на `index.html`),
  приложение — в `web/src/`.
- Go-тесты table-driven (`testing`/`httptest`), база `:memory:`, фиксированное `now`.
- Фронтенд-тесты — vitest + jsdom + @testing-library/react; файлы `*.test.ts(x)`
  рядом с кодом, запуск — `cd web && npm test` (`npm run test:watch` — наблюдение).

## Конвенции

- Комментарии, сообщения об ошибках, логи и тексты интерфейса — на русском языке;
  новый код пишите в том же стиле.
- Доменные термины — канонические из `GLOSSARY.md` (Владелец, Гость, Тип встречи,
  Слот, Бронь…): в идентификаторах, комментариях и UI используйте канонические
  слова, а не синонимы из списков _Avoid_.

## README, роадмап и дизайн

- Раздел «Сценарий бронирования» в README описывает целевой поток в духе Cal.com
  (типы встреч, расписание доступности, часовые пояса) — это роадмап, а не текущее
  состояние. Реализованы только три эндпоинта: `GET /api/slots`,
  `POST /api/bookings`, `GET /api/bookings/upcoming`.
- Целевой дизайн утверждён на дизайн-сессии 2026-12-20 и зафиксирован в
  репозитории: доменный язык — `GLOSSARY.md`, решения — `docs/adr/` (0001 — UTC
  вместо `time.Local`; 0002 — мультитенантность с регистрацией, осознанно шире
  README; 0003 — отмена брони гостем по токену без email). Реализация ведётся по
  этим ADR; при изменении решения пишется новый ADR, а не правка старого.

## Прочее

- `.github/workflows/hexlet-check.yml` запускается на каждый push в любую ветку:
  не удаляйте и не правьте его, не переименовывайте репозиторий.
- `.agents/skills/` — скиллы, закреплённые `skills-lock.json`; вручную не редактируются.

## Agent skills

### Issue tracker

Issues ведутся в GitHub Issues репозитория `sharkmi/ai-for-developers-project-386` через `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

Дефолтные пять канонических ролей, строка лейбла равна имени роли. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `GLOSSARY.md` в корне + `docs/adr/`. See `docs/agents/domain.md`.