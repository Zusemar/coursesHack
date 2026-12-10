# Инфраструктурный API ITAM.Bot

## GET /health

Проверяет готовность API обслуживать запросы к PostgreSQL. Параметры, тело запроса и авторизация отсутствуют. Лимит времени на проверку PostgreSQL — 1 секунда.

Ответы содержат заголовки `Content-Type: application/json` и `Cache-Control: no-store`.

| HTTP | Тело ответа | Условие |
|---|---|---|
| `200 OK` | `{"status":"ok"}` | PostgreSQL отвечает на ping. |
| `503 Service Unavailable` | `{"status":"unavailable"}` | Проверка PostgreSQL завершилась ошибкой или истекло время ожидания. |

Контракт продуктовых маршрутов будет согласован после получения типов и mock JSON фронтенда.
