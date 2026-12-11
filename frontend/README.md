# ITAM.Courses — фронтенд мини-приложения (демо на моках)

Кликабельная копия прототипа из Figma: фрейм «ITAM.Bot · Вариант интерфейса», восемь экранов для участника в Telegram Mini App. Данные демонстрационные, как и в макете.

## Оформление

Компоновка экранов взята из макета Figma, а цвета, шрифт и компоненты — из действующего мини-приложения ITAM.Bot (`itatmisis.ru/community/app-v2`, проверено 10 декабря 2026 года):

- фон `#0e0d0f`, поверхности `#171618` и `#1a1a1a`, рамки `#fafafa14`, текст `#fafafa`, приглушённый `#fafafa99`;
- акцент `#8174e2`, статусы: успех `#5cd493`, предупреждение `#ffc766`, ошибка `#ff7f8d`, дополнительный синий `#60a5fa`;
- шрифт NT Somic подключается с сервера ITAM (файлы отдаются с CORS), запасной — Inter и системный;
- как в ITAM.Bot: шапка с логотипом и кнопкой «Чекин», белая основная кнопка, чипы с рамкой и счётчиком, бейджи «По заявке · осталось N», плавающая нижняя панель.

После чекпоинта 2 (замечание: «приятнее и менее похоже на ИИ») оформление переделано по скиллу `frontend-design` от Anthropic (`.claude/skills/frontend-design/`). Все промежуточные слои стилей удалены, в конце `styles.css` один слой «Чистая тема»:

- поверхности без рамок, только перепад фона: экран `#0e0d0f`, поверхность `#18171a`; три радиуса — обложка 24, группы 16, пилюли полные;
- NT Somic: 400 текст, 500 подписи, 600 заголовки; без капса, стрелок →, разделителя «·» и значка ✦;
- одна запоминающаяся вещь — обложка как пост канала ITAM: мягкое фиолетовое свечение, пилюли с датой, временем и аудиторией, крупное название, логотип itam;
- списки — одна группа, разделитель начинается после даты или иконки, как в Telegram; статусы — цветной текст с точкой;
- логотип в шапке, логотипы клубов и itam на обложках — файлы с `itatmisis.ru/images/*.svg`; без сети остаются пустые места;
- курсы ITAM Education — все 12 курсов осени 2026 с `edu.itatmisis.ru` с их настоящими обложками (`Course.cover`, ссылка на `edu.itatmisis.ru/files/courses/<id>/cover.png`); у «Геймдизайна» обложки нет и на сайте, вместо неё — буква темы. Семь курсов, у которых в демо нет уроков, показаны с закрытым набором.

Токены лежат в начале `styles.css`, тема ITAM.Bot — ниже, итоговый слой — в самом конце («Чистая тема»).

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
| — | Стартовый экран в два шага: «Что тебе интересно?», затем «Где ты учишься?» (институт, академическая группа, «Я учусь не в МИСИС») | `#/welcome` |
| 02 | Каталог: поиск и категории «Курсы / Хакатоны / Стажировки / Митапы / Клубы» со счётчиками. В «Все» — витрина секций со ссылкой «Все» (курсы — лента со стрелками), в «Курсах» — сетка всех курсов, в «Хакатонах» — переход в TeamFinder. Бейджи «Твой институт» / «Только ИЭУ» | `#/catalog`, `#/catalog/:category` |
| 03 | Карточка: когда, где, дедлайн заявки, команда, формат, «Кому доступно»; запись или переход к организатору (для недоступных запись закрыта, при неуказанном институте — «Указать институт»); для хакатонов «Найти команду в TeamFinder»; блок «Похожее» | `#/activity/:id` |
| 01 | Главная после подборки: карусель «Курсы» (все курсы ITAM Education с обложками, сначала с открытым набором) и «Скоро в ITAM» — ближайшие события. У каруселей стрелки ‹ ›: пальцем листается и без них, мышью — только ими. Интересы влияют только на подборку, каталог и курсы показываются целиком | `#/` |
| 04 | Расписание: «Месяц» — сетка месяца с точками (фиолетовая — мои записи, полая — афиша ITAM, жёлтая — дедлайн), под ней список выбранного дня; «Список» — две недели по дням. Недельная сетка по часам убрана после чекпоинта 2: на телефоне её было не прочитать. Сверху ближайшая запись с переносом аудитории и кнопкой QR | `#/my` |
| 05 | После сканирования QR: «Вы на занятии», что дальше | `#/visit/:id` |
| 06 | Профиль: подпись «НИТУ МИСИС · Институт новых материалов», сводка «Моя активность» (ведёт в статистику), «Мои курсы» с прогрессом, вход в перезачёт и менторство, интересы, лист «Где учусь» (институт или вуз) | `#/profile` |
| — | Курс ITAM Education: прогресс, задания, ближайшие уроки, прошедшие уроки, запись на весь курс | `#/course/:id` |
| — | Задание: срок, описание, отправка ответа, статус и оценка | `#/homework/:id` |
| — | Перезачёт: мои заявки со статусами, правила; форма из трёх шагов (тип, соревнование и результат, подтверждения), черновик или отправка комиссии | `#/credits`, `#/credits/new`, `#/credits/:id` |
| — | Менторство ITAM.Alumni: «опишите запрос — подберём», фильтр по направлению, менторы; карточка ментора и заявка | `#/mentors`, `#/mentor/:id`, `#/mentor-request/:id?` |
| — | Статистика: период, тепловая карта посещений, темы, форматы, достижения, история по месяцам | `#/stats` |
| 07 | Клуб и переход в чат | `#/club/:id` |
| 08 | Главная для участника: ближайшее занятие и «Подобрали для вас» | `#/` после записи |

На обеих главных есть «Подобрали для вас»: карусель рекомендаций с причиной показа («Вы были на …», «Вы выбрали интерес …», «Заявки до …»). Кнопка ⋯ открывает все причины, «Не интересно» (с отменой в тосте) и настройку интересов. Без интересов и истории показывается приглашение выбрать интересы.

Сценарий: Главная → карточка «Дизайн на практике» → «Записаться на занятие» → «Расписание» с переносом Б-308 → Б-412 → кнопка «QR» → «Вы на занятии» → «Открыть профиль», где появилось посещение.

QR-сканер открывается в мобильном Telegram. В браузере и Telegram Desktop вместо него показывается шторка с вводом кода. В демо код подсказан (кнопка «Подставить»). Состояние хранится в `localStorage` под ключом `itam.courses.demo.v4`. Его сбрасывает «Сбросить демо-данные» в профиле.

### ITAM Education, перезачёт и менторство внутри мини-аппа

Education bot (`@itatmisis_edu_bot`) сейчас присылает уведомления о новых уроках, переносах и заданиях и выдаёт код входа на `edu.itatmisis.ru`. В мини-аппе это не отдельный раздел, а часть существующих вкладок:

- **Каталог → Курсы**: курсы платформы (все 12 курсов осени 2026 с `edu.itatmisis.ru`, с настоящими обложками; уроки и даты демонстрационные). Запись идёт на весь курс: все уроки попадают в «Расписание», сроки заданий — в полосу дедлайнов («Сдать: …»).
- **Главная**: блок «Задания» с ближайшими несданными заданиями.
- **Карточка урока**: ссылка на курс, кнопка «Записаться на курс».
- **Профиль**: «Мои курсы» с прогрессом; записи уроков и материалы остаются на платформе (ссылка внизу страницы курса).
- Бот остаётся каналом уведомлений: «урок перенесён», «задание проверено», «ответ комиссии».

Перезачёт и менторство — две строки в профиле; плитка «Менторы» на главной ведёт в раздел. Новых вкладок нет, длинные пояснения свёрнуты («Правила перезачёта», «Как это работает»).

### Стартовый экран и студенты других вузов

При первом запуске (`onboarded: false`) открывается `#/welcome` без таббара. Два коротких шага, сверху две полоски прогресса:
1. «Что тебе интересно?» — темы из `interestOptions`, по ним сразу собирается «Подобрали для вас». Кнопка «Дальше» активна, когда выбрана хотя бы одна тема; «Пропустить» ведёт ко второму шагу.
2. «Где ты учишься?» — чипы института (ИКН, ИНМ, ИТ, ИЭУ, ГИ, ИБО), поле «Академическая группа» (`БИВТ-25-15`), галочка «Я учусь не в МИСИС» с необязательным полем «Вуз». Кнопки «Готово» и «Заполню позже», «Назад» возвращает к темам.

Группа необязательна. Ввод приводится к верхнему регистру, пробелы и тире заменяются дефисом («бивт 25 15» → «БИВТ-25-15»), формат — `^[А-ЯЁ]{2,6}-\d{2}-\d{1,3}$`. Неверный формат подсвечивается после ухода с поля и не даёт сохранить. Группа видна в профиле и меняется в листе «Где учусь». Дальше её можно использовать, чтобы подтягивать пары из расписания МИСИС.

Если мини-апп открыли по ссылке из бота (`startapp`), стартовый экран не мешает: участник сразу попадает на нужный экран, а стартовый покажется при следующем обычном запуске. Интересы, институт и вуз меняются в профиле («Интересы», «Где учусь»; в листе те же чипы института). «Сбросить демо-данные» снова показывает стартовый экран.

Что меняется для студента другого вуза:
- **Перезачёт** скрыт в профиле и во вкладке «Хакатоны»: его оформляет учебный офис МИСИС.
- **Карточки очных событий ITAM в кампусе** получают пункт «Проход в корпус: гостевой пропуск».
- **Подпись в профиле** — вуз вместо «Студент МИСИС».

Всё остальное (курсы, хакатоны, менторство, планы) доступно без ограничений.

### Институты МИСИС: что доступно мне

Ключевое требование кейса: студент любого факультета узнаёт, какие курсы и мероприятия ему доступны. Справочник `institutes` (ИКН, ИНМ, ИТ, ИЭУ, ГИ, ИБО) демонстрационный, его нужно сверить с учебным офисом.

У активности два необязательных поля:
- без `institutes` — открыта всем;
- `institutes` + `openToAll: true` — институт в приоритете, но открыто всем (например, «Ярмарка стажировок ИКН», «Данные в материаловедении» ИНМ);
- `institutes` без `openToAll` — только для этих институтов (например, «Кейс-клуб» ИЭУ).

Из этого и из профиля считается `access: { status, label, hint? }`:

| `status` | Когда | В интерфейсе |
| --- | --- | --- |
| `all` | нет ограничений или событие внешнее | «Студентам всех институтов МИСИС» |
| `yours` | институт студента в списке | бейдж «Твой институт» |
| `priority` | другой институт в приоритете, но открыто всем | «В приоритете ИНМ, открыто всем институтам» |
| `closed` | только для других институтов | бейдж «Только ИЭУ», кнопка записи неактивна |
| `unknown` | институт в профиле не указан, а событие ограничено | кнопка «Указать институт» |

Как это видно:
- **Каталог**: показывает всё; фильтр «Только доступное мне» убран после чекпоинта 2 (курсы открыты всем). Бейджи в строках: «Твой институт» и «Только ИЭУ». Параметр `available` у `GET /api/catalog` фронтенд больше не передаёт.
- **Карточка события**: факт «Кому доступно». Для `closed` кнопка неактивна, для `unknown` — «Указать институт».
- **Карточка курса** (для незаписанных): «Студентам всех институтов МИСИС».
- **Рекомендации**: недоступные события не попадают в подборку, а события своего института получают причину «Для студентов ИНМ».
- **Профиль**: подпись «НИТУ МИСИС · Институт новых материалов», роль «Студент ИНМ МИСИС».
- Студентам других вузов институт не спрашивается; для них доступ считается по `openToAll` и внешним событиям.

### В МИСИС и вне вуза

Каждая активность получает `origin: { scope: 'misis' | 'external', name }`. В МИСИС — всё, что проходит в университете: ITAM, клубы, институты (например, «Ярмарка стажировок ИКН»). Вне вуза — события и стажировки внешних организаторов. Как это видно в интерфейсе:

- **Каталог**: переключатель «Все · В МИСИС · Вне вуза» над категориями. Категории без событий в выбранной области прячутся (вне вуза нет курсов и клубов).
- **Строки**: у внешних событий плашка «↗ Вне МИСИС».
- **Карточка**: пункт «Организатор» с пометкой «В МИСИС» или «Вне МИСИС: регистрация на сайте организатора».
- **Расписание**: внешние события попадают сюда через «Добавить в планы» и отмечены стрелкой ↗.

### Перенесено из ITAM.Bot и с itatmisis.ru

- **«Добавить в планы»** для хакатонов и митапов: событие появляется в расписании пунктирной рамкой без записи. Для внешних событий это единственный способ держать их в своём расписании.
- **Диплинки**: `?startapp=activity_<id>` (а также `course_`, `homework_`, `club_`, `mentor_`, `mentors`, `credits`, `catalog_`, `schedule`, `profile`) открывает нужный экран. Кнопка «Открыть мероприятие» в сообщении бота может вести прямо в карточку. В Telegram параметр берётся из `initDataUnsafe.start_param`.
- **Обратная связь**: «Идея / Ошибка / Оспорить посещение» в профиле. На странице курса у пропущенного урока есть кнопка «Оспорить», и шторка открывается уже с этим уроком.
- **Клубы**: все семь клубов с itatmisis.ru (Хакатон, Дизайн, AI Knowledge, GameDev, Робототехника, ACM, CTF).
- **Победы**: во вкладке «Хакатоны» — «275 призовых результатов с 2021 года», последние победы с сайта и кнопка «Засчитать свою победу в учёбу», которая ведёт в перезачёт.

Что добавлено сверх макета, потому что в нём этого нет: месяц в расписании, категории каталога, статистика, рекомендации с объяснением, шторка ввода кода, выбор интересов по «+ Добавить», отмена записи, карточки событий по шаблону экрана 03.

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
    telegram.js       BackButton, вибрация, ссылки, QR-сканер, start_param для диплинков
    format.js         даты по-русски, экранирование
    api/
      index.js        точка подмены: реэкспортирует mock-api.js
      mock-api.js     асинхронные методы с формами будущего API
      mock-data.js    данные макета: курсы, события, клубы, сервисы, победы, пользователь
      mock-education.js  ITAM Education: курсы, задания, перезачёт, менторство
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
| `getCatalog({ query, type })` | `GET /api/catalog?q=&type=course\|event\|club` | `{ courses, events, clubs }` (см. ниже про `category`, `scope`, `available`) |
| `listInstitutes()` | `GET /api/institutes` | `Institute[]` |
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
| `getCourse(id)` | `GET /api/courses/:id` | `Course` с `cover` (URL обложки с edu.itatmisis.ru), `lessons`, `pastLessons`, `homeworks`, `platformUrl` |
| `enroll(id)` / `leaveCourse(id)` | `POST` / `DELETE /api/courses/:id/enrollment` | `{ courseId, enrolled }` |
| `listMyCourses()` | `GET /api/me/courses` | `Course[]` с `progress`, `nextLesson`, `openHomework` |
| `getHomework(id)` | `GET /api/homeworks/:id` | `Homework` |
| `submitHomework(id, { answer })` | `POST /api/homeworks/:id/submissions` | `Homework` со `submission` |
| `getCreditOptions()` | `GET /api/credits/options` | `{ types, competitions, fromVisits, rules, statuses }` |
| `listCreditApplications()` / `getCreditApplication(id)` | `GET /api/credits`, `GET /api/credits/:id` | `CreditApplication[]` / `CreditApplication` |
| `saveCreditApplication(draft, { submit })` | `POST /api/credits` или `PUT /api/credits/:id` | `CreditApplication`; `submit: true` → статус `review` |
| `getMentorProgram()` | `GET /api/mentors/program` | `{ title, about, steps, directions, goals }` |
| `listMentors({ query, direction })` / `getMentor(id)` | `GET /api/mentors?q=&direction=`, `GET /api/mentors/:id` | `Mentor[]` / `Mentor` |
| `sendMentorRequest({ mentorId, goal, details })` | `POST /api/mentor-requests` (`mentorId: null` — подбор координатором) | `MentorRequest` |
| `listMentorRequests()` | `GET /api/me/mentor-requests` | `MentorRequest[]` |
| `completeOnboarding({ interests, fromMisis, university, institute, group })` | `PUT /api/me/onboarding`, `institute` — `id` из `GET /api/institutes` или пусто, `group` — академическая группа (`БИВТ-25-15`) или пусто | `User` |
| `updateEducation({ fromMisis, university, institute, group })` | `PUT /api/me/education`, при `fromMisis: false` институт и группа сбрасываются; неверный формат группы сохраняется как пусто | `User` |
| `addToPlans(id)` / `removeFromPlans(id)` | `PUT` / `DELETE /api/me/plans/:activityId` | `{ activityId, planned }` |
| `sendFeedback({ type, text, subject })` | `POST /api/feedback` (`type: idea \| bug \| appeal`) | `Feedback` |

`getCatalog` теперь принимает `category` вместо `type` и `scope`: `GET /api/catalog?q=&category=course|hackathon|internship|meetup|club&scope=misis|external` → `{ categories, counts, sections: [{ id, title, items }], teamFinder }`. `getHome` вместо `forYou` отдаёт `recommendations`.

Query `available=true` у каталога скрывает активности со статусом доступа `closed` и `unknown`. В ответ каталога добавлено поле `institute` (`Institute | null`, институт студента) рядом с `fromMisis`.

Ошибки: `{ "code": "...", "message": "текст для пользователя" }`. Коды в моках: `NOT_FOUND`, `NOT_REGISTERED`, `WRONG_CODE`, `EXTERNAL`, `CLOSED`, `INVALID`, `EMPTY`, `NOT_ENROLLED`, `NOT_ELIGIBLE`. `NOT_ELIGIBLE` приходит от `POST /api/activities/:id/registrations`, если у активности статус доступа `closed` или `unknown` (запись только для другого института или институт не указан).

Урок курса — это `Activity` с `courseId` и `lessonNumber`; у записанного на курс `viewer.registration.via === 'course'`. В `User` добавлены `onboarded`, `fromMisis`, `university`; у `getActivity` — `guestPass`. В `Activity` добавлены `origin` и `viewer.planned`; у `CalendarItem` — `external` и статус `planned`. Дедлайн в `getCalendar` получил поле `href` и `kind: 'homework'` для заданий. Статусы `CreditApplication`: `draft`, `review`, `changes`, `approved`, `rejected`; при `changes` в `comment` текст комиссии.

```ts
type Institute = { id: string; short: string; title: string };   // { id: 'inm', short: 'ИНМ', title: 'Институт новых материалов' }

type User = {
  id: string; firstName: string; lastName: string; role: string; interests: string[];   // role: «Студент ИНМ МИСИС · участник ITAM»
  onboarded: boolean; fromMisis: boolean; university: string;
  institute: Institute | null;       // null, если не указан или студент из другого вуза
};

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
  institutes?: string[];             // id институтов; нет поля — открыто всем
  openToAll?: boolean;               // с institutes: институт в приоритете, но открыто всем; без — только этим институтам
  access: {                          // считает сервер по профилю студента
    status: 'all' | 'yours' | 'priority' | 'closed' | 'unknown';   // unknown — институт не указан
    label: string;                   // «Для студентов ИЭУ», «Студентам всех институтов МИСИС»
    hint?: string;                   // «Укажи институт в профиле, чтобы проверить доступ»
  };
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
  reasons: { type: 'interest' | 'institute' | 'history' | 'deadline' | 'soon' | 'popular'; weight: number; text: string }[];  // первая — главная
};
```

### Правила, взятые из спецификаций `first_back`

- Стажировки и их дедлайны в расписание не попадают (`specs/calendar.md`). Дедлайн и начало события показываются раздельно.
- Посещением считается только отметка. Запись без отметки не увеличивает число посещений (`specs/analytics.md`). Статистика на демо-данных помечена «демо».
- Рекомендации — простое правило без ML (`specs/recommendations.md`): интересы ×3, похожее на посещённое ×2, институт студента ×2 (причина `institute`, «Для студентов ИНМ»; недоступные активности исключаются), близкий дедлайн, «уже на этой неделе», популярность, минус темы скрытых карточек. Каталог доступен независимо от подборки.

### Что решить вместе с бэкендом

- Чекин в `specs/checkin.md` ветки `first_back` заморожен, а в макете он есть (экраны 04 и 05). Нужно согласовать формат QR (в демо `itam-checkin:<activityId>:<code>`), окно отметки и роль организатора.
- Перенос аудитории: откуда приходит `previousRoom` и нужно ли уведомление в боте.
- Обложки: оставить генерируемую графику по `art` и `color` или отдавать картинки.
- Подтверждённые ссылки: чаты клубов и страницы внешних событий и стажировок. Пока чаты ведут в ITAM.Bot, а у внешних карточек переход отключён. TeamFinder ведёт в `t.me/teamfinder_hack_bot` (из материалов ветки `amir-locals`).
- Цель месяца (сейчас 4 посещения) и период «Семестр» (с 1 сентября) — константы демо.
- Хакатоны, стажировки, история посещений и организаторы в моках демонстрационные.
- ITAM Education: нужен API платформы (курсы, уроки, задания, отправка ответа) или общая авторизация по Telegram вместо кода из бота. Названия курсов взяты с публичной страницы `edu.itatmisis.ru`, уроки, задания и оценки в моках демонстрационные.
- Перезачёт: список соревнований, правила и сроки подачи — от учебного офиса; загрузка файлов (в демо сохраняются только имена).
- Студенты других вузов: можно ли им на все курсы ITAM или только на часть, как оформляется гостевой пропуск (кто подаёт списки на охрану, нужен ли паспорт), можно ли им участвовать в перезачёте у себя в вузе.
- Институты: точный список институтов (в моках шесть, демонстрационные), кто размечает `institutes` и `openToAll` у события (организатор при создании или модератор), нужен ли курс (год обучения) как второй признак доступа, и как поступать с аспирантами и магистрами других институтов.
- В МИСИС или вне вуза: кто проставляет `origin` (организатор при создании события или модератор) и считать ли события партнёров, проходящие в кампусе, внутренними.
- Обратная связь и апелляции: куда приходят (чат организаторов, таблица) и как ответ возвращается пользователю.
- Менторство: менторы в моках вымышленные. Нужны реальный список, кто координатор и куда приходят заявки.
