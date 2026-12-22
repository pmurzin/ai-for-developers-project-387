# Workflows

- `ci.yml` — `mise run check` и Docker smoke на каждый push.
- `opencode.yml` — агент OpenCode по командам `/oc` и `/opencode` в комментариях к issue и pull request: ставит CLI `@opencode/cli@2.6.6` и скиллы, работает с моделью `opencode/deepseek-v4.1-flash`, отвечает комментарием через `GITHUB_TOKEN`, а ветки и PR отправляет токеном `AGENT_GITHUB_TOKEN`. Запускается только владельцем репозитория; ответы и прогоны видны в issue и на вкладке Actions.
- `opencode-triage.yml` — автотриаж новых issue (`issues: [opened]`): запускается для авторов из `vars.AGENT_USERS` с типом `User` и без метки `ready-for-agent`, агент OpenCode читает issue, рекомендует категорию и следующий шаг, применяет метки триажа из `docs/agents/triage-labels.md` и оставляет один комментарий. Права только `contents: read` и `issues: write`, `GH_TOKEN` берётся из `GITHUB_TOKEN`, `AGENT_GITHUB_TOKEN` не используется, код и PR не создаются. Тайм-ауты 10/7 минут, `concurrency` по номеру issue без отмены текущего запуска; issues, созданные `GITHUB_TOKEN`, не запускают воркфлоу повторно.
- `release-please.yml` — release-please в basic-режиме (`release-type: go`) на push в `main`: создаёт/обновляет release PR с корневым `CHANGELOG.md`, а после его merge — git-тег `vX.Y.Z` и GitHub Release. Конфиги manifest-режима и version-файл не используются; `info.version` OpenAPI меняется вручную и независимо от тега.
- `hexlet-check.yml` — автоматические тесты Хекслета; не изменять и не переименовывать репозиторий.

# Automatic tests

After completing all the steps in the project, automatic tests will become available to you. Tests are run on each commit - once all tasks in the Hexlet interface are completed, make a commit, and the tests will run automatically.

The hexlet-check.yml file is responsible for running these tests - do not delete this file, edit it, or rename the repository.
