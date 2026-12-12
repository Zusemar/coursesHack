# Прогресс Claude (продолжение работы Codex)

Ветка `first_back`. Рабочая копия агента — отдельный worktree `../coursesHack-back` рядом с основной папкой, в которой открыта `amir-frontend`. Интерфейс `first_back` уже синхронизирован с `amir-frontend` `a4cb390`, отличия — HTTP-адаптер и `app.js`.

## Окружение проверок (Windows, без Docker)

- Go 1.26.12 и PostgreSQL 17.12 — портативные, в `C:\Users\Administrator\tools`. Кластер: `tools\pgdata`, порт 5433, только 127.0.0.1, роль `itam` с trust. Базы `itam_test` для тестов и `itam` для ручного запуска.
- Запуск кластера: `tools\pg17\pgsql\bin\pg_ctl -D tools\pgdata -l tools\pg.log -o "-p 5433 -c listen_addresses=127.0.0.1" start`.
- Тесты с PostgreSQL (PowerShell, из `backend`):

  ```powershell
  $u='postgres://itam@127.0.0.1:5433/itam_test?sslmode=disable'
  foreach ($n in 'CATALOG','PROFILE','REGISTRATION','CALENDAR','HOME') { Set-Item "env:${n}_TEST_DATABASE_URL" $u }
  go test -count=1 -v ./...
  ```

- `go test -race` на этой машине не запускается: race detector требует cgo и C-компилятора, а gcc не установлен. Race-прогон нужно выполнить в Docker или Linux.
- `gofmt -l` в Windows-checkout перечисляет почти все файлы из-за CRLF (`core.autocrlf=true`). Форматирование проверяется на копиях с LF (см. «Команды»).

## Задачи

### 1. Institutes & Onboarding — проверено, правок нет

- Миграция `00008`, `GET /api/institutes`, институт и группа в профиле, онбординг «интересы → учёба», HTTP-адаптер фронта — на месте.
- Все 7 интеграционных наборов PostgreSQL прошли и не были пропущены (`TestPostgresCalendar`, `Education`, `Home`, `Profile`, `Onboarding`, `ActivityActions`, `Catalog`), `go vet` чистый, `node --test` — 10/10.
- Подозрение на расхождение интересов (13 на фронте и 10 в `00004`) не подтвердилось: недостающие добавляет `00007`, тест это проверяет.

### 2. Wrapped — сделано

- `GET /api/me/stats?period=month|semester|all` на реальных данных: записи, курсы, планы, активные дни, темы, форматы, тепловая карта действий за 15 недель, интересы, флаг `demoContent`. Посещений и часов нет: чекин заморожен.
- Решения:
  - границы семестра 1 сентября и 1 февраля — допущение, задокументировано;
  - одна карточка с планом и записью считается в разбивках один раз;
  - роуты подключаются через новый вариативный параметр `NewRouter(..., modules ...Module)`, чтобы не менять существующие вызовы.
- Фронт: в HTTP-режиме `#/stats` показывает реальную сводку с честным пустым состоянием, в профиле — сводка за семестр. Мок-режим не изменился.
- Файлы:
  - backend: `backend/internal/service/stats.go`, `stats_test.go`, `backend/internal/repository/postgres/stats.go`, `backend/internal/httpapi/stats.go`, `stats_test.go`, `router.go`, `backend/server.go`;
  - frontend: `src/api/http-api.js`, `index.js`, `http-api.test.js`, `src/app.js`;
  - документация: `docs/API.md`, `specs/analytics.md`, `specs/README.md`, `docs/PROJECT_CONTEXT.md`, `frontend/README.md`.
- Тесты: `TestStatsRange`, `TestBuildStats`, `TestStatsRequestValidation`, `TestPostgresStats` (изоляция пользователей, отмена записи, периоды) — PASS.

### 3. Уведомления — сделано

- Миграция `00009`: согласие в `users`, `notification_session_snapshots` (что пользователь уже знает о занятии), `notification_deliveries` (очередь и история, `UNIQUE (user_id, dedupe_key)`).
- Сценарии: напоминание за 24 ч (запись, курс, план), перенос времени или места (сравнение со снимком), дедлайн заявки за 48 ч для карточек в планах, новые события по интересам (после включения, до 3 за цикл).
- Доставка: воркер в том же процессе раз в `NOTIFICATIONS_INTERVAL`. Аренда строк `FOR UPDATE SKIP LOCKED` на 5 минут, до 3 попыток, просроченное → `skipped`. 403 или «chat not found» → `failed` и выключение согласия. Токен не попадает в ошибки.
- API: `GET/PUT /api/me/notifications`. CLI: `notify-preview` (ничего не пишет), `notify-once`.
- Фронт: строка «Уведомления» в профиле, шторка с переключателем (`requestWriteAccess` через `supports('6.9')`) и последними сообщениями. В моке настройка только запоминается.
- Найдено при e2e: экран `stats` не входил в `HTTP_SCREENS` и в HTTP-режиме уводил на главную — исправлено. Родовые формы в текстах заменены нейтральными.
- Тесты: `TestPlanNotifications`, `TestDeliver`, `TestBotSend` (httptest), `TestNotificationsConfiguration`, `TestNotificationsRequestValidation`, `TestPostgresNotifications` (дедупликация, перенос, история, изоляция, отписка) — PASS.
- Внешний блокер: реальная отправка требует боевого `TELEGRAM_BOT_TOKEN` на сервере; проверено только с подменным Bot API. Нужна проверка на двух реальных аккаунтах после деплоя.
- E2E: headless Chrome, локально подписанный initData (скрипт вне репозитория), 390 и 320 px — без горизонтальной прокрутки.

### 4. Внешние мероприятия — сделано (минимальный импорт)

- CLI `import-events -source NAME [-format ics|json] [-kind meetup] [-publish] FILE`. Пакет `internal/importer` (разбор iCalendar и JSON), `service/external_import.go` (нормализация и правила), `postgres/external_import.go` (upsert под advisory-lock), миграция `00010_external_imports.sql`.
- Дедупликация: `(source, external_id)` → та же карточка, хеш содержимого → `unchanged`/`updated`. Дубль из другого источника определяется по названию и московскому дню. Новые карточки по умолчанию не опубликованы.
- Отклоняются события без ID, названия, HTTPS-ссылки, дат, а также прошедшие. Реальные источники не подключались и в базу не загружались. Фикстуры тестов используют example.org.
- Найден и исправлен баг: NUL в ключе `pg_advisory_xact_lock` PostgreSQL не принимает.
- Тесты: `TestParseICS`, `TestParseJSON`, `TestNormalizeExternalEvent`, `TestPostgresExternalImport` — PASS.
- Решения команды: какие источники разрешены, кто проверяет и публикует, как часто запускать.

### 5. Подготовка к деплою — сделано (без запуска Docker)

- Проверено по коду: многоступенчатый Dockerfile (статический бинарник, непривилегированный пользователь, tzdata внутри), миграции отдельным сервисом, `/health` с проверкой PostgreSQL, graceful shutdown (HTTP 10 с, воркер уведомлений останавливается до закрытия пула), отказ dev-входа в production, секреты только из окружения, порты БД и API только на 127.0.0.1.
- Добавлено: `deploy/Caddyfile` и сервис `web` (Caddy, HTTPS Let's Encrypt, один origin для фронта и `/api`) под профилем `web`, поэтому обычный `docker compose up` не изменился. Также `restart: unless-stopped` для db и api, переменные уведомлений и `SITE_ADDRESS` в compose и `.env.example`, инструкция [DEPLOY.md](../DEPLOY.md) с чек-листом приёмки.
- Не проверено: Docker на машине агента отсутствует, `docker compose up` и Caddy не запускались. Публичный деплой и настройки BotFather не выполнялись — это решение владельцев.

## Обнаруженные проблемы и исправления

- `#/stats` отсутствовал в `HTTP_SCREENS` и в HTTP-режиме перебрасывал на главную. Исправлено.
- `FinishDelivery`: неявный тип параметров в `CASE` давал ошибку PostgreSQL 42804. Исправлено явными приведениями, покрыто интеграционным тестом.
- Advisory-lock импорта: NUL в ключе давал ошибку кодировки. Исправлено.
- Родовые формы в текстах («ты записан», «ты выбирал») заменены нейтральными.

## Рекомендации по интересам

- Миграция `00011_interest_tags`: словарь «интерес → теги» с весами для всех 13 интересов. Соседние темы весят меньше 1.
- `recommend` в `service/recommendations.go`: интерес ×3 по лучшему тегу словаря, второй и следующие интересы — половина; история записей, курсов и планов с полураспадом 60 дней (до 2 баллов, без самой карточки); популярность до 0.5 и причина «Популярно» от пяти записей; штраф 1.5 за скрытую тему; не больше двух карточек темы впереди; при полной подборке последнее место — «Новое направление для вас»; без совпадений подборку дополняют ближайшие карточки вместо пустого ответа.
- Репозиторий читает словарь, историю, темы скрытых и число записей в том же снимке, что и каталог.
- Мок фронта считает так же (`mockData.interestTags`), иконка причины `explore`.
- Изменилось ожидаемое поведение: при интересах без совпадений подборка больше не пустая. Обновлены `specs/recommendations.md`, `docs/API.md`, `docs/DATABASE.md`, `frontend/README.md`, тест `TestPostgresHome`.
- Уведомления о новых событиях по-прежнему сравнивают интересы по точной подписи. Перевести их на словарь — следующий шаг.

## Оставшиеся задачи и решения команды

- Race-прогон: `go test -race -count=1 ./...` в Linux или Docker. Здесь нет cgo и gcc.
- Проверить `docker compose --profile web up` на сервере, пройти чек-лист DEPLOY.md на двух реальных Telegram-аккаунтах, проверить доставку уведомлений с боевым токеном.
- Выбрать разрешённые источники внешних событий и ответственного за публикацию импортированных карточек.
- Подтвердить границы семестра для Wrapped (сейчас 1 сентября и 1 февраля).
- В `frontend/src/app.js` остаётся мёртвый код старой почасовой сетки расписания (`grid`, `layoutDay`, `evClass`, `evTag`). Не трогал, это не входило в задачу.

## Заблокировано (не реализуется без решений команды)

Ограничения доступа по институтам, проверка принадлежности к МИСИС, QR-чекин, перезачёт, менторство, Education Bot, гостевые пропуска.

## Локальные коммиты

- `747a2f1` feat: add personal Wrapped stats API and screen
- `8b51559` feat: add Telegram notifications for schedule, deadlines and new events
- `7eae672` feat: import external events from iCalendar and JSON files
- `1f40911` chore: prepare HTTPS deployment with Caddy and document it
- (этот коммит) feat: rank recommendations with an interest dictionary and history

## Команды

- Unit и интеграционные тесты: см. «Окружение проверок».
- Frontend: `cd frontend; node --test`.
- E2E в браузере: бэкенд с локальным тестовым `TELEGRAM_BOT_TOKEN` и `NOTIFICATIONS=off`, прокси `ITAM_API_UPSTREAM=http://127.0.0.1:8080 node server.mjs 5174`. Headless Chrome по CDP подставляет `window.Telegram` с initData, подписанным тем же токеном. Объект нужно заморозить, иначе SDK telegram-web-app.js его перезапишет. Скрипт хранится вне репозитория.
- Проверка gofmt без CRLF (Git Bash, из `backend`): `for f in $(git ls-files '*.go') $(git ls-files -o --exclude-standard '*.go'); do tr -d '\r' < $f | gofmt -l 2>&1 | sed "s|<standard input>|$f|"; done`.
