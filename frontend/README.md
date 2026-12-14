# ITAM.Courses — фронтенд мини-приложения

Режим задаётся перед `#` в адресе Mini App.

- Без параметра открывается локальное демо.
- `?api=http` сохраняет демо и добавляет из публичного `GET /api/catalog?scope=external` опубликованные события парсеров. Тестовые внешние карточки отмечены «демо». В Telegram сервер создаёт профиль по проверенным данным входа и учитывает открытия, сохранения и переходы по карточкам парсеров. Демо-профиль и сами планы остаются на устройстве. Регистрация на внешние события проходит на сайте организатора.
- `?api=server` подключает Go API, включая личные данные и серверные действия.

В смешанном режиме каталог обновляется при следующем обращении спустя пять минут. При сбое сохраняется последняя успешная выдача в памяти вкладки, повтор возможен через 15 секунд. После перезагрузки без сети доступны только демо-карточки.

## Оформление

Компоновка экранов взята из макета Figma, а цвета, шрифт и компоненты — из действующего мини-приложения ITAM.Bot (`itatmisis.ru/community/app-v2`, проверено 10 декабря 2026 года):

- фон `#0e0d0f`, поверхности `#171618` и `#1a1a1a`, рамки `#fafafa14`, текст `#fafafa`, приглушённый `#fafafa99`;
- акцент `#8174e2`, статусы: успех `#5cd493`, предупреждение `#ffc766`, ошибка `#ff7f8d`, дополнительный синий `#60a5fa`;
- шрифт NT Somic подключается с сервера ITAM (файлы отдаются с CORS), запасной — Inter и системный;
- шапка, белая основная кнопка, плитки дат и статусы в списках, единый ряд фильтров, обложки курсов и карточек с монограммами. Кнопка «Чекин» доступна в демо и при входе через Telegram.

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
| 01 | Главная: наверху «Скоро» — карусель до 3 крупных событий внутри вуза на 30 дней (хакатоны и `featured: true`; внешние не попадают). Событие уходит после окончания, хакатон с заявками, закрывающимися за 3 дня, встаёт первым; без картинки — обложка из вида и дат; нет событий — блока нет. Каждый слайд занимает ширину приложения. Несколько событий можно листать пальцем, мышью, стрелками на постере и клавишами ← и →. Индикатор под карточкой показывает позицию. В API поле `highlights` (и `highlight` = первое). Затем сервисы, под ними «Подобрали для вас» с подписью, по каким интересам собрана подборка (ссылка «изменить»), затем своё ближайшее занятие, задания, курсы и «Ещё события» | `#/` без записи |
| 02 | Рекомендации встроены в каталог: в каждом разделе подходящее по интересам стоит выше (над названием — причина), дальше идёт всё остальное. У клубов в списке только название. Каталог: поиск, шторка «Где проходит» и категории в одном ряду. В «Все» — витрина секций. В «Курсах» — сетка карточек. TeamFinder появляется при наличии ссылки | `#/catalog`, `#/catalog/:category` |
| 03 | Карточка: когда, где, дедлайн заявки, команда, формат; запись или переход к организатору; для хакатонов «Найти команду в TeamFinder»; блок «Похожее» | `#/activity/:id` |
| 04 | Расписание «Месяц / Список». Сверху плашка только при переносе аудитории у ближайшего занятия. По умолчанию только своё: уроки курсов, записи и планы; открытые события ITAM включаются кнопкой «Афиша ITAM». QR и ручной код в шапке «Чекин». Сетка целыми неделями, выбор дня, личные занятия, афиша, дедлайны и переносы. QR доступен в демо | `#/my` |
| 05 | После сканирования QR: «Вы на занятии», что дальше | `#/visit/:id` |
| 06 | Профиль: сводка «Моя активность» (ведёт в статистику), «Мои курсы» с прогрессом, вход в перезачёт и менторство, интересы, шторка «Уведомления» с переключателем и последними сообщениями бота | `#/profile` |
| — | Курс ITAM Education: прогресс, задания, ближайшие уроки, прошедшие уроки, запись на весь курс | `#/course/:id` |
| — | Задание: срок, описание, отправка ответа, статус и оценка | `#/homework/:id` |
| — | Перезачёт: мои заявки со статусами, правила; форма из трёх шагов (тип, соревнование и результат, подтверждения), черновик или отправка комиссии | `#/credits`, `#/credits/new`, `#/credits/:id` |
| — | Менторство ITAM.Alumni: «опишите запрос — подберём», фильтр по направлению, менторы; карточка ментора и заявка. В HTTP заявка сохраняется в PostgreSQL (`POST /api/mentor-requests`), статус последней — плашкой на экране и в профиле | `#/mentors`, `#/mentor/:id`, `#/mentor-request/:id?` |
| — | Статистика: период, тепловая карта «Активность» (посещения, записи, сданные задания и заявки по дням), темы, форматы. В демо — посещения, часы, достижения, история; в HTTP — записи, курсы, планы и действия по дням, посещения и история | `#/stats` |
| 07 | Клуб и переход в чат | `#/club/:id` |
| 08 | Главная для участника: ближайшее занятие и «Подобрали для вас» | `#/` после записи |

На обеих главных есть «Подобрали для вас»: карусель рекомендаций с причиной показа («Вы были на …», «Вы выбрали интерес …», «Заявки до …»). Кнопка ⋯ открывает все причины, «Не интересно» (с отменой в тосте) и настройку интересов. Без интересов и истории показывается приглашение выбрать интересы.

Сценарий: Главная → карточка «Дизайн на практике» → «Записаться на занятие» → «Расписание» с переносом Б-308 → Б-412 → кнопка «QR» → «Вы на занятии» → «Открыть профиль», где появилось посещение.

QR-сканер открывается в мобильном Telegram. В браузере и Telegram Desktop вместо него показывается шторка с вводом кода. QR содержит `itam-checkin:<sessionId>:<code>`. Ручной ввод доступен и в мобильном Telegram. Выберите зарегистрированное занятие и введите шесть цифр. В демо код подсказан (кнопка «Подставить»). Состояние хранится в `localStorage` под ключом `itam.courses.demo.v4`. Его сбрасывает «Сбросить демо-данные» в профиле.

### ITAM Education, перезачёт и менторство внутри мини-аппа

Education bot (`@itatmisis_edu_bot`) сейчас присылает уведомления о новых уроках, переносах и заданиях и выдаёт код входа на `edu.itatmisis.ru`. В мини-аппе это не отдельный раздел, а часть существующих вкладок:

- **Каталог → Курсы**: курсы платформы (названия как на `edu.itatmisis.ru`, осень 2026). Запись идёт на весь курс: все уроки попадают в «Расписание», сроки заданий — в полосу дедлайнов («Сдать: …»).
- **Главная**: блок «Задания» с ближайшими несданными заданиями.
- **Карточка урока**: ссылка на курс, кнопка «Записаться на курс».
- **Профиль**: «Мои курсы» с прогрессом; записи уроков и материалы остаются на платформе (ссылка внизу страницы курса).
- Статус проверки задания и ответ комиссии отображаются в приложении. Уведомления о них в боте не подключены.

Перезачёт и менторство — две строки в профиле; плитка «Менторы» на главной ведёт в раздел. Новых вкладок нет, длинные пояснения свёрнуты («Правила перезачёта», «Как это работает»).

### Стартовый экран и студенты других вузов

При первом запуске открываются два шага «Интересы → где учишься». В демо доступны выбор института, необязательная группа и примеры доступности событий. Демо-справочник требует сверки с учебным офисом, а введённые данные служат только для локального сценария. Интересы и место учёбы можно редактировать в профиле. «Сбросить демо-данные» возвращает первый вход. В HTTP-режиме справочник, профиль и шаг первого входа загружаются с сервера. После перехода ко второму шагу перезагрузка восстанавливает выбранные темы. После завершения открывается исходный диплинк, если он был.

В HTTP сервер хранит шаг и итоговые интересы. Черновик тем хранится в текущей вкладке до завершения. Первый вход сохраняет исходную ссылку, а форма сохраняет вуз через действующий API. Институт и группа в HTTP пока недоступны. Условия записи определяет действующий серверный контракт.

### В МИСИС и вне вуза

Каждая активность получает `origin: { scope: 'misis' | 'external', name }`. В МИСИС — всё, что проходит в университете: ITAM, клубы, институты (например, «Ярмарка стажировок ИКН»). Вне вуза — события и стажировки внешних организаторов. Как это видно в интерфейсе:

- **Каталог**. «Где проходит» открывает шторку с вариантами «Неважно», «В МИСИС» и «Вне вуза». Неактивные категории без результатов скрываются.
- **Строки**: у внешних событий плашка «↗ Вне МИСИС».
- **Карточка**: пункт «Организатор» с пометкой «В МИСИС» или «Вне МИСИС: регистрация на сайте организатора».
- **Расписание**: внешние события попадают сюда через «Добавить в планы» и отмечены стрелкой ↗.

### Перенесено из ITAM.Bot и с itatmisis.ru

- **«Добавить в планы»** для хакатонов и митапов: событие появляется в расписании пунктирной рамкой без записи. Для внешних событий это единственный способ держать их в своём расписании.
- **Диплинки**: `?startapp=activity_<id>` (а также `course_`, `homework_`, `club_`, `mentor_`, `mentors`, `credits`, `catalog_`, `schedule`, `profile`) открывает нужный экран. Кнопка «Открыть мероприятие» в сообщении бота может вести прямо в карточку. В Telegram параметр берётся из `initDataUnsafe.start_param`.
- **Обратная связь**: «Идея / Ошибка / Оспорить посещение» в профиле. На странице курса у пропущенного урока есть кнопка «Оспорить», и шторка открывается уже с этим уроком.
- **Клубы**: все семь клубов с itatmisis.ru (Хакатон, Дизайн, AI Knowledge, GameDev, Робототехника, ACM, CTF).
- **Победы**: во вкладке «Хакатоны» — «275 призовых результатов с 2021 года», последние победы с сайта и кнопка «Засчитать свою победу в учёбу», которая ведёт в перезачёт.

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
      index.js        выбирает режим данных
      http-api.js     адаптер реализованных маршрутов Go API
      mock-api.js     асинхронные методы с формами будущего API
      mock-data.js    данные макета: курсы, события, клуб, сервисы, пользователь
```

Экраны получают данные через `src/api/index.js`. Добавь `?api=server` перед `#`, чтобы подключить данные сервера.

```sh
cd frontend
ITAM_API_UPSTREAM=http://127.0.0.1:8080 npm start
```

Открой `http://127.0.0.1:5173/?api=server#/catalog` для гостевой проверки. Для личных действий открой `?api=server` в Telegram Mini App через HTTPS. При размещении проксируй `/api/` на backend с того же origin. Подтверждённый новый аккаунт увидит выбор интересов и затем место учёбы. Сервер запоминает шаг. После завершения открывается исходная карточка или главная, при пропуске обоих шагов без диплинка — каталог. Вуз можно изменить в профиле.

В HTTP доступны менторы (список, фильтр, профили ITAM с фото, заявка ментору или на подбор и статус заявки), обратная связь из профиля, главная, рекомендации со скрытием и возвратом, карточки активностей, клубов и курсов, запись, планы, «Мои курсы», профиль, расписание и перезачёт (заявки студентов МИСИС: черновик, отправка, статусы комиссии; подтверждения — имена файлов или ссылки). Для календарной сетки длиннее 31 дня frontend объединяет несколько HTTP-запросов. Личная статистика в HTTP строится по записям, курсам, планам и подтверждённым посещениям. В HTTP студент может сдать задание после записи на курс. Проверенные ответы показывают оценку и комментарий. Проверки адаптера запускаются командой `node --test src/api/http-api.test.js` из `frontend`.

## Какие данные нужны от API

Серверные маршруты и их ответы описаны в [контракте API](../docs/API.md). Таблица также содержит маршруты, предложенные для демо. Время передаётся в ISO 8601 с часовым поясом.

Авторизация: `Authorization: tma <initData>` из `Telegram.WebApp.initData`. Сервер проверяет подпись токеном бота.

| Метод фронтенда | Запрос | Ответ |
| --- | --- | --- |
| `getMe()` | `GET /api/me` | `User` |
| `setInterests(list)` | `PUT /api/me/interests` | `string[]` |
| `getHome()` | `GET /api/home` | `{ upcoming, featured, services, newEvents, recommendations, homework, hasPreferences, campus }` |
| `getCatalog({ query, category, scope })` | `GET /api/catalog?q=&category=&scope=` | `{ categories, counts, sections, teamFinder, wins }` |
| `getActivity(id)` | `GET /api/activities/:id` | `Activity` |
| `getClub(id)` | `GET /api/clubs/:id` | `Club` с `nextEvent` |
| `register(id)` | `POST /api/activities/:id/registrations` | `Registration`, повтор возвращает ту же запись |
| `cancelRegistration(id)` | `DELETE /api/activities/:id/registrations/me` | `{ ok: true }` |
| `checkIn({ sessionId, code })` | `POST /api/checkins` с `{ sessionId, code }` | `id, activityId, sessionId, checkedInAt` |
| `listAttendances()` | `GET /api/me/attendances` | `Attendance[]` |
| `getSuggestions()` | `GET /api/me/suggestions` | `Club[]` по интересам |
| `getCalendar({ from, to })` | `GET /api/me/calendar?from=&to=` (даты `YYYY-MM-DD`) | `{ items: CalendarItem[], deadlines: Deadline[], next: Activity \| null }` |
| `getStats({ period })` | `GET /api/me/stats?period=month\|semester\|all` | Мок — `Stats` с посещениями; HTTP — `Wrapped` из [API](../docs/API.md#wrapped-личная-статистика) |
| `getNotificationSettings()` | `GET /api/me/notifications` | `{ enabled, available, recent }`; в моке настройка только запоминается |
| `setNotifications(enabled)` | `PUT /api/me/notifications` | То же |
| `getRecommendations({ limit })` | `GET /api/me/recommendations?limit=` | `Recommendation[]` |
| `sendRecommendationFeedback(id, action)` | `POST /api/me/recommendations/:activityId/feedback` с `{ action: 'not_interested' \| 'undo' }` | `{ ok: true }` |
| `getSimilar(id)` | `GET /api/activities/:id/similar` | `Activity[]` |
| `getCourse(id)` | `GET /api/courses/:id` | `Course` с `lessons`, `pastLessons`, `homeworks`, `platformUrl` |
| `enroll(id)` / `leaveCourse(id)` | `POST` / `DELETE /api/courses/:id/enrollment` | `{ courseId, enrolled }` |
| `listMyCourses()` | `GET /api/me/courses` | `Course[]` с `progress`, `nextLesson`, `openHomework` |
| `getHomework(id)` | `GET /api/homeworks/:id` | `Homework` |
| `submitHomework(id, { answer })` | `POST /api/homeworks/:id/submissions` | `Homework` со `submission` |
| `getCreditOptions()` | `GET /api/credits/options` | `{ types, competitions, fromVisits, rules, statuses }` |
| `listCreditApplications()` / `getCreditApplication(id)` | `GET /api/me/credit-applications`, `GET /api/me/credit-applications/:id` | `CreditApplication[]` / `CreditApplication` |
| `saveCreditApplication(draft, { submit })` | `POST /api/me/credit-applications` или `PUT /api/me/credit-applications/:id` с `{ type, competition, result, contribution, proofs, submit }` | `CreditApplication`; `submit: true` → статус `review`; только студенты МИСИС |
| `getMentorProgram()` | `GET /api/mentors/program` | `{ title, about, steps, directions, goals }` (сервер добавляет `isDemo`) |
| `listMentors({ query, direction })` / `getMentor(id)` | `GET /api/mentors?q=&direction=`, `GET /api/mentors/:id` | `Mentor[]` / `Mentor` |
| `sendMentorRequest({ mentorId, goal, details })` | `POST /api/mentor-requests` (`mentorId: null` — подбор координатором; `goal` из `program.goals`, `details` 10–2000 символов) | `MentorRequest` `{ id, mentorId, mentorName, goal, details, status, statusLabel, createdAt }`, `201` |
| `listMentorRequests()` | `GET /api/me/mentor-requests` | `MentorRequest[]`, новые первыми |
| `addToPlans(id)` / `removeFromPlans(id)` | `PUT` / `DELETE /api/activities/{activityId}/saved/me` | Адаптер возвращает `{ activityId, planned }` из серверных ответов `SavedActivity` и `{ ok: true }` |
| `advanceOnboarding()` | `PUT /api/me/onboarding/step` с `{"step":"interests"}` | `User` |
| `completeOnboarding({ interests, fromMisis, university })` | `PUT /api/me/onboarding` | `User` |
| `updateEducation({ fromMisis, university })` | `PUT /api/me/education` | `User` |
| `sendFeedback({ type, text, subject })` | `POST /api/feedback` (`type: idea \| bug \| appeal`, `text` 5–2000 символов, `subject` до 300 или `null`) | `Feedback` `{ id, type, subject, text, createdAt }`, `201` |

Секция `course` использует ID курсов для ссылок на `#/course/:id`. Сервер возвращает `wins: null` и `teamFinder: null` при отсутствии подтверждённых данных. Для неизвестной активности сервер возвращает `404 NOT_FOUND` также в маршруте `similar`; экран показывает состояние «Занятие не найдено». Поля серверных ответов описаны в [контракте API](../docs/API.md#первый-срез-каталог-и-карточки).

Ошибки: `{ "code": "...", "message": "текст для пользователя" }`. Коды в моках: `NOT_FOUND`, `NOT_REGISTERED`, `WRONG_CODE`, `EXTERNAL`, `CLOSED`, `INVALID`, `EMPTY`, `NOT_ENROLLED`.

Урок курса — это `Activity` с `courseId` и `lessonNumber`. У записанного на курс `viewer.registration.via === 'course'`. В HTTP `User` содержит `onboardingStep`, `onboarded`, `fromMisis` и `university`. `guestPass` в карточке сообщает о требовании площадки. В `Activity` есть `origin` и `viewer.planned`, у `CalendarItem` — `external` и статус `planned`. Дедлайны заданий `kind: 'homework'` ведут на `#/homework/:id` и имеют `activityId: null`. Статусы `CreditApplication`: `draft`, `review`, `changes`, `approved`, `rejected`. При `changes` в `comment` указан текст комиссии.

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
  viewer: { registration: Registration | null; attendance?: { sessionId: string; checkedInAt: string } | null };
};

type Club = {
  id: string; title: string; eyebrow: string; summary: string; about: string;
  chatLabel: string; chatUrl: string; topic: string; art: string; color: string;
  nextEvent?: Activity | null;
};

type Service = { id: string; title: string; icon: 'cap' | 'users' | 'book'; url?: string; route?: string };
type Registration = { id: string; activityId: string; status: 'confirmed'; createdAt: string };
type Attendance = {
  id: string; activityId: string; sessionId: string;
  title: string; art: string; color: string;         // снимок для списка в профиле
  startsAt: string; isDemo?: boolean;
  checkedInAt: string;
};

type CalendarItem = {
  id: string; activityId: string | null;   // null — запись из истории посещений
  title: string; kind: string; color: string;
  startsAt: string; endsAt: string; building: string; room: string | null; previousRoom: string | null;
  mine: boolean;                           // false — афиша ITAM
  status: 'registered' | 'planned' | 'attended' | 'missed' | null;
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
  reasons: { type: 'interest' | 'institute' | 'history' | 'deadline' | 'soon' | 'popular' | 'explore'; weight: number; text: string }[];  // первая — главная
};
```

### Правила, взятые из спецификаций `first_back`

- Стажировки и их дедлайны в расписание не попадают (`specs/calendar.md`). Дедлайн и начало события показываются раздельно.
- Посещением считается только отметка. Запись без отметки не увеличивает число посещений (`specs/analytics.md`). Статистика на демо-данных помечена «демо».
- Рекомендации — простое правило без ML (`specs/recommendations.md`, формулы в `docs/API.md`), одинаковое в моке и на сервере: интересы ×3 через словарь «интерес → теги» (`mockData.interestTags` = миграция `00011`, соседние темы — «Близко к интересу …»), второй интерес — половина, похожее на прошлые действия до 2, близкий дедлайн, «уже на этой неделе», популярность, минус темы скрытых карточек. Не больше двух карточек одной темы подряд в начале, при полной подборке последнее место — «Новое направление для вас». Если совпадений нет, подборку дополняют ближайшие карточки. Причина «Для студентов института» есть только в моке. Каталог доступен независимо от подборки.

### Что решить вместе с бэкендом

- Перенос аудитории: откуда приходит `previousRoom` и нужно ли уведомление в боте.
- Обложки: оставить генерируемую графику по `art` и `color` или отдавать картинки.
- Подтверждённые ссылки: чаты клубов и страницы внешних событий и стажировок. Пока чаты ведут в ITAM.Bot, а у внешних карточек переход отключён. TeamFinder ведёт в `t.me/teamfinder_hack_bot` (из материалов ветки `amir-locals`).
- Цель месяца (сейчас 4 посещения) и период «Семестр» (с 1 сентября) — константы демо.
- Хакатоны, стажировки, история посещений и организаторы в моках демонстрационные.
- ITAM Education: нужен API платформы (курсы, уроки, задания, отправка ответа) или общая авторизация по Telegram вместо кода из бота. Названия курсов взяты с публичной страницы `edu.itatmisis.ru`, уроки, задания и оценки в моках демонстрационные.
- Перезачёт: список соревнований, правила и сроки подачи — от учебного офиса (на сервере это справочники `credit_*`); загрузка файлов (и в демо, и на сервере сохраняются только имена или ссылки); интерфейс комиссии для статусов `changes`/`approved`/`rejected`.
- Студенты других вузов: можно ли им на все курсы ITAM или только на часть, как оформляется гостевой пропуск (кто подаёт списки на охрану, нужен ли паспорт), можно ли им участвовать в перезачёте у себя в вузе.
- В МИСИС или вне вуза: кто проставляет `origin` (организатор при создании события или модератор) и считать ли события партнёров, проходящие в кампусе, внутренними.
- Обратная связь и апелляции: куда приходят (чат организаторов, таблица) и как ответ возвращается пользователю.
- Справочник из 35 [менторов ITAM](https://info.itatmisis.ru/programma-mentorstva) и локальные WebP совпадают в обоих режимах. Обновляйте `mock-education.js` вместе с `backend/internal/httpapi/mentors.json`. В демо заявки остаются на устройстве. Автоматической пересылки координатору нет.

### Иллюстрации каталога

В `assets/catalog/` лежат 11 обложек [ITAM Education](https://edu.itatmisis.ru/) в WebP и логотипы [ITAM](https://itatmisis.ru/) в SVG. Соответствие идентификаторов файлам в `src/catalog-art.js` используется в обоих режимах. Обложки запрашиваются с низким приоритетом при запуске. Пока они загружаются, карточка показывает тему курса или монограмму клуба. У «Геймдизайна» нет исходной обложки, поэтому всегда видна тема.
