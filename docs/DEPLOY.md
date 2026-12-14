# Деплой публичного HTTPS-демо

Схема: один сервер с Docker. Compose поднимает PostgreSQL 17, применяет миграции, запускает Go API и, с профилем `web`, Caddy. Caddy раздаёт `frontend/` и проксирует `/api/*` и `/health` на API, на одном HTTPS-адресе. Сертификат Let's Encrypt Caddy получает сам, бесплатно.

```text
Telegram ──HTTPS──▶ Caddy :443 ──▶ /srv (frontend, статика)
                        └── /api/*, /health ──▶ api:8080 ──▶ db:5432
```

> Эта конфигурация собрана по коду, но на машине разработки Docker не было. `docker compose up` и Caddy здесь не запускались. Проверьте их на сервере по чек-листу ниже.

## 1. Что нужно

- VPS с публичным IPv4, Docker Engine и плагином Compose v2. Порты 80 и 443 открыты наружу. Порты 5432 и 8080 Compose публикует только на `127.0.0.1`.
- Домен или поддомен с A-записью на IP сервера, например `itam.example.ru`.
- Токен бота @coursesHack_ITAMBot от владельца бота. Токен хранится только в `.env` на сервере.

## 2. Настройка `.env`

Скопируйте `.env.example` в `.env` в корне репозитория и заполните:

| Переменная | Значение для демо |
|---|---|
| `POSTGRES_PASSWORD` | Длинный случайный пароль, например `openssl rand -hex 24`. |
| `APP_ENV` | `production`. |
| `TELEGRAM_BOT_TOKEN` | Токен бота. Без него работает только гостевой каталог, а уведомления выключены. |
| `DEV_AUTH_TOKEN` | Пусто. В production сервер откажется стартовать с ним. |
| `SITE_ADDRESS` | Домен без схемы, например `itam.example.ru`. |
| `MINI_APP_URL` | `https://t.me/<bot>/<app>`, если у бота есть Mini App с коротким именем: тогда у сообщений будет кнопка «Открыть в ITAM». |
| `NOTIFICATIONS`, `NOTIFICATIONS_INTERVAL` | `on` и `1m` по умолчанию. |

## 3. Запуск

```sh
docker compose --profile web up -d --build --wait
docker compose run --rm api seed-catalog     # демо-каталог, по желанию; повтор безопасен
curl -fsS https://itam.example.ru/health     # {"status":"ok"}
```

Миграции применяет сервис `migrate` при каждом `up`. Логи: `docker compose logs -f api web`. При старте API пишет, включён ли воркер уведомлений.

## 4. Telegram

Эти шаги выполняет владелец бота в @BotFather. Агент их не выполнял.

1. Кнопка меню или Mini App: адрес `https://<SITE_ADDRESS>/` открывает демо на моках, как локальный фронт. Параметр `?api=server` переключает клиент на сервер. Для демо с опубликованными событиями парсеров используйте `https://<SITE_ADDRESS>/?api=http`. Персональные действия останутся локальными.
2. Чтобы бот мог присылать уведомления, пользователь должен открыть чат с ботом. Ещё вариант — разрешить сообщения в запросе `requestWriteAccess`, он появляется при включении уведомлений в профиле.

## 5. Чек-лист приёмки

- [ ] `https://<SITE_ADDRESS>/health` отвечает `ok`, сертификат валиден.
- [ ] Mini App открывается из Telegram на двух разных аккаунтах. У каждого свой профиль, записи и планы.
- [ ] Первый вход: интересы → место учёбы. Повторный вход открывает главную.
- [ ] Запись, план и курс видны в расписании и в «Моей активности» (`#/stats`).
- [ ] Профиль → «Уведомления» → включить. `docker compose run --rm api notify-preview` показывает запланированное. После записи на занятие в ближайшие 24 часа приходит напоминание.
- [ ] `docker compose stop api` завершается без ошибок (graceful shutdown до 15 с).

## 6. Автообновление из main

[GitHub Actions → ITAM release](https://github.com/Zusemar/coursesHack/actions/workflows/release.yml) проверяет PR в `main`. После слияния или прямого push в `main` запускаются тесты и деплой по SSH. Пуш в `first_back` остаётся в тестовой ветке. Устаревший запуск пропускает выпуск, если в `main` уже другой коммит.

### Однократная настройка

1. На VPS подготовьте отдельный клон `main` в `/opt/coursesHack` и выполните разделы 1–3. Пользователю деплоя нужны Docker, `flock`, права записи в клон и чтение GitHub без пароля через отдельный read-only deploy key. Если включали старый cron обновления, уберите его из расписания.
2. Создайте отдельный SSH-ключ для подключения Actions к VPS. Добавьте публичную часть в `authorized_keys` пользователя деплоя.
3. Откройте [Settings → Secrets and variables → Actions](https://github.com/Zusemar/coursesHack/settings/secrets/actions). В Secrets добавьте `VPS_SSH_KEY` (приватная часть ключа Actions) и `VPS_KNOWN_HOSTS` (проверенная по консоли VPS строка known_hosts для адреса и порта сервера). Токен бота и пароль PostgreSQL храните в серверном `.env`.
4. В Variables укажите `VPS_USER`, при необходимости `VPS_PORT` (по умолчанию 22) и последним `VPS_HOST` (IP или имя хоста). Пока `VPS_HOST` пуст, запускаются только проверки.
5. Для первого выпуска или повтора откройте Actions → ITAM release → Run workflow → main. Проверьте результат задания deploy и публичный `/health`.

Перед обновлением сохраняется последний локальный дамп PostgreSQL `.git/itam-deployed.dump`. Повтор той же версии сохраняет исходный дамп. Последний успешный коммит записан в `.git/itam-deployed`. При сбое миграции проверьте состояние базы перед повтором. Возможен краткий перерыв в работе.

## 7. Эксплуатация

- Бэкап: `docker compose exec db pg_dump -U itam itam > backup.sql`. Том `postgres-data` не удаляйте: `docker compose down -v` стирает базу.
- Повтор выпуска доступен в GitHub Actions через Run workflow.
- Импорт внешних событий из разрешённого источника: файл положите в контейнер или смонтируйте его, затем `docker compose run --rm -v "$PWD/events.ics:/events.ics:ro" api import-events -source "Источник" /events.ics`. Повторите с `-publish` после проверки.

## Безопасность

- `initData` проверяется сервером по HMAC с токеном бота и сроком 24 часа. ID пользователя от клиента не принимается.
- Dev-вход работает только при `APP_ENV=development` и отклоняется в production.
- Секреты хранятся только в окружении. `.env` исключён из git и из образа.
- Caddy не ставит `X-Frame-Options`: Telegram Web открывает Mini App во фрейме.
- Публикуется только порт Caddy. API и PostgreSQL доступны лишь с `127.0.0.1` сервера.
- Ошибки Bot API не содержат токена: отправщик не возвращает URL запроса.
