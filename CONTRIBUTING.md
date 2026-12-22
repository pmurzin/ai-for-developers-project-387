# Разработка

## Требования

- [mise](https://mise.jdx.dev/) — установит Go, Node.js, hk, линтеры и остальные инструменты из `mise.toml` в зафиксированных версиях.
- Docker — только для `mise run docker:smoke` и работы с контейнером.

## Первый запуск

```bash
mise install       # инструменты + mise.lock, затем хук postinstall ставит Git-хуки
mise run setup     # npm ci + Chromium для Playwright
mise run dev       # API :8080 и frontend :5173 как daemons
```

Если браузер Playwright не установился вместе с `mise run setup` (например, на Linux не хватает системных библиотек), установите его вручную: `npx playwright install --with-deps chromium` (или `npx playwright install chromium` без установки системных зависимостей).

Если Git-хуки не установились (например, mise уже был установлен до клонирования), выполните:

```bash
mise run hooks:install
```

`mise run dev` запускает два daemon-процесса и не блокирует терминал:

```bash
mise daemons status
mise daemons logs api
mise daemons logs web
mise daemons stop
```

Vite проксирует `/api`, `/docs`, `/openapi.yaml` и `/healthz` на `http://127.0.0.1:8080`. В production статику, Swagger UI на `/docs` и спецификацию `/openapi.yaml` отдаёт Go-сервер со встроенными через `//go:embed` фронтендом и OpenAPI-спецификацией.

## Команды

| Команда | Что делает |
|---|---|
| `mise run setup` | Устанавливает npm-зависимости (`npm ci`) и Chromium для Playwright |
| `mise run dev` | Запускает API и frontend как daemons |
| `mise run check` | Агрегатная проверка: `api:check`, формат, линтеры, типы, сборка, тесты Go и Vitest, браузерный E2E |
| `mise run test` | `go test -race ./...` и Vitest |
| `mise run e2e` | Собирает приложение и запускает Playwright против настоящего Go-сервера на `:18080` |
| `mise run lint` | `golangci-lint`, `oxlint`, `arbitre` |
| `mise run format:check` | Проверка форматирования Go и TypeScript |
| `mise run typecheck` | `tsc -b` для фронтенда |
| `mise run build` | Сборка Vite и Go-бинарника в `bin/server` |
| `mise run fix` | Автоматические исправления через `hk` (проверьте `git diff`) |
| `mise run api:generate` | TypeSpec → OpenAPI → Go-сервер и TypeScript SDK |
| `mise run api:check` | Перегенерирует артефакты и падает, если есть diff или новые файлы |
| `mise run docker:smoke` | Собирает образ, запускает контейнер с `PORT=10000` и проверяет `/healthz`, `/`, `/docs`, `/openapi.yaml` и Docker healthcheck |
| `mise run hooks:install` | Устанавливает Git-хуки `hk` (`hk install --mise`) |

`mise run check` — обязательная проверка перед завершением задачи. Она же запускается в CI на push в `main` и на pull request.

## Контракт и генерация

Единый источник правды — `api/*.tsp`.

- Меняйте TypeSpec-контракт, затем запускайте `mise run api:generate`.
- Не редактируйте вручную `openapi/openapi.yaml`, `internal/api/generated/**` и `web/src/api/generated/**` — они перезаписываются генераторами.
- После изменения контракта или зависимостей генераторов запустите `mise run api:check`.
- Реализация `Handler` находится в `internal/api/handlers/`.
- `/docs` и `/openapi.yaml` в TypeSpec не входят: Swagger UI — статическая страница с CDN в `internal/app/docs.go`, спецификация отдаётся из `openapi/embed.go` и должна совпадать с закоммиченным `openapi/openapi.yaml`.
- Версии TypeSpec, `@hey-api/openapi-ts` и ogen зафиксированы в `package.json` / `go.mod`.

## Git-хуки

`hk.pkl` подключает те же инструменты, что и `mise run check`:

- `pre-commit` — быстрые проверки изменённых файлов: пробелы и переводы строк, `golangci-lint`, `oxlint`, `oxfmt`, `golangci-lint fmt`, `arbitre`;
- `commit-msg` — Conventional Commits;
- `pre-push` — полный `mise run check`.

Хуки устанавливаются через Git-конфигурацию (`hk install --mise`) при `mise install` благодаря `[hooks] postinstall`. Ручной запуск:

```bash
hk check --all
hk run pre-commit
hk run commit-msg .git/COMMIT_EDITMSG
```

Аварийный обход — `HK=0 git commit ...`; не используйте его как обычный способ обойти проверки.

## Коммиты

Используются [Conventional Commits](https://www.conventionalcommits.org/). Заголовок:

```text
<type>(<scope>): <краткое описание в повелительном наклонении>
```

Допустимые типы: `build`, `chore`, `ci`, `docs`, `feat`, `fix`, `perf`, `refactor`, `revert`, `style`, `test`.

Примеры:

```text
feat(api): add meeting types endpoint
fix(web): handle empty slot list
chore: pin oxlint version
docs: describe mise workflow
```

Правила:

- один коммит — одно логическое изменение;
- перед коммитом должен проходить `mise run check`;
- сгенерированные файлы коммитятся вместе с изменением контракта;
- сообщения коммитов проверяются хуком `commit-msg`.

## CI

`.github/workflows/ci.yml` запускается на push в `main` и на `pull_request` и содержит три job-а:

- `check` — `npm ci`, установка Chromium с системными зависимостями (`npx playwright install --with-deps chromium`) и `mise run check`;
- `browser` — на PR из веток этого репозитория проверяет точный `head.sha` без секрета модели и выгружает Playwright trace и `result.txt` с SHA артефактом;
- `docker` — `mise run docker:smoke`.

`mise-action` устанавливает инструменты из `mise.toml`; action-ы закреплены по полным SHA. `.github/workflows/hexlet-check.yml` не изменяется.

`.github/workflows/release-please.yml` запускается на push в `main`: `googleapis/release-please-action` v5.0.4, закреплённый по SHA, в basic-режиме с `release-type: go` и `token: secrets.GITHUB_TOKEN` ведёт корневой `CHANGELOG.md` в release PR, а после его merge создаёт git-тег `vX.Y.Z` и GitHub Release. Конфиги manifest-режима и version-файл не добавляются. Видимые типы коммитов (`feat`, `fix`, `perf`, `revert`) и breaking changes инициируют релиз; скрытые (`docs`, `chore`, `ci`, `test`, `style`, `build`) без breaking change — нет. В настройках репозитория должно быть включено «Allow GitHub Actions to create and approve pull requests»; PR-события от `GITHUB_TOKEN` могут требовать ручного одобрения workflow run. `info.version` OpenAPI остаётся ручным и независимым от тега, Docker-образ в registry не публикуется.
