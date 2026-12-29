# Календарь звонков


[![hexlet-check](https://github.com/AigulBel/ai-for-developers-project-386/actions/workflows/hexlet-check.yml/badge.svg)](https://github.com/AigulBel/ai-for-developers-project-386/actions)

Разработайте совместно с ИИ сервис для бронирования календаря

Учебный проект Хекслета: https://ru.hexlet.io/programs/ai-for-developers
Как это должно работать: https://files.hexlet.app/a/2ipc5m

## Демо

Приложение собрано из Docker-образа и задеплоено на Railway: https://web-git-production-27d962e9.up.railway.app

- Проверка состояния: https://web-git-production-27d962e9.up.railway.app/api/health
- Приложение слушает порт из переменной окружения `PORT`, которую передаёт Railway (локально по умолчанию используется `8080`).
- Сервис собирается Railway из `Dockerfile`; PostgreSQL подключён через `DATABASE_URL=${{Postgres.DATABASE_URL}}`.
- Образ можно запускать автономно без внешней БД: `docker build -t my-cal-app . && docker run --rm -p 8080:8080 -e PORT=8080 my-cal-app`. Если `DATABASE_URL` не задан, entrypoint поднимает локальный PostgreSQL внутри контейнера и применяет миграции; данные такого запуска живут только в контейнере.

**Ограничение хранения данных:** демо-развёртывание работает на тарифе Railway Trial. Записи хранятся в PostgreSQL в volume `postgres-volume` размером 500 МБ; резервное копирование не настроено. При удалении сервиса, volume или проекта, а также при исчерпании/окончании trial-лимитов данные могут быть потеряны — развёртывание подходит только для демонстрации.

## Стек

- Разное

## Установка

<!-- Опишите установку: клонирование, зависимости, переменные окружения -->

```bash
git clone https://github.com/AigulBel/ai-for-developers-project-386.git
cd ai-for-developers-project-386
```

## Использование

<!-- Добавьте примеры запуска и запись asciinema — именно это смотрит работодатель -->

---

<details>
<summary>Автоматические тесты Хекслета</summary>

Тесты запускаются на каждый коммит. За запуск отвечает файл `.github/workflows/hexlet-check.yml` — не удаляйте и не переименовывайте ни его, ни репозиторий.

</details>

## О Хекслете

[Хекслет](https://ru.hexlet.io/) — школа программирования: авторские программы обучения с практикой, поддержкой наставников и реальными проектами, которые остаются в резюме. Этот репозиторий — один из таких проектов.

## О проекте

Сервис бронирования встреч: владелец создаёт типы встреч и видит предстоящие записи, а гость выбирает тип, смотрит свободные слоты на 14 дней вперёд и бронирует удобное время. Бэкенд написан на Go и PostgreSQL, фронтенд — на React и Mantine, контракт описан на TypeSpec и генерирует OpenAPI, TypeScript SDK и Go-интерфейс.

### Быстрый старт

Версии инструментов закреплены в `mise.toml` и `mise.lock`.

```bash
mise install
mise run setup
mise daemons start
mise run check
```

После запуска daemons доступны:

- UI: http://localhost:5173
- API: http://localhost:8080/api (проверка состояния — `/api/health`)
- PostgreSQL: `127.0.0.1:55432`, база `calendar`

Миграции и начальные типы встреч применяются автоматически при старте API; вручную их можно применить командой `mise run db:migrate`.

### Сценарий

1. Владелец открывает http://localhost:5173/admin/event-types и создаёт тип встречи: `ID` (slug), название, описание и длительность. `ID` задаётся владельцем: строчная латиница `a-z`, цифры `0-9` и дефис, от 1 до 64 символов, без ведущего, хвостового и двойного дефиса (например, `intro` или `deep-session`); пробелы по краям обрезаются, регистр не меняется молча, а после создания `ID` изменить нельзя. Созданный тип доступен гостям по ссылке `/book/<id>`.
2. Гость открывает http://localhost:5173/ (или прямую ссылку `/book/<id>`), видит список типов встреч, выбирает нужный и открывает календарь на 14 дней (время указано по Москве, `Europe/Moscow`).
3. Гость выбирает свободный слот, указывает имя и контакт и нажимает «Забронировать» — появляется подтверждение с деталями записи.
4. Владелец открывает http://localhost:5173/admin/bookings и видит предстоящую встречу в списке всех типов; список обновляется кнопкой «Обновить».
5. Если гость пытается занять пересекающееся время, сервер отвечает ошибкой `409 slot_conflict`, интерфейс показывает понятное сообщение и обновляет доступность слотов.

### Политика записи

- Часовой пояс — `Europe/Moscow` (UTC+3).
- Рабочие часы — ежедневно 09:00–18:00.
- Окно записи — 14 календарных дней начиная с завтрашнего дня (завтра — день 1, сегодня+14 — день 14).
- Шаг стартов равен длительности типа встречи (`durationMinutes` от 15 до 540, кратно 15); старты идут от 09:00, хвост дня не заполняется.
- Интервалы полуоткрытые `[start, end)`: соседние встречи допустимы, пересечения запрещены для всех типов, включая конкурентные запросы, и гарантируются exclusion constraint в PostgreSQL.
- Ошибки API возвращаются в формате RFC 9457 `application/problem+json` с полем `code`.

### Команды и разработка

- `mise run setup` — установка зависимостей frontend, contract, backend и git-хуков.
- `mise run gen` — генерация OpenAPI, TS SDK и Go-интерфейса из `contract/main.tsp`; `mise run gen:check` проверяет актуальность сгенерированных файлов.
- `mise run lint`, `mise run typecheck`, `mise run check:boundaries`, `mise run build`, `mise run test:backend`, `mise run test:frontend`, `mise run smoke` — отдельные проверки и сборка.
- `mise run check` — линтеры, проверка типов, генерация, проверка границ слоёв, сборка, тесты бэкенда и фронтенда и дымовой тест.
- Daemons: `mise daemons start | stop | status | logs` (`postgres`, `api`, `web`).
- Git-хук `hk` запускает `mise run check` перед коммитом и проверяет сообщение коммита; GitHub Actions CI выполняет те же проверки.
- Сообщения коммитов — в формате [Conventional Commits](https://www.conventionalcommits.org/): `<тип>(<область>): <описание>`. Типы: `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`, `revert`; области: `backend`, `frontend`, `contract` (для общих изменений область опускается). Пример: `feat(frontend): add owner area for event types and upcoming bookings`.
- Контракт: `contract/main.tsp` → `contract/openapi.yaml` → `frontend/src/api/generated` и `backend/internal/api/api.gen.go` (сгенерированные артефакты коммитятся).

### MCP

Проектная конфигурация MCP для OpenCode — безопасный шаблон `opencode.jsonc.example` без секретов. В нём подключён удалённый Railway MCP (`https://mcp.railway.com/mcp`) с авторизацией по OAuth.

1. Скопируйте шаблон в `opencode.jsonc` (локальные копии конфигурации исключены из Git).
2. Выполните `opencode mcp list` и убедитесь, что сервер `railway` настроен.
3. Авторизуйте сервер: `opencode mcp auth railway` или в TUI `/mcps` → `railway` → вход в браузере.
4. OAuth-токены хранятся вне репозитория. Не записывайте реальные ключи в `opencode.jsonc`, README или код: для серверов, которым нужен ключ, используйте подстановку `{env:ИМЯ_ПЕРЕМЕННОЙ}` (например, `{env:RAILWAY_API_TOKEN}`), а значения задавайте в локальном окружении или секретах CI. Для деплоя из CLI используйте `railway login` либо переменную `RAILWAY_API_TOKEN` из окружения.
