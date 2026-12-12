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

1. Кнопка меню или Mini App: адрес `https://<SITE_ADDRESS>/?api=http`. Параметр `?api=http` переключает клиент с моков на сервер.
2. Чтобы бот мог присылать уведомления, пользователь должен открыть чат с ботом. Ещё вариант — разрешить сообщения в запросе `requestWriteAccess`, он появляется при включении уведомлений в профиле.

## 5. Чек-лист приёмки

- [ ] `https://<SITE_ADDRESS>/health` отвечает `ok`, сертификат валиден.
- [ ] Mini App открывается из Telegram на двух разных аккаунтах. У каждого свой профиль, записи и планы.
- [ ] Первый вход: интересы → место учёбы. Повторный вход открывает главную.
- [ ] Запись, план и курс видны в расписании и в «Моей активности» (`#/stats`).
- [ ] Профиль → «Уведомления» → включить. `docker compose run --rm api notify-preview` показывает запланированное. После записи на занятие в ближайшие 24 часа приходит напоминание.
- [ ] `docker compose stop api` завершается без ошибок (graceful shutdown до 15 с).

## 6. Эксплуатация

- Бэкап: `docker compose exec db pg_dump -U itam itam > backup.sql`. Том `postgres-data` не удаляйте: `docker compose down -v` стирает базу.
- Обновление: `git pull && docker compose --profile web up -d --build --wait`.
- Импорт внешних событий из разрешённого источника: файл положите в контейнер или смонтируйте его, затем `docker compose run --rm -v "$PWD/events.ics:/events.ics:ro" api import-events -source "Источник" /events.ics`. Повторите с `-publish` после проверки.

## Безопасность

- `initData` проверяется сервером по HMAC с токеном бота и сроком 24 часа. ID пользователя от клиента не принимается.
- Dev-вход работает только при `APP_ENV=development` и отклоняется в production.
- Секреты хранятся только в окружении. `.env` исключён из git и из образа.
- Caddy не ставит `X-Frame-Options`: Telegram Web открывает Mini App во фрейме.
- Публикуется только порт Caddy. API и PostgreSQL доступны лишь с `127.0.0.1` сервера.
- Ошибки Bot API не содержат токена: отправщик не возвращает URL запроса.
