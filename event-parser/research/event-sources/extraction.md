# Способы получения данных

Сетевые проверки выполнены 12 декабря 2026 года по МСК. Ответы ниже сокращены до полей, нужных для импорта. Запросы с датами воспроизводят параметры снимка, а число результатов может измениться. Публичный доступ и наличие структурированной разметки сами по себе не подтверждают право на массовое копирование или публикацию.

## REST и документированные интерфейсы

### ConfCal

Публичный JSON через `GET https://confcal.rpa.icu/api/events` и справочники `GET /api/meta`. HTTP 200 в обоих случаях, ключ и авторизация отсутствуют, JavaScript не нужен. Из дополнительных методов ниже проверен `/api/meta`. Документация также перечисляет `/api/events/{id}`, `/api/stats/cities` и `/api/calendars/{slug}`. Поиск поддерживает `city` и `topic` по slug, `format`, `free`, `date_from`, `date_to`, `limit` и `offset`. Список возвращает `items`, размер страницы `count` и общий `total`. [Документация](https://confcal.rpa.icu/llms-full.txt).

```sh
curl -fsSG 'https://confcal.rpa.icu/api/events' \
  --data 'city=moscow' --data 'date_from=2026-12-13' \
  --data 'date_to=2027-01-11' --data 'limit=100' --data 'offset=0'
curl -fsS 'https://confcal.rpa.icu/api/meta'
```

Срез дал `count=23,total=23`. Два дополнительных запроса с `format=online` и `format=hybrid` дали 31 и 17 соответственно. Это пересекающиеся запросы, их результаты объединяли по `id`. После объединения и отбора событий с будущим стартом получилось 59 за 30 дней и 104 за 90. Один сокращённый объект из ответа:

```json
{
  "id": 1730,
  "title": "AIGenConf 2026",
  "url": "https://aigenconf.ru/",
  "start_date": "2026-12-13",
  "end_date": "2026-12-13",
  "starts_at": "2026-12-13T08:00:00+03:00",
  "all_day": false,
  "city": {"slug": "moscow", "title": "Москва"},
  "format": "hybrid",
  "lifecycle": "scheduled",
  "is_free": false,
  "topics": [{"slug":"ai","title":"Нейросети и ML"}]
}
```

`id` подходит как идентификатор карточки, `url` может вести на первоисточник или к другому посреднику. `program_url` иногда помогает выйти на организатора, но назначение поля — программа. Организатор и дедлайн не представлены отдельными полями в проверенном ответе. `end_date` без часа не даёт точного окончания, а при `all_day` или отсутствии `starts_at` нужно узнать время у организатора либо оставить карточку на проверку. `updated_at` позволяет наблюдать изменения. В документации для автоматических клиентов указан темп до одного запроса в секунду и обработка `429`, отдельный предел REST экспериментально не измерялся. Опрос раз в сутки достаточно консервативен для MVP. Лицензия на републикацию данных и описаний не подтверждена. [Каталог](https://confcal.rpa.icu/) · [Страница примера](https://aigenconf.ru/).

**MCP проверен отдельно.** `POST https://confcal.rpa.icu/mcp` с JSON-RPC `initialize` (версия `2025-06-18`) вернул HTTP 200, поток `text/event-stream` и идентификатор сессии. Затем `notifications/initialized` вернул 202, `tools/list` и `tools/call` с `search_events` — 200 в той же сессии. У запросов `Accept: application/json, text/event-stream`, для продолжения передаётся `Mcp-Session-Id`. Для `search_events` доступны `cities`, `topics`, `date_from`, `date_to`, `event_format`, `only_free`, `limit`, `offset`. Данные в `result.content[0].text` надо ещё декодировать как JSON. `count` описывает текущую выборку, это не замена `total` REST. Использовать REST проще для фоновой выгрузки.

```sh
curl -isS 'https://confcal.rpa.icu/mcp' \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  --data '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"itam-research","version":"0.1"}}}'
```

### CTFtime

[Документация](https://ctftime.org/api/) описывает публичный `GET /api/v1/events/`, фильтры `limit`, `start`, `finish`, последние два в Unix-секундах. Авторизация и API-ключ не потребовались. HTTP 200, JSON-массив. `offset` не документирован, поэтому при достижении лимита делить интервал и объединять по `id`. Официальное ограничение частоты не установлено. JavaScript не нужен.

```sh
curl -fsS 'https://ctftime.org/api/v1/events/?limit=100&start=1797022800&finish=1799614800'
```

Этот интервал охватывает 12 декабря 00:00 — 11 января 00:00 по МСК, то есть захватывает день проверки. Получено 14 записей, у 10 `onsite=false`. До 12 марта 00:00 по МСК получено 21 и 16 соответственно. В ответе есть `id`, `title`, `start`, `finish`, `format`, `location`, `organizers` с именами, `description`, внешний `url` и ссылка самого каталога `ctftime_url`. Срока регистрации в ответе нет. Внешний `url` нужно перепроверять. Например, ссылка со [страницы UofTCTF 2027](https://ctftime.org/event/3508/) относилась к предыдущему сезону в проверке. Онлайн-флаг не говорит о доступности участия из России. Автоопрос возможен, условия массового переиспользования не подтверждены. [Календарь](https://ctftime.org/event/list/upcoming).

### Timepad

[Список событий](https://dev.timepad.ru/api/get-v1-events/) и [руководство OAuth](https://dev.timepad.ru/api/oauth/) описывают авторизованный JSON API. Без токена оба запроса ниже дали HTTP 403 и JSON с сообщением «Запрос требует указание токена». Объём и состав выдачи под токеном не измерялся. В документации доступны `limit` до 100, `skip`, фильтры `category_ids`, `cities`, `organization_ids`, `starts_at_min` и `starts_at_max`. Среди полей описаны `id`, `url`, даты, организация, география, `registration_data.is_registration_open`. Последнее — состояние, из него нельзя вывести дедлайн. Частота, покрытие чужих организаторов и полномочия конкретного токена требуют проверки по условиям выданного доступа. JS для API не нужен. На публичной витрине пробник получил CAPTCHA, автоматизация браузера для обхода исключена. Публичные карточки организаторов могут использоваться для ручной проверки, например переход из [Moscow QA](https://moscowqa.ru/events/29-infoteks-yuztech-t1/). [Первый запрос](https://dev.timepad.ru/api/first-request/) · [Правовые документы](https://timepad.ru/legal/).

```sh
curl -isS 'https://api.timepad.ru/v1/events.json?limit=2'
curl -isS 'https://api.timepad.ru/v1/categories.json'
```

### Leader-ID

Страница [публичного каталога](https://leader-id.ru/events) открылась, из начальной выдачи извлекли 24 ссылки. Есть отдельные [Apps Swagger](https://apps.leader-id.ru/swagger/v1.yaml) и [Partner Swagger](https://partners.leader-id.ru/v3.yaml). Первый требует авторизации, в спецификации есть bearer-схема. Партнёрский API вернул ошибку об отсутствующих `access_token` / `master_token`. В Apps Search схема перечисляет `paginationPage`, `paginationSize`, `sort`, `query`, `dateFrom`, `dateTo`, `themeIds[]`, `cityId`, `formats`, `onlyCompetitions` и фильтр открытой регистрации `onlyWithActuralRegistration` (написание в схеме). Partner ListEvent использует параметры, описанные схемами `PageToken` и `MaxResults`. Фактический набор фильтров, ответов и лимитов для выданной роли предстоит проверить с партнёрским доступом. HTML-проверка начальной страницы работала без JS, полный обход и сетевые механизмы фильтров не подтверждены. Условия автосбора и внешней публикации нужно согласовать. [Пользовательское соглашение](https://leader-id.ru/page/user/agreement).

```sh
curl -isS 'https://apps.leader-id.ru/api/v1/events'
curl -isS 'https://apps.leader-id.ru/api/v1/events/search'
curl -isS 'https://leader-id.ru/api/events'
```

В первых двух случаях HTTP 401 JSON, в последнем HTTP 403 JSON. Успешная структура каталога под ключом не получена.

## iCalendar и RSS

**ConfCal ICS.** В документации у `calendar_link` указан Telegram deep link, выдача подписки также описана через кнопку бота. Бот может сформировать фильтр по городу, теме и формату. Получение самого календарного файла и наличие `UID`, `DTSTART`, `DTEND`, `URL` в живом ответе не проверены. Включать ICS имеет смысл после проверки реального URL подписки, его условий и полноты полей. Частота и авторизация конечного URL не установлены. [Документация календаря](https://confcal.rpa.icu/llms-full.txt).

**ICT2GO RSS.** `GET https://ict2go.ru/rss/` дал HTTP 200, XML с корнем `rss`, хотя заголовок содержал `text/html`. В ответе ровно 100 `item`. Видны `title`, `link`, `description`, `enclosure`, `pubDate`, `guid`. `link` ведёт к карточке ICT2GO. Для [High SQL](https://ict2go.ru/events/74955/) из карточки найден переход к [регистрации ЮMoney](https://events.yoomoney.ru/highsql-2026#reg). Сверенный пример показывает, что `pubDate` здесь несёт дату мероприятия. У High SQL RSS указывает `Tue, 15 Dec 2026 19:00:00 +0300`, а FreeITEvent — `2026-12-15T19:00:00.000Z`, то есть 22:00 МСК. Веб-выгрузка первичной страницы не подтвердила час. Без сверки значение нельзя считать гарантированным временем начала. Стабильный числовой id можно брать из `/events/{id}/`, или использовать GUID после проверки стабильности. `DTEND`, часовой пояс организатора и дедлайн отдельными полями не представлены. Фильтры и пагинация RSS не документированы. HTML выдаёт фильтр Москвы `region=4`, это отдельная витрина. Обновлять можно условным GET, если сервер присылает валидаторы, и сравнением id. Лимит запросов и правовой режим RSS для внешней публикации не опубликованы в проверенных материалах. JS или авторизация не требуются. [О сервисе](https://ict2go.ru/about/).

```sh
curl -fsS 'https://ict2go.ru/rss/' -o /tmp/itam-ict2go.xml
python3 - <<'PY'
import xml.etree.ElementTree as ET
items = ET.parse('/tmp/itam-ict2go.xml').findall('./channel/item')
print(len(items))
print([(item.findtext('guid'), item.findtext('link'), item.findtext('pubDate')) for item in items[:2]])
PY
```

У [Хабра](https://habr.com/ru/events/) RSS-запрос перенаправился на поток публикаций, а [лента Yandex Cloud](https://yandex.cloud/ru/feed.rss) содержала записи блога. В качестве фида календаря их не использовать. Публичного календарного GraphQL и отдельных JSON-фидов для нижеприведённых HTML-источников проверка не подтвердила.

## JSON-LD и HTML

| Источник и проверенный URL | Извлечение, идентификатор и время | Фильтры и обновление | Доступ и ограничения |
|---|---|---|---|
| [Hacklist](https://hacklist.ru/) · [пример](https://hacklist.ru/itevents/snezhnyy-gik-batl-phystech-genesis-sber/) | Из списка href и slug, на примере `Event` с названием, организатором и календарными датами. `url` ведёт на редакторский Telegram-пост. Дедлайн не структурирован, а раздел месяца показал продолжающееся событие как прошедшее. | Навигация по месяцам и архив. API, RSS, ICS и лимиты не подтверждены. Повторный GET карточек только для изменившихся или близких событий. | HTTP 200 без JS и входа. Условия систематического сбора и публикации не подтверждены. |
| [FreeITEvent](https://freeitevent.ru/) · [пример](https://freeitevent.ru/itevents/high_sql_yumoney_meetup/) | В каталоге `ItemList`, на карточке High SQL — `Event`, RFC3339, гибридный формат, организатор, бесплатное предложение. `offers.url` ведёт в Telegram, `validFrom` не дедлайн. ID — slug. | Витрина и категории. `ETag` и `Last-Modified` в ответе корня позволяют условный GET. API, фид и квоты не подтверждены. | HTTP 200 без входа или JS. Подтверждённое разрешение на переиспользование карточек не найдено. |
| [Networkly](https://networkly.app/event/moscow) | 43 разных ссылки в исходном HTML, включая архив. В детали Moscow QA есть `Event` с `startDate`, `endDate`, `Place` и `VirtualLocation`. `url` ведёт в Networkly. Оригинал найден по видимой ссылке «Перейти на сайт мероприятия». ID — путь карточки. | Каталог города, выборки по HTML. Частота запросов, API и публичный фид не подтверждены. Повторный обход небольшого окна. | HTTP 200 без авторизации или рендера JS для списка и детали. Условия автоматизированного сбора и публикации уточнить. [Соглашение](https://networkly.app/docs/agreement). |
| [CaptureTheFlag.ru](https://capturetheflag.ru/) · [пример](https://capturetheflag.ru/event/ottisk-2026) | Из HTML видны ссылки карточек, на главной есть структурированный FAQ, тип `Event` там не найден. ID — slug. На карточке выделять дату проведения, время, формат и отдельный срок регистрации из видимой подписи. Для «Оттиска» прямая [регистрация Caplag](https://caplag.ru/competitions/ottisk) открылась и подтвердила время. | Блок открытых регистраций и каталог. Машинная пагинация, фид и квоты не подтверждены. Для MVP ручная выгрузка. | HTTP 200 без аутентификации и JS на проверенных страницах. Автосбор и внешняя публикация нуждаются в согласовании. |

Воспроизводимый просмотр исходной разметки без стороннего парсера. Запускать с одним из URL таблицы или с детальной карточкой. Код показывает типы и поля, не выгружает каталог целиком.

```sh
python3 - 'https://hacklist.ru/itevents/snezhnyy-gik-batl-phystech-genesis-sber/' <<'PY'
from html.parser import HTMLParser
import json
import sys
import urllib.request

class JsonLd(HTMLParser):
    inside = False
    def handle_starttag(self, tag, attrs):
        self.inside = tag == 'script' and dict(attrs).get('type') == 'application/ld+json'
    def handle_endtag(self, tag):
        if tag == 'script':
            self.inside = False
    def handle_data(self, data):
        if not self.inside:
            return
        value = json.loads(data)
        for obj in value if isinstance(value, list) else value.get('@graph', [value]):
            print(obj.get('@type'), obj.get('name'), obj.get('startDate'), obj.get('url'))

with urllib.request.urlopen(sys.argv[1], timeout=20) as response:
    JsonLd().feed(response.read().decode('utf-8'))
PY
```

**Прямые календари.** В [Хабре](https://habr.com/ru/events/), [Yandex Cloud](https://yandex.cloud/ru/events), [ИТМО](https://itmo.events/), [МИСИС](https://misis.ru/events/) и [Young&&Yandex](https://yandex.ru/yaintern/events) проверены открытые начальные страницы с ссылками. Взять URL страницы организатора и даты из полей карточек можно вручную. Полноценный машинный каталог, пагинацию, квоты и лицензию на перепубликацию для них не подтверждали. У [Ozon Tech](https://ozon.tech/events/) браузерная выдача сработала, отдельный пробник остановился на HTTP 307. Это недостаточно для оценки автоматического обновления, в MVP отдельный адаптер не нужен.

## Telegram

Проверенные публичные HTML-превью `https://t.me/s/ITeventsrus`, `https://t.me/s/freeitevent`, `https://t.me/s/hackathons` и `https://t.me/s/mos_events` вернули HTTP 200 и по 20 видимых сообщений. В исходнике `data-post` содержит `канал/id`, `time[datetime]` — время публикации, а ссылки и текст сообщения находятся в HTML. Стабильный ID сообщения подходит для редакторской ссылки, дата поста для `StartsAt` не подходит. Подсчёт и обновление общего архива через HTML не подтверждены, внешние ссылки нужно проверять отдельно.

```sh
curl -fsS 'https://t.me/s/hackathons' -o /tmp/itam-hackathons.html
rg -o 'data-post="[^"]+"|datetime="[^"]+"' /tmp/itam-hackathons.html | head
```

- **Bot API при договорённости с владельцем канала.** Добавить бота и получать `channel_post` и `edited_channel_post` по webhook или `getUpdates` с `allowed_updates`. Эти режимы взаимоисключающие. Telegram хранит непринятые обновления до 24 часов, произвольную историю публичного канала Bot API не отдаёт. Обработку правок привязать к `chat.id + message_id`. Требуется bot token. [Bot API](https://core.telegram.org/bots/api#getupdates) · [Модель Update](https://core.telegram.org/bots/api#update).
- **MTProto.** `messages.getHistory` принимает peer и параметры постраничного запроса, доступен пользовательским клиентам. Требует `api_id`, `api_hash` и пользовательскую сессию с доступом к каналу, регулируется условиями Telegram. Авторизованный сбор здесь не запускали. [Метод истории](https://core.telegram.org/method/messages.getHistory) · [Условия Telegram API](https://core.telegram.org/api/terms).
- **Публичное превью.** Пригодно для контролируемой ручной проверки и обнаружения оригинальной ссылки. Это HTML-страница Telegram, формальные фильтры по свойствам события и гарантированный фид отсутствуют. Для демо дешевле брать только проверенные ссылки организатора, чем автоматически обрабатывать посты.

## Правила для пилота

Запрашивать маленькие страницы с тайм-аутом, ограничивать параллелизм на хост и обрабатывать `429` по `Retry-After`. Для источников с неизвестной квотой согласовать регулярный опрос, использовать `ETag`/`Last-Modified` там, где они есть, и кэшировать карточки. HTTP 401, 403, CAPTCHA и платные ограничения означают паузу для источника и пересмотр способа доступа. Собирать ссылку, даты и собственную короткую аннотацию после проверки, а для автоматизированного переиспользования описаний, изображений и крупных выборок получить применимое разрешение. В исследовании полученные образцы использованы для проверки структуры, договоров с источниками не заключали.
