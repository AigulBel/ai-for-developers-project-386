# AGENTS.md

## Проект
Календарь звонков: Go + PostgreSQL backend (`backend/`), React + Mantine frontend (`frontend/`), TypeSpec-контракт (`contract/`).
Карта: `contract/main.tsp` → `contract/openapi.yaml` → `frontend/src/api/generated` и `backend/internal/api/api.gen.go`; правила домена — `backend/internal/policy`; ADR и глоссарий — `docs/adr/`, `GLOSSARY.md`.

## Команды
Установка и запуск: `mise install`, `mise run setup`, `mise daemons start` (UI http://localhost:5173, API http://localhost:8080/api, PostgreSQL 127.0.0.1:55432).
Полная проверка перед коммитом: `mise run check` (линтеры, типы, `gen:check`, сборка, тесты backend/frontend, smoke).
Точечно: `mise run lint:backend`, `mise run lint:frontend`, `mise run typecheck`, `mise run gen:check`, `mise run check:boundaries`, `mise run test:backend`, `mise run test:frontend`, `mise run smoke`, `mise run db:migrate`.
Генерация после изменения контракта: `mise run gen`; руками генерируемые файлы не править.

## Коммиты
Формат Conventional Commits: `<тип>(<область>): <описание>`; типы `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`, `revert`; область необязательна, в проекте используются `backend`, `frontend`, `contract`.
Коммит, который выполняет задачу из GitHub Issue, ссылается на закрываемый тикет в конце первой строки: `feat: запись на свободный слот (#12)`. GitHub превращает `#12` в ссылку, поэтому по истории видно, какой коммит какую задачу закрыл. Если коммит не относится к тикету, номер не нужен.
Сообщение проверяет git-хук `commit-msg` (`hk util check-conventional-commit`); в CI та же проверка идёт по коммитам push/PR.

## Архитектурные правила
Контракт: правки поведения начинать с `contract/main.tsp`, затем `mise run gen`.
`backend/internal/api`: только сгенерированный код, не импортирует другие `internal/*`.
`backend/internal/policy`: чистая доменная логика (stdlib), не импортирует `api`, `server`, `db`, `pgx`.
`backend/internal/db`: миграции и SQL; не импортирует `server`, `api`, `policy`.
`backend/internal/server`: HTTP и сценарии, импортирует `api` и `policy`; SQL и `pgx` должны жить только в `internal/db`. Известный долг: в `server.go` SQL/pgx пока остались.
`backend/main.go`, `backend/cmd/*`: только композиция зависимостей.
`frontend/src/api/index.ts`: фасад API; `errors.ts` — ошибки; `generated/` и `client.ts` — SDK и его конфиг.
`frontend/src/pages`, `layouts`, `App.tsx`: API только через `../api`, без прямых `fetch()` и импортов `api/generated`.
Исключение: `frontend/src/test/setup.ts` может импортировать `api/generated/client.gen` для настройки тестов.
`frontend/src/lib`: чистые утилиты без React и API.
Бизнес-правила (слоты, окно 14 дней, Europe/Moscow, лимиты) — в контракте и `internal/policy`; фронт валидирует только для UX.

## Проверки границ зависимостей
Автоматически выполняются в `mise run check:boundaries` (входит в `mise run check`). Те же правила вручную — ожидается пустой вывод:
`git grep -nE 'internal/(api|server|db)|pgx' -- backend/internal/policy`
`git grep -n 'my-cal-app/backend/internal/' -- backend/internal/api`
`git grep -nE 'my-cal-app/backend/internal/(server|api|policy)' -- backend/internal/db`
`git grep -nE "from ['\"][^'\"]*generated" -- frontend/src ':!frontend/src/api' ':!frontend/src/test/setup.ts'`
`git grep -nE 'fetch\(|api/generated' -- frontend/src/pages frontend/src/layouts`
Долг по SQL в HTTP-слое: `git grep -nE 'pgx|pool\.|SELECT |INSERT INTO' -- backend/internal/server`

## Образцы и детали
Образцы: `backend/internal/policy/policy.go`, `backend/internal/db/db.go`, `frontend/src/api/index.ts`, `frontend/src/api/errors.ts`, `frontend/src/pages/EventTypesPage.tsx`, `frontend/src/lib/datetime.ts`, `contract/main.tsp`, `docs/adr/0001-design-first-typespec-contract.md`.
Антипример строгого правила: `backend/internal/server/server.go`.

## Agent skills
Issues: GitHub Issues + `gh` CLI, см. `docs/agents/issue-tracker.md`; метки triage — `docs/agents/triage-labels.md`; доменные доки (`GLOSSARY.md`, `docs/adr/`) — `docs/agents/domain.md`.
