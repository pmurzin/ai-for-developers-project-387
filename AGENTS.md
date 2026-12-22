# AGENTS.md

Продуктовые требования и целевой дизайн — в [README.md](README.md), процесс разработки и все правила — в [CONTRIBUTING.md](CONTRIBUTING.md).

## Команды

Все команды выполняются через mise из корня репозитория.

```bash
mise install           # инструменты из mise.toml + Git-хуки
mise run setup         # npm ci + Chromium для Playwright
mise run dev           # API :8080 и Vite :5173 как daemons

mise run check         # обязательная агрегатная проверка перед завершением задачи
mise run test          # go test -race ./... + Vitest
mise run e2e           # Playwright против собранного Go-сервера :18080
mise run lint          # golangci-lint + oxlint + arbitre
mise run format:check  # golangci-lint fmt --diff + oxfmt --check
mise run typecheck     # tsc -b
mise run build         # Vite build + go build -o bin/server
mise run fix           # автоисправления через hk; проверяйте git diff

mise run api:generate  # TypeSpec → OpenAPI → Go (ogen) + TypeScript SDK
mise run api:check     # перегенерация + ошибка при diff или untracked-файлах
mise run docker:smoke  # сборка образа и smoke-тест контейнера
```

Dev-процессы: `mise daemons status`, `mise daemons logs api`, `mise daemons logs web`, `mise daemons stop`.

## Структура

- `api/*.tsp` — единственный источник правды по API (TypeSpec); сейчас в контракте `GET /healthz`, `GET /api/v1/organizer`, `GET|POST /api/v1/meeting-types`, `GET /api/v1/meeting-types/{meetingTypeId}/slots`, `POST|GET /api/v1/bookings`.
- `openapi/openapi.yaml` — сгенерированная OpenAPI-спецификация; `openapi/embed.go` — `//go:embed openapi.yaml` для отдачи `/openapi.yaml`.
- `internal/api/generated/` — сгенерированный ogen-сервер; `internal/api/handlers/` — реализация `api.Handler`.
- `internal/domain/` — доменные модели (`Slot`, `Booking`, `Overlaps`), `DefaultCalendarParams`, `Clock` и валидация; `internal/slots/` — сетка слотов, 14-дневное окно, `from`/`to` и доступность; `internal/store/` — in-memory хранилище под `sync.RWMutex`.
- `internal/app/` — сборка `http.ServeMux`, статика, `/docs` со Swagger UI, `/openapi.yaml`, SPA-fallback и integration-тесты через `httptest` и сгенерированный ogen-клиент.
- `cmd/server/main.go` — точка входа; `internal/web/` — `//go:embed all:dist` для статики.
- `web/src/` — React + TypeScript + Vite + Mantine; `/book` — мастер выбора типа встречи, даты/времени, данных гостя и подтверждения с пустыми состояниями и fallback ошибок; `/organizer` — типы встреч и предстоящие встречи; `web/src/api/generated/` — сгенерированный hey-api SDK.
- `e2e/` и `playwright.config.ts` — браузерные E2E-тесты Playwright (@playwright/test) против настоящего Go-сервера со встроенным фронтендом на `:18080`, без подмены API бронирования; сценарии бронирования и конфликта 60/30 минут.
- `mise.toml` / `mise.lock` — инструменты, daemons и задачи; `hk.pkl` — Git-хуки; `.github/workflows/ci.yml` — CI на push в `main` и `pull_request`: `check` (устанавливает Chromium для Playwright перед `mise run check`), `browser` (точный head SHA PR без секрета модели, trace и артефакт с SHA) и `docker`; `.github/workflows/release-please.yml` — release-please в basic-режиме (`release-type: go`, `googleapis/release-please-action` v5.0.4 по SHA) на push в `main`: ведёт корневой `CHANGELOG.md` в release PR и создаёт тег/GitHub Release, без manifest-конфигов и version-файла; `info.version` OpenAPI и Docker registry не затрагиваются.
- `.github/workflows/opencode.yml` — агент OpenCode по командам `/oc` и `/opencode` в issue и PR: CLI `@opencode/cli@2.6.6`, модель `opencode/deepseek-v4.1-flash`, скиллы `mattpocock/skills` в `~/.agents/skills`, ответы через `GITHUB_TOKEN`, ветки и PR через `AGENT_GITHUB_TOKEN`; запускается только владельцем репозитория. До шага модели считает попытки PR по истории запусков (`OPENCODE_PR_ATTEMPTS_LIMIT: "3"`, сумма `run_attempt` без пропущенных условием задания запусков, с текущей попыткой) и при исчерпании, таймауте или сбое публикует отдельным шагом без модели статус «нужен человек» с причиной, последним SHA и ссылкой на логи.
- `.github/workflows/opencode-review.yml` — независимое авторевью PR на `pull_request` для PR владельца из веток этого репозитория: права только на чтение, `OPENCODE_CONFIG_CONTENT` запрещает правки и оболочку кроме read-only команд, критерии из `REVIEW.md` передаются явно, `concurrency` отменяет устаревшее ревью, тайм-ауты 20/12 минут; отдельное задание `publish` с `pull-requests: write` публикует ревью через `GITHUB_TOKEN`.
- `.github/pull_request_template.md` — обязательные разделы PR: связь с обращением, спецификацией, тикетами и согласованием, проверки с командами и SHA, риск с обоснованием глубины проверки, способ отката; `REVIEW.md` — критерии ревью календаря и бронирования.
- `.github/workflows/opencode-triage.yml` — автотриаж новых issue (`issues: [opened]`) для авторов из `vars.AGENT_USERS` без метки `ready-for-agent`: агент OpenCode ставит метки триажа из `docs/agents/triage-labels.md` и оставляет один комментарий через `GITHUB_TOKEN`, без `AGENT_GITHUB_TOKEN`, изменений кода и PR; права `contents: read`, `issues: write`, тайм-ауты 10/7, `concurrency` по номеру issue.
- `.github/workflows/lighthouse-audit.yml` — ежедневный Lighthouse-аудит приложения из `vars.APP_URL` по `schedule` (`17 3 * * *`, `timezone: Europe/Moscow`) и ручной `workflow_dispatch` с `report_source` (`lighthouse` / `training`): отчёт и вывод агента сохраняются в игнорируемый `reports/` и артефактом на 14 дней, агент публикует итог в журнале `audit-log` и создаёт issue по новым находкам без дублей; права `contents: read`, `issues: write`, без `AGENT_GITHUB_TOKEN`; тайм-ауты 20/10 минут, `concurrency`, отдельные исходы `no_data` и учебная метка `training`.
- `docs/demo.cast` — короткая демо-запись asciinema v2, ссылка на неё — в разделе «Демо» README.
- `opencode.json` — MCP Railway (`https://mcp.railway.com`, OAuth в браузере без секретов в файле) и правило `external_directory`: файловым инструментам запрещён выход за репозиторий, кроме `~/.agents/skills/*`; деплой и ограничения хранения данных описаны в README.

## Правила

- Не редактируйте вручную `openapi/openapi.yaml`, `internal/api/generated/**` и `web/src/api/generated/**`: меняйте `api/*.tsp` и запускайте `mise run api:generate`. Сгенерированные файлы коммитятся вместе с контрактом.
- Бизнес-эндпоинты версионируются в `/api/v1/...`; параметры слотов и формат ошибок описаны в README.
- Коммиты — Conventional Commits: `<type>(<scope>): <описание>`, типы `build|chore|ci|docs|feat|fix|perf|refactor|revert|style|test`. Правило проверяет `commit-msg` hook. Перед созданием PR и перед мержем проверьте формат новых коммитов и итогового сообщения мержа (при squash-мерже оно берётся из заголовка PR); старую опубликованную историю не переписывайте.
- Коммит ссылается на тикет: в конце заголовка указывайте номер issue в скобках, например `feat: запись на свободный слот (#12)`.
- PR заполняется по `.github/pull_request_template.md`: исходное обращение, спецификация, тикеты, ссылка на согласование человеком, `Closes #N`, проверки с командами, ссылками на прогоны и проверенным SHA, риск с обоснованием глубины проверки по последствиям ошибки и способ отката. Авторевью в PR не запускает исправления само — правку запускает только команда человека `/oc`, а замечания авторевью разбираются по существу.
- `pre-commit` запускает быстрые проверки `hk`, `pre-push` — `mise run check`; аварийный обход — `HK=0 git commit ...` только в исключительных случаях.
- Не изменяйте `.github/workflows/hexlet-check.yml` и не переименовывайте репозиторий.
- Перед коммитом должен проходить `mise run check`; если меняли контракт — дополнительно `mise run api:check`.

## Agent skills

### Issue tracker

Issues и спеки живут в GitHub Issues (`pmurzin/ai-for-developers-project-387`) через `gh` CLI. См. `docs/agents/issue-tracker.md`.

Исходная спецификация и решения первого проекта — в [README.md](README.md#исходный-проект-и-решения): [спецификация #18](https://github.com/pmurzin/ai-for-developers-project-386/issues/18), [карта решений #1](https://github.com/pmurzin/ai-for-developers-project-386/issues/1), а также `GLOSSARY.md` и `docs/adr/`.

### Triage labels

Пять дефолтных ролей: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. См. `docs/agents/triage-labels.md`.

### Domain docs

single-context: `GLOSSARY.md` и `docs/adr/` в корне. См. `docs/agents/domain.md`.
