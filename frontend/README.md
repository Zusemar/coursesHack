# ITAM.Courses — фронтенд мини-приложения (демо на моках)

Кликабельная копия прототипа из Figma: фрейм «ITAM.Bot · Вариант интерфейса», восемь экранов для участника в Telegram Mini App. Данные демонстрационные, как и в макете.

## Оформление

Компоновка экранов взята из макета Figma, а цвета, шрифт и компоненты — из действующего мини-приложения ITAM.Bot (`itatmisis.ru/community/app-v2`, проверено 10 декабря 2026 года):

- фон `#0e0d0f`, поверхности `#171618` и `#1a1a1a`, рамки `#fafafa14`, текст `#fafafa`, приглушённый `#fafafa99`;
- акцент `#8174e2`, статусы: успех `#5cd493`, предупреждение `#ffc766`, ошибка `#ff7f8d`, дополнительный синий `#60a5fa`;
- шрифт NT Somic подключается с сервера ITAM (файлы отдаются с CORS), запасной — Inter и системный;
- как в ITAM.Bot: шапка с логотипом и кнопкой «Чекин», надзаголовок над заголовком раздела, белая основная кнопка, чипы с рамкой и счётчиком, плитка даты в списках, бейджи «По заявке · осталось N», плавающая нижняя панель.

Токены лежат в начале `styles.css`, слой темы — в конце файла («Тема ITAM.Bot»).

## Запуск

Нужен Node.js 18 или новее. Зависимостей и сборки нет.

```powershell
cd frontend
npm start
```

Открой http://127.0.0.1:5173/. Порт можно передать аргументом: `node server.mjs 8080`. Чтобы сервер был доступен по сети, задай `$env:HOST = '0.0.0.0'`. Через `file://` страница не откроется: ES-модулям нужен HTTP.

Для проверки в Telegram страницу нужно отдавать по HTTPS (например, через туннель) и указать адрес как Web App URL бота. Вне Telegram код из `telegram.js` ничего не делает.

## Экраны из макета

| № в Figma | Экран | Маршрут |
| --- | --- | --- |
| 01 | Главная «Для вас»: курс, сервисы ITAM, новые события | `#/` без записи |
| 02 | Каталог: поиск и категории «Курсы / Хакатоны / Стажировки / Митапы / Клубы» со счётчиками. В «Все» — витрина секций с «Все →», в «Хакатонах» — переход в TeamFinder | `#/catalog`, `#/catalog/:category` |
| 03 | Карточка: когда, где, дедлайн заявки, команда, формат; запись или переход к организатору; для хакатонов «Найти команду в TeamFinder»; блок «Похожее» | `#/activity/:id` |
| 04 | Расписание: сетка «Неделя / 3 дня / День» как в Google Календаре и Школе 21 и режим «Список». Мои записи, афиша ITAM пунктиром, полоса «весь день» для хакатонов и дедлайнов, линия «сейчас». Сверху ближайшая запись с переносом аудитории и кнопкой QR | `#/my` |
| 05 | После сканирования QR: «Вы на занятии», что дальше | `#/visit/:id` |
| 06 | Профиль: «Моя активность» (посещения, часы, серия недель, доля дошедших записей, цель месяца), интересы, последние посещения | `#/profile` |
| — | Статистика: период, тепловая карта посещений, темы, форматы, достижения, история по месяцам | `#/stats` |
| 07 | Клуб и переход в чат | `#/club/:id` |
| 08 | Главная для участника: ближайшее занятие и «Подобрали для вас» | `#/` после записи |

На обеих главных есть «Подобрали для вас»: карусель рекомендаций с причиной показа («Вы были на …», «Вы выбрали интерес …», «Заявки до …»). Кнопка ⋯ открывает все причины, «Не интересно» (с отменой в тосте) и настройку интересов. Без интересов и истории показывается приглашение выбрать интересы.

Сценарий: Главная → карточка «Дизайн на практике» → «Записаться на занятие» → «Расписание» с переносом Б-308 → Б-412 → кнопка «QR» → «Вы на занятии» → «Открыть профиль», где появилось посещение.

QR-сканер открывается в мобильном Telegram. В браузере и Telegram Desktop вместо него показывается шторка с вводом кода. В демо код подсказан (кнопка «Подставить»). Состояние хранится в `localStorage` под ключом `itam.courses.demo.v3`. Его сбрасывает «Сбросить демо-данные» в профиле.

Что добавлено сверх макета, потому что в нём этого нет: недельная сетка расписания, категории каталога, статистика, рекомендации с объяснением, шторка ввода кода, выбор интересов по «+ Добавить», отмена записи, карточки событий по шаблону экрана 03.

## Устройство

```
frontend/
  index.html          оболочка и SDK Telegram
  styles.css          стили по макету, проверено на 320 и 390 px
  server.mjs          статический сервер без зависимостей
  src/
    app.js            роутер на hash, экраны макета, расписание, статистика и рекомендации
    art.js            линейная графика макета, нарисованная кодом
    icons.js          SVG-иконки
    telegram.js       BackButton, вибрация, ссылки, QR-сканер
    format.js         даты по-русски, экранирование
    api/
      index.js        точка подмены: реэкспортирует mock-api.js
      mock-api.js     асинхронные методы с формами будущего API
      mock-data.js    данные макета: курсы, события, клуб, сервисы, пользователь
```

Экраны получают данные только через `src/api/index.js`. Для перехода на бэкенд создай `src/api/http-api.js` с теми же экспортами и поменяй реэкспорт. Флаг `isMock = false` скроет демо-подсказки.

## Какие данные нужны от API

Предлагаемый контракт совпадает с формами из `mock-api.js`. Его нужно согласовать с бэкендом (Go, REST, JSON, см. `specs/` в ветке `first_back`). Время передаётся в ISO 8601 с часовым поясом.

Авторизация: `Authorization: tma <initData>` из `Telegram.WebApp.initData`. Сервер проверяет подпись токеном бота.

| Метод фронтенда | Запрос | Ответ |
| --- | --- | --- |
| `getMe()` | `GET /api/me` | `User` |
| `setInterests(list)` | `PUT /api/me/interests` | `string[]` |
| `getHome()` | `GET /api/home` | `{ upcoming, featured, services, newEvents, forYou }` |
| `getCatalog({ query, type })` | `GET /api/catalog?q=&type=course\|event\|club` | `{ courses, events, clubs }` |
| `getActivity(id)` | `GET /api/activities/:id` | `Activity` |
| `getClub(id)` | `GET /api/clubs/:id` | `Club` с `nextEvent` |
| `register(id)` | `POST /api/activities/:id/registrations` | `Registration`, повтор возвращает ту же запись |
| `cancelRegistration(id)` | `DELETE /api/activities/:id/registrations/me` | `{ ok: true }` |
| `getSchedule()` | `GET /api/me/schedule` | `Activity[]` с записью пользователя |
| `checkIn({ activityId, code })` | `POST /api/checkins` с `{ sessionId, code }` или `{ qrPayload }` | `Attendance` |
| `listAttendances()` | `GET /api/me/attendances` | `Attendance[]` |
| `getSuggestions()` | `GET /api/me/suggestions` | `Club[]` по интересам |
| `getCalendar({ from, to })` | `GET /api/me/calendar?from=&to=` (даты `YYYY-MM-DD`) | `{ items: CalendarItem[], deadlines: Deadline[], next: Activity \| null }` |
| `getStats({ period })` | `GET /api/me/stats?period=month\|semester\|all` | `Stats` |
| `getRecommendations({ limit })` | `GET /api/me/recommendations?limit=` | `Recommendation[]` |
| `sendRecommendationFeedback(id, action)` | `POST /api/me/recommendations/:activityId/feedback` с `{ action: 'not_interested' \| 'undo' }` | `{ ok: true }` |
| `getSimilar(id)` | `GET /api/activities/:id/similar` | `Activity[]` |

`getCatalog` теперь принимает `category` вместо `type`: `GET /api/catalog?q=&category=course|hackathon|internship|meetup|club` → `{ categories, counts, sections: [{ id, title, items }], teamFinder }`. `getHome` вместо `forYou` отдаёт `recommendations`.

Ошибки: `{ "code": "...", "message": "текст для пользователя" }`. Коды в моках: `NOT_FOUND`, `NOT_REGISTERED`, `WRONG_CODE`, `EXTERNAL`.

```ts
type User = { id: string; firstName: string; lastName: string; role: string; interests: string[] };

type Session = {
  id: string; label?: string;          // «Занятие 1»
  startsAt: string; endsAt: string;
  building: string;                    // «Корпус Б» или «У организатора»
  room: string | null;                 // актуальная аудитория
  previousRoom: string | null;         // если перенесли — для плашки «Изменилась аудитория»
};

type Activity = {
  id: string; type: 'course' | 'event';
  kind: 'course' | 'hackathon' | 'internship' | 'meetup';   // категория каталога
  deadline?: string;                                // дедлайн заявки, отдельно от начала
  teamSize?: string; format?: string; startLabel?: string;   // хакатоны и стажировки
  popularity?: number;                              // 0..1, для рекомендаций
  title: string; description: string;
  level: string; topic: string; audience: string;   // «Начальный», «Дизайн», «Начальный уровень»
  eyebrow: string;                                  // «Курс / Первое занятие»
  series: string; number: string;                   // «ITAM COURSES», «01» на обложке
  art: 'arc' | 'rosette' | 'squares'; color: 'orange' | 'lavender' | 'mint' | 'beige';
  organizer: string; external?: boolean; externalUrl?: string | null;
  clubId?: string;
  session: Session | null;           // у стажировок занятия нет, только дедлайн
  viewer: { registration: Registration | null; attendance: Attendance | null };
};

type Club = {
  id: string; title: string; eyebrow: string; summary: string; about: string;
  chatLabel: string; chatUrl: string; topic: string; art: string; color: string;
  nextEvent?: Activity | null;
};

type Service = { id: string; title: string; icon: 'chat' | 'peaks' | 'book'; url?: string; route?: string };
type Registration = { id: string; activityId: string; status: 'confirmed'; createdAt: string };
type Attendance = {
  id: string; activityId: string; sessionId: string;
  title: string; art: string; color: string;         // снимок для списка в профиле
  startsAt: string; building: string; room: string | null;
  checkedInAt: string;
};

type CalendarItem = {
  id: string; activityId: string | null;   // null — запись из истории посещений
  title: string; kind: string; color: string;
  startsAt: string; endsAt: string; building: string; room: string | null; previousRoom: string | null;
  mine: boolean;                           // false — афиша ITAM
  status: 'registered' | 'attended' | 'missed' | null;
};
type Deadline = { id: string; activityId: string; title: string; kind: string; date: string; mine: boolean };

type Stats = {
  period: string; from: string; to: string;
  visits: number; hours: number; planned: number; streakWeeks: number;
  byTopic: { topic: string; count: number }[]; byKind: { id: string; title: string; count: number }[];
  heatmap: { from: string; weeks: number; days: Record<string, number> };
  goal: { target: number; done: number };
  achievements: { id: string; title: string; done: boolean }[];
  isDemo: boolean;
};

type Recommendation = {
  activity: Activity; score: number;
  reasons: { type: 'interest' | 'history' | 'deadline' | 'soon' | 'popular'; weight: number; text: string }[];  // первая — главная
};
```

### Правила, взятые из спецификаций `first_back`

- Стажировки и их дедлайны в расписание не попадают (`specs/calendar.md`). Дедлайн и начало события показываются раздельно.
- Посещением считается только отметка. Запись без отметки не увеличивает число посещений (`specs/analytics.md`). Статистика на демо-данных помечена «демо».
- Рекомендации — простое правило без ML (`specs/recommendations.md`): интересы ×3, похожее на посещённое ×2, близкий дедлайн, «уже на этой неделе», популярность, минус темы скрытых карточек. Каталог доступен независимо от подборки.

### Что решить вместе с бэкендом

- Чекин в `specs/checkin.md` ветки `first_back` заморожен, а в макете он есть (экраны 04 и 05). Нужно согласовать формат QR (в демо `itam-checkin:<activityId>:<code>`), окно отметки и роль организатора.
- Перенос аудитории: откуда приходит `previousRoom` и нужно ли уведомление в боте.
- Обложки: оставить генерируемую графику по `art` и `color` или отдавать картинки.
- Подтверждённые ссылки: чаты клубов и страницы внешних событий и стажировок. Пока чаты ведут в ITAM.Bot, а у внешних карточек переход отключён. TeamFinder ведёт в `t.me/teamfinder_hack_bot` (из материалов ветки `amir-locals`).
- Цель месяца (сейчас 4 посещения) и период «Семестр» (с 1 сентября) — константы демо.
- Хакатоны, стажировки, история посещений и организаторы в моках демонстрационные.
