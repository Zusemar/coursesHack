# ITAM.Bot

Telegram Mini App для внеучебных активностей студентов. В режиме `?api=server` приложение использует серверный каталог, главную, рекомендации, первый вход, профиль, запись, планы, календарь, задания, каталог менторов с заявками, перезачёт, обратную связь и [чекин](#чекин). [Контекст проекта](docs/PROJECT_CONTEXT.md)

Разработка и тестирование идут в `first_back`. Для выпуска объедините изменения с `main` через Pull Request. [Деплой на VPS через GitHub Actions](docs/DEPLOY.md#6-автообновление-из-main).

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

Команда `seed-catalog` добавляет маркированные демонстрационные курсы, клубы, активности и занятия из frontend-моков. При повторе существующий контент сохраняется, ранее загруженным демо-урокам добавляются недостающие связи с курсами. Даты взяты из моков. Завершившиеся мероприятия скрываются из ленты и доступны по прямым ссылкам. Курсы остаются в каталоге, а завершившиеся уроки отображаются в истории курса. Каталог доступен гостям без заголовка `Authorization`. Для впервые загружаемых демо-карточек набор открыт на четырёх курсах, прямая запись включена на `go-meetup` и `career-talk` до начала встреч. Повторный seed сохраняет настройки уже существующих карточек.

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

## Подключение Telegram на frontend

1. Задайте `TELEGRAM_BOT_TOKEN` в окружении backend или в локальном `.env` для Compose и примените миграции. По умолчанию `APP_ENV=production`. Пустой токен оставляет доступными гостевые запросы.
2. Откройте frontend с параметром `?api=server`. Адаптер передаёт исходную `Telegram.WebApp.initData` в `Authorization: tma <initData>`. Для размещения используйте HTTPS и прокси `/api/…` на том же origin, что и frontend.
3. При запущенном backend на порту 8080 выполните из корня репозитория:

   ```sh
   cd frontend
   ITAM_API_UPSTREAM=http://127.0.0.1:8080 npm start
   ```

   Для демо с событиями парсеров откройте [смешанный каталог](http://127.0.0.1:5173/?api=http#/catalog). В Telegram сервер создаёт профиль по проверенным данным входа и учитывает открытия, сохранения и переходы по карточкам парсеров. Демо-профиль и сами планы остаются на устройстве.

   Откройте [каталог с реальным API](http://127.0.0.1:5173/?api=server#/catalog). Node-сервер проксирует `/api/…` на backend. Параметр `?api=server` перед `#` переключает клиент с моков на HTTP. Для личных сценариев откройте Mini App в Telegram с валидным `initData`. [Инструкция frontend](frontend/README.md#устройство)

### Локальная проверка вне Telegram

Используйте отдельную локальную БД, адрес `127.0.0.1:8080` и случайный секрет. Для запуска Go на хосте задайте переменные до запуска сервера. Для Compose задайте те же значения в локальном `.env` и пересоздайте сервис API.

```sh
export APP_ENV=development
export DEV_AUTH_TOKEN="$(openssl rand -hex 32)"
curl -fsS -H "Authorization: dev $DEV_AUTH_TOKEN" http://127.0.0.1:8080/api/me
```

`dev` открывает один фиксированный локальный профиль. В production сервер отклоняет этот способ входа, а при заданном `DEV_AUTH_TOKEN` завершает запуск с ошибкой конфигурации.

### Запись на активности, курсы и планы

Вызовы принимают пустое тело и требуют тот же `Authorization`, что и профиль. При авторизованном чтении карточки API возвращает личный `viewer`. Для проверки воспользуйтесь активным тестовым событием с включённой записью и будущим занятием. Пример ниже использует `go-meetup` из свежего демо-набора до его начала.

```sh
api_url=http://127.0.0.1:8080/api
auth_header="Authorization: dev $DEV_AUTH_TOKEN"
curl -fsS -X POST -H "$auth_header" "$api_url/activities/go-meetup/registrations"
curl -fsS -X PUT -H "$auth_header" "$api_url/activities/go-meetup/saved/me"
curl -fsS -H "$auth_header" "$api_url/activities/go-meetup"
curl -fsS -X POST -H "$auth_header" "$api_url/courses/frontend/enrollment"
curl -fsS -H "$auth_header" "$api_url/me/courses"
```

Для отмены используйте `DELETE /api/activities/{activityId}/registrations/me`, `DELETE /api/activities/{activityId}/saved/me` и `DELETE /api/courses/{courseId}/enrollment` соответственно.

### Персональный календарь

`GET /api/me/calendar` использует тот же `Authorization`. Передайте обе даты в формате `YYYY-MM-DD`. Допустимый диапазон до 31 московского календарного дня включительно.

```sh
curl -fsS -H "$auth_header" "$api_url/me/calendar?from=2026-12-11&to=2026-12-17"
```

Ответ содержит занятия и мероприятия в `items`, сроки подачи заявок и открытых заданий в `deadlines` и ближайшее подтверждённое занятие в `next`. У личных записей стоит `mine: true`. Для демонстрации откройте `/#/my`. Для личного расписания на данных сервера откройте `/?api=server#/my` в Telegram Mini App.

### Главная и рекомендации

Главная доступна гостям. С проверенным `Authorization` она дополнительно возвращает ближайшее подтверждённое занятие и персональную подборку, включая выбор по срокам для новичка. В «Сервисах ITAM» доступен переход в каталог клубов.

```sh
api_url=http://127.0.0.1:8080/api
auth_header="Authorization: dev $DEV_AUTH_TOKEN"
curl -fsS "$api_url/home"
curl -fsS -H "$auth_header" "$api_url/home"
curl -fsS -H "$auth_header" "$api_url/me/recommendations?limit=6"
```

Для проверки через интерфейс откройте Mini App с `?api=server` и выберите на главной «Не интересно», затем «Вернуть». Адаптер передаёт `{"action":"not_interested"}` или `{"action":"undo"}` в `POST /api/me/recommendations/{activityId}/feedback`. При первом входе после выбора тем открывается экран места учёбы. Шаг и темы сохраняются на сервере. Институт и группу МИСИС или название другого вуза можно изменить в профиле. Введите группу как в расписании, например `БПМ-23-РК-1`, `БИВТ-25-4-8` или `МПМ-26-1`. Справочник доступен через `GET /api/institutes` после миграции `00008`. [Контракт профиля](docs/API.md#профиль-и-личные-действия)

### Уведомления в Telegram

Фоновый процесс запускается вместе с API, если задан `TELEGRAM_BOT_TOKEN` и `NOTIFICATIONS` не равен `off`. Пользователь включает сообщения в профиле (`PUT /api/me/notifications`). Бот пишет за сутки до занятия, о переносе времени или аудитории, о дедлайне заявки за двое суток и о новых событиях по интересам. Повтор цикла не дублирует сообщения.

| Переменная | По умолчанию | Назначение |
|---|---|---|
| `NOTIFICATIONS` | `on` | `off` выключает фоновую отправку. |
| `NOTIFICATIONS_INTERVAL` | `1m` | Период цикла, от `10s` до `1h`. |
| `MINI_APP_URL` | пусто | Ссылка вида `https://t.me/<bot>/<app>` для кнопки «Открыть в ITAM». Без неё сообщения уходят без кнопки. |

```sh
go run . notify-preview   # показать, что было бы отправлено, ничего не сохраняя
go run . notify-once      # один цикл планирования и отправки, нужен токен
```

Бот может написать только тому, кто открыл его чат или разрешил сообщения. При включении клиент запрашивает `requestWriteAccess`. Если Telegram отвечает 403, согласие пользователя выключается. [Правила и контракт](docs/API.md#уведомления-в-telegram)

### Импорт внешних событий

Команда загружает события одного разрешённого источника из файла iCalendar или JSON. Новые карточки сохраняются неопубликованными. После проверки повторите запуск с `-publish`.

```sh
go run . import-events -source "Название источника" -kind hackathon events.ics
go run . import-events -source "Название источника" -publish events.ics
```

JSON: `{"events":[{"id","title","url","kind","description","organizer","location","topic","tags","startsAt","endsAt","deadline"}]}`, время в RFC 3339. [Правила импорта](specs/external-import.md)

### Обновление внешнего каталога

Из корня репозитория на Mac или VPS выполните

```sh
make help
make parsing
```

Нужны Make и локальный Docker с Compose v2. При первой настройке создайте `.env` по `.env.example`. Compose использует сервисы текущего проекта и при необходимости поднимает PostgreSQL, применяет миграции и запускает API. Парсер запускается в контейнере Go, поэтому Go и DATABASE_URL на хосте не требуются. Перед запуском на VPS проверьте, что выбраны нужные Compose-проект и постоянный том. Для стенда с отдельной конфигурацией передайте `ITAM_ENV_FILE=/абсолютный/путь/.env`.

`make parsing` собирает ConfCal, Sobes.tech, FutureToday и Хакатоны.рус, импортирует готовые файлы текущего запуска и публикует карточки, прошедшие валидацию. Команда показывает сбор и результаты импорта по каждому источнику, включая новые публикации, а также снятые по сроку стажировки и число карточек, видимых гостю по категориям. При частичном отказе успешно собранные файлы обрабатываются, а команда завершится с ненулевым кодом. Сигналы снятия и ручное повторное открытие стажировок подчиняются прежним правилам.

Постоянная история лежит в `event-parser/.parser-state/`, отдельные снимки запуска в `event-parser/output/run.*/`. При необходимости задайте `PARSER_STATE_DIR` и `PARSER_OUTPUT_DIR`. Повторный запуск переиспользует историю и обновляет записи по существующему ключу. Общую историю защищает блокировка `update.lock`.

Если Docker недоступен, команда пробует Go 1.26+ и локальную PostgreSQL с настроенным `DATABASE_URL` или `PGDATABASE` и параметрами pgx. Можно явно выбрать `ITAM_RUNTIME=native` или `ITAM_RUNTIME=docker`. Нативный режим допускает только loopback и локальный Unix-сокет. Убедитесь, что локальный порт ведёт в нужную БД, если используете SSH-форвардинг. Настройки `ITAM_RUNTIME` и `ITAM_ENV_FILE` действуют также для `make checking`.

#### Ручное обновление и модерация

Если перед публикацией нужна ручная проверка, используйте прежний скрипт без флагов. Ниже пример отдельной тестовой БД. Для этих низкоуровневых команд нужны Go 1.26+ и Node.js 18+ для просмотра каталога.

```sh
POSTGRES_PORT=55432 docker compose -p itam-import-test --env-file .env.example up -d --wait db
export DATABASE_URL='postgres://itam:itam_local_only@127.0.0.1:55432/itam?sslmode=disable'
export PARSER_STATE_DIR="$PWD/event-parser/.parser-state"
(cd backend && go run . migrate)
(cd backend && HTTP_ADDR=127.0.0.1:8080 NOTIFICATIONS=off go run .) &
(cd frontend && ITAM_API_UPSTREAM=http://127.0.0.1:8080 npm start) &
./scripts/update-catalog.sh
```

Скрипт печатает путь `Feeds`, собирает четыре источника и импортирует только законченные JSON текущего запуска. Новые карточки ждут проверки. **Уже опубликованные карточки обновляются, явные снятия исполняются и без `-publish`.** Если источник недоступен, обработка остальных и `expire-internships` продолжаются, код завершения будет ненулевым. Смотрите также счётчик `rejected` в отчёте CLI. Пропуск карточки не означает закрытие. Технический срок стажировки без дат истекает через 14 суток от первого наблюдения.

Для ручного запуска вместо скрипта используйте следующие команды. Если часть источников недоступна, проверьте список созданных файлов.

```sh
mkdir -p "$PARSER_STATE_DIR"
FEEDS=$(mktemp -d "$PARSER_STATE_DIR/run.XXXXXXXX")
(cd event-parser && go run ./cmd/parser -source all -state-dir "$PARSER_STATE_DIR" -output "$FEEDS")
(cd backend && go run . import-events -source futuretoday -format json "$FEEDS/futuretoday.json")
```

После автоматического сбора скопируйте путь из строки `Feeds` в переменную `FEEDS` командой `export FEEDS="/абсолютный/путь/к/run.XXXXXXXX"`. Проверьте ссылки, даты, организаторов, дубли и сигналы снятия. Для публикации всего проверенного каталога выполните первую команду ниже. Для отдельной программы подготовьте файл по [правилам выборки lifecycle](event-parser/INTEGRATION.md) и используйте CLI только для этого файла.

```sh
./scripts/update-catalog.sh --publish-reviewed "$FEEDS"
curl -fsS 'http://127.0.0.1:8080/api/catalog?scope=external&category=internship'
```

```sh
(cd backend && go run . import-events -source futuretoday -publish "$FEEDS/futuretoday-reviewed.json")
```

Откройте [каталог с реальным API](http://127.0.0.1:5173/?api=server#/catalog). В деталях доступны ссылка и даты программы. Стажировки не попадают в расписание. После снятия планы сохраняются в БД. Старый файл и обычный `-publish` не откроют закрытый набор. [Повторное открытие](event-parser/INTEGRATION.md) требует решения редактора.

Для периодического обновления после согласования добавьте в cron, заменив путь к репозиторию. Задайте в окружении планировщика PATH с Go, DATABASE_URL и постоянный абсолютный PARSER_STATE_DIR. Пример запускает сбор ежедневно и фиксирует истечение каждый час. Новые карточки публикует редактор отдельно.

```cron
15 4 * * * cd /opt/itam && ./scripts/update-catalog.sh
0 * * * * cd /opt/itam/backend && go run . expire-internships
```

Не запускайте два сбора с общей историей. Храните резервную копию истории. Снимки `run.*` сохраняются отдельно. После аварии проверьте отсутствие работающего процесса перед снятием блокировки `update.lock`. [Источники и ограничения](event-parser/README.md)

## Чекин

Из корня репозитория выполните

```sh
make checking
make checking SESSION=go-meetup-1
```

Первая команда выводит даты, названия и ID опубликованных внутренних сессий. Вторая выпускает код на один час и сохраняет PNG в `checkins/` с ID сессии и временем выпуска. В терминале будут название, код, срок (МСК) и абсолютный путь. В интерактивном локальном терминале macOS изображение открывается автоматически. Для сохранения без открытия задайте `ITAM_OPEN_PNG=0`. На Linux и через SSH команда только сохраняет файл. Повторный выпуск отзывает предыдущий код, посещения сохраняются.

### Низкоуровневый выпуск

Закрытая команда организатора работает с той же БД и конфигурацией, что и API. Перед первым запуском примените миграции. Для HMAC по умолчанию используется `TELEGRAM_BOT_TOKEN` с отдельным префиксом сообщения. Для независимого ключа задайте в окружении API и CLI одинаковый случайный `CHECKIN_SECRET` (минимум 32 символа, например результат `openssl rand -hex 32`). Без обоих секретов выпуск и проверка отключены. После смены ключа выпустите новые коды. Не помещайте ключи, PNG и вывод команды в Git, публичный frontend или журналы CI.

Возьмите ID из `sessions[].id` в `GET /api/activities/{activityId}`. Из `backend` с настроенной БД выполните

```sh
go run . checkin-create -session go-meetup-1 -ttl 20m -output checkin.png
```

В запущенном Compose выполните из корня проекта

```sh
docker compose exec -T api itam-api checkin-create -session go-meetup-1 -output /tmp/checkin.png &&
  docker compose cp api:/tmp/checkin.png ./checkin.png &&
  docker compose exec -T api rm /tmp/checkin.png
```

Команда печатает шестизначный код и срок действия по Москве. Новый выпуск сразу отзывает предыдущий код этой сессии. Срок по умолчанию 20 минут, минимум 1 секунда. Под QR на изображении напечатан тот же шестизначный код для ручного ввода. Показывайте изображение участникам на месте. После показа удалите локальный PNG. Пересылка кода возможна, поэтому отметка не гарантирует физического присутствия.

В Telegram с `?api=server` запишитесь на встречу или курс, откройте «Чекин», отсканируйте QR либо выберите занятие и введите шесть цифр. В ручном списке доступны ближайшие занятия по вашей записи, включая завершившиеся не более 14 суток назад и ещё не отмеченные. Проверьте карточку, календарь и историю в профиле. [Полный сценарий показа](specs/checkin.md) · [HTTP-контракт](docs/API.md#чекин)

## Проверки

```sh
cd backend
go test -count=1 ./...
go test -race -count=1 ./...
go vet ./...
CATALOG_TEST_DATABASE_URL="$DATABASE_URL" PROFILE_TEST_DATABASE_URL="$DATABASE_URL" \
  REGISTRATION_TEST_DATABASE_URL="$DATABASE_URL" CALENDAR_TEST_DATABASE_URL="$DATABASE_URL" \
  HOME_TEST_DATABASE_URL="$DATABASE_URL" go test -count=1 ./...
```

Укажите локальную тестовую базу в `DATABASE_URL`. У роли должно быть право создать схему. Интеграционные тесты применяют goose в отдельных схемах и удаляют их после выполнения.

Для race-прогона с PostgreSQL используйте те же пять переменных `*_TEST_DATABASE_URL` с командой `go test -race -count=1 ./...`. Проверьте в выводе `-v`, что 13 наборов `TestPostgres*` получили `PASS`. Из `frontend` запустите `node --test` для проверки HTTP-адаптера.

Из корня для парсера и клиента выполните следующее. Для включения TestReplaySaved задайте PARSER_REPLAY равным абсолютному пути к выгрузке с обычными и native JSON Sobes, FutureToday и Hackrus.

```sh
(cd event-parser && go test -count=1 ./... && go test -race -count=1 ./... && go vet ./...)
(cd frontend && node --test)
```

Для проверки профиля, авторизации и онбординга отдельно запустите из `backend`:

```sh
PROFILE_TEST_DATABASE_URL="$DATABASE_URL" go test -count=1 -v ./internal/httpapi \
  -run '^Test(AuthorizationMiddleware|ProfileRequestValidation|OnboardingRequestValidation|ProfileDatabaseErrors|PostgresProfile|PostgresOnboarding|PostgresEducation)$'
```

Проверьте, что `TestPostgresProfile`, `TestPostgresOnboarding` и `TestPostgresEducation` отмечены `PASS`. Размещение кода профиля и границы транзакций описаны в [контексте проекта](docs/PROJECT_CONTEXT.md#архитектура-backend).

Правила прямой записи проверяет `go test -count=1 ./internal/domain`. Для HTTP-проверок записи, планов, набора на курс и конкурентной регистрации запустите из `backend`:

```sh
REGISTRATION_TEST_DATABASE_URL="$DATABASE_URL" go test -race -count=1 -v ./internal/httpapi \
  -run '^TestPostgresActivityActions$'
```

Для повторной проверки последнего места добавьте `-count=25` вместо `-count=1` и выберите `-run '^TestPostgresActivityActions$/^concurrent_last_seat$'`. Границы транзакций и результаты регрессии описаны в [плане записи](docs/plans/registration.md).

Из `backend` можно отдельно проверить каталог, курсы и клубы:

```sh
CATALOG_TEST_DATABASE_URL="$DATABASE_URL" go test -count=1 -v -run '^TestPostgresCatalog$' ./internal/repository/postgres
go test -count=1 -run '^Test(Catalog|ViewerPlanAlias)' ./internal/httpapi
```

Чтение «Моих курсов» с учётом записи текущего пользователя проверяет `TestPostgresActivityActions`. Снимки чтения и результаты сравнения с исходным API описаны в [плане каталога](docs/plans/catalog.md#архитектурный-срез-catalog-courses--clubs).

```sh
curl -fsS -G --data-urlencode 'q=дизайн' --data-urlencode 'scope=misis' http://127.0.0.1:8080/api/catalog
curl -fsS 'http://127.0.0.1:8080/api/catalog?scope=external'
curl -fsS http://127.0.0.1:8080/api/activities/design-practice
curl -fsS http://127.0.0.1:8080/api/courses/product-design
curl -fsS http://127.0.0.1:8080/api/clubs/design-club
curl -fsS 'http://127.0.0.1:8080/api/activities/design-practice/similar?limit=3'
```

## Документация

- [Реализованный HTTP API и предложения к согласованию](docs/API.md)
- [Архитектура backend и регрессионные проверки](docs/ARCHITECTURE.md)
- [Текущая схема PostgreSQL](docs/DATABASE.md)
- [Деплой публичного HTTPS-демо](docs/DEPLOY.md)
- [Прогресс Claude: сделанное, решения, блокеры](docs/plans/claude-progress.md)
- [Приоритеты защиты, серверные задачи и решения команды](docs/plans/api-sync.md)
- [История frontend и задачи интеграции с маршрутами](docs/plans/frontend-integration.md)
- [План Registration, Enrollment & Plans](docs/plans/registration.md)
- [План Auth & Profile](docs/plans/auth-profile.md)
- [План Catalog](docs/plans/catalog.md)
- [План Backend Foundation](docs/plans/foundation.md)
- [Контекст проекта и решения команды](docs/PROJECT_CONTEXT.md)
- [Спецификации модулей](specs/README.md)

## Отчёт для дирекции

В личном чате с ботом отправьте `/analytics_help` или `/analytics help`, чтобы открыть подсказку с примерами команд. В подписи к отчёту есть ссылка на справку. Справка и отчёты доступны только сотрудникам из списка дирекции.

`/analytics courses` выдаёт CSV по внутренним курсам и список кодов. Для дашборда и CSV одного курса отправьте `/analytics course backend-golang 30`. Период можно опустить или заменить двумя датами. Для синтетики используйте `/analytics demo courses` и `/analytics demo course backend-golang 7`. Локально `make analytics-demo COURSE=frontend DAYS=7` сохраняет общий PNG, оба CSV и PNG выбранного курса. По умолчанию выбран backend-golang.

В обычной выдаче учитываются только серверные курсы без флага is_demo. В смешанном режиме с моковыми курсами события по ним не поступают. Для демонстрации есть 12 синтетических курсов с кодами фронтенда.


Локальная проверка на синтетике — `make analytics-demo` или `make analytics-demo DAYS=30` из корня проекта. Требуются Python 3.9+, Go и PostgreSQL с initdb и pg_ctl в PATH. Команда запускает временный PostgreSQL только на локальном Unix-сокете, проверяет расчёты и сохраняет PNG и CSV в `tmp/analytics/`. Период от 1 до 60 дней.

Для показа отправьте боту `/analytics demo` за неделю, `/analytics demo 30` за месяц либо `/analytics demo 2026-12-08 2026-12-14` за свои даты. По умолчанию демо выключено. Локальная выгрузка из каталога backend с настроенным PostgreSQL — `go run . analytics-export 2026-12-08 2026-12-14 --demo > itam-demo.csv`. Демо использует последние 60 дней по Москве, при смене дня окно моделируется заново. Для сравнения периодов сформируйте оба отчёта в один день.


После миграции 00020 в сводке и CSV доступны DAU, WAU, MAU, D1, D7, охват карточек, CTR, конверсии и популярность разделов. [Определения и окна расчёта](specs/analytics.md#аудитория-и-показы-с-миграции-00020).

В личном чате с ботом отправьте `/analytics` за последние семь дней, `/analytics 1` за сегодня или `/analytics 2026-12-01 2026-12-14` за свои даты. Бот отправляет PNG с ключевыми показателями и отдельный CSV только отправителю из списка дирекции. При ошибке картинки сводка остаётся в подписи к CSV. Период до 366 дней, границы включены по Москве. Команды старше 10 минут пропускаются.

Для отдельного бота без вебхука и других потребителей обновлений включите `ANALYTICS_POLLING=on` на одном экземпляре API. Этот процесс получает всю очередь Telegram и пропускает посторонние сообщения.


В .env укажите через запятую Telegram ID сотрудников в DIRECTORATE_TELEGRAM_IDS и пересоздайте API. Сотрудники получают отчёт только через бота. Для оператора контейнера доступна служебная команда выгрузки.

```sh
docker compose exec -T api itam-api analytics-export 2026-12-01 2026-12-13 > itam.csv
```

[Метрики и ограничения](specs/analytics.md) · [API](docs/API.md#аналитика-дирекции)
