# HTTP API ITAM.Bot

## GET /health

Проверяет готовность API обслуживать запросы к PostgreSQL. Параметры, тело запроса и авторизация отсутствуют. Лимит времени на проверку PostgreSQL — 1 секунда.

Ответы содержат заголовки `Content-Type: application/json` и `Cache-Control: no-store`.

| HTTP | Тело ответа | Условие |
|---|---|---|
| `200 OK` | `{"status":"ok"}` | PostgreSQL отвечает на ping. |
| `503 Service Unavailable` | `{"status":"unavailable"}` | Проверка PostgreSQL завершилась ошибкой или истекло время ожидания. |

## Статус продуктового контракта

Реализованы `GET /health`, каталог, профиль, онбординг, изменение вуза, прямая регистрация, запись на курс, список курсов пользователя, личное сохранение активностей и `GET /api/me/calendar`. Frontend по обычному адресу использует демо-данные. Режим `?api=http` подключает каталог, базовый профиль, личные действия и расписание. Главная, персональная подборка и обратная связь по рекомендациям доступны через HTTP. Главную, действия с рекомендациями, онбординг и изменение вуза предстоит подключить в клиенте. Доступ к своим данным требует проверенной сервером Telegram `initData`. [Инструкция подключения](../README.md#подключение-онбординга-и-главной) · [Спецификации](../specs/README.md) · [Контекст проекта](PROJECT_CONTEXT.md)

Раздел «Синхронизация с новым frontend» описывает оставшиеся предложения по интеграции. Сравнение с кодом и порядок работ приведены в [плане синхронизации](plans/api-sync.md), схема хранения — в [DATABASE.md](DATABASE.md).

## Общие правила черновика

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
  id: Id; label: string | null;
  startsAt: Instant; endsAt: Instant;
  building: string | null; room: string | null; previousRoom: string | null;
};
type Registration = {
  id: Id; activityId: Id; status: 'confirmed'; createdAt: Instant;
};
type SavedActivity = { activityId: Id; savedAt: Instant };
type CourseLessonRegistration = Registration & { via: 'course'; courseId: Id };
type Viewer = { registration: Registration | CourseLessonRegistration | null; saved: boolean; planned: boolean };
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
  openHomework: 0;
};
type PastLesson = { title: string; startsAt: Instant; past: true; attended: null };
type CourseDetail = CourseSummary & {
  about: string; tags: string[]; format: string | null;
  semester: string | null; platformUrl: string | null;
  lessons: Activity[]; pastLessons: PastLesson[]; homeworks: [];
  progress: { done: number; total: number; attended: null };
};
type Wins = {
  sourceUrl: string; prizeResults: number; since: number;
  latest: { event: string; track: string; team: string; place: number }[];
};
type Service = {
  id: Id; title: string; icon: 'chat' | 'peaks' | 'book';
  url: string | null; route: '#/catalog/club' | null;
};
type User = {
  id: Id; firstName: string; lastName: string; role: string; interests: string[];
  fromMisis: boolean; university: string;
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
  reasons: { type: 'interest' | 'deadline' | 'soon'; weight: number; text: string }[];
};
type Home = {
  upcoming: Activity | null; featured: Activity | null; services: Service[];
  newEvents: Activity[]; recommendations: Recommendation[];
  hasPreferences: boolean; campus: string; homework: [];
};
type CalendarItem = {
  id: Id; activityId: Id; title: string; kind: CalendarKind; color: Color;
  startsAt: Instant; endsAt: Instant; building: string | null;
  room: string | null; previousRoom: string | null;
  mine: boolean; saved: boolean; external: boolean; status: 'registered' | 'planned' | null;
};
type Deadline = {
  id: Id; activityId: Id; href: string; title: string; kind: CalendarKind;
  date: Instant; mine: boolean;
};
type Calendar = { items: CalendarItem[]; deadlines: Deadline[]; next: Activity | null };
type Wrapped = {
  period: 'month' | 'semester' | 'all'; from: LocalDate; to: LocalDate;
  registrations: number; saves: number;
  byTopic: { topic: string; count: number }[];
  isDemo: boolean;
};
```

`Activity.type` вычисляется из `kind` для совместимости с UI. `session` — ближайшее занятие, которое ещё не закончилось, или последнее известное занятие для прошедшей карточки, или `null`. При одинаковом времени порядок задаёт ID. `sessions` отсортирован по `startsAt`, затем ID. У `Home.upcoming` и `Calendar.next` в `session` помещается именно ближайшее незавершённое занятие выбранной личной записи. У `Home.featured` всегда есть незавершённое занятие. `ClubDetail.nextEvent` — ближайшая незавершённая встреча клуба, при её отсутствии — `null`. Дата, место, ссылка и прежняя аудитория могут быть неизвестны. `number` остаётся строкой, включая ведущий ноль. `role` — текст для экрана профиля, например «Участник ITAM».

У гостя `viewer` равен `{"registration":null,"saved":false,"planned":false}`. `saved` — основной флаг API, `planned` — его эквивалент для текущего frontend. Оба поля отражают одно состояние. В переходном HTTP-адаптере можно локально добавить `viewer.attendance: null` для совместимости деструктуризации. Место занятия показывается актуальным для всех, `previousRoom` берётся из последнего подтверждённого изменения аудитории. В контенте демо `isDemo: true`; маркировка должна быть видна пользователю на карточках и в сводке. `externalUrl`, `chatUrl` и ссылки сервисов отдавать только при подтверждённом адресе. Для сервиса с неизвестным адресом оба назначения могут быть `null`; UI потребуется состояние «ссылка недоступна». Так же обрабатываются пустой `chatUrl` и `teamFinder`.

## Первый срез. Каталог и карточки

Все пять маршрутов в таблице реализованы. Запрос без `Authorization` считается гостевым. Если заголовок передан, сервер проверяет его по общим правилам. `registrationState` и `seatsLeft` отражают общую доступность прямой записи. При проверенной авторизации `viewer` содержит личную запись и сохранение, в том числе во вложенных карточках каталога, курсов, клубов и «Похожего». `teamFinder` остаётся `null` до подтверждения ссылки.

Секция `course` возвращает опубликованные `CourseSummary` с ID из `courses`. Счётчик считает курсы. Курсы доступны в областях «Все» и «В МИСИС», включая курсы без расписания. Поиск проверяет поля курса и видимые в каталоге связанные уроки. Уроки остаются доступны по прямым ссылкам `/api/activities/{activityId}`. Остальные активности группируются по `kind`. `wins` равен `null`, пока нет подтверждённых данных, и клиент скрывает блок результатов. У каждой активности `origin.scope` равен `external` при `external: true` и `misis` в остальных случаях. `origin.name` берётся из `organizer`. Клубы относятся к `misis`. Для урока опубликованного курса того же набора данных заполнены `courseId`, `lessonNumber` и `course`. У остальных активностей эти поля равны `null`.

| Метод и URL | Авторизация | Параметры и JSON запроса | Успех, JSON ответа | Ошибки |
|---|---|---|---|---|
| `GET /api/catalog` | Г | Query `q` — строка до 120 символов, по умолчанию пустая. `category` — `CategoryId`, отсутствующая или пустая означает все. `scope` — `misis` или `external`, отсутствующий или пустой означает все. Повтор любого из трёх параметров даёт `400`. Без тела. | `200 Catalog` | `400 INVALID_ARGUMENT`, `401` |
| `GET /api/activities/{activityId}` | Г | Путь `activityId`. Без query и тела. | `200 ActivityDetail` | `400 INVALID_ARGUMENT`, `401`, `404 NOT_FOUND` |
| `GET /api/courses/{courseId}` | Г | Путь `courseId`. Без query и тела. | `200 CourseDetail` | `400 INVALID_ARGUMENT`, `401`, `404 NOT_FOUND` |
| `GET /api/clubs/{clubId}` | Г | Путь `clubId`. Без query и тела. | `200 ClubDetail` | `400 INVALID_ARGUMENT`, `401`, `404 NOT_FOUND` |
| `GET /api/activities/{activityId}/similar` | Г | Путь `activityId`, query `limit` — целое 1–12, по умолчанию 3. Без тела. | `200 Activity[]` | `400 INVALID_ARGUMENT`, `401`, `404 NOT_FOUND` |

Для небольшого каталога демо предлагается выдача без пагинации. Секции упорядочены как в моках: `course`, `hackathon`, `internship`, `meetup`, `club`. `counts` содержит все пять ключей, учитывает `q` и `scope` и отражает объём категорий до применения фильтра `category`. Пустые секции пропускаются. Поиск без совпадений даёт `200` и пустой `sections`. Черновое правило поиска: регистр и «ё/е» игнорируются, все слова запроса должны встретиться как подстроки в названии, описании, теме, формате, организаторе, категории, уровне, тегах или тексте клуба. Моковый эвристический обрез суффиксов оставлен для обсуждения. Порядок активностей — ближайшее расписание или дедлайн при отсутствии расписания, без даты в конце, при равенстве по ID. Курсы и клубы упорядочены по названию и ID.

Прошедшие активности скрываются из выдачи, если все занятия завершились или у карточки без занятий истёк дедлайн. Активности без дат остаются допустимыми. Прямые ссылки на опубликованные карточки продолжают работать, включая встречи, скрытые из каталога и доступные из клуба. «Похожее» ранжируется по числу общих уникальных меток (тема входит в набор вместе с тегами), затем в порядке каталога. Из кандидатов исключаются сама карточка, скрытые и прошедшие активности. `200 []` означает отсутствие похожих у доступной карточки. Клуб выбирает ближайшую незавершённую опубликованную активность типа `meetup`, включая скрытые встречи. Действующим считается занятие с `endsAt > now`. При отсутствии действующих занятий деталь использует занятие с максимальным `startsAt`, при равенстве — с меньшим ID.

Карточка опубликованного курса включает опубликованные уроки того же набора данных по возрастанию `lessonNumber`, в том числе прошедшие уроки. `nextLesson` выбирается по ближайшему незавершённому занятию, при равенстве времени порядок задаёт ID активности. Для урока с расписанием, у которого все занятия закончились, `pastLessons` содержит одну строку с началом последнего занятия. История упорядочена по дате от ранней к поздней. `progress.done` считает такие уроки, `progress.total` — все опубликованные уроки курса, включая уроки без расписания. Посещение неизвестно, поэтому `attended` равен `null`. Курс без доступных уроков возвращает `lessons: []`, `pastLessons: []` и `nextLesson: null`. `homeworks` равен `[]`. `enrollmentOpen` соответствует настройке курса, `enrolled` показывает запись текущего пользователя и равен `false` у гостя. `platformUrl` заполняется при подтверждённом адресе.

`Catalog.fromMisis` отражает данные текущего профиля. Для гостя и аккаунта без строки в БД возвращается `true`, как начальное значение формы. Поле не влияет на выдачу или права доступа. `ActivityDetail.guestPass` равно `true`, если текущий пользователь указал другой вуз, а выбранное незавершённое занятие внутренней активности явно помечено в каталоге как требующее гостевого пропуска. У гостя, у внешней активности и при неизвестном требовании поле равно `false`. `true` означает требование площадки. API не оформляет пропуск.

## Профиль и личные действия

При первом чтении профиля или первом персональном действии, создающем пользователя, backend сохраняет идентификатор и имя из подписанных данных. Профиль обновляет имя по свежим данным Telegram. Новый аккаунт получает `interests: []`, `fromMisis: true`, `university: ""`, `onboarded: false` и `onboardingStep: "welcome"`. У существовавших до миграции аккаунтов `onboarded: true` и `onboardingStep: "done"`; их сохранённые интересы остаются доступными.

| Метод и URL | Авторизация | Параметры и JSON запроса | Успех, JSON ответа | Ошибки |
|---|---|---|---|---|
| `GET /api/me` | Т | Без параметров и тела. | `200 User`; профиль создаётся или обновляет имя идемпотентно при валидном входе. | `401` |
| `GET /api/interest-options` | Г | Без параметров и тела. | `200 string[]` — 13 тем в порядке формы frontend, включая «Алгоритмы», «Безопасность» и «Робототехника». | `401` |
| `PUT /api/me/interests` | Т | Без параметров. JSON `{"interests":["Дизайн","Figma"]}`; до 20 значений из справочника, повторы схлопываются. `{"interests":[]}` очищает выбор. | `200 string[]` — сохранённый выбор в порядке справочника. | `400 INVALID_ARGUMENT`, `401`, `415 UNSUPPORTED_MEDIA_TYPE` |
| `PUT /api/me/onboarding/step` | Т | JSON `{"step":"interests"}`. | `200 User`. Переводит `welcome` в `interests`; повтор или запрос после завершения возвращает текущий профиль. | `400 INVALID_ARGUMENT`, `401`, `415 UNSUPPORTED_MEDIA_TYPE` |
| `PUT /api/me/onboarding` | Т | JSON `{"interests":["Go"],"fromMisis":false,"university":"МФТИ"}`. Пустой массив интересов означает пропуск. | `200 User`. Первый успешный запрос сохраняет выбор и вуз одной транзакцией и ставит шаг `done`. Повтор возвращает текущий профиль, включая последующие правки. | `400 INVALID_ARGUMENT`, `401`, `415 UNSUPPORTED_MEDIA_TYPE` |
| `PUT /api/me/education` | Т | JSON `{"fromMisis":true,"university":""}`. | `200 User`. Обновляет только данные о вузе. | `400 INVALID_ARGUMENT`, `401`, `415 UNSUPPORTED_MEDIA_TYPE` |
| `POST /api/activities/{activityId}/registrations` | Т | Путь `activityId`. Без query и тела. | `201 Registration` при создании, `200 Registration` с тем же ID и временем при повторе действующей записи. | `400 INVALID_ARGUMENT`, `401`, `404 NOT_FOUND`, `409 EXTERNAL`, `409 REGISTRATION_CLOSED`, `409 REGISTRATION_FULL`, `409 REGISTRATION_DISABLED` |
| `DELETE /api/activities/{activityId}/registrations/me` | Т | Путь `activityId`. Без query и тела. | `200 {"ok":true}` для отмены или повторного запроса, пока активность доступна. | `400 INVALID_ARGUMENT`, `401`, `404 NOT_FOUND` |
| `PUT /api/activities/{activityId}/saved/me` | Т | Путь `activityId`. Без query и тела. | `201 SavedActivity` впервые, `200 SavedActivity` с тем же временем при повторе. | `400 INVALID_ARGUMENT`, `401`, `404 NOT_FOUND` |
| `DELETE /api/activities/{activityId}/saved/me` | Т | Путь `activityId`. Без query и тела. | `200 {"ok":true}` при удалении либо отсутствии сохранения у доступной активности. | `400 INVALID_ARGUMENT`, `401`, `404 NOT_FOUND` |
| `POST /api/courses/{courseId}/enrollment` | Т | Путь `courseId`. Без query и тела. | `200 {"courseId":"frontend","enrolled":true}` при записи и при повторе. | `400 INVALID_ARGUMENT`, `401`, `404 NOT_FOUND`, `409 CLOSED` |
| `DELETE /api/courses/{courseId}/enrollment` | Т | Путь `courseId`. Без query и тела. | `200 {"courseId":"frontend","enrolled":false}` при выходе и при повторе для доступного курса. | `400 INVALID_ARGUMENT`, `401`, `404 NOT_FOUND` |
| `GET /api/me/courses` | Т | Без query и тела. | `200 MyCourse[]`, опубликованные курсы пользователя по названию и ID. | `400 INVALID_ARGUMENT`, `401` |

Для завершения или пропуска `interests` обязателен и принимает 0–20 меток из справочника с теми же правилами, что `PUT /api/me/interests`. Завершиться можно с любого шага. `onboarded` вычисляется из шага `done` и остаётся истинным, даже если пользователь затем очистит выбор. Для запросов с вузом требуется JSON boolean `fromMisis`. `university` — необязательная строка до 120 символов после удаления пробелов с краёв. Пропущенное значение, `null` и пустая строка сохраняются как `""`. При `fromMisis: true` название также очищается. `role` — подпись для экрана; данные вуза сообщены пользователем и не дают дополнительных прав. Незнакомые поля, параметры URL и тело больше 8 КиБ отклоняются новыми маршрутами.

Прямая запись относится к самостоятельной активности целиком и включает все её занятия. Для новой записи нужны внутренняя опубликованная активность с включённой записью, хотя бы одно занятие с `startsAt > now`, незакрытый дедлайн при его наличии и свободное место, если задана вместимость. При исчерпанном лимите сервер возвращает `409 REGISTRATION_FULL`; при `now >= deadline` либо отсутствии будущего занятия — `409 REGISTRATION_CLOSED`; для внешней активности — `409 EXTERNAL`; для внутренней с выключенной записью или связанного урока курса — `409 REGISTRATION_DISABLED`. Для повтора действующей записи проверяется доступность карточки, затем возвращается существующее подтверждение, даже если набор уже закрыт. Отмена относится к текущему пользователю, освобождает место и оставляет сохранение в планах. После отмены новая успешная запись получает новый ID. Одобрение заявок отложено. `seatsLeft` — вычисляемый остаток мест для прямой записи, `null` при отсутствии лимита и для связанных уроков или внешних активностей. Действие сохранения доступно на опубликованной активности, включая внешнюю, и не оформляет заявку у организатора. Сохранённая стажировка остаётся сохранённой на карточке, календарь её исключает.

Для новой записи на курс проверяются публикация и `enrollmentOpen`. При закрытом наборе новый запрос получает `409 CLOSED`; ранее записанному пользователю повтор возвращает `200`. Лимит и дедлайн набора курса требуют отдельных правил. На каждом опубликованном связанном уроке того же набора данных `viewer.registration` содержит общий UUID записи на курс, её время создания, ID текущего урока в `activityId`, `via: 'course'` и `courseId`. `registrationState: 'disabled'` у такого урока обозначает недоступность прямой записи. Выход из курса убирает эту проекцию из уроков и сохраняет их отдельные планы. В «Моих курсах» прогресс и ближайший урок рассчитываются по тому же расписанию, что в карточке курса. До подключения заданий `openHomework` равен нулю.

```json
{"id":"f1915aa0-fd12-44cd-a3ea-a614b2238306","activityId":"go-meetup","status":"confirmed","createdAt":"2026-12-11T13:00:00Z"}
```

```json
{"activityId":"go-meetup","savedAt":"2026-12-11T13:05:00Z"}
```

## Главная и рекомендации

| Метод и URL | Авторизация | Параметры и JSON запроса | Успех, JSON ответа | Ошибки |
|---|---|---|---|---|
| `GET /api/home` | Г | Без параметров и тела. | `200 Home`. У гостя `upcoming: null`, `hasPreferences: false`, `recommendations: []`. | `400 INVALID_ARGUMENT`, `401`, `503 UNAVAILABLE` |
| `GET /api/me/suggestions` | Т | Без параметров и тела. Кандидат для блока клубов по интересам. Маршрут пока в моках. | `200 Club[]` | `401` |
| `GET /api/me/recommendations` | Т | Query `limit` — целое 1–20, по умолчанию 6. Самостоятельный маршрут для отдельной загрузки подборки. Без тела. | `200 Recommendation[]` | `400 INVALID_ARGUMENT`, `401`, `503 UNAVAILABLE` |
| `POST /api/me/recommendations/{activityId}/feedback` | Т | Путь `activityId`. JSON `{"action":"not_interested"}` или `{"action":"undo"}`. | `200 {"ok":true}`; оба действия повторяемы. | `400 INVALID_ARGUMENT`, `401`, `404 NOT_FOUND`, `415 UNSUPPORTED_MEDIA_TYPE`, `503 UNAVAILABLE` |

Главная возвращает `upcoming` по тому же правилу, что `Calendar.next`, включая прямую регистрацию и запись на курс. Сохранения сами по себе не влияют на `upcoming`. В `featured` выбирается ближайшая видимая внутренняя активность типа `course` с незавершённым занятием. `newEvents` содержит до четырёх видимых мероприятий с незавершённым занятием по времени начала и ID активности. При отсутствии подходящего контента `upcoming` и `featured` равны `null`, а коллекции остаются массивами.

`hasPreferences` отражает наличие выбора в общем справочнике интересов и навыков. Для авторизованного пользователя без выбора главная возвращает до шести актуальных карточек по срокам. При заполненном профиле нужны совпадения темы или тегов с выбором пользователя. Если совпадений нет, возвращается `[]`. Оба маршрута используют одну подборку. `homework: []` сохраняет совместимость с текущим экраном.

Подборка исключает скрытые в каталоге и снятые с публикации карточки, завершившиеся активности, закрытые дедлайны, активности без занятия и дедлайна, а также действующие записи пользователя. Отмена активности представлена снятием публикации. Скрытие пользователем действует до `undo` и применяется только в его подборке.

За каждое различное совпадение после нормализации регистра и «ё» начисляется 3 балла. Дедлайн в ближайшие семь суток добавляет 1.2 балла, предстоящее начало занятия в этот период — 0.6. Если у новичка есть актуальная карточка без ближайшего срока, она получает 0.1 балла. Причины отсортированы по убыванию веса, карточки — по убыванию оценки, затем по порядку каталога (дата и ID).

`services` содержит подтверждённый вход «Клубы» с `route: "#/catalog/club"` и `url: null`. Переходы к менторам и базе знаний требуют подтверждённых адресов.

## Персональный календарь

| Метод и URL | Авторизация | Параметры запроса | Успех | Ошибки |
|---|---|---|---|---|
| `GET /api/me/calendar` | Т | Query `from` и `to` обязательны, `LocalDate`, обе границы включены, `from <= to`, максимум 31 календарный день. Без тела. | `200 Calendar` | `400 INVALID_ARGUMENT`, `401`, `503 UNAVAILABLE` |

Диапазон начинается в полночь `from` и заканчивается в полночь после `to` по Москве. Занятие входит, если `startsAt < rangeEnd` и `endsAt > rangeStart`. Событие, закончившееся ровно в полночь, занимает только предыдущие дни. Дедлайн входит, если `rangeStart <= date < rangeEnd`. Занятия сортируются по началу и ID, дедлайны по моменту и ID.

Публичная афиша включает внутренние опубликованные активности, видимые по правилам каталога. Личная часть добавляет уроки курсов с действующей записью, активности с прямой регистрацией и сохранения, включая внешние. Стажировки исключены из обоих слоёв. Новичок получает пустую личную часть и может получить записи афиши с `mine: false`.

Каждому занятию соответствует одна строка с ID из расписания. `mine` означает наличие записи или сохранения. Действующая запись даёт `status: "registered"`, одно сохранение — `"planned"`, публичная запись — `null`. `saved` показывает сохранение независимо от статуса. Отмена регистрации и выход из курса снимают соответствующее основание. После удаления последнего личного основания событие остаётся только при видимости в афише.

Дедлайн активности имеет ID `{activityId}-deadline` и ссылку `#/activity/{activityId}`. Он может существовать отдельно от расписания. `mine` вычисляется так же, как для занятий. `next` возвращает ближайшее незавершённое занятие с подтверждённой записью, включая урок курса, независимо от диапазона запроса. При равном начале выбирается меньший ID занятия. Время, место и предыдущая аудитория читаются из актуального расписания. При отсутствии подходящего занятия `next` равно `null`.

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

## Wrapped. Кандидат после согласования метрик

| Метод и URL | Авторизация | Параметры и JSON запроса | Успех, JSON ответа | Ошибки |
|---|---|---|---|---|
| `GET /api/me/stats` | Т | Query `period=month\|semester\|all`, по умолчанию `semester`. Без тела. | `200 Wrapped` | `400 INVALID_ARGUMENT`, `401` |

Предварительно предлагаем считать действующие регистрации и сохранения, созданные внутри периода, группируя их по теме. Действия обоих видов на одной карточке дают по одному в соответствующем счётчике; в `byTopic.count` считаются различные активности по теме, карточки без темы в разбивку не входят. `month` — текущий календарный месяц; `semester` — период из академического календаря, границы предстоит получить; `all` — с даты создания профиля. `from` и `to` включительны в Москве, `to` не позже текущей даты. `isDemo` отражает выбранный набор данных, включая пустую сводку демо. Демо и реальные агрегаты формируются раздельно. Эта форма потребует изменить отображение `#/stats` и секций профиля: текущее UI ждёт посещения, часы, серию, цель, тепловую карту и достижения.

```json
{"period":"month","from":"2026-12-01","to":"2026-12-11","registrations":1,"saves":2,"byTopic":[{"topic":"Дизайн","count":2}],"isDemo":true}
```

Чекин, QR, история посещений и `GET /api/me/schedule` для быстрого чекина остаются в моках. Для уведомлений сначала нужны решение о канале, триггерах и объёме демо.

## Синхронизация с новым frontend

Предложения ниже дополняют аудит. Действующий гостевой контракт приведён в разделе «Первый срез». Нерешённые вопросы собраны в [плане](plans/api-sync.md#вопросы-к-команде).

| Участок | Предлагаемая форма и совместимость |
|---|---|
| Запись на курс | Карточка урока использует `courseId` и `enrollmentOpen` из карточки курса. Каталог показывает статус записи по `enrolled`; прогресс доступен в карточке курса и `GET /api/me/courses`. Мок проецирует запись с синтетическим ID и без `createdAt`. HTTP отдаёт UUID и время записи на курс. |
| Планы | HTTP-адаптер вызывает `/api/activities/{activityId}/saved/me` и преобразует ответы сохранения и снятия в интерфейс `{activityId, planned}`. Карточки читают `viewer.planned` и показывают план независимо от записи. |
| Календарь и главная | Экран расписания использует HTTP при `?api=http` и моки по обычному адресу. Демо-QR доступен в моковом режиме. Уведомление о переносе показывает номер прежней аудитории и актуальное место. `Home.upcoming` использует правило `Calendar.next`. HTTP-адаптер главной ещё предстоит подключить. |
| Задания | Дополнительный объём. Мок предполагает `GET /api/homeworks/{id}`, `POST /api/homeworks/{id}/submissions` с `{answer}`, поля `Home.homework`, `Course.homeworks`, `CourseSummary.openHomework` и календарный дедлайн `kind: 'homework'`. Доступ к персональному ответу зависит от подтверждённого пользователя, право сдачи — от записи на курс и согласованных правил. Формы задания, статусы, сроки, источник данных и выдача ссылок требуют отдельного решения. |

Перезачёт, заявки менторам, отзывы и апелляции остаются клиентскими демонстрациями. Черновые пути из frontend README для этих экранов не включены в серверный контракт. Базовые точки входа к сервисам ITAM могут использовать подтверждённые ссылки из `Home.services`. Полная интеграция Education Bot требует отдельного согласования с владельцем сервиса.
