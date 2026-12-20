# AGENTS.md

## Обзор проекта

«Календарь звонков» — учебный проект Хекслета (программа ai-for-developers): сервис
бронирования календаря по мотивам Cal.com. Репозиторий: `sharkmi/ai-for-developers-project-386`.

- **Бэкенд:** Go (`net/http`, маршрутизация по шаблону метода `"GET /api/slots"`),
  SQLite через `modernc.org/sqlite` (чистый Go, без CGO). Модуль —
  `github.com/sharkmi/ai-for-developers-project-386`, `go 1.27.5`.
- **Фронтенд:** React 19 + Vite 8 + TypeScript, в `web/`; собранная сборка
  встраивается в бинарник сервера через `go:embed` (`web/embed.go`).
- **Сервер** настраивается только флагами `-addr` (по умолчанию `:8080`) и `-db`
  (по умолчанию `bookings.db`, `":memory:"` — база в памяти); переменные
  окружения не используются. Логирование — `log/slog` в stderr.
- **Тулчейн** закреплён в `mise.toml` (`mise install`): go 1.27.5, node 26.13.1,
  golangci-lint 2.16.0, typos 1.53.0, hk 2.18.0, betterleaks 2.0.3.
  govulncheck v1.11.0 запускается через Makefile.

Реализованы пять эндпоинтов API:

- `GET /api/meeting-types` — публичный список типов встреч (id, название,
  описание, длительность в минутах — поле `durationMinutes`);
- `POST /api/meeting-types` — создание типа встречи (разделы Владельца,
  без входа): `201`, занятый id — `409`, ошибка валидации — `400`;
- `GET /api/slots?date=YYYY-MM-DD&id=<id типа>` — сетка слотов дня в поясе
  Владельца (рабочие часы 09:00–18:00, шаг стартов 30 мин, длительность
  слота — у выбранного типа) со статусами `available` / `taken`; день
  вне окна записи `[сегодня, сегодня + 13]` (решение D1) — `400`; слоты —
  моменты RFC3339 в UTC, ответ подписывает часовой пояс Владельца;
- `POST /api/bookings` — бронь `{"date","start","meetingTypeId","name",
  "email","comment"}`, где дата — день Владельца из окна записи, `start` —
  момент начала слота в RFC3339; имя и email обязательны (механизм
  демо-пользователя отменён), комментарий необязателен; ответ `201`,
  занятый момент — `409`, ошибка валидации или дата вне окна — `400`;
- `GET /api/bookings/upcoming` — список предстоящих броней: все типы
  в одном списке, отсортированном по моменту начала; у каждой брони —
  тип встречи, данные Гостя и комментарий, а также статус, вычисляемый
  при чтении (`upcoming` / `completed`; статус не хранится — ADR 0005).

Помимо них у сервера есть операционный эндпоинт `GET /health` — liveness-проверка
для healthcheck Docker-контейнера (ответ `200 {"status":"ok"}`); в
TypeSpec-контракт эндпоинт не входит.

## Сборка и запуск

- На свежем чекауте первым делом `make build`: ставит зависимости фронтенда
  (`npm install`), собирает фронтенд в `web/dist` (`tsc -b && vite build`) и
  компилирует бинарник в `bin/server`.
- Без собранного `web/dist` падают `go build`, `go run ./cmd/server` и
  `go test ./...`: `web/embed.go` встраивает этот каталог через `//go:embed all:dist`.
- `web/dist` хранится в репозитории намеренно (комментарий в `web/.gitignore`) —
  не добавляйте его в игнор. Это генерируемый каталог: руками не редактируется,
  орфография в нём не проверяется (`_typos.toml`), oxlint его игнорирует.
- `make run` — сервер на http://localhost:8080 с базой `bookings.db`;
  `./bin/server -db :memory:` — база в памяти.
- `make web-dev` — vite dev-server на :5173, запросы `/api` проксируются на :8080
  (`web/vite.config.ts`).
- Docker-контур (тикет #26): `make docker-build` собирает образ (`Dockerfile`,
  многоступенчатая сборка: фронтенд → бинарник → alpine), `make docker-up`
  запускает сервис через `docker-compose.yml` (сервер на :8080, база в
  именованном volume `bookings-data`, healthcheck — `/health`),
  `make docker-down` останавливает сервис (volume с базой сохраняется).
- Быстрая проверка типов фронтенда — `cd web && npm run typecheck` (`tsc -b`);
  в `npm run build` типы проверяются автоматически.
- `contracts/` — контракт API на TypeSpec (требование программы курса, этап 1):
  зависимости ставит `make contracts-install`, компиляция — `cd contracts && npm run
  compile` (генерирует OpenAPI в `contracts/tsp-output/`). Сгенерированный
  `openapi.yaml` хранится в репозитории как golden-файл контракта.

## Проверки и качество

- `make check` — все проверки проекта (то же, что запускает CI): golangci-lint,
  oxlint `--deny-warnings`, `tsc -b`, vitest (фронтенд-тесты), компиляция контракта
  TypeSpec (`cd contracts && npm run compile`), `go test ./...`, typos, betterleaks
  (история коммитов) и govulncheck. Задачи `check`/`fix` закреплены в `mise.toml`;
  `make check` = `mise run check` + `make vuln`.
- `make fix` — безопасные автофиксы: `golangci-lint fmt`, `golangci-lint run --fix`,
  `oxlint --fix`.
- `make vuln` — govulncheck отдельно (нужен интернет).
- `make lint` — gofmt + oxlint (оставлена для совместимости).
- `make hooks` — установить git-хуки (hk по `hk.pkl`): pre-commit проверяет
  изменённые файлы (betterleaks по staged-строкам, typos, golangci-lint fmt+lint,
  oxlint), pre-push запускает `make check`.
- **Изменение считается законченным, только если `make check` проходит.**
- Не отключать правила линтеров, чтобы «протащить» изменение: исключение должно
  быть узким (один путь и одно правило), с обоснованием и решением человека.
- Линтер фронтенда — oxlint (не ESLint), конфиг `web/.oxlintrc.json`;
  предупреждения считаются ошибками (`--deny-warnings`).
- Go-линтер — golangci-lint v2 (`.golangci.yml`): стандартный набор v2
  (errcheck, govet, ineffassign, staticcheck, unused) + depguard; форматтер —
  gofmt (на gofumpt не переходим).
- CI — `.github/workflows/quality-gates.yml`: `make check` на push в `main`
  и на PR, еженедельно (пн 06:00) — govulncheck; экшены закреплены по SHA.

## Архитектура

- `cmd/server` — точка входа: флаги → `storage.Open` → `api.NewServer(...).RegisterRoutes(mux)`
  → статика `web.NewStaticHandler(web.Dist())` на `/`. Graceful shutdown
  по SIGINT/SIGTERM, `ReadHeaderTimeout` 5 с, middleware логирует каждый запрос.
- `internal/domain` — чистая логика без зависимостей от API и хранилища
  (контролирует depguard в `.golangci.yml`): сетка слотов — рабочие часы
  09:00–18:00 в поясе Владельца, шаг стартов 30 минут (константы
  `DayStartHour`/`DayEndHour`/`SlotStepMinutes` и `OwnerTimeZone` в
  `slot.go`), длительность слота задаёт Тип встречи; окно записи
  `BookingWindowDays`/`ValidateDateInWindow` (решение D1), `WindowForDay`/
  `GenerateSlots`/`BookingStart`, статусы слотов с учётом пересечений
  (`MarkTaken`, тип `BookingInterval`), тип `MeetingType`, тип `Booking`,
  `BookingRequest.Validate`/`Normalize` (имя и email обязательны),
  `IsPast`, статус брони `BookingStatusFor` (вычисляется при чтении:
  «предстоящая» / «завершена», ADR 0005), доменные ошибки (`ErrSlotTaken`,
  `ErrPastSlot`, `ErrUnknownSlot`, `ErrInvalidBooking`,
  `ErrDateOutsideWindow`, `ErrMeetingTypeNotFound`).
- `internal/storage` — SQLite: схема создаётся в `Open()`, миграций нет;
  таблицы `bookings` и `meeting_types`; бронь ссылается на тип встречи
  (`meeting_type_id`) и может содержать комментарий (`comment`);
  правило занятости: интервалы броней `[старт, старт + длительность)`
  не пересекаются между любыми типами — проверка пересечения (JOIN с
  `meeting_types` за длительностями) и вставка в транзакции
  `BEGIN IMMEDIATE` (конфликт — `domain.ErrSlotTaken`, ответ 409);
  статусы сетки слотов с учётом пересечений: `TakenIntervals` отдаёт
  интервалы броней дня (JOIN с `meeting_types` за длительностями);
  одно соединение (`MaxOpenConns(1)`); `start_at` и `created_at` хранятся
  в UTC RFC3339.
- `internal/api` — `Server` с хранилищем, подменяемыми функцией `now` и часовым
  поясом Владельца (в тестах задаются фиксированные время и пояс). Ответы —
  JSON-конверты `{"slots":…}`, `{"booking":…}`, `{"bookings":…}`,
  `{"meetingTypes":…}`, `{"meetingType":…}`; ошибки — `{"error": "…"}`.
- `web/` — два пакета: `web` (корень, `embed.go`: встраивание + SPA-фолбэк
  на `index.html`) и приложение в `web/src/`. React без роутера: страницы
  (`Home` — лендинг, `Booking` — фазы type → choose → form → done,
  `MeetingTypes`, `Upcoming` — брони всех типов со статусом, `Owner`)
  переключаются через `useState`
  в `App.tsx`; общие компоненты — `Calendar` (окно записи `minDate`/`maxDate`),
  `SlotList`; HTTP-клиент — `api.ts` с классом `ApiError`; форматирование
  моментов в поясе Гостя — `time.ts` (Intl). Публичная ссылка `/<slug>`
  (тикет #24): при монтировании `App.tsx` читает `window.location.pathname` —
  если сегмент совпадает с id типа встречи, открывается страница записи с
  предвыбранным типом (проп `initialType` в `Booking`); роутер не вводится,
  путь читается один раз при загрузке, SPA-фолбэк отдаёт `index.html` на любой путь.

### Модель времени

Реализовано по ADR 0001 (тикет #13): слоты вычисляются в IANA-поясе Владельца
(`OwnerTimeZone` = `Europe/Moscow`), моменты броней хранятся в UTC, API отдаёт
время в RFC3339 UTC. Гость видит время в своём часовом поясе: конвертация
выполняется на фронтенде через Intl (пояс браузера), параметра «пояс Гостя»
на сервере нет. Выводы по вычислению слотов в UTC-модели (DST, границы дня,
конвертация для гостя) — `research/slot-computation-utc.md` (тикет #3).

## Тестирование

- Go-тесты table-driven (`testing`/`httptest`): база `:memory:`, фиксированный
  `now` (поле `Server.now`, опорное время тестов — `2026-03-27T12:00:00Z`),
  часовой пояс Владельца подменяется полем `Server.ownerLoc`, `t.Parallel()`.
  Запуск — `make test` (= `go test ./...`).
- Фронтенд-тесты — vitest + jsdom + @testing-library/react; файлы `*.test.ts(x)`
  рядом с кодом; `fetch` подменяется через `vi.stubGlobal`; часовой пояс тестов
  фиксирован в `test-setup.ts` (America/New_York), чтобы форматирование времени
  не зависело от машины. Запуск — `cd web && npm test`
  (`npm run test:watch` — наблюдение).
- Тесты на то, что SPA-фолбэк и встроенный `dist` работают, — в `web/embed_test.go`.
- Точечный запуск: `go test ./internal/api -run TestHandleSlots` (Go),
  `cd web && npx vitest run src/pages/Booking.test.tsx` (фронтенд).

## Стиль и конвенции

- Комментарии, сообщения об ошибках, логи и тексты интерфейса — на русском языке;
  новый код пишите в том же стиле.
- Доменные термины — канонические из `GLOSSARY.md` (Владелец, Гость, Тип встречи,
  Доступность, Слот, Бронь…): в идентификаторах, комментариях и UI используйте
  канонические слова, а не синонимы из списков _Avoid_.

## README, роадмап и дизайн

- Раздел «Сценарий бронирования» в README описывает целевой поток в духе Cal.com
  (типы встреч, расписание доступности, часовые пояса) — это роадмап, а не текущее
  состояние. Реализованы эндпоинты, перечисленные выше.
- Целевой дизайн утверждён на дизайн-сессии 2026-12-20 и зафиксирован в
  репозитории: доменный язык — `GLOSSARY.md`, решения — `docs/adr/`
  (0001 — UTC вместо `time.Local`; 0002 — мультитенантность с регистрацией,
  отменён 0004; 0003 — отмена брони гостем по токену, отменён 0005;
  0004 — один предустановленный Владелец, без регистрации и аутентификации:
  публичная ссылка `/<slug>`, новая Бронь сразу «предстоящая», разделы Владельца
  открыты без входа; 0005 — без отмены брони: Бронь необратима). Реализация
  ведётся по этим ADR; при изменении решения пишется новый ADR, а не правка старого.

## Безопасность

- betterleaks сканирует историю коммитов (`make check`) и добавленные строки
  индекса (pre-commit): секреты в репозиторий не коммитить.
- govulncheck проверяет Go-модули и используемый код стандартной библиотеки
  (`make vuln`, еженедельно в CI).
- Сервер не читает переменные окружения; поверхность настройки — только флаги
  `-addr`/`-db`.

## Прочее

- `.github/workflows/hexlet-check.yml` запускается на каждый push в любую ветку:
  не удаляйте и не правьте его, не переименовывайте репозиторий.
- `.agents/skills/` — скиллы из `mattpocock/skills`, закреплённые `skills-lock.json`;
  вручную не редактируются.
- `bookings.db` в корне — локальная база разработки, в git не коммитится (`*.db`
  в `.gitignore`); `bin/` — каталог сборки.

## Agent skills

### Issue tracker

Issues ведутся в GitHub Issues репозитория `sharkmi/ai-for-developers-project-386`
через `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

Дефолтные пять канонических ролей, строка лейбла равна имени роли. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `GLOSSARY.md` в корне + `docs/adr/`. See `docs/agents/domain.md`.
