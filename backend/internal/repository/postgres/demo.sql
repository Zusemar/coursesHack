-- Демо-контент из frontend/src/api/mock-data.js и mock-education.js.
-- Повторная загрузка сохраняет существующие карточки и расписание. Ссылки-заглушки опущены.
INSERT INTO courses (id, title, about, art, color, topic, level, format, semester, tags, published_at, is_demo, enrollment_open)
SELECT demo.*, now(), true, demo.id <> 'gamedesign'
FROM (VALUES
    ('product-design', 'Продуктовый дизайн', 'Продуктовый UX/UI-дизайн: Figma и дизайн-системы, исследования, сценарии и интерфейс от идеи до макета.',
     'arc', 'orange', 'Дизайн', 'С нуля', 'Офлайн в корпусе Б, записи уроков на платформе', 'Осень 2026',
     ARRAY['дизайн', 'figma', 'ux', 'ui', 'интерфейсы']),
    ('backend-golang', 'Бэкенд на Golang', 'Курс про бэкенд на Go: HTTP, базы данных, деплой и проектирование систем. В конце — свой сервис в команде.',
     'squares', 'lavender', 'Backend', 'Нужна база программирования', 'Онлайн и офлайн в Б-835', 'Осень 2026',
     ARRAY['go', 'golang', 'backend', 'бэкенд', 'postgresql']),
    ('frontend', 'Frontend', 'Для тех, кто хочет в веб-разработку со стороны фронтенда: от вёрстки и CSS до первых интерфейсов на JavaScript.',
     'arc', 'mint', 'Фронтенд', 'С нуля', 'Офлайн в корпусе Б', 'Осень 2026',
     ARRAY['фронтенд', 'html', 'css', 'javascript', 'вёрстка']),
    ('classic-ml', 'Classic ML', 'Классическое машинное обучение: данные, метрики, линейные модели и деревья, честная валидация.',
     'rosette', 'beige', 'ML', 'Нужен Python', 'Офлайн в корпусе А', 'Осень 2026',
     ARRAY['ml', 'python', 'данные', 'аналитика']),
    ('gamedesign', 'Геймдизайн', 'Как придумать механику, собрать прототип и проверить, интересно ли в это играть.',
     'squares', 'orange', 'Геймдев', 'С нуля', 'Офлайн в корпусе Б', 'Осень 2026',
     ARRAY['геймдев', 'игры', 'геймдизайн'])
) AS demo(id, title, about, art, color, topic, level, format, semester, tags)
ON CONFLICT (id) DO NOTHING;

INSERT INTO clubs (id, title, eyebrow, summary, about, chat_label, topic, art, color, tags, published_at, is_demo)
SELECT demo.*, now(), true
FROM (VALUES
    ('design-club', 'Дизайн-клуб', 'Сообщество / ITAM', 'Обсуждения и разборы работ',
     'Обсуждаем дизайн интерфейсов, разбираем работы и делимся находками.', 'Чат участников', 'Дизайн', 'rosette', 'lavender',
     ARRAY['дизайн', 'клуб', 'сообщество', 'figma']),
    ('hack-club', 'Хакатон-клуб', 'Сообщество / ITAM', 'Команды, подготовка и разборы защит',
     'Собираем команды на соревнования, готовимся к защитам и ведём базу знаний по хакатонам.', 'Чат клуба', 'Хакатоны', 'arc', 'orange',
     ARRAY['хакатон', 'хакатоны', 'команда', 'клуб']),
    ('ai-club', 'AI Knowledge Club', 'Сообщество / ITAM', 'Разборы статей и практика с ML',
     'Читаем и обсуждаем статьи, делаем небольшие ML-проекты и готовимся к соревнованиям по анализу данных.', 'Чат клуба', 'ML', 'rosette', 'beige',
     ARRAY['ml', 'ai', 'данные', 'клуб']),
    ('gamedev-club', 'GameDev клуб', 'Сообщество / ITAM', 'Джемы и прототипы игр',
     'Собираем команды на геймджемы, делаем прототипы и показываем их друг другу.', 'Чат клуба', 'Геймдев', 'squares', 'orange',
     ARRAY['геймдев', 'игры', 'джем', 'клуб']),
    ('robotics-club', 'Клуб робототехники', 'Сообщество / ITAM', 'Роботы и битвы роботов',
     'Конструируем и программируем роботов, выступаем в битвах роботов.', 'Чат клуба', 'Робототехника', 'squares', 'lavender',
     ARRAY['роботы', 'робототехника', 'железо', 'клуб']),
    ('acm-club', 'ACM клуб', 'Сообщество / ITAM', 'Спортивное программирование и ICPC',
     'Тренировки по алгоритмам и подготовка команд к олимпиаде ICPC.', 'Чат клуба', 'Алгоритмы', 'arc', 'mint',
     ARRAY['алгоритмы', 'icpc', 'олимпиады', 'спортивное программирование', 'клуб']),
    ('ctf-club', 'CTF клуб', 'Сообщество / ITAM', 'Кибербезопасность и CTF',
     'Решаем задачи CTF, разбираем уязвимости и выступаем на соревнованиях по информационной безопасности.', 'Чат клуба', 'Безопасность', 'rosette', 'lavender',
     ARRAY['ctf', 'безопасность', 'кибербезопасность', 'клуб'])
) AS demo(id, title, eyebrow, summary, about, chat_label, topic, art, color, tags)
ON CONFLICT (id) DO NOTHING;

INSERT INTO activities (
    id, club_id, kind, title, description, level, topic, audience, tags, eyebrow,
    series, poster_number, art, color, organizer, external, source_name,
    deadline_at, team_size, format, start_label, hidden_in_catalog, published_at, is_demo,
    registration_enabled, capacity
)
SELECT demo.id, clubs.id, demo.kind, demo.title, demo.description, demo.level, demo.topic,
       demo.audience, demo.tags, demo.eyebrow, demo.series, demo.poster_number, demo.art,
       demo.color, demo.organizer, demo.external, demo.source_name, demo.deadline::timestamptz,
       demo.team_size, demo.format, demo.start_label, demo.hidden_in_catalog, now(), true,
       demo.id IN ('career-talk', 'go-meetup', 'ai-agents-masterclass'), CASE WHEN demo.id = 'career-talk' THEN 18 WHEN demo.id = 'ai-agents-masterclass' THEN 40 END
FROM (VALUES
    ('design-practice', 'design-club', 'course', 'Дизайн на практике',
     'Соберём первый экран приложения в Figma и разберём его вместе.', 'Начальный', 'Дизайн', 'Начальный уровень',
     ARRAY['дизайн', 'figma', 'интерфейсы', 'ui', 'ux'],
     'Урок 5 / Продуктовый дизайн', 'ITAM EDUCATION', '05', 'arc', 'orange', 'ITAM', false, NULL,
     NULL, NULL, NULL, NULL, false),
    ('go-team', NULL, 'course', 'Go в команде',
     'Пишем сервис на Go вчетвером: ветки, ревью и общий код без конфликтов.', 'Продвинутый', 'Backend', 'Продвинутый уровень',
     ARRAY['go', 'golang', 'backend', 'бэкенд', 'команда'],
     'Урок 14 / Бэкенд на Golang', 'ITAM EDUCATION', '14', 'squares', 'lavender', 'ITAM', false, NULL,
     NULL, NULL, NULL, NULL, false),
    ('frontend-start', NULL, 'course', 'Фронтенд с нуля',
     'Вёрстка адаптивного экрана по макету: сетка, отступы и состояния кнопок.', 'Начальный', 'Фронтенд', 'Начальный уровень',
     ARRAY['фронтенд', 'html', 'css', 'вёрстка', 'интерфейсы', 'figma'],
     'Урок 5 / Frontend', 'ITAM EDUCATION', '05', 'arc', 'mint', 'ITAM', false, NULL,
     NULL, NULL, NULL, NULL, false),
    ('ml-intro', NULL, 'course', 'Введение в ML',
     'Первая модель классификации: данные, метрики и честная проверка на отложенной выборке.', 'Начальный', 'ML', 'Начальный уровень, нужен Python',
     ARRAY['ml', 'python', 'данные', 'аналитика'],
     'Урок 2 / Classic ML', 'ITAM EDUCATION', '02', 'rosette', 'beige', 'ITAM', false, NULL,
     NULL, NULL, NULL, NULL, false),
    ('gamedev-proto', NULL, 'course', 'Геймдев: первый прототип',
     'Собираем играбельный прототип за полтора часа: управление, камера и одна механика.', 'Начальный', 'Геймдев', 'Начальный уровень',
     ARRAY['геймдев', 'игры', 'unity', 'дизайн'],
     'Урок 1 / Геймдизайн', 'ITAM EDUCATION', '01', 'squares', 'orange', 'ITAM', false, NULL,
     NULL, NULL, NULL, NULL, false),
    ('pd-design-system', NULL, 'course', 'Дизайн-система за вечер',
     'Собираем библиотеку компонентов и токены цвета для своего проекта.', 'Урок курса', 'Дизайн', 'Участникам курса',
     ARRAY['дизайн', 'figma', 'дизайн-система'],
     'Урок 6 / Продуктовый дизайн', 'ITAM EDUCATION', '06', 'arc', 'orange', 'ITAM', false, NULL,
     NULL, NULL, NULL, NULL, false),
    ('go-deploy', NULL, 'course', 'Deploy в прод',
     'Docker, docker compose и выкладка сервиса на VPS.', 'Урок курса', 'Backend', 'Участникам курса',
     ARRAY['go', 'backend', 'docker', 'деплой'],
     'Урок 15 / Бэкенд на Golang', 'ITAM EDUCATION', '15', 'squares', 'lavender', 'ITAM', false, NULL,
     NULL, NULL, NULL, NULL, false),
    ('fe-forms', NULL, 'course', 'Формы и состояния',
     'Поля ввода, ошибки, загрузка и пустые состояния интерфейса.', 'Урок курса', 'Фронтенд', 'Участникам курса',
     ARRAY['фронтенд', 'javascript', 'формы'],
     'Урок 6 / Frontend', 'ITAM EDUCATION', '06', 'arc', 'mint', 'ITAM', false, NULL,
     NULL, NULL, NULL, NULL, false),
    ('ml-trees', NULL, 'course', 'Деревья решений',
     'Решающие деревья, переобучение и как его заметить.', 'Урок курса', 'ML', 'Участникам курса',
     ARRAY['ml', 'python', 'деревья'],
     'Урок 3 / Classic ML', 'ITAM EDUCATION', '03', 'rosette', 'beige', 'ITAM', false, NULL,
     NULL, NULL, NULL, NULL, false),
    ('ikn-career-fair', NULL, 'meetup', 'Ярмарка стажировок ИКН',
     'Компании-партнёры института рассказывают о стажировках и проводят экспресс-собеседования. Организует ИКН МИСИС, ITAM помогает с афишей.', 'Для всех', 'Карьера', 'Студентам ИКН и всего МИСИС',
     ARRAY['карьера', 'стажировки', 'работа', 'мисис', 'икн'],
     'Событие / Институт', 'ИКН МИСИС', '15', 'rosette', 'beige', 'ИКН МИСИС', false, NULL,
     NULL, NULL, NULL, NULL, false),
    ('winter-hack', 'hack-club', 'hackathon', 'Зимний хакатон ITAM',
     'Два дня делаем Telegram Mini App для кампуса. Менторы ITAM на площадке, защита в воскресенье.', 'Для всех', 'Хакатоны', 'Командам из 3–5 человек',
     ARRAY['хакатон', 'хакатоны', 'команда', 'telegram', 'фронтенд', 'backend', 'дизайн'],
     'Хакатон / Внутренний', 'ITAM HACK', '48ч', 'arc', 'lavender', 'ITAM', false, NULL,
     '2026-12-16T23:59:00+03:00', '3–5 человек', 'Очно, коворкинг ITAM', NULL, false),
    ('case-cup', NULL, 'hackathon', 'Кейс-чемпионат по продуктовой аналитике',
     'Онлайн-чемпионат внешнего организатора. Регистрация и правила на его странице.', 'Для всех', 'Аналитика', 'Командам из 2–4 человек',
     ARRAY['хакатон', 'хакатоны', 'аналитика', 'данные', 'продукт'],
     'Хакатон / У организатора', 'ВНЕШНЕЕ СОБЫТИЕ', '72ч', 'squares', 'mint', 'Внешний организатор (демо)', true, 'Внешний организатор (демо)',
     '2026-12-11T23:59:00+03:00', '2–4 человека', 'Онлайн', NULL, false),
    ('ml-hack', NULL, 'hackathon', 'Хакатон ML-сервисов',
     'Нужно довести модель до работающего сервиса с API. Организатор внешний.', 'Средний', 'ML', 'Командам из 3–4 человек',
     ARRAY['хакатон', 'хакатоны', 'ml', 'backend', 'python'],
     'Хакатон / У организатора', 'ВНЕШНЕЕ СОБЫТИЕ', '36ч', 'rosette', 'beige', 'Внешний организатор (демо)', true, 'Внешний организатор (демо)',
     '2026-12-20T23:59:00+03:00', '3–4 человека', 'Очно', NULL, false),
    ('intern-backend', NULL, 'internship', 'Стажировка: backend на Go',
     'Демо-карточка. Три месяца в команде платформы: сервисы на Go, PostgreSQL и code review.', '3–4 курс', 'Backend', 'Студентам 3–4 курса',
     ARRAY['стажировка', 'карьера', 'go', 'backend', 'postgresql'],
     'Стажировка / Компания-партнёр', 'СТАЖИРОВКА', 'Go', 'squares', 'lavender', 'Компания-партнёр (демо)', true, 'Компания-партнёр (демо)',
     '2026-12-18T23:59:00+03:00', NULL, 'Гибрид, 20 ч/нед', 'Февраль 2027', false),
    ('intern-design', NULL, 'internship', 'Стажировка: продуктовый дизайнер',
     'Демо-карточка. Исследования, прототипы в Figma и работа с продуктовой командой.', 'Есть портфолио', 'Дизайн', 'Студентам с портфолио',
     ARRAY['стажировка', 'карьера', 'дизайн', 'figma', 'ux'],
     'Стажировка / Компания-партнёр', 'СТАЖИРОВКА', 'UX', 'arc', 'orange', 'Компания-партнёр (демо)', true, 'Компания-партнёр (демо)',
     '2026-12-25T23:59:00+03:00', NULL, 'Офис, полный день', 'Март 2027', false),
    ('design-club-meetup', 'design-club', 'meetup', 'Встреча дизайн-клуба',
     'Знакомимся с клубом, показываем свои первые макеты и выбираем темы следующих встреч.', 'Для всех', 'Дизайн', 'Всем, кому интересен дизайн',
     ARRAY['дизайн', 'клуб', 'встреча', 'figma'],
     'Событие / Дизайн-клуб', 'ITAM EVENTS', '13', 'rosette', 'lavender', 'ITAM', false, NULL,
     NULL, NULL, NULL, NULL, false),
    ('open-meetup', NULL, 'meetup', 'Открытый митап',
     'Митап внешнего организатора. Регистрация проходит на его странице, ITAM только рассказывает о событии.', 'Для всех', 'Разработка', 'Студентам и выпускникам',
     ARRAY['митап', 'разработка', 'внешнее', 'backend', 'фронтенд'],
     'Событие / У организатора', 'ВНЕШНЕЕ СОБЫТИЕ', '14', 'squares', 'mint', 'Внешний организатор (демо)', true, 'Внешний организатор (демо)',
     NULL, NULL, NULL, NULL, false),
    ('career-talk', NULL, 'meetup', 'Как пройти первое собеседование',
     'Выпускники ITAM рассказывают, как готовиться к техническому интервью и что смотрят в резюме.', 'Для всех', 'Карьера', 'Всем, кто ищет стажировку',
     ARRAY['карьера', 'собеседование', 'стажировка', 'резюме'],
     'Митап / Карьера', 'ITAM EVENTS', '15', 'arc', 'beige', 'ITAM', false, NULL,
     NULL, NULL, NULL, NULL, false),
    ('go-meetup', NULL, 'meetup', 'Go-митап: конкурентность на практике',
     'Горутины, каналы и типичные гонки на примерах из студенческих проектов.', 'Средний', 'Backend', 'Тем, кто пишет на Go',
     ARRAY['go', 'golang', 'backend', 'митап'],
     'Митап / Backend', 'ITAM EVENTS', '16', 'squares', 'lavender', 'ITAM', false, NULL,
     NULL, NULL, NULL, NULL, false),
    ('design-review', 'design-club', 'meetup', 'Разбор работ участников',
     'Каждый приносит один экран, остальные дают обратную связь по сетке, типографике и сценарию.', 'Для участников клуба', 'Дизайн', 'Участникам дизайн-клуба',
     ARRAY['дизайн', 'разбор', 'клуб'],
     'Встреча / Дизайн-клуб', 'ДИЗАЙН-КЛУБ', '13', 'squares', 'beige', 'ITAM', false, NULL,
     NULL, NULL, NULL, NULL, true),
    ('ai-agents-masterclass', 'ai-club', 'meetup', 'Мастер-класс по ИИ-агентам',
     'Альфа-Будущее и AI Knowledge Club разбирают, как устроены ИИ-агенты: планирование, инструменты, память и оценка качества. Спикеры — Никита Беловашин и Максим Хандусь (Альфа-Банк). Участие по заявке.', 'Для всех', 'ML', 'Студентам МИСИС',
     ARRAY['ml', 'ии', 'агенты', 'llm', 'ai'],
     'Мастер-класс / AI Knowledge Club', 'Альфа-Будущее × AI Knowledge Club', '14', 'rosette', 'mint', 'AI Knowledge Club', false, NULL,
     NULL, NULL, NULL, NULL, false)
) AS demo(
    id, club_id, kind, title, description, level, topic, audience, tags, eyebrow, series,
    poster_number, art, color, organizer, external, source_name, deadline, team_size,
    format, start_label, hidden_in_catalog
)
LEFT JOIN clubs ON clubs.id = demo.club_id AND clubs.is_demo
ON CONFLICT (id) DO NOTHING;

-- Связываем также ранее загруженные демо-уроки по стабильным ID.
UPDATE activities AS lesson
SET course_id = course.id, lesson_number = demo.lesson_number
FROM (VALUES
    ('design-practice', 'product-design', 5),
    ('go-team', 'backend-golang', 14),
    ('frontend-start', 'frontend', 5),
    ('ml-intro', 'classic-ml', 2),
    ('gamedev-proto', 'gamedesign', 1),
    ('pd-design-system', 'product-design', 6),
    ('go-deploy', 'backend-golang', 15),
    ('fe-forms', 'frontend', 6),
    ('ml-trees', 'classic-ml', 3)
) AS demo(activity_id, course_id, lesson_number)
JOIN courses AS course ON course.id = demo.course_id AND course.is_demo
WHERE lesson.id = demo.activity_id AND lesson.is_demo AND lesson.kind = 'course'
    AND NOT lesson.external AND lesson.course_id IS NULL
    AND NOT EXISTS (
        SELECT 1 FROM activities AS existing
        WHERE existing.course_id = course.id AND existing.lesson_number = demo.lesson_number
    );

INSERT INTO activity_sessions (id, activity_id, label, starts_at, ends_at, building, room, previous_room)
SELECT demo.id, demo.activity_id, demo.label, demo.starts_at::timestamptz, demo.ends_at::timestamptz,
       demo.building, demo.room, demo.previous_room
FROM (VALUES
    ('design-practice-1', 'design-practice', 'Урок 5', '2026-12-12T18:30:00+03:00',
     '2026-12-12T20:00:00+03:00', 'Корпус Б', '412', '308'),
    ('go-team-1', 'go-team', 'Урок 14', '2026-12-15T18:30:00+03:00',
     '2026-12-15T20:00:00+03:00', 'Корпус Б', '835', NULL),
    ('frontend-start-4', 'frontend-start', 'Урок 5', '2026-12-09T18:00:00+03:00',
     '2026-12-09T19:30:00+03:00', 'Корпус Б', '512', NULL),
    ('ml-intro-2', 'ml-intro', 'Урок 2', '2026-12-10T19:00:00+03:00',
     '2026-12-10T20:30:00+03:00', 'Корпус А', '217', NULL),
    ('gamedev-proto-1', 'gamedev-proto', 'Урок 1', '2026-12-11T18:30:00+03:00',
     '2026-12-11T20:00:00+03:00', 'Корпус Б', '410', NULL),
    ('pd-design-system-1', 'pd-design-system', 'Урок 6', '2026-12-19T18:30:00+03:00',
     '2026-12-19T20:00:00+03:00', 'Корпус Б', '308', NULL),
    ('go-deploy-1', 'go-deploy', 'Урок 15', '2026-12-22T18:00:00+03:00',
     '2026-12-22T19:30:00+03:00', 'Корпус Б', '835', NULL),
    ('fe-forms-1', 'fe-forms', 'Урок 6', '2026-12-16T18:00:00+03:00',
     '2026-12-16T19:30:00+03:00', 'Корпус Б', '512', NULL),
    ('ml-trees-1', 'ml-trees', 'Урок 3', '2026-12-17T19:00:00+03:00',
     '2026-12-17T20:30:00+03:00', 'Корпус А', '217', NULL),
    ('ikn-career-fair-1', 'ikn-career-fair', NULL, '2026-12-15T15:00:00+03:00',
     '2026-12-15T18:00:00+03:00', 'Корпус А, атриум', NULL, NULL),
    ('winter-hack-1', 'winter-hack', NULL, '2026-12-19T10:00:00+03:00',
     '2026-12-20T18:00:00+03:00', 'Коворкинг ITAM', NULL, NULL),
    ('case-cup-1', 'case-cup', NULL, '2026-12-12T12:00:00+03:00',
     '2026-12-14T12:00:00+03:00', 'Онлайн', NULL, NULL),
    ('ml-hack-1', 'ml-hack', NULL, '2026-12-26T10:00:00+03:00',
     '2026-12-27T22:00:00+03:00', 'У организатора', NULL, NULL),
    ('design-club-meetup-1', 'design-club-meetup', NULL, '2026-12-13T15:00:00+03:00',
     '2026-12-13T16:30:00+03:00', 'Корпус Б', '412', NULL),
    ('open-meetup-1', 'open-meetup', NULL, '2026-12-14T19:00:00+03:00',
     '2026-12-14T21:00:00+03:00', 'У организатора', NULL, NULL),
    ('career-talk-1', 'career-talk', NULL, '2026-12-11T19:00:00+03:00',
     '2026-12-11T20:30:00+03:00', 'Корпус А', '305', NULL),
    ('go-meetup-1', 'go-meetup', NULL, '2026-12-17T19:00:00+03:00',
     '2026-12-17T20:30:00+03:00', 'Корпус Б', '835', NULL),
    ('design-review-1', 'design-review', NULL, '2026-12-16T18:30:00+03:00',
     '2026-12-16T20:00:00+03:00', 'Коворкинг ITAM', NULL, NULL),
    ('ai-agents-masterclass-1', 'ai-agents-masterclass', NULL, '2026-12-14T18:00:00+03:00',
     '2026-12-14T20:00:00+03:00', 'Корпус Б', '734', NULL)
) AS demo(id, activity_id, label, starts_at, ends_at, building, room, previous_room)
JOIN activities ON activities.id = demo.activity_id AND activities.is_demo
ON CONFLICT (id) DO NOTHING;

-- Обложка и флаг «крупное событие» для блока «Скоро» на главной.
UPDATE activities SET cover_url = './assets/events/ai-agents-masterclass.jpg', featured = true
WHERE id = 'ai-agents-masterclass' AND is_demo;

INSERT INTO homeworks (id, course_id, title, description, deadline_at)
SELECT demo.id, demo.course_id, demo.title, demo.description, demo.deadline_at::timestamptz
FROM (VALUES
    ('fe-grid', 'frontend', 'Сетка по макету', 'Сверстать экран по макету из урока, без фреймворков.', '2026-12-05T23:59:00+03:00'),
    ('fe-card', 'frontend', 'Адаптивная карточка события', 'Карточка с обложкой, датой и кнопкой. Должна выглядеть хорошо от 320 до 480 px. Ответ — ссылка на репозиторий или песочницу.', '2026-12-14T23:59:00+03:00'),
    ('pd-onboarding', 'product-design', 'Экран онбординга в Figma', 'Один экран онбординга для мини-приложения: заголовок, иллюстрация, основная кнопка. Пришлите ссылку на фрейм.', '2026-12-18T23:59:00+03:00'),
    ('go-postgres', 'backend-golang', 'Добавляем PostgreSQL', 'Подключить PostgreSQL к сервису из прошлых уроков, вынести конфиг в окружение, добавить миграции.', '2026-12-20T23:59:00+03:00'),
    ('ml-hw2', 'classic-ml', 'ДЗ по второму занятию', 'Обучить модель на датасете из урока и сравнить метрики на отложенной выборке. Ответ — ссылка на ноутбук.', NULL)
) AS demo(id, course_id, title, description, deadline_at)
JOIN courses c ON c.id = demo.course_id AND c.is_demo
ON CONFLICT (id) DO NOTHING;
