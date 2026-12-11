# ITAM.Bot

Telegram Mini App для внеучебных активностей студентов. Backend создаётся с нуля в общем с фронтендом репозитории.

## Запуск через Docker Compose

Выполните команды из корня репозитория с запущенным Docker.

```sh
(test -f .env || cp .env.example .env) &&
  docker compose up --build --wait &&
  docker compose run --rm --no-deps api seed-catalog &&
  api_addr=$(docker compose port api 8080) &&
  curl -fsS "http://$api_addr/health" &&
  curl -fsS "http://$api_addr/api/catalog"
```

Compose запускает PostgreSQL 17, применяет SQL-миграции через goose и запускает API после их успешного завершения. `GET /health` возвращает `200 {"status":"ok"}` при доступной БД и `503 {"status":"unavailable"}` при потере соединения. Порты API и PostgreSQL привязаны к `127.0.0.1`. Их можно изменить через `API_PORT` и `POSTGRES_PORT` в `.env`. Пароль в `.env.example` предназначен для локальной разработки.

Команда `seed-catalog` добавляет маркированные демонстрационные курсы, клубы, активности и занятия из frontend-моков. При повторе существующий контент сохраняется, ранее загруженным демо-урокам добавляются недостающие связи с курсами. Даты взяты из моков, поэтому завершившиеся активности со временем исчезают из ленты, сохраняя доступ по прямым ссылкам. Каталог доступен гостям без заголовка `Authorization`.

`docker compose down` останавливает сервисы и сохраняет данные PostgreSQL в именованном томе.

## Запуск Go на хосте

Для запуска нужны Go 1.26+ и PostgreSQL. Пример запускает БД в Docker с настройками из `.env.example`.

```sh
docker compose --env-file .env.example up -d --wait db
cd backend
export HTTP_ADDR=127.0.0.1:8080
export DATABASE_URL='postgres://itam:itam_local_only@127.0.0.1:5432/itam?sslmode=disable'
go run . migrate
go run . seed-catalog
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
CATALOG_TEST_DATABASE_URL="$DATABASE_URL" go test -count=1 -run TestPostgresCatalog ./internal/catalog
```

Укажите локальную тестовую базу в `DATABASE_URL`. У роли должно быть право создать схему. Тест применяет goose в отдельной схеме и удаляет её после выполнения.

```sh
curl -fsS -G --data-urlencode 'q=дизайн' --data-urlencode 'scope=misis' http://127.0.0.1:8080/api/catalog
curl -fsS 'http://127.0.0.1:8080/api/catalog?scope=external'
curl -fsS http://127.0.0.1:8080/api/activities/design-practice
curl -fsS http://127.0.0.1:8080/api/courses/product-design
curl -fsS http://127.0.0.1:8080/api/clubs/design-club
curl -fsS 'http://127.0.0.1:8080/api/activities/design-practice/similar?limit=3'
```

## Документация

- [HTTP API и черновик продуктового контракта](docs/API.md)
- [Предлагаемая схема PostgreSQL](docs/DATABASE.md)
- [Актуальный аудит frontend и план синхронизации API](docs/plans/api-sync.md)
- [Первоначальный аудит frontend и план интеграции](docs/plans/frontend-integration.md)
- [План Catalog](docs/plans/catalog.md)
- [План Backend Foundation](docs/plans/foundation.md)
- [Контекст проекта и решения команды](docs/PROJECT_CONTEXT.md)
- [Спецификации модулей](specs/README.md)
