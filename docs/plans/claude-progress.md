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

### 3. Уведомления — в работе

### 4. Внешние мероприятия — не начато

### 5. Подготовка к деплою — не начато

## Заблокировано (не реализуется без решений команды)

Ограничения доступа по институтам, проверка принадлежности к МИСИС, QR-чекин, перезачёт, менторство, Education Bot, гостевые пропуска.

## Локальные коммиты

(заполняется по мере коммитов)

## Команды

- Unit и интеграционные тесты: см. «Окружение проверок».
- Frontend: `cd frontend; node --test`.
- Проверка gofmt без CRLF (Git Bash, из `backend`): `for f in $(git ls-files '*.go') $(git ls-files -o --exclude-standard '*.go'); do tr -d '\r' < $f | gofmt -l 2>&1 | sed "s|<standard input>|$f|"; done`.
