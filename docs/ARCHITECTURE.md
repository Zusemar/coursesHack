# Архитектура ITAM.Bot

Один Go-бинарник обслуживает Telegram Mini App, миграции и загрузку демоданных. Точка входа осталась в корне Go-модуля `backend`. `main.go` читает конфигурацию и запускает режим из CLI. `server.go` связывает зависимости с одним пулом PostgreSQL, задаёт таймауты сервера и завершает его по сигналу.

## Дерево backend

```text
backend/
├── internal/
│   ├── auth/
│   │   ├── auth_test.go
│   │   ├── development.go
│   │   └── telegram.go
│   ├── config/
│   │   ├── config.go
│   │   └── config_test.go
│   ├── domain/
│   │   ├── catalog.go
│   │   ├── catalog_test.go
│   │   ├── identity.go
│   │   ├── itam_service.go
│   │   ├── profile.go
│   │   ├── registration.go
│   │   └── registration_test.go
│   ├── importer/
│   │   ├── importer.go
│   │   └── importer_test.go
│   ├── httpapi/
│   │   ├── auth.go
│   │   ├── calendar.go
│   │   ├── calendar_test.go
│   │   ├── catalog.go
│   │   ├── catalog_response.go
│   │   ├── catalog_test.go
│   │   ├── home.go
│   │   ├── internship_test.go
│   │   ├── external_import_test.go
│   │   ├── home_test.go
│   │   ├── notifications.go
│   │   ├── notifications_test.go
│   │   ├── profile.go
│   │   ├── profile_response.go
│   │   ├── profile_test.go
│   │   ├── registration.go
│   │   ├── registration_response.go
│   │   ├── registration_test.go
│   │   ├── request.go
│   │   ├── response.go
│   │   ├── router.go
│   │   ├── router_test.go
│   │   ├── stats.go
│   │   ├── stats_test.go
│   │   └── student_feed_response.go
│   ├── repository/
│   │   └── postgres/
│   │       ├── catalog.go
│   │       ├── catalog_seed.go
│   │       ├── catalog_test.go
│   │       ├── demo.sql
│   │       ├── errors.go
│   │       ├── errors_test.go
│   │       ├── internship.go
│   │       ├── external_import.go
│   │       ├── notifications.go
│   │       ├── participation.go
│   │       ├── profile.go
│   │       ├── stats.go
│   │       └── student_feed.go
│   ├── service/
│   │   ├── authentication.go
│   │   ├── authentication_test.go
│   │   ├── calendar.go
│   │   ├── catalog.go
│   │   ├── catalog_models.go
│   │   ├── courses.go
│   │   ├── internship.go
│   │   ├── external_import.go
│   │   ├── internship_test.go
│   │   ├── external_import_test.go
│   │   ├── home.go
│   │   ├── notifications.go
│   │   ├── notifications_test.go
│   │   ├── participation.go
│   │   ├── profile.go
│   │   ├── recommendations.go
│   │   ├── recommendations_test.go
│   │   ├── stats.go
│   │   ├── stats_test.go
│   │   └── student_feed.go
│   └── telegram/
│       ├── bot.go
│       └── bot_test.go
├── migrations/
│   ├── 00001_baseline.sql
│   ├── 00002_catalog.sql
│   ├── 00003_courses.sql
│   ├── 00004_auth_profile.sql
│   ├── 00005_registration.sql
│   ├── 00006_hidden_recommendations.sql
│   ├── 00007_onboarding.sql
│   ├── 00008_institutes_education.sql
│   ├── 00009_notifications.sql
│   ├── 00010_external_imports.sql
│   ├── 00011_interest_tags.sql
│   ├── 00012_internship_lifecycle.sql
│   └── migrations.go
├── .dockerignore
├── Dockerfile
├── go.mod
├── go.sum
├── main.go
└── server.go
```

## Направление импортов

```mermaid
flowchart LR
    Main["backend (main.go, server.go)"] --> Config["config"]
    Main --> HTTP["httpapi"]
    Main --> Auth["auth"]
    Main --> Service["service"]
    Main --> PG["repository/postgres"]
    Main --> Migrations["migrations"]
    HTTP --> Domain["domain"]
    HTTP --> Service
    Service --> Domain
    Auth --> Domain
    PG --> Domain
    PG --> Service
    Main --> Telegram["telegram"]
    Main --> Importer["importer"]
    Telegram --> Service
    Importer --> Service
    Config --> Driver["pgx"]
    Main --> Driver
    Migrations --> Driver
    PG --> Driver
    HTTP --> Chi["chi"]
    Migrations --> Goose["goose"]
```

Стрелка показывает направление импорта. PostgreSQL-адаптер возвращает модели портов и ошибки, определённые в `service`. Сервис получает реализации интерфейсов через конструкторы в `server.go`.

| Слой | Ответственность |
|---|---|
| `domain` | Сущности, идентичность, продуктовые ошибки, доступность регистрации и выбор ближайшей сессии. |
| `service` | Сценарии профиля и участия, подборки каталога, курсы, календарь, рекомендации и выбор способа авторизации. Сервис определяет порты хранения и проверки учётных данных. |
| `auth` | Проверка Telegram initData и локального токена, преобразование подписанных данных в `domain.Identity`. Пределы Telegram-входа — 24 часа давности и до минуты опережения. |
| `repository/postgres` | Ввод-вывод PostgreSQL, сканирование результатов, классификация pgx-ошибок, блокировки и снимки. Очередь уведомлений и импорт внешних событий. |
| `telegram` | Отправка сообщений через Bot API, классификация ответов Telegram без раскрытия токена. |
| `importer` | Разбор iCalendar и JSON-фидов внешних событий в `service.RawEvent`. |
| `httpapi` | Группы публичных и защищённых маршрутов, middleware, идентичность в контексте запроса, валидация, DTO и преобразование ошибок в HTTP. |
| `config`, `migrations`, точка входа | Переменные окружения, миграции, DI, healthcheck, запуск и завершение процесса. |

## Согласованность

- Прямая запись, отмена и планы блокируют строку активности через `FOR NO KEY UPDATE` внутри `READ COMMITTED`. Повтор возвращает текущую запись перед проверкой новой доступности. Подсчёт мест выполняется отдельным запросом после захвата блокировки. Проверка и вставка атомарны.
- Набор на курс блокирует строку курса в отдельной транзакции. Профиль и интересы используют транзакции с блокировкой пользователя. Домен нормализует данные об учёбе, а внешний ключ PostgreSQL проверяет институт. Переход ко второму экрану сохраняет интересы и шаг атомарно. Повтор завершённого онбординга возвращает актуальный профиль.
- Каталог, «Мои курсы» и персональная подборка читаются в `REPEATABLE READ READ ONLY`. Подборка включает активности, интересы и скрытые карточки из одного снимка. Гостевая главная и календарь используют одну выборку активностей. Скрытие рекомендации использует ту же блокировку активности, что и другие личные действия.
- Авторизация запроса проверяет учётные данные. Создание и обновление пользователя выполняются при чтении профиля и в соответствующих командах. Это сохраняет прежний порядок операций, включая запись пользователя и регистрации одной транзакцией.

Отдельный Go-модуль `event-parser` передаёт файлы JSON через [скрипт обновления](../scripts/update-catalog.sh). Доступ к БД есть у CLI backend. Импорт блокирует ключ источника и ID в транзакции, команда `expire-internships` фиксирует истечение. Чтение учитывает срок сразу.

## Запуск и проверка

Из корня репозитория используйте `docker compose up --build --wait`. При запуске Go на хосте из `backend` примените `go run . migrate`, при необходимости загрузите демоданные командой `go run . seed-catalog`, затем запустите `go run .`. Подробности конфигурации и команды прогонов см. в [README](../README.md#проверки).

Для локального frontend запустите из `frontend` команду `ITAM_API_UPSTREAM=http://127.0.0.1:8080 npm start`. Откройте [гостевой каталог с HTTP-адаптером](http://127.0.0.1:5173/?api=server#/catalog).

При независимом ревью на PostgreSQL 17 прошли обычный и race-прогоны. В каждом 159 успешных результатов Go с учётом подтестов, включая все шесть интеграционных наборов. На `first_back` прошли 143 теста и подтеста, включая те же шесть наборов. `go vet` прошёл. Запись на последнее место прошла 20 повторов под race detector. Прошли девять тестов frontend.

Совпали 96 HTTP-ответов с `first_back` (`6fed436`) по статусам, `Content-Type`, `Cache-Control` и JSON после нормализации генерируемых UUID и времени. Сверены 31 SQL-фрагмент и число чтений в контрольных сценариях. В локальном прокси совпали пять ответов с прямыми запросами. На предыдущем этапе Docker Compose подтвердил миграции 1–7, healthcheck, повторный seed и graceful shutdown.

## Текущие компромиссы

- HTTP-пакет использует файлы по сценариям и общие request/response DTO. Общие проекции вложенной активности остаются в одном пакете транспорта.
- Один `CatalogRepository` обслуживает каталог и сценарии чтения студентом. Эти сценарии используют одни SQL-проекции и разные потребительские интерфейсы.
- Проверка публичного HTTPS-входа на реальных Telegram-аккаунтах относится к приёмке окружения. Локальные проверки используют независимо подписанный тестовый initData.
- Карточка активности и `GET /api/me` игнорируют лишние query-параметры в обеих сборках, хотя API-спецификация описывает вызовы без них. Сервер определяет личность по заголовку авторизации. Строгая проверка query потребует отдельного решения о совместимости.
