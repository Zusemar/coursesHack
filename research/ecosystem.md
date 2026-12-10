# Связи экосистемы ITAM · AS-IS
Сплошная стрелка — наблюдаемый переход или явно описанный пользовательский маршрут. Пунктир — тематическое пересечение или устаревший маршрут, который не работает в проверенной сессии. Направление показывает перемещение участника или размещение контента. Обмен данными, общая БД и технический владелец подтверждаются отдельно.

```mermaid
flowchart LR
  subgraph PUBLIC["Публичный контур ITAM"]
    SITE["itatmisis.ru · сайт и проекты"]
    INFO["ITAM Info · база знаний и возможности"]
    ALUMNI["ITAM.Alumni · каталог менторов"]
    GUIDE["Гид первокурсника"]
    CHANNEL["Канал ITAM"]
    VK["VK и внешние видео"]
    SHORT["Короткие ссылки"]
    OLD["Прежняя витрина Notion"]
    FIG["Библиотека Figma"]
  end
  subgraph TELEGRAM["Telegram · участник"]
    CHAT["Чат ITAM.Bot"]
    MINI["ITAM Community Mini App"]
    CLUBS["Каналы и чаты клубов"]
    TF["TeamFinder"]
    EDB["ITAM Education Bot"]
  end
  subgraph LEARNING["Учебный контур ITAM"]
    LMS["ITAM Education LMS"]
    SALUT["Salut · Frontend ITAM"]
  end
  ICAL["Google Calendar и .ics"]
  EXT["Формы и боты партнёров"]
  UNI["Общий ЛК, Moodle и расписание МИСИС"]
  STAFF["Гид сотрудника на pdf.itatmisis.ru"]

  GUIDE --> SITE
  GUIDE --> UNI
  STAFF --> SHORT
  SITE --> CHANNEL
  SITE --> VK
  SITE --> CLUBS
  SITE -. "старые пути Info" .-> INFO
  CHANNEL --> SITE
  CHANNEL --> INFO
  CHANNEL --> CHAT
  CHANNEL --> EXT
  CHANNEL --> VK
  CLUBS --> TF
  CLUBS --> CHAT
  CLUBS --> INFO
  INFO --> TF
  INFO --> ALUMNI
  INFO --> CHAT
  INFO --> SHORT
  SHORT --> FIG
  SHORT -. "страница недоступна" .-> OLD
  SHORT --> SITE
  ALUMNI --> CHAT
  CHAT --> MINI
  MINI --> CLUBS
  MINI --> ICAL
  INFO -. "одноимённые материалы" .-> MINI
  MINI -. "пересечение каталога курсов" .-> LMS
  LMS --> EDB
  LMS --> SALUT
  LMS -. "неработающий путь календаря" .-> INFO
```

| Связь | Проверяемая опора |
|---|---|
| Канал → сайт, Info, бот | Ссылки в описании канала. [ITAM в Telegram](https://t.me/itatmisis) |
| Чат → Mini App | Кнопка ITAM Community в действующем чате открыла интерфейс по /community/app-v2/ в Telegram. [Чат](https://t.me/itatmisis_bot) · [Mini App](https://itatmisis.ru/community/app-v2/) |
| Сайт → Info и клубы | Две ссылки Info в подвале приводят на экраны «Страница не найдена». Клубные страницы ведут к чату/каналу. [Сайт](https://itatmisis.ru/) · [клуб](https://itatmisis.ru/club/hakaton) · [старый путь базы](https://info.itatmisis.ru/itam/baza-znaniy) · [старый путь витрины](https://info.itatmisis.ru/itam/vitrina-vozmozhnostey) |
| Info/Alumni → бот | Публичный каталог направляет в бот для запроса и статуса. В профиле доступен статус существующей заявки. Перезачёт также описан как процедура в боте. [Менторство](https://info.itatmisis.ru/programma-mentorstva) · [перезачёт](https://info.itatmisis.ru/perezachet-predmetov) · [Mini App](https://itatmisis.ru/community/app-v2/) |
| Хакатон-клуб, Info → TeamFinder | Бот указан в описании чата и статье о подборе. [Чат клуба](https://t.me/+WQeYWDOPnvs5yhhY) · [Info о командах](https://info.itatmisis.ru/podbor-komandy) |
| LMS → Education Bot | Код в форме входа выдаёт отдельный бот. [LMS](https://edu.itatmisis.ru/) · [Education Bot](https://t.me/itatmisis_edu_bot) |
| LMS → Salut | Прямые ссылки на материалы курса Frontend и описание использования внешней среды. [О курсе](https://edu.itatmisis.ru/c/2026/autumn/frontend/about) · [Salut](https://courses.salut.uno/courses/frontend-itam/lessons/16-git-figma-teamwork) |
| Main, Info, Mini App → клубы | Совпадающие сущности и видимые ссылки. Состав выдач отличается. На примере ACM в Mini App показаны ссылка на чат и отдельная подписка на обновления. [Сайт](https://itatmisis.ru/) · [Info](https://info.itatmisis.ru/gde-nas-nayti) · [Mini App](https://itatmisis.ru/community/app-v2/) |
| Mini App → календарь | В проверенной карточке Google Calendar/ICS. Формирование записи во внешнем календаре не выполнялось. [Mini App](https://itatmisis.ru/community/app-v2/) |
| Канал → внешние формы и медиа | Анонсы выводят к организаторам партнёрских активностей и на внешние трансляции. [Архив постов](https://telemoon.app/ru/channel/itatmisis/posts) · [примеры медиа](https://telemetr.io/en/channels/1258316668-itatmisis/posts) |
| Гиды → ITAM и университет | Гид первокурсника показывает онбординг в оба контура. Гид сотрудника — отдельный общеуниверситетский материал. [Гид первокурсника](https://welcome.itatmisis.ru/assets/welcome.pdf#page=43) · [гид сотрудника](https://pdf.itatmisis.ru/) · [сервисы вуза](https://misis.ru/students/portal/) |

**Граница технического знания.** Проверка подтверждает связи на уровне экранов, ссылок и описаний. Распределение владения записями на курсы, источники QR-отметок, контракт ролей, связь между заявками, деталями LMS и календарём остались открытыми. Смотрите [integration.md](integration.md) для необходимых уточнений.
