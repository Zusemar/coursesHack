// Демо-данные для учёбы, перезачёта и менторства.
// Курсы и устройство уроков и заданий повторяют образовательную платформу ITAM Education
// (edu.itatmisis.ru, уведомления — @itatmisis_edu_bot). Даты, задания, оценки и заявки — демонстрационные.

export const education = {
  platformUrl: 'https://edu.itatmisis.ru',
  botUrl: 'https://t.me/itatmisis_edu_bot',

  // Уроки курсов — это активности kind: 'course' с полем courseId в mock-data.js.
  // pastLessons — прошедшие уроки до начала демо, чтобы был виден прогресс.
  courses: [
    {
      id: 'product-design',
      cover: 'https://edu.itatmisis.ru/files/courses/593c259b-7a2e-4ebd-95d6-3a7a0ae041ed/cover.png',
      title: 'Продуктовый дизайн',
      topic: 'Дизайн',
      level: 'С нуля',
      semester: 'Осень 2026',
      about: 'Продуктовый UX/UI-дизайн: Figma и дизайн-системы, исследования, сценарии и интерфейс от идеи до макета.',
      format: 'Офлайн в корпусе Б, записи уроков на платформе',
      color: 'orange',
      art: 'arc',
      enrollmentOpen: true,
      lessonsTotal: 12,
      pastLessons: [
        { title: 'Figma: автолейаут', startsAt: '2026-09-17T18:30:00+03:00', historyId: 'h2' },
        { title: 'Figma: компоненты', startsAt: '2026-09-24T18:30:00+03:00', historyId: 'h3' },
        { title: 'Типографика в интерфейсах', startsAt: '2026-11-19T18:30:00+03:00', historyId: 'h12' },
        { title: 'Дизайн-система за час', startsAt: '2026-11-28T18:30:00+03:00', historyId: 'h14' },
      ],
      tags: ['дизайн', 'figma', 'ux', 'ui', 'интерфейсы'],
    },
    {
      id: 'backend-golang',
      cover: 'https://edu.itatmisis.ru/files/courses/4b18ea76-686c-4530-bbeb-35af34ca25a7/cover.png',
      title: 'Бэкенд на Golang',
      topic: 'Backend',
      level: 'Нужна база программирования',
      semester: 'Осень 2026',
      about: 'Курс про бэкенд на Go: HTTP, базы данных, деплой и проектирование систем. В конце — свой сервис в команде.',
      format: 'Онлайн и офлайн в Б-835',
      color: 'lavender',
      art: 'squares',
      enrollmentOpen: true,
      lessonsTotal: 16,
      pastLessons: [
        { title: 'БД 1', startsAt: '2026-10-19T18:20:00+03:00' },
        { title: 'Deploy 1', startsAt: '2026-10-26T18:00:00+03:00' },
        { title: 'System design 1', startsAt: '2026-11-02T18:00:00+03:00' },
      ],
      tags: ['go', 'golang', 'backend', 'бэкенд', 'postgresql'],
    },
    {
      id: 'frontend',
      cover: 'https://edu.itatmisis.ru/files/courses/c82c0f30-f77c-47bd-ac39-426b55a4d00f/cover.png',
      title: 'Frontend',
      topic: 'Фронтенд',
      level: 'С нуля',
      semester: 'Осень 2026',
      about: 'Для тех, кто хочет в веб-разработку со стороны фронтенда: от вёрстки и CSS до первых интерфейсов на JavaScript.',
      format: 'Офлайн в корпусе Б',
      color: 'mint',
      art: 'arc',
      enrollmentOpen: true,
      lessonsTotal: 10,
      pastLessons: [
        { title: 'Вёрстка: занятие 1', startsAt: '2026-10-08T18:00:00+03:00', historyId: 'h5' },
        { title: 'Вёрстка: занятие 2', startsAt: '2026-10-15T18:00:00+03:00', historyId: 'h6' },
        { title: 'Вёрстка: занятие 3', startsAt: '2026-10-29T18:00:00+03:00', historyId: 'h8' },
        { title: 'Практикум по сетке', startsAt: '2026-12-02T18:00:00+03:00', historyId: 'h15' },
      ],
      tags: ['фронтенд', 'html', 'css', 'javascript', 'вёрстка'],
    },
    {
      id: 'classic-ml',
      cover: 'https://edu.itatmisis.ru/files/courses/fdbb3941-d489-4132-b5b4-5a0e0965a7ee/cover.png',
      title: 'Classic ML',
      topic: 'ML',
      level: 'Нужен Python',
      semester: 'Осень 2026',
      about: 'Классическое машинное обучение: данные, метрики, линейные модели и деревья, честная валидация.',
      format: 'Офлайн в корпусе А',
      color: 'beige',
      art: 'rosette',
      enrollmentOpen: true,
      lessonsTotal: 10,
      pastLessons: [
        { title: 'Введение и данные', startsAt: '2026-11-12T19:00:00+03:00', historyId: 'h10' },
      ],
      tags: ['ml', 'python', 'данные', 'аналитика'],
    },
    {
      id: 'gamedesign',
      title: 'Геймдизайн',
      topic: 'Геймдев',
      level: 'С нуля',
      semester: 'Осень 2026',
      about: 'Как придумать механику, собрать прототип и проверить, интересно ли в это играть.',
      format: 'Офлайн в корпусе Б',
      color: 'orange',
      art: 'squares',
      enrollmentOpen: false,
      lessonsTotal: 8,
      pastLessons: [],
      tags: ['геймдев', 'игры', 'геймдизайн'],
    },
    // Ниже — остальные курсы осени 2026 с edu.itatmisis.ru: названия и обложки настоящие, описания и расписание демонстрационные.
    {
      id: '3d-game-art',
      cover: 'https://edu.itatmisis.ru/files/courses/c7e8f50c-65ae-4486-8f2f-1f79a7fbafc9/cover.png',
      title: '3D Game Art',
      topic: 'Геймдев',
      level: 'С нуля',
      semester: 'Осень 2026',
      about: 'Моделирование и текстуры для игр в Blender: от простого пропса до персонажа.',
      format: 'Офлайн в корпусе Б, записи уроков на платформе',
      color: 'orange',
      art: 'squares',
      enrollmentOpen: true,
      lessonsTotal: 10,
      pastLessons: [
        { title: 'Интерфейс Blender и первые формы', startsAt: '2026-09-21T18:00:00+03:00' },
        { title: 'Low poly моделирование', startsAt: '2026-10-12T18:00:00+03:00' },
        { title: 'UV-развёртка', startsAt: '2026-11-16T18:00:00+03:00' },
      ],
      tags: ['3d', 'blender', 'геймдев', 'игры'],
    },
    {
      id: 'advanced-golang',
      cover: 'https://edu.itatmisis.ru/files/courses/c86eebdc-d57b-425f-9b3c-d12373f7329e/cover.png',
      title: 'Advanced Golang',
      topic: 'Backend',
      level: 'Нужна база Go',
      semester: 'Осень 2026',
      about: 'Продвинутый Go: конкурентность, профилирование, устройство рантайма.',
      format: 'Онлайн и офлайн в Б-836',
      color: 'lavender',
      art: 'squares',
      enrollmentOpen: false,
      lessonsTotal: 8,
      pastLessons: [
        { title: 'Горутины и планировщик', startsAt: '2026-10-20T18:00:00+03:00' },
        { title: 'Каналы и select', startsAt: '2026-11-17T18:00:00+03:00' },
      ],
      tags: ['go', 'golang', 'backend', 'бэкенд'],
    },
    {
      id: 'ctf',
      cover: 'https://edu.itatmisis.ru/files/courses/5a1c9ac3-b154-4848-9941-1db607232b35/cover.png',
      title: 'CTF Crash Course',
      topic: 'Безопасность',
      level: 'С нуля',
      semester: 'Осень 2026',
      about: 'Вход в кибербезопасность: задачи CTF по вебу, криптографии и реверсу.',
      format: 'Офлайн в корпусе Г, задачи на платформе',
      color: 'mint',
      art: 'rosette',
      enrollmentOpen: true,
      lessonsTotal: 12,
      pastLessons: [
        { title: 'Что такое CTF и как играть', startsAt: '2026-09-25T18:30:00+03:00' },
        { title: 'Веб: SQL-инъекции', startsAt: '2026-10-16T18:30:00+03:00' },
        { title: 'Криптография: шифры', startsAt: '2026-11-20T18:30:00+03:00' },
      ],
      tags: ['ctf', 'безопасность', 'кибербезопасность'],
    },
    {
      id: 'flutter',
      cover: 'https://edu.itatmisis.ru/files/courses/4cfdcf0a-e3c2-476b-b681-bb837c95f613/cover.png',
      title: 'Flutter',
      topic: 'Мобильная разработка',
      level: 'Нужна база программирования',
      semester: 'Осень 2026',
      about: 'Мобильные приложения на Flutter и Dart для Android и iOS.',
      format: 'Офлайн в корпусе Б',
      color: 'beige',
      art: 'arc',
      enrollmentOpen: true,
      lessonsTotal: 10,
      pastLessons: [
        { title: 'Dart за вечер', startsAt: '2026-10-22T18:00:00+03:00' },
        { title: 'Виджеты и вёрстка экранов', startsAt: '2026-11-19T18:00:00+03:00' },
      ],
      tags: ['flutter', 'dart', 'мобильная разработка'],
    },
    {
      id: 'touchdesigner',
      cover: 'https://edu.itatmisis.ru/files/courses/286501a3-3e89-44f4-94a4-d3bb7ac5cd68/cover.png',
      title: 'TouchDesigner',
      topic: 'Дизайн',
      level: 'С нуля',
      semester: 'Осень 2026',
      about: 'Основы нодовой среды TouchDesigner: генеративная графика и интерактив.',
      format: 'Офлайн в корпусе Г',
      color: 'orange',
      art: 'rosette',
      enrollmentOpen: false,
      lessonsTotal: 8,
      pastLessons: [
        { title: 'Знакомство с интерфейсом', startsAt: '2026-10-23T18:00:00+03:00' },
        { title: 'Операторы TOP и CHOP', startsAt: '2026-11-27T18:00:00+03:00' },
      ],
      tags: ['touchdesigner', 'дизайн', 'медиаарт'],
    },
    {
      id: 'analytics',
      cover: 'https://edu.itatmisis.ru/files/courses/9284243c-944b-424c-9ab1-94a9dcb05d18/cover.png',
      title: 'Аналитика',
      topic: 'Аналитика',
      level: 'С нуля',
      semester: 'Осень 2026',
      about: 'Продуктовая аналитика: метрики, SQL и проверка гипотез.',
      format: 'Онлайн и офлайн в корпусе А',
      color: 'mint',
      art: 'rosette',
      enrollmentOpen: true,
      lessonsTotal: 12,
      pastLessons: [
        { title: 'Метрики продукта', startsAt: '2026-09-28T18:30:00+03:00' },
        { title: 'SQL: выборки и фильтры', startsAt: '2026-10-19T18:30:00+03:00' },
        { title: 'SQL: джойны и группировки', startsAt: '2026-11-09T18:30:00+03:00' },
        { title: 'Воронки и когорты', startsAt: '2026-11-30T18:30:00+03:00' },
      ],
      tags: ['аналитика', 'sql', 'данные'],
    },
    {
      id: 'graphic-design',
      cover: 'https://edu.itatmisis.ru/files/courses/07c6b141-6b81-4596-bd36-de14e5a059da/cover.png',
      title: 'Графический дизайн',
      topic: 'Дизайн',
      level: 'С нуля',
      semester: 'Осень 2026',
      about: 'Композиция, цвет, типографика и работа в Figma.',
      format: 'Офлайн в корпусе Б, записи уроков на платформе',
      color: 'beige',
      art: 'arc',
      enrollmentOpen: true,
      lessonsTotal: 10,
      pastLessons: [
        { title: 'Композиция', startsAt: '2026-09-29T18:00:00+03:00' },
        { title: 'Цвет', startsAt: '2026-10-27T18:00:00+03:00' },
        { title: 'Шрифтовые пары', startsAt: '2026-11-24T18:00:00+03:00' },
      ],
      tags: ['дизайн', 'графический дизайн', 'figma', 'типографика'],
    },
  ],

  // Задания. deadline: null — «можно без ограничений по времени», как в уведомлениях бота.
  // demoStatus — статус у участника, уже записанного на курс в начале демо.
  homeworks: [
    { id: 'fe-grid', courseId: 'frontend', title: 'Сетка по макету', description: 'Сверстать экран по макету из урока, без фреймворков.', deadline: '2026-12-05T23:59:00+03:00', demoStatus: { status: 'graded', grade: '9 / 10', feedback: 'Аккуратно. Проверь отступы на ширине 320 px.' } },
    { id: 'fe-card', courseId: 'frontend', title: 'Адаптивная карточка события', description: 'Карточка с обложкой, датой и кнопкой. Должна выглядеть хорошо от 320 до 480 px. Ответ — ссылка на репозиторий или песочницу.', deadline: '2026-12-14T23:59:00+03:00' },
    { id: 'pd-onboarding', courseId: 'product-design', title: 'Экран онбординга в Figma', description: 'Один экран онбординга для мини-приложения: заголовок, иллюстрация, основная кнопка. Пришлите ссылку на фрейм.', deadline: '2026-12-18T23:59:00+03:00' },
    { id: 'go-postgres', courseId: 'backend-golang', title: 'Добавляем PostgreSQL', description: 'Подключить PostgreSQL к сервису из прошлых уроков, вынести конфиг в окружение, добавить миграции.', deadline: '2026-12-20T23:59:00+03:00' },
    { id: 'ml-hw2', courseId: 'classic-ml', title: 'ДЗ по второму занятию', description: 'Обучить модель на датасете из урока и сравнить метрики на отложенной выборке. Ответ — ссылка на ноутбук.', deadline: null },
  ],

  // ---------- Перезачёт предметов ----------
  credits: {
    types: [
      { id: 'prize', title: 'Победа или призовое место', hint: 'Хакатоны, олимпиады, кейс-чемпионаты' },
      { id: 'sport-programming', title: 'Участие в спортивном программировании', hint: 'ICPC и отборочные этапы' },
    ],
    competitions: ['ICPC, отборочный этап', 'Цифровой прорыв', 'Кейс-чемпионат по продуктовой аналитике', 'Хакатон ML-сервисов'],
    rules: [
      'Подайте заявку в течение семестра, в котором прошло соревнование.',
      'Нужны подтверждения: диплом, ссылка на результаты или письмо организатора.',
      'Комиссия рассматривает заявки до конца сессии и отвечает здесь и в боте.',
      'Одна заявка — одно достижение.',
    ],
    // Заявки участника на старте демо.
    applications: [
      {
        id: 'cr-autumn-hack',
        type: 'prize',
        competition: 'Осенний хакатон ITAM',
        result: '2 место, команда из 4 человек',
        contribution: 'Фронтенд мини-приложения и презентация решения.',
        proofs: ['diploma-autumn-hack.pdf'],
        semester: 'Осень 2026',
        status: 'approved',
        comment: 'Достижение подтверждено, перезачёт оформлен.',
        updatedAt: '2026-10-20T12:00:00+03:00',
      },
      {
        id: 'cr-case-cup',
        type: 'prize',
        competition: 'Кейс-чемпионат по продуктовой аналитике',
        result: 'Финалист',
        contribution: 'Исследование пользователей и прототип дашборда.',
        proofs: [],
        semester: 'Осень 2026',
        status: 'changes',
        comment: 'Приложите диплом финалиста или ссылку на таблицу результатов.',
        updatedAt: '2026-12-08T16:30:00+03:00',
      },
    ],
  },

  // ---------- Менторская программа ITAM.Alumni ----------
  // Снимок каталога ITAM. Данные совпадают с backend/internal/httpapi/mentors.json.
  // Снимок каталога ITAM. Данные совпадают с backend/internal/httpapi/mentors.json.
  mentorProgram: {
    "about": "Выберите специалиста по направлению или опишите свой запрос для подбора ментора.",
    "directions": [
      "Backend",
      "Python",
      "Golang",
      "ИИ-разработка",
      "Product Analyst",
      "Design",
      "Fullstack",
      "C++",
      "Go",
      "БД",
      "Распределённые системы",
      "Frontend",
      "Vue",
      "React",
      "TypeScript",
      "Angular",
      "AI",
      "Кибербезопасность",
      "Алгоритмы",
      "Data Analyst",
      "DS",
      "Research",
      "Product Management",
      "QA",
      "Mobile",
      "NLP",
      "Android",
      "Kotlin",
      "Compose",
      "Робототехника",
      "DevOps",
      "iOS",
      "UIKit",
      "SwiftUI"
    ],
    "goals": [
      "Разобрать проект или код",
      "Подготовиться к собеседованию",
      "Выбрать направление",
      "Подготовиться к хакатону"
    ],
    "isDemo": false,
    "steps": [
      "Выберите направление и изучите профили.",
      "Откройте карточку, чтобы посмотреть темы и формат встреч.",
      "Опишите запрос — координатор подберёт ментора, статус виден в профиле."
    ],
    "title": "Менторство ITAM.Alumni",
    "source": "https://info.itatmisis.ru/programma-mentorstva"
  },
  mentors: [
    {
      "id": "parkievxdu",
      "name": "Степан Пискунов",
      "role": "Backend · Python · Golang · ИИ-разработка",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/parkievxdu.webp",
      "about": "AI coding enjoyer, cо 2 курса познаю российский IT. Успел поработать в гос учреждениях, маленьких компаниях и бигтехах, могу рассказать о плюсах и минусах работы в каждой из них. Дам рефку в Яндекс☺️\n\nПобедитель различных хакатонов: ЛЦТ, ИТС, Весна. Умею создавать решения, которые попадают в желания жюри и забирают первые места.",
      "experience": "Около 3 лет backend-разработки. Сейчас — Middle+ Backend-разработчик в Яндексе, до этого работал в Сбере, Positive Technologies и других компаниях.",
      "topics": [
        "Разобраться, с чего начать в backend-разработке и что изучать дальше.",
        "Разобрать код: найти слабые места, улучшить структуру, тесты и производительность.",
        "Научиться применять AI-инструменты и кодинг-агентов в реальных задачах.",
        "Обсудить старт карьеры и особенности работы в небольших компаниях и бигтехе."
      ],
      "directions": [
        "Backend",
        "Python",
        "Golang",
        "ИИ-разработка"
      ],
      "audience": "Начинающие backend-разработчики, которые изучают Python или Go, готовятся к первой работе или хотят вырасти на текущем месте",
      "links": [],
      "source": "https://info.itatmisis.ru/programma-mentorstva/parkievxdu",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "aleksandr-surikov",
      "name": "Александр Суриков",
      "role": "Product Analyst",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/aleksandr-surikov.webp",
      "about": "ПМ(1/2 курс), ИВТ(3/4). Продуктовый аналитик в Яндекс, могу кинуть рефералку и проследить чтобы HR отвечала не спустя месяц, пингуя ее в лс",
      "experience": "Яндекс, аналитика",
      "topics": [
        "Консультация по собеседованиям",
        "Консультация по продукту, бизнес-юниту, команде",
        "Карьерная консультация",
        "Могу пояснить за аналитику Рекламы в Яндексе и в Директе в частности"
      ],
      "directions": [
        "Product Analyst"
      ],
      "audience": "3+ курс",
      "links": [],
      "source": "https://info.itatmisis.ru/programma-mentorstva/aleksandr-surikov",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "arseniy-koveshnikov",
      "name": "Арсений Ковешников",
      "role": "Design",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/arseniy-koveshnikov.webp",
      "about": "Я — человек, который делает графику. Занимаюсь 3D, моушн-дизайном, иногда практикую всякий прочий дизайн, процедурную графику, VFX и даже разработку. Выпускник Университета МИСИС, бакалавр проектирования САПР и магистр графического дизайна. Контрибьючу в ITAM (наставник в ITAM Media, ментор на первом креатоне Дизайн-клуба)",
      "experience": "В сфере с 2018 года. Участвовал в проектах крупных видеопродакшенов, включая рекламные видеоролики для известных брендов (Сбер, Авито, Ренессанс Страхование и др.). Работаю моушн-дизайнером в Медиадоме «Сириус»",
      "topics": [
        "Выбор направления развития в компьютерной графике (CG)",
        "Практические и технические вопросы по CG и дизайну",
        "Вопросы по работе в ПО (Blender, софт Adobe, Figma и другое)",
        "Короткий фидбэк по проектам"
      ],
      "directions": [
        "Design"
      ],
      "audience": "Любые студенты",
      "links": [
        {
          "url": "https://t.me/arskvshru",
          "label": "t.me"
        }
      ],
      "source": "https://info.itatmisis.ru/programma-mentorstva/arseniy-koveshnikov",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "liza-plastinina",
      "name": "Лиза Пластинина",
      "role": "Middle+ разработчик в Яндексе • Backend • Python",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/liza-plastinina.webp",
      "about": "Пишу бэкенд в ядре Биллинга, Яндекс. Моя команда отвечает за деньги всей компании, помогает получать прибыль и осуществлять выплаты партнерам. В том числе занимаюсь разработкой мультиагентных систем. Отучилась в Летних школах Яндекса (ШБР) — а сейчас сама читаю там лекции, после попала на стажировку и осталась в штате\n\nПомимо этого, выиграла различные хакатоны (Т1, Цифровая Эра Транспорта, InnoGlobal, Purple и др), являюсь медалистом олимпиады Я-Профессионал.",
      "experience": "",
      "topics": [
        "Могу помочь с карьерой: определиться с направлением, выстроить роадмап",
        "Поговорить непосредственно о работе: как попасть на стажировку, как вести себя на собеседованиях, к каким задачам готовиться, как хорошо пройти пробный период",
        "Есть контакт HR — могу пореферить в компанию"
      ],
      "directions": [
        "Backend",
        "Python"
      ],
      "audience": "Для всех студентов любого курса",
      "links": [],
      "source": "https://info.itatmisis.ru/programma-mentorstva/liza-plastinina",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "peter-ibragimov",
      "name": "Петер Ибрагимов",
      "role": "Backend · Golang · Python",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/peter-ibragimov.webp",
      "about": "Имею хороший опыт разработки, проектирования и эксплуатации высоко и средне нагруженных систем, ни раз побеждал в хакатонах и даже иногда выступаю с докладами!",
      "experience": "5 лет коммерческой бекенд разработки.\n\nСфера: бекенд-разработка, high-load. Стек: postgres, redis, go/python, облачные провайдеры, serverless.",
      "topics": [
        "Консультация по технологиям: \"что использовать?\", \"что изучить?\", \"как работает?\""
      ],
      "directions": [
        "Backend",
        "Golang",
        "Python"
      ],
      "audience": "Любые студенты",
      "links": [
        {
          "url": "https://github.com/TeaDove/",
          "label": "github.com"
        },
        {
          "url": "https://www.linkedin.com/in/peter-ibragimov-7907871b7/",
          "label": "www.linkedin.com"
        }
      ],
      "source": "https://info.itatmisis.ru/programma-mentorstva/peter-ibragimov",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "artem-luchnoy",
      "name": "Артем Лучной",
      "role": "Fullstack",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/artem-luchnoy.webp",
      "about": "Учился в мисис на \"Информатика и вычислительная техника (ИВТ)\". Перепробовал себя в разных сферах с разными инструментами. От разработки видеоигр до разработки целых систем. [Стек: NestJS (Node.js) + Prisma + TypeORM, Redis, Kafka, PostgreSQL, TS]",
      "experience": "Опыт (3 года):\n2022-2023: фриланс (fullstack) - в этот период в одиночку разработал систему для медцентра, которой пользуются менеджеры таких компаний как: Теремок, Rostics, Роснефть и другие (1000+).\n2023: \"РОЛЬФ ТЕХ\" middle Backend разработчик (NestJS) – Занимаюсь разработкой корпоративного сервиса. Прошел все циклы разработки в крупной компании с инициализации репозитория и настройки проекта до выхода на prod.\n\nСейчас я - teamlead/techlead backend, руковожу разработкой в 4 проектах и лидирую команду из 11 разработчиков",
      "topics": [
        "Консультации по проектной деятельности",
        "Консультации по жизненному циклу продукта",
        "Консультации по карьерным вопросам",
        "Консультации по технологиям и архитектуре приложений и систем"
      ],
      "directions": [
        "Fullstack"
      ],
      "audience": "Любые студенты",
      "links": [],
      "source": "https://info.itatmisis.ru/programma-mentorstva/artem-luchnoy",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "ivan-ilin",
      "name": "Иван Ильин",
      "role": "Backend · C++ · Go · Python",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/ivan-ilin.webp",
      "about": "• Работаю разработчиком в автономном транспорте Яндекса.\n• Лектор курса по продуктовой разработке в Центральном Университете.\n• Победитель 15+ хакатонов.\n• Полуфиналист ICPC.",
      "experience": "В Яндексе занимаюсь инфраструктурой для автономных грузовиков, машин и роботов.\n\nРаньше работал Python-разработчиком в NlogN и стажёром-разработчиком в Маркетплейсе Яндекс Облака.",
      "topics": [
        "Построить план по обучению.",
        "Посоветоваться, как расти в бигтехе."
      ],
      "directions": [
        "Backend",
        "C++",
        "Go",
        "Python"
      ],
      "audience": "Уровень опыта не важен.",
      "links": [
        {
          "url": "https://vanya.space",
          "label": "Сайт-резюме"
        },
        {
          "url": "https://claude.ai",
          "label": "Claude"
        }
      ],
      "source": "https://info.itatmisis.ru/programma-mentorstva/ivan-ilin",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "roman-merzlikin",
      "name": "Роман Мерзликин",
      "role": "БД · Backend · Распределённые системы",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/roman-merzlikin.webp",
      "about": "Выпускник МИСИС, инженер / руководитель инженерных команд по треку DevOps / Data Engineering - core опыт - распределенные системы хранения и обработки данных.\nПомогаю найти свое направление в IT и стартануть в нем.",
      "experience": "• (текущее) DBA / DBRE - Т-банк (Greenplum, Clickhouse, ETL, DevOps)\n\n• Руководитель направления инфраструктуры в ДОМ.РФ (Greenplum, Postgres, Clickhouse, DevOps).\n\n• Инженер интеграции в CleanData - (PostgreSQL, Java, Python)\n\n• Техлид в проекте по созданию сервиса гео-аналитики и интеграции данных\n\n• Ведущий инженер в Сбер (Teradata, Greenplum, ETL, DevOps).",
      "topics": [
        "Карьерная консультация для начинающих специалистов в IT",
        "Помощь в выходе на рынок труда / росту по скиллам, ЗП",
        "Консультации по технологиям: базы данных (PostgreSQL, Greenplum, Clickhouse), ETL-процессы (airflow, kafka), DevOps (CI/CD, Ansible, Docker)",
        "Best-practices в индустрии - современные архитектуры, паттерны работы с данными",
        "Придумать пет-проект, помочь с проектированием, подогнать под реалии",
        "Провалидировать идеи стартапа",
        "Подкинуть идеи для реализации"
      ],
      "directions": [
        "БД",
        "Backend",
        "Распределённые системы"
      ],
      "audience": "Мотивированные, заинтересованные студенты любых курсов. Будет ближе, если интересует сфера backend / data.\nИдеально - если загрузка позволяет выходить на работу в течение 1-3 мес",
      "links": [],
      "source": "https://info.itatmisis.ru/programma-mentorstva/roman-merzlikin",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "asya-diveha",
      "name": "Ася Дивеха",
      "role": "Design",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/asya-diveha.webp",
      "about": "Прошла путь от стажера до арт-директора за пять лет, развивала три года дизайн-сообщество университета МИСИС, работала в Сбере, Яндексе и Газпромбанке. Сейчас развиваю собственную дизай-студию Blank. Не кусаюсь и готова пригласить на стажировку активных менти 😺",
      "experience": "7 лет, Сбер, Яндекс, Газпромбанк. Дизайн коммуникаций, иллюстрация, маркетинг, PR, SMM",
      "topics": [
        "Консультация по портфолио",
        "Консультация по траектории развития",
        "Консультация по выбору специализации"
      ],
      "directions": [
        "Design"
      ],
      "audience": "Любые студенты",
      "links": [],
      "source": "https://info.itatmisis.ru/programma-mentorstva/asya-diveha",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "timur-nagimov",
      "name": "Тимур Нагимов",
      "role": "Backend ⋅ Python ⋅ Карьера",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/timur-nagimov.webp",
      "about": "Backend-разработчик на Python, поддерживаю и создаю новые процессы в Екоме международного поиска Яндекса. Также провожу собеседования для стажеров",
      "experience": "Третий год работаю в Яндекс, до этого около года работал в банке на роли DS",
      "topics": [
        "Подготовка к интервью в крупные компании",
        "Mock-interview",
        "Карьерная консультация",
        "Рекомендации по резюме"
      ],
      "directions": [
        "Backend",
        "Python"
      ],
      "audience": "Студенты 2 курса и старше",
      "links": [],
      "source": "https://info.itatmisis.ru/programma-mentorstva/timur-nagimov",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "aydar-abdykayymov",
      "name": "Айдар Абдыкайымов",
      "role": "Frontend · Vue · React",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/aydar-abdykayymov.webp",
      "about": "Занимаюсь фронтендом, уже 2 года, за плечами около 15 фриланс проектов, работал в стартапе. В данный момент работаю в криптобирже миддлом на Vue.js x React Js",
      "experience": "Коммерческий опыт работы 1.5 года, сфера деятельности Frontend(Vue, React)",
      "topics": [
        "Консультация по технологиям",
        "Консультация по карьере"
      ],
      "directions": [
        "Frontend",
        "Vue",
        "React"
      ],
      "audience": "Любые студенты",
      "links": [
        {
          "url": "https://github.com/DreamerAI",
          "label": "github.com"
        }
      ],
      "source": "https://info.itatmisis.ru/programma-mentorstva/aydar-abdykayymov",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "evgeniy-shmat",
      "name": "Евгений Шмат",
      "role": "Фронтенд · Продуктовая разработка · Хакатоны",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/evgeniy-shmat.webp",
      "about": "Фронтенд-разработчик в банке. Проектирую платформенные решения, то есть внутренние инструменты, которыми пользуются другие команды. Мне интересна не только разработка, но и продукт: участвую в дискавери и собираю прототипы, чтобы защищать продуктовые решения. Учусь в магистратуре ВШЭ на продуктовом менеджменте.\n\nВ Центральном университете тренирую сборные по хакатонам и веду курс по продуктовой разработке: составляю программу и читаю лекции. Выиграл больше 15 хакатонов, менторю школьников на олимпиаде Т-Банка ПРОД.",
      "experience": "С 2023 года работаю в банке, прошёл путь от стажёра до техлида фронтенд-команды. Отвечаю за фронтенд нескольких сервисов, планирую работу команды и помогаю ребятам расти. Участвую в найме: собеседую фронтендеров в свою и соседние команды.",
      "topics": [
        "Как попасть на стажировку в бигтех и как вырасти после неё: что реально влияет на рост",
        "Резюме и подготовка к собеседованиям, mock-интервью по фронтенду",
        "Хакатоны: как собрать команду, распределить роли, быстро сделать прототип и защитить его.",
        "Тренирую сборные по хакатонам, поэтому могу помочь и с подготовкой команды к конкретному соревнованию",
        "Продуктовая разработка: как от идеи дойти до работающего продукта, участвовать в дискавери и защищать решения",
        "Код-ревью и ревью архитектуры фронтенда",
        "AI-агенты в разработке: как встроить их в свою работу и в работу команды"
      ],
      "directions": [
        "Frontend",
        "TypeScript",
        "Angular",
        "React"
      ],
      "audience": "Работаю со студентами с 1 курса, которые уже пишут код. Особенно рад тем, кто идёт во фронтенд, готовится к стажировке или хочет участвовать в хакатонах.",
      "links": [
        {
          "url": "https://github.com/ShmatEugene?utm_source=chatgpt.com",
          "label": "GitHub"
        }
      ],
      "source": "https://info.itatmisis.ru/programma-mentorstva/evgeniy-shmat",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "daniil-kuznetsov",
      "name": "Даниил Кузнецов",
      "role": "Backend",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/daniil-kuznetsov.webp",
      "about": "3 года распиливал монолит в логистике, чтоб катать коробочки. Теперь считаю денюшки. Адепт DDD и прочего кровавого энтерпрайза",
      "experience": "4 года backend разработки в Ozon Tech. На данный момент ведущий разработчик",
      "topics": [
        "Карьерная консультация",
        "Консультация по направлениям разработки в IT, как проходит разработка в продуктовых командах",
        "Консультация по технологиям (.NET, Backend разработке и по технологиям в целом)",
        "Ревью архитектуры проекта",
        "Код-ревью"
      ],
      "directions": [
        "Backend"
      ],
      "audience": "Любые студенты",
      "links": [
        {
          "url": "https://github.com/daniilda",
          "label": "github.com"
        },
        {
          "url": "https://www.linkedin.com/in/daniilda/",
          "label": "www.linkedin.com"
        }
      ],
      "source": "https://info.itatmisis.ru/programma-mentorstva/daniil-kuznetsov",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "daniil-strizhakov",
      "name": "Даниил Стрижаков",
      "role": "AI",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/daniil-strizhakov.webp",
      "about": "Занимаюсь ML в Т-банке, призер различных соревнований по мл и хакатонов, попал в топ-5 студентов МИСИС в номинации Профессиональная деятельность",
      "experience": "Больше года опыта работы, занимаюсь NLP/LLM",
      "topics": [
        "Рост в профессиональной сфере",
        "Эффективный путь во время обучения в ВУЗе",
        "DS/ML/NLP",
        "Другие запросы обсуждаемы"
      ],
      "directions": [
        "AI"
      ],
      "audience": "Скорее со второго, но в принципе готов пообщаться и с ребятами с 1-го курса",
      "links": [
        {
          "url": "https://github.com/triflt",
          "label": "github.com"
        },
        {
          "url": "https://www.linkedin.com/in/daniil-strizhakov-99a883241?utm_source=share&utm_campaign=share_via&utm_content=profile&utm_medium=ios_app",
          "label": "www.linkedin.com"
        }
      ],
      "source": "https://info.itatmisis.ru/programma-mentorstva/daniil-strizhakov",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "daniil-volkov",
      "name": "Даниил Волков",
      "role": "AI",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/daniil-volkov.webp",
      "about": "Я Team Lead AI (LLM) с более чем 4 годами опыта в ML/AI. Ранее работал в Wildberries над задачами логистики, скоринга, автоматизации техподдержки, создавал свой аналог Kaggle для WB. Также работал в таких компаниях, как: Сбер, AIRI, Госуслуги. Параллельно развиваю свой AI-стартап Udarnik AI как CTO, где создаем экосистему AI-сотрудников (ИИ агентов) для автоматизации бизнес-процессов, начали с AI BDR (менеджера продаж) Евы. Веду канал о реальных трудностях, с которыми сталкивается CTO на старте и в росте продукта",
      "experience": "4+ лет в ML/AI, сейчас руковожу разработкой AI-решений на базе LLM",
      "topics": [
        "Адвайзер в стартап",
        "Помощь в запуске своего стартапа",
        "Консультация по ML, LLM",
        "Карьерная консультация"
      ],
      "directions": [
        "AI"
      ],
      "audience": "Со студентами и специалистами, увлечёнными AI, ML, LLM и стартапами",
      "links": [
        {
          "url": "https://t.me/volkovd_cto",
          "label": "t.me"
        },
        {
          "url": "https://udarnikai.ru/",
          "label": "https://udarnikai.ru"
        }
      ],
      "source": "https://info.itatmisis.ru/programma-mentorstva/daniil-volkov",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "danila-artamonov",
      "name": "Данила Артамонов",
      "role": "Senior Golang в Kaspersky · Backend · AppSec",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/danila-artamonov.webp",
      "about": "Прошёл путь от стажёра на первом курсе до senior-инженера за 4 года.\nРазрабатываю высоконагруженные сервисы для системы мониторинга и анализа в ИБ (SIEM/XDR).\nСпроектировал и написал с нуля сервис управления активами - сейчас держит 500k+ активов.\nSecurity champion в команде: делаю threat modeling, SDL, разбор применимости CVE.\n\nПровёл болee 30 технических собеседований как интервьюер - хорошо знаю, как выглядит найм с той стороны стола и по каким критериям вас реально оценивают.\n\nЧитал три бесплатных курса по Go, последний - по распределённым системам.\nСпикер GolangConf 2026 с CTF-воркшопом по SDL в Go. Регулярно хожу на Go/Backend/Cybersec митапы и сам на них выступаю.\n\nИнтересуюсь оптимизацией кода и распиливанием легаси-монолитов в промышленных масштабах. Продвигаю эргономичные рабочие сетапы и work-life-study balance.\n\nСтек: Go, PostgreSQL, NATS JetStream, gRPC, Docker, Kubernetes, MongoDB, ClickHouse, Redis, OpenTelemetry, Jaeger, Grafana, VictoriaMetrics, Vault",
      "experience": "Senior Golang Developer at Kaspersky\nРаботаю с 2022 года",
      "topics": [
        "Моковые собеседования",
        "Анализ резюме",
        "Оценка уровня",
        "Карьерная консультация",
        "Технические консультации по Golang и Backend разработке",
        "Рекомендации материалов для изучения",
        "Оптимизация процесса работы и рабочего места",
        "Мотивационная речь"
      ],
      "directions": [
        "Backend",
        "Golang",
        "Кибербезопасность",
        "Распределённые системы"
      ],
      "audience": "Любые студенты и выпускники",
      "links": [
        {
          "url": "https://www.linkedin.com/in/danila-artamonov-go/",
          "label": "LinkedIn"
        },
        {
          "url": "https://github.com/hexzedels",
          "label": "GitHub"
        },
        {
          "label": "GolangConf 2026",
          "url": "https://golangconf.ru/2026/abstracts/18227"
        }
      ],
      "source": "https://info.itatmisis.ru/programma-mentorstva/danila-artamonov",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "dariush-piskevich",
      "name": "Дариуш Пискевич",
      "role": "Backend · Алгоритмы",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/dariush-piskevich.webp",
      "about": "Учился в МИСиС на прикладной математике и занимался в секции спортивного программирования\nНачал работать со второго курса без предварительных знаний промышленного программирования, в Яндексе и после стажировки сразу вышел на работу\nНа третьем курсе смог пройти собеседования в Майкрософт и сейчас работаю в лучших местах!\nРасскажу, как попасть на работу в FAANG*, что задают на собеседованиях, как человек который их проводит, и что вообще нужно для переезда :)",
      "experience": "Пол года в МИСиС как лаборант (и преподавал на лабах по с#), 2 года в Яндексе в системе АБ-экспериментов, 3 года в Microsoft в контент-системе рекомендательной платформы, а сейчас присоединился к Waymo (Google) и пытаюсь сделать мир лучше с помощью self-driving cars",
      "topics": [
        "Карьерная консультация",
        "Алгоритмы",
        "Прохождение собеседований"
      ],
      "directions": [
        "Backend",
        "Алгоритмы"
      ],
      "audience": "Любые студенты",
      "links": [],
      "source": "https://info.itatmisis.ru/programma-mentorstva/dariush-piskevich",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "darya-petrova",
      "name": "Дарья Петрова",
      "role": "Data Analyst · Product Analyst · DS · AI",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/darya-petrova.webp",
      "about": "Окончила ПМ МИСиСа и ШАД в 2021, после этого успела поработать в нескольких крупных компаниях. Могу пояснить за МЛ, но занимаюсь аналитикой",
      "experience": "Аналитик, успела поработать в Яндексе, Авито и ВК, в настоящий момент работаю в ВК Видео",
      "topics": [
        "Карьерная консультация",
        "Консультация по технологиям (особенно аналитика и машинное обучение (не могу помочь в НЛП и сложном дип лернинге, но хорошо понимаю концепцию того, как что должно работать))"
      ],
      "directions": [
        "Data Analyst",
        "Product Analyst",
        "DS",
        "AI"
      ],
      "audience": "3+ курс",
      "links": [
        {
          "url": "https://ru.linkedin.com/in/indevem",
          "label": "ru.linkedin.com"
        }
      ],
      "source": "https://info.itatmisis.ru/programma-mentorstva/darya-petrova",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "dmitriy-din",
      "name": "Дмитрий Дин",
      "role": "Fullstack · TypeScript · Python",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/dmitriy-din.webp",
      "about": "Евангелист Svelte, Дзена Python и простого кода. Мейнтейнер нескольких OpenSource фреймворков. Победитель хакатонов ЛЦТ, ЦП, TrueTech и других.\n\nЯвляюсь спикером крупнейших конференций: HolyJS, Стачка и TeamLead Conf",
      "experience": "Работаю в Диджитал продакшене на позиции Lead Full-Stack dev. По совместительству менторю стажёров в УИТ МИСИСа. Активно применяю Svelte, SvelteKit, Prisma, TypeScript, Python, FastAPI",
      "topics": [
        "Консультация по карьере и трудоустройству в УИТ МИСИСа",
        "Поддержка в своем стеке",
        "Консультация по участию в хакатонах"
      ],
      "directions": [
        "Fullstack",
        "TypeScript",
        "Python"
      ],
      "audience": "Готов работать со студентами, которые уверенно владеют JS и понимают, почему React - зло",
      "links": [
        {
          "url": "https://github.com/dmdin",
          "label": "github.com"
        }
      ],
      "source": "https://info.itatmisis.ru/programma-mentorstva/dmitriy-din",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "egor-konovalov",
      "name": "Егор Коновалов",
      "role": "Research · Product Management · AI",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/egor-konovalov.webp",
      "about": "Студент 3 курса прикладной математики, победитель 5+ хакатонов, преподаватель и организатор проектных смен",
      "experience": "Middle ML Engineer @ GigaChat Pretrain Data, исследователь в Международной лаборатории интеллектуальных систем и структурного анализа НИУ ВШЭ, продакт менеджер Deep Learning School",
      "topics": [
        "Консультации по MLOps",
        "Консультации по преподаванию",
        "Консультации по продуктовому менеджменту"
      ],
      "directions": [
        "Research",
        "Product Management",
        "AI"
      ],
      "audience": "Любые студенты",
      "links": [],
      "source": "https://info.itatmisis.ru/programma-mentorstva/egor-konovalov",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "egor-tarasov",
      "name": "Егор Тарасов",
      "role": "Fullstack · Golang",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/egor-tarasov.webp",
      "about": "Бедный студент, который дошел до \"биг теха\" через хакатоны. Или Хакатощик, который нашел работу",
      "experience": "(backend, ml, frontend)\n\n• 2021: Аналитик (Кейс-лаборатория крок) разработка системы геймификации для сотрудников\n\n• 2022-2023: фриланс, python / react\n\n• 2024: Golang developer в mts cloud\n\n• 2 года в Авито как backend разработчик",
      "topics": [
        "Консультация по поиску и применению open source решений в своих проектах / хакатонах",
        "Консультация по python / Go",
        "Консультация по распределенным системам, микросервесам (SRE)",
        "Могу провести mock собеседования на начальные позиции backend"
      ],
      "directions": [
        "Fullstack",
        "Golang"
      ],
      "audience": "С человеком, который готов углубится в rabit hole по разработке backend приложений",
      "links": [
        {
          "url": "https://github.com/EgorTarasov/",
          "label": "github.com"
        }
      ],
      "source": "https://info.itatmisis.ru/programma-mentorstva/egor-tarasov",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "ekaterina-hammatova",
      "name": "Екатерина Хамматова",
      "role": "Design",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/ekaterina-hammatova.webp",
      "about": "Привет! меня зовут Катя 🙂 я продуктовый дизайнер, окончила ниту мисис, сейчас учусь в магистратуре центрального университета.\n\nя люблю разбираться в сложных вещах, наводить в них порядок и делиться тем, что уже поняла сама. в менторстве ценю открытый диалог и совестный поиск решений. в свободное время экспериментирую с визуальными генеративными нейросетями и веду собственные творческие проекты",
      "experience": "более 4 лет в продуктовом дизайне и исследованиях. в основном работаю со сложными b2b- и saas-продуктами, исследованиями, дизайн-системами и развитием дизайн-процессов.\n\nработала с гэс-2, кофеманией, яндексом, центральным университетом.",
      "topics": [
        "Консультация по технологиям и процессам",
        "Консультация по логике продукта, типографике и насмотренности",
        "Консультация по резюме"
      ],
      "directions": [
        "Design"
      ],
      "audience": "Любые студенты, заинтересованные в развитии в продуктовом дизайне и исследованиях 🙂\n\nТелеграм канал: t.me/neurokva",
      "links": [
        {
          "url": "https://disk.yandex.ru/i/5m-3_-7cgZzzIw",
          "label": "Резюме"
        }
      ],
      "source": "https://info.itatmisis.ru/programma-mentorstva/ekaterina-hammatova",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "volkov-valentin",
      "name": "Волков Валентин",
      "role": "Manual QA · AQA · SDET",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/volkov-valentin.webp",
      "about": "Ведущий инженер по автоматизации тестирования в МТС, в зоне ответственности более 20 микросервисов.\n\nЗнаю, как устроен рынок изнутри, где можно сократить путь до первой работы и как получать результат, а не застревать в бесконечном обучении и поиске работы.\n\nПишу автотесты на TypeScript (Playwright) и Python (pytest), с нуля поднимаю репозитории автотестов для сервисов.\n\nЗнаю, где и как оптимизировать работу и что можно делегировать AI. Научу пользоваться нейросетями так, чтобы ускорять обучение и работу и при этом уметь отличать плохой результат от хорошего.",
      "experience": "Начинал стажёром в Т-Банке и за 7 месяцев, включая стажировку, вырос до Middle. Поэтому хорошо помню, на чём буксуешь в начале и что помогает быстрее освоиться.",
      "topics": [
        "Готов помочь получить свою первую работу в IT или продвинуться по карьере",
        "Довести до первого оффера: составить план обучения, подготовить резюме, отрепетировать собеседования, разобрать тестовые задания. Помогу построить карьеру в Manual QA/AQA",
        "Консультации: расскажу как устроен найм, как делегировать задачи AI от анализа документации до тестов в пайплайне"
      ],
      "directions": [
        "QA"
      ],
      "audience": "Все студенты",
      "links": [],
      "source": "https://info.itatmisis.ru/programma-mentorstva/volkov-valentin",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "gennadiy-alheev",
      "name": "Геннадий Альхеев",
      "role": "Mobile",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/gennadiy-alheev.webp",
      "about": "Выпускник кафедры инженерной кибернетики по направлению Прикладная математика, многократный победитель различных хакатонов",
      "experience": "Мобильный разработчик. В данный момент работаю в Интер РАО, до этого работал в SberAI. Иногда пилю стартапы, пару раз получал гранты.\nВ 2024 году преподавал на КИКе предмет \"Основы мобильной разработки\". В 2021 году преподавал основы мобильной разработки на курсах ITAM",
      "topics": [
        "По технической части: Мой основной стек – Flutter. Работал со SwiftUI и Java (с котлином не работал). Примерно представляю как, на чем и в каких условиях работают мобильные приложения, какой у них жизненный цикл. Немного работал с CI/CD и сопутствующей инфраструктурой. Среду разработки за вас настроить не смогу. В остальном – пишите.",
        "Продуктовая разработка:  UX/UI, гайдлайны, тренды. Много работаю с MVP, могу подсказать что можно срезать, а на чем акцентировать внимание."
      ],
      "directions": [
        "Mobile"
      ],
      "audience": "Готов работать со всеми",
      "links": [],
      "source": "https://info.itatmisis.ru/programma-mentorstva/gennadiy-alheev",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "ivan-pleshakov",
      "name": "Иван Плешаков",
      "role": "AI",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/ivan-pleshakov.webp",
      "about": "Студент 2 курса Продуктового менеджмента Центрального Университета, Senior ML разработчик в команде Рекомендаций Маркета. Многократный призер и победитель всероссийских хакатонов, лауреат международной премии Гравитация. Автор \"Канала доброго Вани\" 😃",
      "experience": "Senior ML разработчик в Яндексе с опытом работы более 3 лет. Основные задачи - Ранжирование, RecSys, классический ML и TimeSeries. Есть опыт в НЛП, CV, Metric Learning. Стэк - python, sklearn, pytorch, catboost, Git, Docker, SQL…",
      "topics": [
        "Консультация по карьере",
        "Консультация по проектной деятельности (запуск, план, продукт, гранты и пр)",
        "Консультация по ДС хакатонам"
      ],
      "directions": [
        "AI"
      ],
      "audience": "Любые студенты\n\nhttps://www.linkedin.com/in/ivan-pleshakov-312b85330/",
      "links": [
        {
          "url": "https://github.com/IvanPleshakov",
          "label": "github.com"
        },
        {
          "url": "https://t.me/pleshakovsky",
          "label": "t.me"
        }
      ],
      "source": "https://info.itatmisis.ru/programma-mentorstva/ivan-pleshakov",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "kirill-kireev",
      "name": "Кирилл Киреев",
      "role": "Frontend",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/kirill-kireev.webp",
      "about": "Стартапер, хакатонщик, преподавал в мисис на student2student. За карьеру успел перепробовать вообще все направления разработки, но остановился на фронтенде, так как очень люблю веб платформы и интерфейсы, расскзывать всем как работают бразуеры. Путешествовую в далекие места, обожаю видеоигры и общение на английском.",
      "experience": "3 года коммерческого опыта, сейчас разработчик интерфейсов в приложении Умного Дома",
      "topics": [
        "Ревью проекта",
        "Консультации по выбору пет-проекта",
        "Консультации по хакатонам",
        "Консультации по эффективному сбору интерфейсов",
        "Консультации по выбору технологии",
        "Помощь с траекторией развития",
        "Консультации по поиску первой компании"
      ],
      "directions": [
        "Frontend"
      ],
      "audience": "С вопросами рефов хотя бы больше 6 месяцев во фронтенде и нормальными проектами. А так – любые студенты",
      "links": [],
      "source": "https://info.itatmisis.ru/programma-mentorstva/kirill-kireev",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "maksim-afanasev",
      "name": "Максим Афанасьев",
      "role": "AI · NLP",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/maksim-afanasev.webp",
      "about": "Я Staff Research Engineer, занимаюсь распределённым обучением и ковыряюсь в трансформерных моделях. Собрал с нуля и руководил командой из 20+ человек, которая обучает foundation модели и делает весь стек вокруг них. Иногда пишу Triton-кернели. Занимаюсь опенсорсом. До этого занимался звуком и классикой.",
      "experience": "5 лет - от стажёра до руководителя",
      "topics": [
        "Разовая карьерная консультация",
        "Поговорить про сложные штуки в распределённом обучении"
      ],
      "directions": [
        "AI",
        "NLP"
      ],
      "audience": "Любые студенты, кто действительно хочет делать прикольные штуки и кому действительно интересен NLP/Deep Learning",
      "links": [
        {
          "url": "https://www.linkedin.com/in/mafanasev/",
          "label": "www.linkedin.com"
        },
        {
          "url": "https://github.com/mrapplexz/",
          "label": "github.com"
        }
      ],
      "source": "https://info.itatmisis.ru/programma-mentorstva/maksim-afanasev",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "maksim-merzhanov",
      "name": "Максим Мержанов",
      "role": "Backend · Golang",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/maksim-merzhanov.webp",
      "about": "Занимаюсь backend разработкой уже более 5 лет, успел поработать как в продуктовой разработке, так и в инфраструктурной-платформенной. Из последних проектов мы построили с командой свой S3 с нуля для миллиардов объектов и десятков петабайт данных, сейчас занимаюсь развитием Go языковой платформы в компании на 5+ тысяч микросервисов. Основная сфера профессиональных интересов: highload, распределенные системы, сетевые протоколы, оптимизация производительности.",
      "experience": "На данный момент работаю как Tech Lead в Ozon, до этого успел поработать в Авито и ещё в двух компаниях поменьше.",
      "topics": [
        "Карьерная консультация, могу рассказать про разные направления в разработке в IT, как проходит разработка в инфраструктурных и продуктовых командах",
        "Найти точки роста, составить дальнейший план профессионального развития",
        "Подготовка к собеседованию, mock interview, рекомендации по резюме",
        "Ревью архитектуры проекта",
        "Code review\n\nКомпетенции:\nBackend, Golang, System Design, Cassandra, ScyllaDB, PostgreSQL, S3, Ceph, Clickhouse, Kafka, Code Review"
      ],
      "directions": [
        "Backend",
        "Golang"
      ],
      "audience": "2+ курс, предпочтительнее менти с опытом стажировки/работы",
      "links": [
        {
          "url": "https://github.com/pymq",
          "label": "github.com"
        }
      ],
      "source": "https://info.itatmisis.ru/programma-mentorstva/maksim-merzhanov",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "margarita-bolgar",
      "name": "Маргарита Болгар",
      "role": "Design",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/margarita-bolgar.webp",
      "about": "Привет, меня зовут Марго! Я коммуникационный дизайнер, училась на кафедре АПД, руковожу нашим Дизайн-клубом и обожаю мерч) Люблю все, что связано с брендингом и кайфовым визуалом",
      "experience": "1 год в Яндекс Картах, коммуникационный дизайнер. Сотрудничала с НИЯУ МИФИ, Университетом «Сириус», Кластером «Ломоносов» и ГМЗ «Останкино и Кусково»",
      "topics": [
        "Обратная связь по проектам, портфолио и работам"
      ],
      "directions": [
        "Design"
      ],
      "audience": "С любыми студентами, кого интересует графический/коммуникационный дизайн",
      "links": [
        {
          "url": "https://t.me/soouthwindchannel",
          "label": "t.me"
        }
      ],
      "source": "https://info.itatmisis.ru/programma-mentorstva/margarita-bolgar",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "nikita-krylov",
      "name": "Никита Крылов",
      "role": "Android · Kotlin · Compose",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/nikita-krylov.webp",
      "about": "Студент 3го курса Прикладной информатики и Middle Android разработчик в бигтехе. Начал карьеру как бекендер на Python, но нашел свое место и любовь в мобилке.\n\nАктивно участвую в хакатонах в составе сборной MISIS52, больше 8 побед в разных городах России.\n\nСоздатель курса Kotlin for Android в рамках ITAM`a.\n\nСтек: Kotlin, Android SDK, Coroutines, Compose, Hilt, Koin, Ktor, Retrofit, MVVM, MVI",
      "experience": "Android, Kotlin, KMP, Python Backend\n\n• Middle Android разработчик в MTS Membrana (c 2025 года)\n\n• Стажер KMP разработчик MTS Membrana Junior / Kids. Core и платформа Android\n(2024г - 2025г)\n\n• Учебный стартап Eventify (2024г-2025г)\n\n• Частная разработка для маркетплейсов. Python Backend (2023г-2024г)",
      "topics": [
        "Карьерные консультации",
        "Рекомендации материала для изучения",
        "Составление технического роадмапа",
        "Моковые собеседования / оценка уровня знаний",
        "Анализ и разбор резюме",
        "Техническая консультация по стеку и технологиям (нужно уточнять)"
      ],
      "directions": [
        "Android",
        "Kotlin",
        "Compose"
      ],
      "audience": "Любые студенты (и не только), главное иметь желание развиваться",
      "links": [],
      "source": "https://info.itatmisis.ru/programma-mentorstva/nikita-krylov",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "nikolay-kalyazin",
      "name": "Николай Калязин",
      "role": "AI",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/nikolay-kalyazin.webp",
      "about": "Выпускник направления \"Прикладная математика\" с опытом работы более трех лет в машинном обучении. В своей профессиональной деятельности занимаюсь компьютерным зрением, основные направления - мультимодальные модели, диффузионные модели, восстановление и улучшение изображений, написал диплом по удалению дождя, так что шаманизм тоже практикую :) Также поступил в несколько зарубежных университетов",
      "experience": "Работаю уже более трех лет, успел побывать в таких компаниях как Сбер и Huawei в роли исследователя, сейчас тружусь в Wildberries, а также начал работать в корейской лаборатории. В основном занимался задачами восстановления и улучшения изображений, при этом мы использовали как и эффективные модели, так и большие генеративные (диффузионные) модели для решения сложных задач с реальными деградациями камеры",
      "topics": [
        "Консультации по карьере в машинном обучении",
        "Консультации по собеседованию",
        "Консультации по компьютерному зрению (особенно если интересна задача восстановления изображений)",
        "Консультации по поступлению в различные зарубежные университеты Европы и Азии (а также ОАЭ и Саудовской Аравии)"
      ],
      "directions": [
        "AI"
      ],
      "audience": "С любыми студентами, но про поступление можно начинать говорить со студентами, начиная с 3 курса",
      "links": [
        {
          "url": "https://www.linkedin.com/in/nikolay-kalyazin/",
          "label": "www.linkedin.com"
        }
      ],
      "source": "https://info.itatmisis.ru/programma-mentorstva/nikolay-kalyazin",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "stanislav-kiselev",
      "name": "Станислав Киселев",
      "role": "Робототехника · Backend · DevOps",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/stanislav-kiselev.webp",
      "about": "В свободное время пишу:\n\nЗнаю Actix и tokio в Rust. Нейронные сети пишу на Pytorch\nИмеется опыт в DevOps, администрации Linux серверов и поднятии пакетных репозиториев.\nСайты пишу преимущественно на Rust c использованием Tailwind CSS.\nСмогу поделиться настройкой Obsidian для ведения проектов и заметок",
      "experience": "7 лет опыта в сфере роботехники. Сбер. Основной стек на работе C++|Python из открытых библиотек ROS1|2, Eigen, Boost, ImGui",
      "topics": [
        "Консультация по технологиям",
        "Консультация по стеку проекта",
        "Консультация по карьере"
      ],
      "directions": [
        "Робототехника",
        "Backend",
        "DevOps"
      ],
      "audience": "Готов работать со студентами любого курса. Go не смогу помочь лично, так как знаю только базовые элементы (Правда могу спросить коллег совета или перенаправить к ним)",
      "links": [
        {
          "url": "https://gitlab.com/ristle",
          "label": "gitlab.com"
        },
        {
          "url": "https://t.me/raccoons_blog",
          "label": "t.me"
        }
      ],
      "source": "https://info.itatmisis.ru/programma-mentorstva/stanislav-kiselev",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "timur-byazrov",
      "name": "Тимур Бязров",
      "role": "Frontend",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/timur-byazrov.webp",
      "about": "Middle Frontend Developer, активный участник хакатон-сообщества и хакатонов в принципе. Участвую в этом движении с 2019 года и довольно продуктивно.",
      "experience": "Авито 2021 — 2023, Emerging Travel Group 2023 — н.в.",
      "topics": [
        "Карьерная консультация",
        "Консультация по стеку",
        "Консультация по roadmap развития и в принципе по развитию",
        "Менторство на хакатонах"
      ],
      "directions": [
        "Frontend"
      ],
      "audience": "Любые студенты",
      "links": [],
      "source": "https://info.itatmisis.ru/programma-mentorstva/timur-byazrov",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "vadim-porvatov",
      "name": "Вадим Порватов",
      "role": "Data Analyst",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/vadim-porvatov.webp",
      "about": "UvA'23, МИСИС'21",
      "experience": "Data Analyst в GlowByte Consulting",
      "topics": [
        "Консультации по исследовательской работе (публикации, НИРы, etc.)"
      ],
      "directions": [
        "Data Analyst"
      ],
      "audience": "Предпочтительно 3+ курс, остальные на свой страх и риск",
      "links": [
        {
          "url": "https://github.com/Eighonet",
          "label": "github.com"
        }
      ],
      "source": "https://info.itatmisis.ru/programma-mentorstva/vadim-porvatov",
      "accepting": true,
      "isDemo": false
    },
    {
      "id": "zahar-litvinchuk",
      "name": "Захар Литвинчук",
      "role": "iOS · UIKit · SwiftUI",
      "badge": "ITAM.Alumni",
      "photo": "./assets/mentors/zahar-litvinchuk.webp",
      "about": "Middle iOS-разработчик, активный участник хакатон-сообщества, а также автор ITAM-курса \"Hello, Swift!\".",
      "experience": "• Сбер (Сбербанк Онлайн)\n\n• K2Fintech\n\n• Korpu - сейчас тута работаю.",
      "topics": [
        "Карьерная консультация",
        "Консультация по стеку",
        "Консультация по роадмапу и в принципе по развитию"
      ],
      "directions": [
        "iOS",
        "UIKit",
        "SwiftUI"
      ],
      "audience": "Любые студенты",
      "links": [
        {
          "url": "https://github.com/raynelz",
          "label": "github.com"
        },
        {
          "url": "https://t.me/zahar_raynelz",
          "label": "t.me"
        }
      ],
      "source": "https://info.itatmisis.ru/programma-mentorstva/zahar-litvinchuk",
      "accepting": true,
      "isDemo": false
    }
  ],
};
