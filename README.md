# ITAM.Bot

Telegram Mini App для студентов НИТУ МИСИС. В одном месте можно найти курс, клуб или мероприятие, записаться на занятие и проверить расписание.

[Открыть @coursesHack_ITAMBot в Telegram](https://web.telegram.org/k/#@coursesHack_ITAMBot)

## Возможности

- Поиск по каталогу и персональные рекомендации по интересам.
- Запись на курсы и мероприятия, сохранение в планы.
- Личный календарь с занятиями и сроками подачи заявок.
- Напоминания и уведомления о переносах в Telegram.
- Поиск ментора и подача заявки на менторство.

## Стек

- **Клиент** — HTML, CSS, JavaScript, Telegram Web Apps API.
- **Сервер** — Go, chi, REST API (JSON).
- **База данных** — PostgreSQL 17, pgx, миграции goose.

## Локальный запуск

Понадобятся Docker с Compose v2 и Node.js 18+ с npm.
Чтобы запустить приложение с демоданными, выполните команды из корня репозитория.

```sh
test -f .env || cp .env.example .env
docker compose up --build --wait
docker compose run --rm --no-deps api seed-catalog
cd frontend
ITAM_API_UPSTREAM=http://127.0.0.1:8080 npm start
```

Откройте [каталог](http://127.0.0.1:5173/?api=server#/catalog) в браузере. Просмотр доступен без авторизации.

Для записи и личного календаря задайте `TELEGRAM_BOT_TOKEN` в `.env` до запуска и откройте Mini App [через Telegram по HTTPS](docs/DEPLOY.md).

## Документация

[API](docs/API.md) · [Архитектура](docs/ARCHITECTURE.md) · [Схема БД](docs/DATABASE.md) · [Деплой](docs/DEPLOY.md)
