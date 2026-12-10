# ITAM.Bot

Telegram Mini App для внеучебных активностей студентов. Backend создаётся с нуля в общем с фронтендом репозитории.

## Запуск через Docker Compose

Выполните команды из корня репозитория с запущенным Docker.

```sh
cp .env.example .env
docker compose up --build --wait
curl -i http://127.0.0.1:8080/health
```

Compose запускает PostgreSQL 17, применяет SQL-миграции через goose и запускает API после их успешного завершения. `GET /health` возвращает `200 {"status":"ok"}` при доступной БД и `503 {"status":"unavailable"}` при потере соединения. Порты API и PostgreSQL привязаны к `127.0.0.1`. Их можно изменить через `API_PORT` и `POSTGRES_PORT` в `.env`. Пароль в `.env.example` предназначен для локальной разработки.

`docker compose down` останавливает сервисы и сохраняет данные PostgreSQL в именованном томе.

## Запуск Go на хосте

Для запуска нужны Go 1.26+ и PostgreSQL. Пример запускает БД в Docker с настройками из `.env.example`.

```sh
docker compose --env-file .env.example up -d --wait db
cd backend
export HTTP_ADDR=127.0.0.1:8080
export DATABASE_URL='postgres://itam:itam_local_only@127.0.0.1:5432/itam?sslmode=disable'
go run . migrate
go run .
```

- `HTTP_ADDR` задаёт адрес HTTP-сервера. Значение по умолчанию — `:8080`. Для доступа только с хоста задайте `127.0.0.1:8080`.
- `DATABASE_URL` задаёт строку подключения PostgreSQL. При пустом `DATABASE_URL` укажите `PGDATABASE` и параметры pgx `PGHOST`, `PGPORT`, `PGUSER`, `PGPASSWORD`, `PGSSLMODE`. Go-процесс читает переменные окружения. Файл `.env` загружает Docker Compose.
- SQL-миграции лежат в `backend/migrations/` и встраиваются при сборке. Добавляйте файлы вида `00002_description.sql` с секциями `-- +goose Up` и `-- +goose Down`. Команда `go run . migrate` применяет новые версии. В Compose они применяются при очередном `docker compose up --build --wait`.

## Проверки

```sh
cd backend
go test ./...
go vet ./...
```

## Документация

- [HTTP API и черновик продуктового контракта](docs/API.md)
- [Предлагаемая схема PostgreSQL](docs/DATABASE.md)
- [Аудит фронтенда и план интеграции](docs/plans/frontend-integration.md)
- [План Backend Foundation](docs/plans/foundation.md)
- [Контекст проекта и решения команды](docs/PROJECT_CONTEXT.md)
- [Спецификации модулей](specs/README.md)
