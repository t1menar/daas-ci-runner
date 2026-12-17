# daas-ci-runner

CLI, который в CI заказчика отправляет обновление сервиса в daas-core. Код на Go 1.23 (в `go.mod` зафиксирован 1.23.12). Один бинарь `daas-ci-runner`.

На этапе S0 процесс принимает команду `update`, читает уровень лога из окружения и пишет одну JSON-строку в stdout. Запросы к core, git diff и POST обновления подключаются следующими задачами. Контракт тела обновления уже закреплен фикстурой `testdata/update.json`.

## Слои

Зависимости идут только вниз:

```text
handler (CLI)
  -> service / use case
    -> внешний клиент
```

Доменная модель не импортирует транспорт.

- Handler в `cmd/daas-ci-runner` разбирает аргументы и переменные окружения, пишет лог и код выхода.
- Use case не знает про JSON-теги HTTP.
- Клиент core не содержит правил сценария.

## Пакеты

Дерево из спеки `docs/specs/daas-ci-runner/overview.md` тега `spec-v1.0`:

```text
daas-ci-runner/
  cmd/daas-ci-runner/main.go
  internal/config/config.go
  internal/update/run.go
  internal/coreclient/client.go
  internal/diff/diff.go
  .golangci.yml
  Dockerfile
  README.md
  examples/gitlab-ci.yml
  examples/github-actions.yml
  testdata/update.json
```

Сейчас в репозитории есть `cmd/daas-ci-runner`, пример `examples/gitlab-ci.yml`, фикстура `testdata/update.json`, линтер, Dockerfile и CI. Каталогов `internal` и файла `examples/github-actions.yml` в S0 нет: их добавляют следующие задачи. Порог покрытия 80% statements считается по пакетам `internal`. Пока таких пакетов нет, порог не нарушен.

## Переменные окружения

Конфигурации в файлах нет, только окружение.

Сейчас процесс читает `DAAS_LOG_LEVEL`. Если переменная пустая, уровень `info`. Допустимы `debug`, `info`, `warn`, `error`. Иное значение: код выхода 1 и JSON-лог с кодом `CONFIG_INVALID`. Значение переменной в лог не пишется.

`DAAS_CORE_URL`, `DAAS_SERVICE_ID` и `DAAS_TARGET_BRANCH` заданы спекой команды `update` и этим каркасом не читаются.

## Локальный запуск

```bash
go run ./cmd/daas-ci-runner update
```

В stdout одна строка JSON с полями `ts` (RFC3339Nano, UTC), `level`, `service`, `msg`. Поле `service` равно `ci-runner`.

Неизвестная команда завершает процесс с кодом 1.

## Пример GitLab CI

`examples/gitlab-ci.yml` описывает job `docs`. У job `allow_failure: true` и одно правило: job запускается, только если `CI_COMMIT_BRANCH` равен `DAAS_TARGET_BRANCH`. Ключа `needs` нет. Комментарий в файле говорит, что `needs: [test]` заказчик добавляет сам, если стадия test есть. Так пример валиден в репозитории без стадии test.

`allow_failure: true` означает, что ненулевой код runner не роняет пайплайн заказчика. Когда команда начнет ходить в core, недоступный core все равно будет завершать бинарь с кодом 4.

## Контракт

Сверен с `docs/contracts/openapi/daas-core.yaml` тега `spec-v1.0`, компонент `UpdateRequest` (и `UpdateFile` по `$ref`). Файл `testdata/update.json` повторяет пример POST `/api/v1/ci/services/{serviceId}/updates` из этого OpenAPI: sha, base_sha, branch, committed_at, files[].status=`modified`, diff_gzip_base64. Поле diff в примере - gzip байт, не секрет.

Проверка:

```bash
python3 -m pip install pyyaml==6.0.2 jsonschema==4.26.0 rfc3339-validator==0.1.4
bash scripts/check-contracts.sh
```

Скрипт читает `spec.lock`, клонирует `https://github.com/t1menar/daas-infra.git` на тег, если рядом нет каталога `spec/`, и вызывает `python3` и `diff`. В CI каталог `spec/` готовит checkout.

## Локальные проверки

Нужны Go 1.23.12, golangci-lint v1.64.8, python3, git и diff.

Линтер (набор `errcheck`, `govet`, `staticcheck`, `revive`, `ineffassign`, `unused`, `gofmt`, `goimports`, таймаут 5m):

```bash
golangci-lint run --timeout 5m
```

Unit-тесты и порог 80% statements:

```bash
bash scripts/check-unit.sh
```

## Сборка Docker

Образ multi-stage. Сборка с `CGO_ENABLED=0` под `linux/amd64` и `linux/arm64`. Сборочный образ `golang:1.23.12-alpine` (линия Go 1.23 из спеки, патч зафиксирован). Runtime: `alpine:3.20`, пакеты `git` и `ca-certificates`, пользователь `daas` с uid 10001. Образ в реестр не пушится.

HEALTHCHECK не задан. Спека daas-ci-runner описывает CLI без HTTP, пути `/healthz` у процесса нет. Проверка живости по HTTP к этому образу не применяется.

```bash
docker buildx build --platform linux/amd64,linux/arm64 --output type=cacheonly .
```

Одна архитектура для локального запуска:

```bash
docker build -t daas-ci-runner:local .
docker run --rm daas-ci-runner:local update
```

## Спека

`spec.lock` закрепляет репозиторий и тег `spec-v1.0`. Этот тег указывает на коммит `95d3278ab1b2dfa1509241699e6b233b986696ac`.
