# HTTP API ITAM.Bot

Действующий контракт `first_back` после рефакторинга и подключения справочника институтов. [Архитектура backend](ARCHITECTURE.md)

## GET /health

Проверяет готовность API обслуживать запросы к PostgreSQL. Параметры, тело запроса и авторизация отсутствуют. Лимит времени на проверку PostgreSQL — 1 секунда.

Ответы содержат заголовки `Content-Type: application/json` и `Cache-Control: no-store`.

| HTTP | Тело ответа | Условие |
|---|---|---|
| `200 OK` | `{"status":"ok"}` | PostgreSQL отвечает на ping. |
| `503 Service Unavailable` | `{"status":"unavailable"}` | Проверка PostgreSQL завершилась ошибкой или истекло время ожидания. |

## Статус продуктового контракта

Таблицы каталога, личных действий, главной и календаря описывают зарегистрированные маршруты. Frontend по обычному адресу использует моки. В режиме `?api=http` он дополняет их данными парсеров из публичного `GET /api/catalog?scope=external` без авторизации. Планы хранятся локально. Режим `?api=server` подключает каталог, карточки, профиль, интересы, запись, планы, расписание, главную, обратную связь по рекомендациям, онбординг, справочник институтов, редактирование данных об учёбе и личную статистику Wrapped. Доступ к своим данным требует проверенной сервером Telegram `initData`. [Инструкция подключения](../README.md#подключение-telegram-на-frontend) · [Задачи фронтенда](plans/frontend-integration.md#задачи-frontend-разработчика)

Предложения по расширению помечены отдельно. [Открытые решения](plans/api-sync.md#вопросы-к-команде) · [Схема PostgreSQL](DATABASE.md)

## Общие правила

- JSON в camelCase, UTF-8. Для JSON-тела требуется `Content-Type: application/json`. Если тело отсутствует, клиент отправляет запрос без тела. В примерах и схемах отсутствующее значение обозначено `null`, пустые коллекции — `[]`. Любое поле схемы без `?` присутствует. Корневые ответы приведены в таблицах.
- ID передаются строками. ID активностей, курсов, клубов и занятий — стабильные slug для ссылок (например, `design-practice`), ID регистрации — непрозрачная строка UUID, ID пользователя — строковое представление Telegram ID. Клиент не извлекает смысл из ID. Параметры `activityId`, `courseId` и `clubId` — slug длиной 1–100, строчные латинские буквы, цифры и одиночные дефисы-разделители.
- Моменты — RFC 3339 с явным смещением, сервер обычно отдаёт UTC с `Z`. Моки используют `+03:00` для расписания и `Z` для действий. Календарные даты `YYYY-MM-DD` интерпретируются в `Europe/Moscow`, как в текущем клиенте. `deadline` — момент закрытия заявки, `startsAt` и `endsAt` — время проведения, `startLabel` — справочный текст. Например, `2026-12-12T19:00:00+03:00` и `2026-12-12T16:00:00Z` обозначают один момент.
- Знак **Г** в таблицах означает гостевой доступ с опциональной авторизацией. Без заголовка запрос анонимный и `viewer` пустой по смыслу. При переданном заголовке его валидируют, при ошибке возвращают `401`. **Т** означает обязательную авторизацию Telegram.
- Передавайте исходную строку `Telegram.WebApp.initData` по HTTPS в заголовке `Authorization: tma <initData>`. Сервер проверяет HMAC с токеном бота из окружения и определяет личность по подписанному полю `user`. Срок действия составляет 24 часа от `auth_date`. Допустимое опережение серверного времени составляет 60 секунд. При `AUTH_EXPIRED` предложите заново открыть Mini App. Первый вызов `GET /api/me` выполняет вход. Тот же заголовок нужен для каждого персонального запроса. Ответы на авторизованные запросы и ошибки авторизации содержат `Cache-Control: private, no-store`.
- Ошибка продукта содержит стабильный `code` для ветвления и `message` для интерфейса. Клиент отображает `401` как проблему входа, `404` как отсутствие карточки и `503` как повод повторить запрос. Пользовательские ID в теле и query для персональных операций отсутствуют.

```json
{"code":"REGISTRATION_CLOSED","message":"Приём заявок закрыт"}
```

| HTTP | Общий код | Когда применяется |
|---|---|---|
| 400 | `INVALID_ARGUMENT` | Некорректный параметр пути, query или JSON, отсутствующее обязательное поле либо неподдерживаемое значение. |
| 401 | `AUTH_REQUIRED`, `AUTH_INVALID`, `AUTH_EXPIRED` | Для **Т** отсутствует заголовок или для **Г**/**Т** переданы недействительные либо просроченные данные. |
| 415 | `UNSUPPORTED_MEDIA_TYPE` | Маршрут принимает JSON, клиент прислал тело с другим типом. |
| 500 | `INTERNAL` | Неожиданная ошибка обработки. |
| 503 | `UNAVAILABLE` | PostgreSQL временно недоступен при выполнении запроса. |

Коды `500` и `503` применимы ко всем продуктовым маршрутам при соответствующем сбое. В таблицах перечислены остальные ошибки для каждого маршрута. `404 NOT_FOUND` для ресурса означает отсутствие доступной карточки.

## Формы JSON

Ниже структурные схемы для JSON-запросов и ответов. `Instant` и `LocalDate` — строки в форматах выше, `Id` — строка.

```ts
type Instant = string;
type LocalDate = string;
type Id = string;
type Kind = 'course' | 'hackathon' | 'internship' | 'meetup';
type CategoryId = Kind | 'club';
type CalendarKind = Exclude<Kind, 'internship'>;
type Art = 'arc' | 'rosette' | 'squares';
type Color = 'orange' | 'lavender' | 'mint' | 'beige';

type Session = {
  checkedInAt?: Instant;
  id: Id; label: string | null;
  startsAt: Instant; endsAt: Instant;
  building: string | null; room: string | null; previousRoom: string | null;
};
type Registration = {
  id: Id; activityId: Id; status: 'confirmed'; createdAt: Instant;
};
type SavedActivity = { activityId: Id; savedAt: Instant };
type CourseLessonRegistration = Registration & { via: 'course'; courseId: Id };
type Viewer = { attendance?: { sessionId: Id; checkedInAt: Instant }; registration: Registration | CourseLessonRegistration | null; saved: boolean; planned: boolean };
type Scope = 'misis' | 'external';
type Origin = { scope: Scope; name: string };
type CourseRef = { id: Id; title: string };
type TeamFinder = { title: string; description: string; url: string };
type Activity = {
  id: Id; type: 'course' | 'event'; kind: Kind;
  title: string; description: string; level: string | null;
  topic: string | null; audience: string | null; tags: string[];
  eyebrow: string; series: string; number: string;
  art: Art; color: Color; organizer: string; origin: Origin; external: boolean;
  externalUrl: string | null; sourceName: string | null; clubId: Id | null;
  courseId: Id | null; lessonNumber: number | null; course: CourseRef | null;
  deadlineOn?: string; startsOn?: string; // YYYY-MM-DD
  deadline: Instant | null; teamSize: string | null; format: string | null;
  startLabel: string | null; seatsLeft: number | null;
  registrationState: 'open' | 'closed' | 'full' | 'external' | 'disabled';
  session: Session | null; viewer: Viewer; isDemo: boolean;
};
type ActivityDetail = Activity & { sessions: Session[]; teamFinder: TeamFinder | null; guestPass: boolean };
type Club = {
  id: Id; title: string; eyebrow: string; summary: string; about: string;
  chatLabel: string | null; chatUrl: string | null; topic: string | null;
  art: Art; color: Color; tags: string[]; isDemo: boolean;
};
type ClubDetail = Club & { nextEvent: Activity | null };
type CourseSummary = CourseRef & {
  art: Art; color: Color; topic: string | null; level: string | null; isDemo: boolean;
  enrollmentOpen: boolean; enrolled: boolean; nextLesson: Activity | null;
};
type MyCourse = CourseSummary & {
  progress: { done: number; total: number; attended: null };
  openHomework: number;
};
type PastLesson = { title: string; startsAt: Instant; past: true; attended: null };
type CourseDetail = CourseSummary & {
  about: string; tags: string[]; format: string | null;
  semester: string | null; platformUrl: string | null;
  lessons: Activity[]; pastLessons: PastLesson[]; homeworks: Homework[];
  progress: { done: number; total: number; attended: null };
};
type Wins = {
  sourceUrl: string; prizeResults: number; since: number;
  latest: { event: string; track: string; team: string; place: number }[];
};
type Service = {
  id: Id; title: string; icon: 'cap' | 'users' | 'book';
  url: string | null; route: '#/catalog/club' | null;
};
type Institute = { id: string; short: string; title: string };
type User = {
  id: Id; firstName: string; lastName: string; role: string; interests: string[];
  fromMisis: boolean; university: string; institute: Institute | null; group: string;
  onboarded: boolean; onboardingStep: 'welcome' | 'interests' | 'done';
};
type Category = { id: CategoryId; title: string; short: string };
type Catalog = {
  categories: Category[]; counts: Record<CategoryId, number>;
  sections: ({ id: 'club'; title: string; items: Club[] }
           | { id: 'course'; title: string; items: CourseSummary[] }
           | { id: Exclude<Kind, 'course'>; title: string; items: Activity[] })[];
  teamFinder: TeamFinder | null; wins: Wins | null; fromMisis: boolean;
};
type Recommendation = {
  activity: Activity; score: number;
  reasons: { type: 'interest' | 'history' | 'popular' | 'deadline' | 'soon' | 'explore'; weight: number; text: string }[];
};
type Home = {
  upcoming: Activity | null; featured: Activity | null; services: Service[];
  highlights: Activity[]; highlight: Activity | null;
  newEvents: Activity[]; recommendations: Recommendation[];
  hasPreferences: boolean; campus: string; homework: Homework[];
};
type CalendarItem = {
  id: Id; activityId: Id; title: string; kind: CalendarKind; color: Color;
  startsAt: Instant; endsAt: Instant; building: string | null;
  room: string | null; previousRoom: string | null;
  mine: boolean; saved: boolean; external: boolean; status: 'attended' | 'registered' | 'planned' | null;
};
type Deadline = {
  id: Id; activityId: Id | null; href: string; title: string; kind: CalendarKind | 'homework';
  date: Instant; mine: boolean;
};
type Calendar = { items: CalendarItem[]; deadlines: Deadline[]; next: Activity | null };
type Wrapped = {
  period: 'month' | 'semester' | 'all'; from: LocalDate; to: LocalDate;
  registrations: number; courses: number; saves: number; visits: number; activeDays: number;
  topTopic: string | null;
  byTopic: { topic: string; count: number }[];
  byKind: { id: 'course' | 'hackathon' | 'internship' | 'meetup'; title: string; count: number }[];
  interests: string[];
  heatmap: { from: LocalDate; weeks: number; days: Record<LocalDate, number> };
  demoContent: boolean; isDemo: false;
};
```

`Activity.type` вычисляется из `kind` для совместимости с UI. `session` — ближайшее занятие, которое ещё не закончилось, или последнее известное занятие для прошедшей карточки, или `null`. При одинаковом времени порядок задаёт ID. `sessions` отсортирован по `startsAt`, затем ID. У `Home.upcoming` и `Calendar.next` в `session` помещается именно ближайшее незавершённое занятие выбранной личной записи. У `Home.featured` всегда есть незавершённое занятие. `ClubDetail.nextEvent` — ближайшая незавершённая встреча клуба, при её отсутствии — `null`. Дата, место, ссылка и прежняя аудитория могут быть неизвестны. `number` остаётся строкой, включая ведущий ноль. `role` — текст для экрана профиля, например «Участник ITAM».

У внешней стажировки и хакатона `deadlineOn` и `startsOn` передают соответственно последний день подачи заявки и день начала без времени. Клиент отображает дату без часов. Для одного поля приходит только одна точность. При отсутствии точного срока `deadline` равен null. Дата начала без времени не создаёт сессию. Техническое окно видимости `expiresAt` остаётся внутри импорта. Если срок не известен, показываем «Срок подачи не указан». После закрытия или истечения карточка исчезает из выдачи, детали и добавление в планы возвращают 404. Связь с существующим планом остаётся в БД. [Контракт файлов](../event-parser/INTEGRATION.md)

У гостя `viewer` равен `{"registration":null,"saved":false,"planned":false}`. `saved` и `planned` отражают одно состояние. После отметки выбранной сессии появляется `viewer.attendance`. У каждой посещённой сессии в `sessions[]` заполнено `checkedInAt` только для текущего пользователя. Актуальное место и прежняя аудитория читаются из занятия. У демо-контента `isDemo: true`. Видимую маркировку карточек ещё предстоит добавить. При подготовке опубликованных данных проверяйте адреса `externalUrl`, `chatUrl` и переходов к сервисам. Для пустых ссылок и `teamFinder: null` клиенту нужно состояние недоступного перехода.

## Первый срез. Каталог и карточки

Все пять маршрутов в таблице реализованы. Запрос без `Authorization` считается гостевым. Если заголовок передан, сервер проверяет его по общим правилам. `registrationState` и `seatsLeft` отражают общую доступность прямой записи. При проверенной авторизации `viewer` содержит личную запись и сохранение, в том числе во вложенных карточках каталога, курсов, клубов и «Похожего». `teamFinder` остаётся `null` до подтверждения ссылки. Выдача работает без пагинации.

Секция `course` возвращает опубликованные `CourseSummary` с ID из `courses`. Счётчик считает курсы. Курсы доступны в областях «Все» и «В МИСИС», включая курсы без расписания. Поиск проверяет поля курса и видимые в каталоге связанные уроки. Уроки остаются доступны по прямым ссылкам `/api/activities/{activityId}`. Остальные активности группируются по `kind`. `wins` равен `null`, пока нет подтверждённых данных, и клиент скрывает блок результатов. У каждой активности `origin.scope` равен `external` при `external: true` и `misis` в остальных случаях. `origin.name` берётся из `organizer`. Клубы относятся к `misis`. Для урока опубликованного курса того же набора данных заполнены `courseId`, `lessonNumber` и `course`. У остальных активностей эти поля равны `null`.

| Метод и URL | Авторизация | Параметры и JSON запроса | Успех, JSON ответа | Ошибки |
|---|---|---|---|---|
| `GET /api/catalog` | Г | Query `q` — строка до 120 символов, по умолчанию пустая. `category` — `CategoryId`, отсутствующая или пустая означает все. `scope` — `misis` или `external`, отсутствующий или пустой означает все. Повтор любого из трёх параметров даёт `400`. Без тела. | `200 Catalog` | `400 INVALID_ARGUMENT`, `401` |
| `GET /api/activities/{activityId}` | Г | Путь `activityId`. Без query и тела. | `200 ActivityDetail` | `400 INVALID_ARGUMENT`, `401`, `404 NOT_FOUND` |
| `GET /api/courses/{courseId}` | Г | Путь `courseId`. Без query и тела. | `200 CourseDetail` | `400 INVALID_ARGUMENT`, `401`, `404 NOT_FOUND` |
| `GET /api/clubs/{clubId}` | Г | Путь `clubId`. Без query и тела. | `200 ClubDetail` | `400 INVALID_ARGUMENT`, `401`, `404 NOT_FOUND` |
| `GET /api/activities/{activityId}/similar` | Г | Путь `activityId`, query `limit` — целое 1–12, по умолчанию 3. Без тела. | `200 Activity[]` | `400 INVALID_ARGUMENT`, `401`, `404 NOT_FOUND` |

Секции идут в порядке `course`, `hackathon`, `internship`, `meetup`, `club`. `counts` содержит все пять ключей, учитывает `q` и `scope` и отражает объём категорий до применения фильтра `category`. Пустые секции пропускаются. Поиск без совпадений даёт `200` и пустой `sections`. Поиск нормализует регистр и «ё/е». Каждое слово запроса должно встретиться как подстрока в одном из полей поиска. Моковая обработка суффиксов отсутствует. Активности отсортированы по расписанию или дедлайну, карточки без даты идут в конце, при равенстве порядок задаёт ID. Курсы и клубы упорядочены по названию и ID.

Прошедшие активности скрываются из выдачи, если все занятия завершились или у карточки без занятий истёк дедлайн. Активности без дат остаются допустимыми. Прямые ссылки на опубликованные карточки продолжают работать, включая встречи, скрытые из каталога и доступные из клуба. «Похожее» ранжируется по числу общих уникальных меток (тема входит в набор вместе с тегами), затем в порядке каталога. Из кандидатов исключаются сама карточка, скрытые и прошедшие активности. `200 []` означает отсутствие похожих у доступной карточки. Клуб выбирает ближайшую незавершённую опубликованную активность типа `meetup`, включая скрытые встречи. Действующим считается занятие с `endsAt > now`. При отсутствии действующих занятий деталь использует занятие с максимальным `startsAt`, при равенстве — с меньшим ID.

Карточка опубликованного курса включает опубликованные уроки того же набора данных по возрастанию `lessonNumber`, в том числе прошедшие уроки. `nextLesson` выбирается по ближайшему незавершённому занятию, при равенстве времени порядок задаёт ID активности. Для урока с расписанием, у которого все занятия закончились, `pastLessons` содержит одну строку с началом последнего занятия. История упорядочена по дате от ранней к поздней. `progress.done` считает такие уроки, `progress.total` — все опубликованные уроки курса, включая уроки без расписания. `progress.attended` считает уроки хотя бы с одной отметкой. В истории такого урока `attended: true`. Без отметок оба значения остаются `null`. Курс без доступных уроков возвращает `lessons: []`, `pastLessons: []` и `nextLesson: null`. `homeworks` содержит задания по возрастанию срока, затем задания без срока. `enrollmentOpen` соответствует настройке курса, `enrolled` показывает запись текущего пользователя и равен `false` у гостя. `platformUrl` заполняется при подтверждённом адресе.

`Catalog.fromMisis` отражает данные текущего профиля. Для гостя и аккаунта без строки в БД возвращается `true`, как начальное значение формы. Поле не влияет на выдачу или права доступа. `ActivityDetail.guestPass` равно `true`, если текущий пользователь указал другой вуз, а выбранное незавершённое занятие внутренней активности явно помечено в каталоге как требующее гостевого пропуска. У гостя, у внешней активности и при неизвестном требовании поле равно `false`. `true` означает требование площадки. API не оформляет пропуск.

## Профиль и личные действия

Первый персональный запрос, который создаёт профиль, сохраняет данные проверенного Telegram-аккаунта. Новый профиль получает `interests: []`, `fromMisis: true`, `university: ""`, `institute: null`, `group: ""`, `onboarded: false` и `onboardingStep: "welcome"`. Миграция `00008` сохраняет этап, интересы и вуз прежних профилей.

Актуальный frontend открывает интересы на шаге `welcome` и место учёбы на шаге `interests`. При переходе на второй экран сервер сохраняет темы вместе с шагом. «Пропустить» на первом экране тоже открывает второй. «Заполню позже» завершает сценарий с уже сохранённым выбором. Если пользователь открыл Mini App по диплинку, исходная карточка открывается после завершения или пропуска. §5.3 общей спецификации описывает прежний порядок «приветствие → интересы». [План среза](plans/education-onboarding.md)

| Метод и URL | Авторизация | Параметры и JSON запроса | Успех, JSON ответа | Ошибки |
|---|---|---|---|---|
| `GET /api/me` | Т | Без параметров и тела. | `200 User`; профиль создаётся или обновляет имя идемпотентно при валидном входе. | `401` |
| `GET /api/interest-options` | Г | Без параметров и тела. | `200 string[]` — 13 тем в порядке справочника PostgreSQL, включая «Алгоритмы», «Безопасность» и «Робототехника». | `401` |
| `GET /api/institutes` | Г | Без параметров и тела. | `200 Institute[]` с шестью записями PostgreSQL в порядке frontend. | `401` при неверном заголовке, `503 UNAVAILABLE` при недоступности базы. |
| `PUT /api/me/interests` | Т | Без параметров. JSON `{"interests":["Дизайн","Figma"]}`; до 20 значений из справочника, повторы схлопываются. `{"interests":[]}` очищает выбор. | `200 string[]` — сохранённый выбор в порядке справочника. | `400 INVALID_ARGUMENT`, `401`, `415 UNSUPPORTED_MEDIA_TYPE` |
| `PUT /api/me/onboarding/step` | Т | JSON `{"step":"interests","interests":["Go"]}`. Поле `interests` необязательно. | `200 User`. Переводит профиль на экран места учёбы и атомарно заменяет темы, если передан массив. После завершения возвращает актуальный профиль. | `400 INVALID_ARGUMENT`, `401`, `415 UNSUPPORTED_MEDIA_TYPE` |
| `PUT /api/me/onboarding` | Т | JSON `{"interests":["Go"],"fromMisis":true,"institute":"ikn","group":"БИВТ-25-4-8"}` или `{"skip":true}`. | `200 User`. Завершение сохраняет введённые данные, пропуск сохраняет ранее записанные данные. Оба варианта переводят профиль в `done`. Повтор возвращает актуальный профиль. | `400 INVALID_ARGUMENT`, `401`, `415 UNSUPPORTED_MEDIA_TYPE` |
| `PUT /api/me/education` | Т | JSON `{"fromMisis":false,"university":"МФТИ"}` или `{"fromMisis":true,"institute":"ikn","group":"БИВТ-25-4-8"}`. | `200 User` с обновлёнными данными об учёбе. | `400 INVALID_ARGUMENT`, `401`, `415 UNSUPPORTED_MEDIA_TYPE` |
| `POST /api/activities/{activityId}/registrations` | Т | Путь `activityId`. Без query и тела. | `201 Registration` при создании, `200 Registration` с тем же ID и временем при повторе действующей записи. | `400 INVALID_ARGUMENT`, `401`, `404 NOT_FOUND`, `409 EXTERNAL`, `409 REGISTRATION_CLOSED`, `409 REGISTRATION_FULL`, `409 REGISTRATION_DISABLED` |
| `DELETE /api/activities/{activityId}/registrations/me` | Т | Путь `activityId`. Без query и тела. | `200 {"ok":true}` для отмены или повторного запроса, пока активность доступна. | `400 INVALID_ARGUMENT`, `401`, `404 NOT_FOUND` |
| `PUT /api/activities/{activityId}/saved/me` | Т | Путь `activityId`. Без query и тела. | `201 SavedActivity` впервые, `200 SavedActivity` с тем же временем при повторе. | `400 INVALID_ARGUMENT`, `401`, `404 NOT_FOUND` |
| `DELETE /api/activities/{activityId}/saved/me` | Т | Путь `activityId`. Без query и тела. | `200 {"ok":true}` при удалении либо отсутствии сохранения у доступной активности. | `400 INVALID_ARGUMENT`, `401`, `404 NOT_FOUND` |
| `POST /api/courses/{courseId}/enrollment` | Т | Путь `courseId`. Без query и тела. | `200 {"courseId":"frontend","enrolled":true}` при записи и при повторе. | `400 INVALID_ARGUMENT`, `401`, `404 NOT_FOUND`, `409 CLOSED` |
| `DELETE /api/courses/{courseId}/enrollment` | Т | Путь `courseId`. Без query и тела. | `200 {"courseId":"frontend","enrolled":false}` при выходе и при повторе для доступного курса. | `400 INVALID_ARGUMENT`, `401`, `404 NOT_FOUND` |
| `GET /api/me/courses` | Т | Без query и тела. | `200 MyCourse[]`, опубликованные курсы пользователя по названию и ID. | `400 INVALID_ARGUMENT`, `401` |

Для завершения `interests` содержит 0–20 меток по правилам `PUT /api/me/interests`. Запрос пропуска содержит только `skip: true` и допустим на любом шаге. Прежние запросы перехода без массива и завершения с пустым массивом поддерживаются. `onboarded` вычисляется из шага `done`.

Для выбора места учёбы обязателен JSON boolean `fromMisis`. Для внешнего студента `university` — необязательная строка длиной до 120 символов после обрезки пробелов, а поля МИСИС очищаются. Для студента МИСИС название внешнего вуза очищается. `institute` в запросе принимает ID из справочника, а в ответе содержит объект `Institute` или `null`. `group` в ответе всегда строка. Группа приводится к верхнему регистру, крайние пробелы удаляются, а последовательности пробелов, дефисов, тире и подчёркиваний заменяются одним дефисом. Формат группы — 2–6 русских букв, 2 цифры года и один или два номера по 1–3 цифры, как в расписании МИСИС: `БИВТ-25-4-8`, `БПМ-26-6-4`, `МПМ-26-1`.

Для студента МИСИС пропущенные поля `institute` и `group` или значения `null` сохраняют прежнее значение, а пустая строка очищает поле. Неизвестный ID института и неверная группа дают `400 INVALID_ARGUMENT`. Учебные данные заявлены пользователем и не дают дополнительных прав. `role` — подпись для интерфейса. Запросы на изменение данных об учёбе и онбординга отклоняют неизвестные поля, параметры URL и тело больше 8 КиБ.

Прямая запись относится к самостоятельной активности целиком и включает все её занятия. Для новой записи нужны внутренняя опубликованная активность с включённой записью, хотя бы одно занятие с `startsAt > now`, незакрытый дедлайн при его наличии и свободное место, если задана вместимость. При исчерпанном лимите сервер возвращает `409 REGISTRATION_FULL`; при `now >= deadline` либо отсутствии будущего занятия — `409 REGISTRATION_CLOSED`; для внешней активности — `409 EXTERNAL`; для внутренней с выключенной записью или связанного урока курса — `409 REGISTRATION_DISABLED`. Для повтора действующей записи проверяется доступность карточки, затем возвращается существующее подтверждение, даже если набор уже закрыт. Отмена относится к текущему пользователю, освобождает место и оставляет сохранение в планах. После отмены новая успешная запись получает новый ID. Одобрение заявок отложено. `seatsLeft` — вычисляемый остаток мест для прямой записи, `null` при отсутствии лимита и для связанных уроков или внешних активностей. Действие сохранения доступно на опубликованной активности, включая внешнюю, и не оформляет заявку у организатора. Сохранённая стажировка остаётся сохранённой на карточке, календарь её исключает.

Для новой записи на курс проверяются публикация и `enrollmentOpen`. При закрытом наборе новый запрос получает `409 CLOSED`; ранее записанному пользователю повтор возвращает `200`. Лимит и дедлайн набора курса требуют отдельных правил. На каждом опубликованном связанном уроке того же набора данных `viewer.registration` содержит общий UUID записи на курс, её время создания, ID текущего урока в `activityId`, `via: 'course'` и `courseId`. `registrationState: 'disabled'` у такого урока обозначает недоступность прямой записи. Выход из курса убирает эту проекцию из уроков и сохраняет их отдельные планы. В «Моих курсах» прогресс и ближайший урок рассчитываются по тому же расписанию, что в карточке курса. `openHomework` считает открытые задания курса.

```json
{"id":"f1915aa0-fd12-44cd-a3ea-a614b2238306","activityId":"go-meetup","status":"confirmed","createdAt":"2026-12-11T13:00:00Z"}
```

```json
{"activityId":"go-meetup","savedAt":"2026-12-11T13:05:00Z"}
```

## Главная и рекомендации

В HTTP-режиме главная загружается через `GET /api/home`. После скрытия или возврата карточки frontend обновляет подборку через `GET /api/me/recommendations`.

| Метод и URL | Авторизация | Параметры и JSON запроса | Успех, JSON ответа | Ошибки |
|---|---|---|---|---|
| `GET /api/home` | Г | Без параметров и тела. | `200 Home`. У гостя `upcoming: null`, `hasPreferences: false`, `recommendations: []`. | `400 INVALID_ARGUMENT`, `401`, `503 UNAVAILABLE` |
| `GET /api/me/recommendations` | Т | Query `limit` — целое 1–20, по умолчанию 6. Самостоятельный маршрут для отдельной загрузки подборки. Без тела. | `200 Recommendation[]` | `400 INVALID_ARGUMENT`, `401`, `503 UNAVAILABLE` |
| `POST /api/me/recommendations/{activityId}/feedback` | Т | Путь `activityId`. JSON `{"action":"not_interested"}` или `{"action":"undo"}`. | `200 {"ok":true}`; оба действия повторяемы. | `400 INVALID_ARGUMENT`, `401`, `404 NOT_FOUND`, `415 UNSUPPORTED_MEDIA_TYPE`, `503 UNAVAILABLE` |

`highlights` — блок «Скоро»: до 3 крупных событий внутри вуза (хакатоны и `featured`), которые начинаются в ближайшие 30 дней и ещё не закончились; внешние не попадают. Хакатон с дедлайном заявок в ближайшие 3 дня идёт первым, остальные — по началу. `highlight` — первый элемент или `null`; эти события не повторяются в `newEvents`. У `Activity` есть `cover` (путь к обложке или `null`) и `featured`. Клиент выводит один слайд на всю ширину и показывает управление только при нескольких событиях. Для оформления курсов и клубов он сопоставляет их `id` с локальными изображениями в `frontend/assets/catalog/`. Дополнительные запросы к API для изображений не нужны.

Главная возвращает `upcoming` по тому же правилу, что `Calendar.next`, включая прямую регистрацию и запись на курс. Сохранения сами по себе не влияют на `upcoming`. В `featured` выбирается ближайшая видимая внутренняя активность типа `course` с незавершённым занятием. `newEvents` содержит до четырёх видимых мероприятий с незавершённым занятием по времени начала и ID активности. При отсутствии подходящего контента `upcoming` и `featured` равны `null`, а коллекции остаются массивами.

`hasPreferences` отражает наличие выбора в общем справочнике интересов и навыков. Для авторизованного пользователя без выбора главная возвращает до шести актуальных карточек по срокам. Подходящие карточки идут первыми, остальные дополняют подборку по срокам и популярности. Пустой массив возвращается, только если в каталоге нет актуальных карточек. Оба маршрута используют одну подборку. `homework` содержит до двух ближайших открытых заданий студента. У гостя список пуст.

Подборка исключает скрытые в каталоге и снятые с публикации карточки, завершившиеся активности, закрытые дедлайны, активности без занятия и дедлайна, а также действующие записи пользователя. Отмена активности представлена снятием публикации. Скрытие пользователем действует до `undo` и применяется только в его подборке.

Оценка складывается из весов причин. Правило реализовано в `backend/internal/service/recommendations.go`.

- **interest.** Интерес сопоставляется с темой и тегами карточки через словарь `interest_tags` после нормализации регистра и «ё». Подпись интереса совпадает сама с собой с весом 1. Лучшее совпадение интереса даёт `3 × вес`. Второй и следующие совпавшие интересы дают половину. Текст: «Вы выбрали интерес «Go»» при весе 1, «Близко к интересу «ML»» при меньшем.
- **history.** Записи (1.5), записи на курс (1.5) и планы (0.75) с общим тегом или темой. Вес действия убывает вдвое каждые 60 дней, сумма ограничена 2. Действие с самой карточкой не учитывается. Текст называет самое весомое действие: «Вы записывались на «…»», «Вы записаны на курс «…»», «Похоже на сохранённое «…»». Запись не считается посещением.
- **deadline** и **soon.** Дедлайн в ближайшие семь суток добавляет 1.2 балла, начало занятия в этот период — 0.6.
- **Популярность.** До 0.5 балла пропорционально числу записей относительно самой популярной карточки. При пяти записях и больше появляется причина `popular` «Популярно у участников ITAM».
- **Скрытые темы.** Каждая скрытая карточка с той же темой вычитает 1.5 балла. Карточки с оценкой не выше нуля не показываются.
- **Без причин.** Новичок без интересов и истории видит «Открыт приём заявок», «Предстоящее занятие» или «Занятие уже идёт» с весом 0.1. У пользователя с интересами или историей такая карточка получает причину `explore` «Новое направление для вас».

Карточки с причинами `interest` или `history` считаются подходящими и идут первыми по убыванию оценки, затем по порядку каталога (дата и ID). Третья и следующие карточки одной темы перемещаются за остальные подходящие. Затем идут прочие карточки по тем же правилам сортировки. Если подходящие заполняют всю подборку, `limit` не меньше 4 и есть прочие карточки, последнее место занимает лучшая из прочих. Причины отсортированы по убыванию веса.

В `services` доступны «Менторы» (`#/mentors`) и «Клубы» (`#/catalog/club`). Оба перехода внутренние, поле url равно null.

- `GET /api/mentors/program` возвращает описание программы, направления, цели заявки `goals`, шаги и isDemo.
- `GET /api/mentors?direction=Backend&q=Go` возвращает массив профилей. Оба фильтра необязательны. При отсутствии совпадений возвращается пустой массив.
- `GET /api/mentors/{id}` возвращает профиль с темами и форматом встреч или 404 NOT_FOUND.

Публичный справочник использует пять вымышленных профилей из прототипа с isDemo=true.

## Задания

`GET /api/homeworks/{id}` возвращает задание опубликованного курса. У гостя и студента без записи `submission` равен `null`. У записанного студента виден только собственный ответ.

```ts
type Homework = {
  id: Id; title: string; description: string; courseId: Id; course: { id: Id; title: string };
  enrolled: boolean; isDemo: boolean; deadline: Instant | null;
  status: 'open' | 'overdue' | 'submitted' | 'graded';
  submission: null | { status: 'submitted' | 'graded'; answer: string; submittedAt: Instant;
                       grade: string | null; feedback: string | null };
};
```

`POST /api/homeworks/{id}/submissions` принимает `{"answer":"Текст или ссылка"}` и возвращает `200 Homework`. Ограничения — JSON до 16 КиБ, от 1 до 4000 символов после обрезки пробелов. До выставления оценки ответ можно заменить, в том числе после срока. Возможны `400 INVALID_ARGUMENT`, `401`, `403 NOT_ENROLLED`, `404 NOT_FOUND`, `409 GRADED`, `415`, `503 UNAVAILABLE`. Открытые задания со сроком входят в `GET /api/me/calendar` с `kind: "homework"`, `mine: true`, `activityId: null` и `href: "#/homework/{id}"`.

## Менторы

Публичный справочник воспроизводит [каталог программы ITAM.Alumni](https://info.itatmisis.ru/programma-mentorstva) на 13 декабря 2026 года. `GET /api/mentors/program` отдаёт описание, шаги, направления и четыре цели заявки. `GET /api/mentors` поддерживает `q` и `direction`. `GET /api/mentors/{id}` отдаёт профиль или `404 NOT_FOUND`. В профиле есть `name`, `role`, `badge`, `photo`, `about`, `experience`, `directions`, `topics`, `audience`, `links` (пары `label` и `url`), `source` и `accepting`. Ссылки на фотографии относятся к корню приложения. При `accepting: false` адресная заявка получает `409 CLOSED`. Приложение хранит заявку в PostgreSQL без пересылки в ITAM.Bot.

## Заявки менторам и обратная связь

Все три маршрута требуют авторизации (**Т**) и не принимают query. POST принимает один JSON-объект до 16 КиБ, лишние поля (включая `userId`) дают `400 INVALID_ARGUMENT`. Профиль пользователя создаётся или обновляется в той же транзакции.

| Метод и URL | Авторизация | Параметры и JSON запроса | Успех, JSON ответа | Ошибки |
|---|---|---|---|---|
| `POST /api/mentor-requests` | Т | `{"mentorId":"danila-artamonov"\|null,"goal":"Подготовиться к хакатону","details":"..."}`. `mentorId` — ID из `GET /api/mentors` или `null` (подбор координатором). `goal` — одно из `program.goals`. `details` после обрезки пробелов 10–2000 символов. | `201 MentorRequest` | `400 INVALID_ARGUMENT` («Выберите, с чем нужна помощь», «Опишите запрос хотя бы парой предложений»), `401`, `404 NOT_FOUND` (неизвестный ментор), `415`, `503 UNAVAILABLE` |
| `GET /api/me/mentor-requests` | Т | Без query и тела. | `200 MentorRequest[]` от новых к старым, пустой массив без заявок. | `400 INVALID_ARGUMENT`, `401`, `503 UNAVAILABLE` |
| `POST /api/feedback` | Т | `{"type":"idea"\|"bug"\|"appeal","text":"...","subject":"Go: урок 3"\|null}`. `text` после обрезки 5–2000 символов, `subject` необязателен, до 300 символов, пустой превращается в `null`. | `201 Feedback` | `400 INVALID_ARGUMENT` («Выберите тип обращения», «Напишите пару слов»), `401`, `415`, `503 UNAVAILABLE` |

`MentorRequest`: `{"id":"<uuid>","mentorId":"danila-artamonov"|null,"mentorName":"Данила Артамонов"|null,"goal":"...","details":"...","status":"review","statusLabel":"У координатора","createdAt":"RFC 3339"}`. Имя ментора сохраняется на момент отправки. Статусы: `review` «У координатора», `matched` «Ментор назначен», `declined` «Отклонена»; студент создаёт только `review`, остальные выставляет координатор в базе.

`Feedback`: `{"id":"<uuid>","type":"appeal","subject":"Go: урок 3"|null,"text":"...","createdAt":"RFC 3339"}`. Ответ пользователю пока не отправляется, обращения читают в таблице `feedback`.

## Персональный календарь

Для месячной сетки frontend разбивает диапазон длиннее 31 дня на допустимые окна и объединяет сессии и дедлайны по ID. Следующее занятие возвращается сервером независимо от окна.

| Метод и URL | Авторизация | Параметры запроса | Успех | Ошибки |
|---|---|---|---|---|
| `GET /api/me/calendar` | Т | Query `from` и `to` обязательны, `LocalDate`, обе границы включены, `from <= to`, максимум 31 календарный день. Без тела. | `200 Calendar` | `400 INVALID_ARGUMENT`, `401`, `503 UNAVAILABLE` |

Диапазон начинается в полночь `from` и заканчивается в полночь после `to` по Москве. Занятие входит, если `startsAt < rangeEnd` и `endsAt > rangeStart`. Событие, закончившееся ровно в полночь, занимает только предыдущие дни. Дедлайн входит, если `rangeStart <= date < rangeEnd`. Занятия сортируются по началу и ID, дедлайны по моменту и ID.

Публичная афиша включает внутренние опубликованные активности, видимые по правилам каталога. Личная часть добавляет уроки курсов с действующей записью, активности с прямой регистрацией и сохранения, включая внешние. Стажировки исключены из обоих слоёв. Новичок получает пустую личную часть и может получить записи афиши с `mine: false`.

Каждому занятию соответствует одна строка с ID из расписания. `mine` означает наличие записи, сохранения или отметки. У посещённой сессии приоритет имеет статус `attended`. Действующая запись даёт `status: "registered"`, одно сохранение — `"planned"`, публичная запись — `null`. `saved` показывает сохранение независимо от статуса. Отмена регистрации и выход из курса снимают соответствующее основание. После удаления последнего личного основания событие остаётся только при видимости в афише.

Дедлайн активности имеет ID `{activityId}-deadline` и ссылку `#/activity/{activityId}`. Он может существовать отдельно от расписания. `mine` вычисляется так же, как для занятий. `next` возвращает ближайшее незавершённое занятие с подтверждённой записью, включая урок курса, независимо от диапазона запроса. При равном начале выбирается меньший ID занятия. Время, место и предыдущая аудитория читаются из актуального расписания. При отсутствии подходящего занятия `next` равно `null`.

`previousRoom` возвращается в проекции занятия для всех получателей. Отдельная видимость прежней аудитории по статусу участия требует решения. `CalendarItem` и `Deadline` пока не содержат `isDemo`. Полная активность в `Calendar.next` содержит этот флаг.

```json
{
  "items": [
    {"id":"design-practice-1","activityId":"design-practice","title":"Дизайн на практике","kind":"course","color":"orange","startsAt":"2026-12-12T16:00:00Z","endsAt":"2026-12-12T17:30:00Z","building":"Корпус Б","room":"412","previousRoom":"308","mine":true,"saved":true,"external":false,"status":"registered"}
  ],
  "deadlines": [
    {"id":"design-practice-deadline","activityId":"design-practice","href":"#/activity/design-practice","title":"Дизайн на практике","kind":"course","date":"2026-12-11T18:00:00Z","mine":true}
  ],
  "next": null
}
```

Пример показывает прошлый диапазон, когда дальнейших занятий у пользователя нет.

## Чекин

`GET /api/me/checkin-options` требует авторизацию и возвращает массив с полями `id` (ID сессии), `activityId`, `title`, `startsAt`, `endsAt`. Он включает внутренние сессии по прямой записи или записи на курс, без отметки пользователя и с окончанием не раньше текущего момента минус 14 суток. Интерфейс сортирует их по расстоянию до интервала занятия.

Оба маршрута требуют авторизации и не принимают query-параметры. Сервер определяет студента по `Authorization`. Используйте `Content-Type: application/json` для POST.

| Метод | Запрос | Успех |
|---|---|---|
| `POST /api/checkins` | `{"sessionId":"go-meetup-1","code":"012345"}` | `200` с полями `id` (UUID), `activityId`, `sessionId`, `checkedInAt` (RFC 3339) |
| `GET /api/me/attendances` | Без тела | `200` с массивом отметок от новых к старым. К полям POST добавляются `title`, `art`, `color`, `startsAt`, `isDemo` из занятия |

QR имеет вид `itam-checkin:<sessionId>:<code>`. Клиент передаёт две строки. ID сессии — slug до 100 символов. Код содержит ровно шесть ASCII-цифр с сохранением ведущих нулей. Время действия задаёт [оператор](../README.md#чекин). Повтор с действующим кодом при наличии записи возвращает исходную отметку.

Ошибки используют общий JSON `{code,message}`. Без входа — 401. Неверный формат, лишние поля (включая `userId`) или тело больше 1024 байт — 400 `INVALID_ARGUMENT`, неверный тип содержимого — 415. Отсутствующая или неопубликованная сессия — 404 `NOT_FOUND`, внешняя карточка — 409 `EXTERNAL`, нет регистрации или записи на курс — 403 `NOT_REGISTERED`. Неверный, неактивный, просроченный или отозванный код — 409 `WRONG_CODE`. С 11-й попытки за минуту на пользователя — 429 `RATE_LIMITED`. Недоступность проверки — 503 `UNAVAILABLE`.

## Wrapped (личная статистика)

| Метод и URL | Авторизация | Параметры и JSON запроса | Успех, JSON ответа | Ошибки |
|---|---|---|---|---|
| `GET /api/me/stats` | Т | Query `period=month\|semester\|all`, по умолчанию `semester`. Других параметров и тела нет. | `200 Wrapped` | `400 INVALID_ARGUMENT`, `401`, `503 UNAVAILABLE` |

Сводка строится только из реальных действий в PostgreSQL. `registrations` — действующие прямые записи на активности, `courses` — записи на курсы, `saves` — карточки в планах. Отменённая запись или удалённый план из сводки исчезают, потому что строки удаляются. `visits` считает подтверждённые сессии по времени отметки. Они входят в активные дни, тепловую карту и разбивки. Отмена регистрации не удаляет посещение. Часы и серии не вычисляются.

- Период. `month` — с первого числа текущего месяца, `all` — с даты создания профиля. `semester` — с 1 сентября (сентябрь–январь) или с 1 февраля (февраль–август). Границы семестра — допущение до получения академического календаря. `from` и `to` — даты по Москве включительно, `to` — сегодня.
- Разбивки. `byTopic` и `byKind` считают различные карточки: план и запись на одну карточку дают 1. Карточки без темы в `byTopic` не входят. Курс считается в формате `course`. Сортировка — по убыванию, затем по `topic`/`id`. `topTopic` — первая тема или `null`.
- `activeDays` — число московских дней периода с хотя бы одним действием. `heatmap` — действия по дням за последние 15 недель с понедельника, независимо от периода. `interests` — текущие интересы профиля.
- `demoContent: true`, если хотя бы одно действие периода относится к демо-карточке (`is_demo`). `isDemo` всегда `false`: агрегат реальный, демо-статистика остаётся в моках.
- Пользователь без сохранённого профиля получает нули и пустые массивы.

```json
{"period":"month","from":"2026-12-01","to":"2026-12-12","registrations":1,"courses":1,"saves":2,"visits":0,"activeDays":2,"topTopic":"Дизайн","byTopic":[{"topic":"Дизайн","count":2}],"byKind":[{"id":"course","title":"Курсы","count":1},{"id":"meetup","title":"Митапы","count":1}],"interests":["Дизайн"],"heatmap":{"from":"2026-08-31","weeks":15,"days":{"2026-12-02":3,"2026-12-05":1}},"demoContent":true,"isDemo":false}
```

Последняя колонка CSV дирекции «Посещения» считает отметки за период без демо-контента. Отметки на уроках суммируются по курсу.

## Уведомления в Telegram

| Метод и URL | Авторизация | Параметры и JSON запроса | Успех, JSON ответа | Ошибки |
|---|---|---|---|---|
| `GET /api/me/notifications` | Т | Без query и тела. | `200 NotificationSettings` | `400 INVALID_ARGUMENT`, `401`, `503 UNAVAILABLE` |
| `PUT /api/me/notifications` | Т | `{"enabled": boolean}`, другие поля запрещены. | `200 NotificationSettings` | `400 INVALID_ARGUMENT`, `401`, `415`, `503 UNAVAILABLE` |

```ts
type NotificationSettings = {
  enabled: boolean;      // согласие пользователя, по умолчанию false
  available: boolean;    // сервер отправляет сообщения: задан TELEGRAM_BOT_TOKEN и NOTIFICATIONS=on
  recent: { kind: 'reminder' | 'change' | 'deadline' | 'new_activity'; text: string;
            status: 'pending' | 'sent' | 'failed' | 'skipped'; createdAt: Instant; sentAt: Instant | null }[]; // до 10, новые первыми
};
```

Фоновый процесс в том же бинарнике раз в `NOTIFICATIONS_INTERVAL` (по умолчанию минута) планирует и отправляет сообщения подписанным пользователям. Получатель — личный чат с Telegram ID из проверенного `initData`. Сценарии:

- `reminder` — за 24 часа до начала занятия по записи, записи на курс или плану. Один раз на занятие.
- `change` — у занятия из записей или планов изменились время, корпус или аудитория по сравнению с последним известным пользователю. Сообщение содержит новое и прежнее значение. Один раз на каждое новое состояние. Первое наблюдение занятия только запоминается.
- `deadline` — за 48 часов до `deadline_at` карточки в планах без записи. Текст прямо говорит, что это срок подачи заявок, а не начало.
- `new_activity` — карточка опубликована после включения согласия (и не раньше 7 дней назад), совпадает с интересами по теме или тегам, не скрыта, ещё актуальна и не в записях или планах. Не больше трёх за цикл, сначала новые.

Время в сообщениях — московское. При заданном `MINI_APP_URL` у сообщения есть кнопка «Открыть в ITAM» с `startapp=activity_<id>`. Сообщение, не отправленное до начала занятия или дедлайна, получает `skipped`. Ответ Telegram 403 или «chat not found» означает, что бот не может писать пользователю: сообщение получает `failed`, согласие выключается. Временные ошибки повторяются через 5 минут, не больше трёх попыток. Включение в клиенте запрашивает `requestWriteAccess` (Bot API 6.9+).

Команды: `go run . notify-preview` печатает сообщения, которые были бы запланированы, ничего не сохраняя. `go run . notify-once` выполняет один цикл планирования и отправки (нужен токен).

## Перезачёт

Победы на соревнованиях и спортивное программирование студенты МИСИС засчитывают в учёбу. Все маршруты требуют авторизации и не принимают query. Формы совпадают с моками фронтенда.

| Метод и URL | Авторизация | Параметры и JSON запроса | Успех, JSON ответа | Ошибки |
|---|---|---|---|---|
| `GET /api/credits/options` | Т | Без тела. | `200 CreditOptions` | `400 INVALID_ARGUMENT`, `401`, `503 UNAVAILABLE` |
| `GET /api/me/credit-applications` | Т | Без тела. | `200 CreditApplication[]`, новые изменения первыми | `400`, `401`, `503` |
| `GET /api/me/credit-applications/{id}` | Т | Без тела. | `200 CreditApplication` | `400`, `401`, `404 NOT_FOUND`, `503` |
| `POST /api/me/credit-applications` | Т | `CreditApplicationInput` | `201 CreditApplication` | `400 INVALID_ARGUMENT`, `401`, `403 NOT_MISIS`, `415`, `422 INVALID`, `503` |
| `PUT /api/me/credit-applications/{id}` | Т | `CreditApplicationInput` | `200 CreditApplication` | те же и `404 NOT_FOUND`, `409 LOCKED` |

```ts
type CreditOptions = {
  types: { id: string; title: string; hint: string }[];
  fromVisits: string[];    // хакатоны, где у студента есть подтверждённое посещение, свежие первыми
  competitions: string[];  // fromVisits, затем справочник без повторов
  rules: string[];
  statuses: Record<CreditStatus, string>;
};
type CreditStatus = 'draft' | 'review' | 'changes' | 'approved' | 'rejected';
type CreditApplicationInput = {
  type: string | null; competition: string; result: string; contribution: string;
  proofs: string[];        // имена файлов или ссылки, до 10 по 300 символов
  submit: boolean;         // false — черновик, true — отправка комиссии
};
type CreditApplication = Omit<CreditApplicationInput, 'submit'> & {
  id: string;              // UUID
  semester: string;        // «Осень 2026»: сентябрь–январь — осень, февраль–август — весна (по Москве, при создании)
  status: CreditStatus; statusLabel: string;
  comment: string;         // ответ комиссии или «Заявка у комиссии…» после отправки
  createdAt: Instant; updatedAt: Instant; submittedAt: Instant | null;
};
```

- Сохранять и отправлять могут только студенты МИСИС (`users.from_misis`), иначе 403 `NOT_MISIS` «Перезачёт доступен только студентам МИСИС». Читать свои заявки может любой вошедший; чужие заявки — 404.
- Поля обрезаются по краям, пустой `type` становится `null`, повторы в `proofs` убираются. `competition` и `result` до 200 символов, `contribution` до 2000. Нарушения, лишние поля и неизвестный тип — 400 `INVALID_ARGUMENT`.
- Черновик сохраняется в любом виде, статус `draft`, комментарий очищается. При `submit: true` нужны тип, соревнование, результат и хотя бы одно подтверждение, иначе 422 `INVALID` с сообщением «Заполните: тип достижения, соревнование, …». Отправка ставит `review` и `submittedAt`.
- Править можно статусы `draft` и `changes`; `review`, `approved`, `rejected` только читаются — 409 `LOCKED`. Статусы комиссии (`changes`, `approved`, `rejected`) и `comment` пока выставляются в базе: интерфейса комиссии и загрузки файлов нет.

## Клиентские моки и предложения

Серверный маршрут клубных рекомендаций `GET /api/me/suggestions` пока не реализован. Подключение Education Bot требует согласования с владельцем LMS. [Задачи frontend](plans/frontend-integration.md#задачи-frontend-разработчика) · [Открытые решения](plans/api-sync.md#вопросы-к-команде)

## Аналитика дирекции

Все маршруты требуют заголовка Authorization. Экспорт разрешён только с валидным tma и Telegram ID сотрудника из серверного списка DIRECTORATE_TELEGRAM_IDS. Пустой список закрывает выгрузку для всех. Ответы персональные, с Cache-Control private, no-store.

- `GET /api/me/analytics-access` возвращает `{"export":true}` для сотрудника, иначе false. Доступ проверяется повторно при выгрузке.
- `GET /api/directorate/analytics/export?from=2026-12-01&to=2026-12-13` возвращает файл CSV. Даты включительно по Москве, от 1 до 366 дней. Ошибки 400 при неверном периоде, 401 без входа, 403 при отсутствии прав.
- `POST /api/directorate/analytics/send?from=2026-12-01&to=2026-12-13` без тела отправляет такой же CSV со сводкой из того же запроса в личный Telegram-чат вошедшего сотрудника. Принимает только даты. Права и период проверяются как при скачивании. При успехе возвращает 200 и `{"sent":true}`, 409 при недоступном чате, 502 при ошибке доставки. Повторный запрос инициирует новую отправку.
- `POST /api/me/analytics/{entity}/{id}/{action}` без тела принимает view для activity и course, outbound и save для внешних activity. Сигнал save отражает локальное сохранение в смешанном режиме и не меняет серверные планы. Идентификатор пользователя определяется по авторизации. Сервер возвращает 204, в том числе при повторе или отсутствии опубликованной карточки. Для view и outbound действует уникальность за московские сутки. При save проверяется наличие сохранения за день. В отчёте сохранявший человек считается один раз за период. Для outbound требуется внешняя ссылка. Назначить себе регистрацию через этот маршрут нельзя.

[Определения показателей и границы истории](../specs/analytics.md)

### Сигналы аудитории

С миграции 00020 авторизованный POST без тела по адресу `/api/me/analytics/app/{id}/open` принимает launch, home, catalog, my, profile, mentors, stats и credits. Для activity и course добавлено действие impression. Успешный ответ 204. Сервер определяет пользователя и время, исключает повторы за московские сутки. [Правила расчёта](../specs/analytics.md#аудитория-и-показы-с-миграции-00020).
