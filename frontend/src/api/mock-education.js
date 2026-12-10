// Демо-данные для учёбы, перезачёта и менторства.
// Курсы и устройство уроков и заданий повторяют образовательную платформу ITAM Education
// (edu.itatmisis.ru, уведомления — @itatmisis_edu_bot). Даты, задания, оценки, заявки и менторы — демонстрационные.

export const education = {
  platformUrl: 'https://edu.itatmisis.ru',
  botUrl: 'https://t.me/itatmisis_edu_bot',

  // Уроки курсов — это активности kind: 'course' с полем courseId в mock-data.js.
  // pastLessons — прошедшие уроки до начала демо, чтобы был виден прогресс.
  courses: [
    {
      id: 'product-design',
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
  mentorProgram: {
    title: 'Менторство ITAM.Alumni',
    about: 'Выпускники и опытные участники ITAM помогают с учёбой, проектами и карьерой. Встречи бесплатные, онлайн или в кампусе.',
    steps: [
      'Выберите ментора или опишите запрос — подберём сами.',
      'Координатор согласует запрос с ментором.',
      'Ментор напишет вам в Telegram, статус виден в профиле.',
    ],
    directions: ['Дизайн', 'Backend', 'Фронтенд', 'ML', 'Карьера', 'Хакатоны'],
    goals: ['Разобрать проект или код', 'Подготовиться к собеседованию', 'Выбрать направление', 'Подготовиться к хакатону'],
  },

  // Имена менторов вымышленные (демо).
  mentors: [
    { id: 'anna', name: 'Анна Левина', role: 'Продуктовый дизайнер', badge: 'Выпускница ITAM', directions: ['Дизайн', 'Карьера'], experience: '5 лет в продуктовых командах, вела курс по Figma в ITAM.', topics: ['Разбор портфолио', 'Дизайн-системы и Figma', 'Первое собеседование в продуктовую команду'], format: 'Онлайн, 45 минут', accepting: true, color: 'orange' },
    { id: 'ilya', name: 'Илья Сафонов', role: 'Backend-разработчик, Go', badge: 'Выпускник ITAM', directions: ['Backend', 'Хакатоны'], experience: 'Пишет высоконагруженные сервисы на Go, трижды призёр хакатонов.', topics: ['Ревью кода и архитектуры', 'Подготовка к хакатону', 'Go и PostgreSQL на практике'], format: 'Онлайн или в кампусе', accepting: true, color: 'lavender' },
    { id: 'maria', name: 'Мария Ким', role: 'ML-инженер', badge: 'Выпускница ITAM', directions: ['ML', 'Карьера'], experience: 'Рекомендательные системы и классический ML в продакшене.', topics: ['С чего начать в ML', 'Разбор пет-проекта', 'Подготовка к стажировке'], format: 'Онлайн, 30–60 минут', accepting: false, nextWindow: 'Запись откроется в январе', color: 'beige' },
    { id: 'dmitry', name: 'Дмитрий Орлов', role: 'Frontend-разработчик', badge: 'Ментор ITAM', directions: ['Фронтенд'], experience: 'Делает интерфейсы на React и Telegram Mini Apps.', topics: ['Вёрстка и CSS', 'Первый проект на JavaScript', 'Ревью pet-проекта'], format: 'Онлайн, 45 минут', accepting: true, color: 'mint' },
    { id: 'oleg', name: 'Олег Белов', role: 'Тимлид', badge: 'Выпускник ITAM', directions: ['Карьера', 'Backend'], experience: 'Нанимает стажёров и джунов, знает, что смотрят на собеседовании.', topics: ['Резюме и первое собеседование', 'Выбор стажировки', 'Как расти в команде'], format: 'Онлайн, 45 минут', accepting: true, color: 'lavender' },
  ],
};
