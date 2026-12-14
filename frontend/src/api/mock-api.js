// Моковая реализация API. Все методы асинхронные и возвращают те же формы,
// что ожидаются от бэкенда. Состояние участника хранится в localStorage.

import { mockData } from './mock-data.js';
import { education as edu } from './mock-education.js';
import { dayKey, lastEventDay, addDays, weekStart, todayKey, diffDays, shortDate } from '../format.js';

// All demo readers share this overlay, including direct links and saved plans.
const data = { ...mockData };
export function replaceImportedActivities(items) {
  data.activities = mockData.activities.concat(items);
}

const STORAGE_KEY = 'itam.courses.demo.v4';
const LATENCY_MS = 150;
const DAY_MS = 24 * 60 * 60 * 1000;
let memory = null;

export class ApiError extends Error {
  constructor(code, message) {
    super(message);
    this.code = code;
  }
}

const ok = value => new Promise(resolve => setTimeout(() => resolve(structuredClone(value)), LATENCY_MS));
const fail = (code, message) => new Promise((_, reject) => setTimeout(() => reject(new ApiError(code, message)), LATENCY_MS));

function emptyState() {
  return {
    registrations: [], attendances: [], hidden: [],
    // Новый участник: интересы и вуз спрашиваем на стартовом экране.
    interests: [], onboarded: false, fromMisis: true, university: '', institute: '', group: '',
    // Учёба: на старте демо участник уже на курсе Frontend (видно по истории посещений).
    enrollments: ['frontend'],
    submissions: {},
    creditApps: structuredClone(edu.credits.applications),
    mentorRequests: [],
    plans: [],
    feedback: [],
    notifications: false,
  };
}

function load() {
  try {
    const stored = JSON.parse(localStorage.getItem(STORAGE_KEY));
    if (stored?.registrations && stored?.attendances && stored?.interests) return { ...emptyState(), onboarded: true, ...stored };
  } catch {
    // хранилище недоступно
  }
  return memory ?? emptyState();
}

function save(state) {
  memory = state;
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(state));
  } catch {
    // остаёмся в памяти
  }
}

export function normalize(text) {
  return String(text ?? '').toLocaleLowerCase('ru').replaceAll('ё', 'е');
}

function matches(haystack, query) {
  const words = normalize(query).split(/\s+/).filter(Boolean);
  const text = normalize(haystack);
  return words.every(word => text.includes(word) || (word.length > 4 && text.includes(word.slice(0, -2))));
}

// Код чекина знает только сервер. Перенос аудитории виден записавшимся.
function viewSession(session, registered) {
  if (!session) return null;
  const { checkinCode, movedTo, ...rest } = session;
  const moved = Boolean(registered && movedTo);
  return {
    ...rest,
    room: moved ? movedTo : rest.room,
    previousRoom: moved ? rest.room : null,
  };
}

// Запись на урок есть, если участник записан на сам урок или на весь курс.
function registrationFor(activity, state) {
  const own = state.registrations.find(item => item.activityId === activity.id);
  if (own) return own;
  if (activity.courseId && state.enrollments.includes(activity.courseId)) {
    return { id: `enr-${activity.courseId}`, activityId: activity.id, status: 'confirmed', via: 'course', courseId: activity.courseId };
  }
  return null;
}
const isRegistered = (state, activityId) => {
  const activity = data.activities.find(item => item.id === activityId);
  return Boolean(activity && registrationFor(activity, state));
};
const courseRef = id => { const c = edu.courses.find(item => item.id === id); return c ? { id: c.id, title: c.title, cover: c.cover } : null; };

// Где проходит активность: в МИСИС (ITAM, клубы, институты) или у внешнего организатора.
export const originOf = item => ({ scope: item.external ? 'external' : 'misis', name: item.organizer ?? 'ITAM' });

// Студенту другого вуза для прохода в корпус МИСИС нужен гостевой пропуск.
const ONLINE = /онлайн|у организатора/i;
const needsGuestPass = (activity, state) => !state.fromMisis && !activity.external && Boolean(activity.session) && !ONLINE.test(activity.session.building);

// Кому доступно: студенту любого института, институту в приоритете или только своему институту.
// status: all | yours | priority | closed | unknown (институт в профиле не указан).
const instituteById = id => data.institutes.find(item => item.id === id) ?? null;
const instituteShort = ids => ids.map(id => instituteById(id)?.short ?? id).join(', ');
export function accessOf(activity, state = load()) {
  const ids = activity.institutes ?? [];
  if (activity.external) return { status: 'all', label: 'Условия участия — у организатора' };
  if (!ids.length) return { status: 'all', label: state.fromMisis ? 'Студентам всех институтов МИСИС' : 'Открыто и студентам других вузов' };
  const names = instituteShort(ids);
  if (state.fromMisis && ids.includes(state.institute)) return { status: 'yours', label: `Для студентов ${names} — твой институт` };
  if (activity.openToAll) return { status: 'priority', label: `В приоритете ${names}, открыто всем институтам` };
  if (state.fromMisis && !state.institute) return { status: 'unknown', label: `Только для студентов ${names}`, hint: 'Укажи институт в профиле, чтобы проверить доступ' };
  return { status: 'closed', label: `Только для студентов ${names}`, hint: 'Запись открыта только студентам этого института' };
}

function viewActivity(activity, state = load()) {
  const registration = registrationFor(activity, state);
  const planned = state.plans.includes(activity.id);
  const attendance = state.attendances.find(item => item.activityId === activity.id) ?? null;
  return { ...activity, course: activity.courseId ? courseRef(activity.courseId) : null, origin: originOf(activity), access: accessOf(activity, state), session: viewSession(activity.session, registration), viewer: { registration, attendance, planned } };
}

// Сортировка: по началу, а стажировки (без занятия) — по дедлайну.
const sortDate = item => new Date(item.session?.startsAt ?? item.deadline ?? 0);
const byStart = (a, b) => sortDate(a) - sortDate(b);
const now = () => Date.now();
const isUpcoming = item => (item.session ? new Date(item.session.endsAt) > now() : item.deadline ? new Date(item.deadline) > now() : true);

const categoryTitle = id => data.categories.find(item => item.id === id)?.title ?? '';

// ---- Методы. Предлагаемые эндпоинты в комментариях. ----

// GET /api/me
export function getMe() {
  const state = load();
  const tgUser = globalThis.Telegram?.WebApp?.initDataUnsafe?.user;
  const base = tgUser ? { ...data.user, id: String(tgUser.id), firstName: tgUser.first_name, lastName: tgUser.last_name ?? '' } : data.user;
  const institute = state.fromMisis ? instituteById(state.institute) : null;
  return ok({
    ...base, interests: state.interests, onboarded: state.onboarded, fromMisis: state.fromMisis, university: state.university,
    institute: institute ? { ...institute } : null,
    group: state.fromMisis ? state.group : '',
    role: state.fromMisis ? `Студент ${state.group || (institute ? `${institute.short} МИСИС` : 'МИСИС')} · участник ITAM` : `${state.university || 'Студент другого вуза'} · участник ITAM`,
  });
}

// Академическая группа как в расписании МИСИС (@misis_sch_bot): буквы направления, год поступления, номера — например, БИВТ-25-4-8.
export const GROUP_PATTERN = /^[А-ЯЁ]{2,6}-\d{2}-\d{1,3}(-\d{1,3})?$/;
const normalizeGroup = value => String(value ?? '').trim().toLocaleUpperCase('ru').replace(/[\s–—_]+/g, '-').replace(/-+/g, '-');

function applyEducation(state, { fromMisis, university, institute, group }) {
  state.fromMisis = Boolean(fromMisis);
  state.university = state.fromMisis ? '' : String(university ?? '').trim();
  state.institute = state.fromMisis && instituteById(institute) ? institute : '';
  const normalized = normalizeGroup(group);
  state.group = state.fromMisis && GROUP_PATTERN.test(normalized) ? normalized : '';
}

// GET /api/institutes — справочник институтов МИСИС
export function listInstitutes() {
  return ok(data.institutes);
}

// PUT /api/me/onboarding { interests, fromMisis, university, institute, group } — стартовый экран
export function completeOnboarding({ interests = [], fromMisis = true, university = '', institute = '', group = '' } = {}) {
  const state = load();
  state.interests = [...new Set(interests)];
  applyEducation(state, { fromMisis, university, institute, group });
  state.onboarded = true;
  save(state);
  return getMe();
}

// PUT /api/me/education { fromMisis, university, institute, group }
export function updateEducation({ fromMisis = true, university = '', institute = '', group = '' } = {}) {
  const state = load();
  applyEducation(state, { fromMisis, university, institute, group });
  save(state);
  return getMe();
}

// PUT /api/me/interests
export function setInterests(interests) {
  const state = load();
  state.interests = [...new Set(interests)];
  save(state);
  return ok(state.interests);
}

export function listInterestOptions() {
  return ok(data.interestOptions);
}

// GET /api/home
export async function getHome() {
  const state = load();
  const activities = data.activities.filter(item => item.session).map(item => viewActivity(item, state)).sort(byStart);
  const upcoming = activities.find(item => item.viewer.registration && !item.viewer.attendance && isUpcoming(item)) ?? null;
  const featured = activities.find(item => item.id === 'design-practice') ?? activities.find(item => item.kind === 'course') ?? null;
  // «Скоро» наверху главной — крупные события внутри вуза на ближайшие 30 дней (как в ITAM.Bot): хакатоны
  // и события с флагом featured; внешние (у организатора) сюда не попадают. Событие уходит из блока, когда закончилось. Хакатон, у которого заявки
  // закрываются в ближайшие 3 дня, встаёт первым. Если крупных событий нет, блок на главной скрыт.
  const events = activities.filter(item => item.type === 'event' && !item.hiddenInCatalog && isUpcoming(item));
  const horizon = now() + 30 * 864e5;
  const major = events.filter(item => !item.external && (item.featured || item.kind === 'hackathon') && new Date(item.session.startsAt) <= horizon);
  const closingSoon = item => item.deadline && new Date(item.deadline) > now() && new Date(item.deadline) - now() <= 3 * 864e5;
  const highlights = [...major.filter(closingSoon), ...major.filter(item => !closingSoon(item))].slice(0, 3);
  const newEvents = events.filter(item => !highlights.includes(item)).slice(0, 4);
  return ok({
    highlights,
    highlight: highlights[0] ?? null,
    upcoming,
    featured,
    services: data.services,
    newEvents,
    recommendations: recommend(state, { limit: 6 }),
    // Все курсы ITAM Education, сначала с открытым набором: интересы влияют только на подборку, не на то, что видно.
    courses: edu.courses.map(course => viewCourse(course, state)).sort((x, y) => Number(y.enrollmentOpen) - Number(x.enrollmentOpen)),
    homework: openHomework(state).slice(0, 2),
    hasPreferences: state.interests.length > 0 || data.history.length > 0,
    campus: data.campus,
  });
}

// GET /api/catalog?q=&category=course|hackathon|internship|meetup|club
// Ответ: секции по категориям в фиксированном порядке и счётчики для чипов.
export function getCatalog({ query = '', category = '', scope = '', available = false } = {}) {
  const state = load();
  const activities = data.activities
    .filter(item => !item.hiddenInCatalog && item.kind !== 'course' && isUpcoming(item))
    .filter(item => !scope || originOf(item).scope === scope)
    .filter(item => !available || !['closed', 'unknown'].includes(accessOf(item, state).status))
    .filter(item => matches([item.title, item.description, item.level, item.topic, item.organizer, categoryTitle(item.kind), item.tags.join(' ')].join(' '), query))
    .map(item => viewActivity(item, state))
    .sort(byStart);
  const clubs = data.clubs.filter(() => scope !== 'external').filter(club => matches([club.title, club.about, club.summary, 'клуб', club.tags.join(' ')].join(' '), query));

  // Курсы — отдельные сущности с уроками, как на платформе ITAM Education.
  const courses = edu.courses
    .filter(course => matches([course.title, course.about, course.topic, course.level, 'курс', course.tags.join(' ')].join(' '), query))
    .map(course => viewCourse(course, state))
    .filter(() => scope !== 'external');
  const byCategory = id => (id === 'club' ? clubs : id === 'course' ? courses : activities.filter(item => item.kind === id));
  const counts = Object.fromEntries(data.categories.map(item => [item.id, byCategory(item.id).length]));
  const sections = data.categories
    .filter(item => !category || item.id === category)
    .map(item => ({ id: item.id, title: item.title, items: byCategory(item.id) }))
    .filter(section => section.items.length);
  const institute = state.fromMisis ? instituteById(state.institute) : null;
  return ok({ categories: data.categories, counts, sections, teamFinder: data.teamFinder, wins: data.wins, fromMisis: state.fromMisis, institute });
}

// GET /api/activities/:id
export function getActivity(id) {
  const activity = data.activities.find(item => item.id === id);
  if (!activity) return fail('NOT_FOUND', 'Занятие не найдено');
  const state = load();
  return ok({ ...viewActivity(activity, state), teamFinder: activity.kind === 'hackathon' ? data.teamFinder : null, guestPass: needsGuestPass(activity, state) });
}

// GET /api/clubs/:id
export function getClub(id) {
  const club = data.clubs.find(item => item.id === id);
  if (!club) return fail('NOT_FOUND', 'Клуб не найден');
  const next = data.activities.find(item => item.id === club.nextEventId);
  return ok({ ...club, nextEvent: next ? viewActivity(next) : null });
}

// POST /api/activities/:id/registrations (повтор возвращает ту же запись)
export function register(activityId) {
  const activity = data.activities.find(item => item.id === activityId);
  if (!activity) return fail('NOT_FOUND', 'Занятие не найдено');
  if (activity.external) return fail('EXTERNAL', 'Регистрация у организатора');
  const state = load();
  if (['closed', 'unknown'].includes(accessOf(activity, state).status)) return fail('NOT_ELIGIBLE', 'Запись открыта только студентам другого института');
  const existing = state.registrations.find(item => item.activityId === activityId);
  if (existing) return ok(existing);
  const registration = { id: `reg-${Date.now().toString(36)}`, activityId, status: 'confirmed', createdAt: new Date().toISOString() };
  state.registrations.push(registration);
  save(state);
  return ok(registration);
}

// DELETE /api/activities/:id/registrations/me
export function cancelRegistration(activityId) {
  const state = load();
  state.registrations = state.registrations.filter(item => item.activityId !== activityId);
  save(state);
  return ok({ ok: true });
}

// GET /api/me/schedule — плоский список записей (оставлен для совместимости).
export function getSchedule() {
  const state = load();
  const items = data.activities
    .map(item => viewActivity(item, state))
    .filter(item => item.viewer.registration)
    .sort(byStart);
  return ok(items);
}

// GET /api/me/calendar?from=YYYY-MM-DD&to=YYYY-MM-DD
// Личные записи (mine) и афиша ITAM (mine: false) за период, плюс дедлайны.
// Стажировки и их дедлайны в календарь не попадают (specs/calendar.md).
// Ответ: { items: CalendarItem[], deadlines: Deadline[], next: Activity | null }
export function getCalendar({ from, to }) {
  const state = load();
  const inRange = (startIso, endIso) => dayKey(startIso) <= to && lastEventDay(endIso) >= from;

  const items = data.activities
    .filter(item => item.session && item.kind !== 'internship')
    .map(item => viewActivity(item, state))
    .filter(item => inRange(item.session.startsAt, item.session.endsAt))
    .filter(item => item.viewer.registration || item.viewer.planned || !item.hiddenInCatalog)
    .map(item => ({
      id: item.session.id,
      activityId: item.id,
      title: item.title,
      kind: item.kind,
      color: item.color,
      startsAt: item.session.startsAt,
      endsAt: item.session.endsAt,
      building: item.session.building,
      room: item.session.room,
      previousRoom: item.session.previousRoom,
      mine: Boolean(item.viewer.registration || item.viewer.planned),
      external: Boolean(item.external),
      status: item.viewer.attendance ? 'attended' : item.viewer.registration ? 'registered' : item.viewer.planned ? 'planned' : null,
    }));

  // Прошлые посещения из истории, чтобы при листании назад неделя не была пустой.
  const past = data.history
    .filter(item => inRange(item.startsAt, item.endsAt))
    .map(item => ({
      id: item.id, activityId: null, title: item.title, kind: item.kind, color: 'history',
      startsAt: item.startsAt, endsAt: item.endsAt, building: '', room: null, previousRoom: null,
      mine: true, status: item.attended ? 'attended' : 'missed',
    }));

  const deadlines = data.activities
    .filter(item => item.deadline && item.kind !== 'internship')
    .filter(item => dayKey(item.deadline) >= from && dayKey(item.deadline) <= to)
    .map(item => ({
      id: `${item.id}-deadline`, activityId: item.id, href: `#/activity/${item.id}`, title: item.title, kind: item.kind, date: item.deadline,
      mine: isRegistered(state, item.id) || state.plans.includes(item.id),
    }));
  // Дедлайны заданий по курсам, на которые записан участник (кроме уже сданных).
  openHomework(state)
    .filter(hw => hw.deadline && dayKey(hw.deadline) >= from && dayKey(hw.deadline) <= to)
    .forEach(hw => deadlines.push({ id: `${hw.id}-deadline`, activityId: null, href: `#/homework/${hw.id}`, title: hw.title, kind: 'homework', date: hw.deadline, mine: true }));

  const next = data.activities
    .filter(item => item.session)
    .map(item => viewActivity(item, state))
    .filter(item => item.viewer.registration && !item.viewer.attendance && isUpcoming(item))
    .sort(byStart)[0] ?? null;

  return ok({ items: [...items, ...past].sort((a, b) => new Date(a.startsAt) - new Date(b.startsAt)), deadlines, next });
}

export function listCheckinOptions() {
  const state = load();
  return ok(data.activities
    .filter(item => item.session && !item.external && registrationFor(item, state))
    .filter(item => !state.attendances.some(visit => visit.sessionId === item.session.id))
    .map(({ id: activityId, title, session: { id, startsAt, endsAt } }) => ({
      id, activityId, title, startsAt, endsAt,
    })));
}

// POST /api/checkins { sessionId, code }
export function checkIn({ sessionId, code }) {
  const activity = data.activities.find(item => item.session?.id === sessionId);
  const activityId = activity?.id;
  if (!activity?.session || activity.external) return fail('NOT_FOUND', 'Занятие не найдено');
  const state = load();
  if (!isRegistered(state, activityId)) return fail('NOT_REGISTERED', 'Сначала запишись на занятие');
  const existing = state.attendances.find(item => item.activityId === activityId);
  if (typeof code !== 'string' || !/^\d{6}$/.test(code) || code !== activity.session.checkinCode) return fail('WRONG_CODE', 'Код не подошёл. Проверь его у организатора');
  if (existing) return ok(existing);
  const session = viewSession(activity.session, true);
  const attendance = {
    id: `att-${Date.now().toString(36)}`,
    activityId,
    sessionId: session.id,
    title: activity.title,
    art: activity.art,
    color: activity.color,
    startsAt: session.startsAt,
    building: session.building,
    room: session.room,
    checkedInAt: new Date().toISOString(),
  };
  state.attendances.push(attendance);
  save(state);
  return ok(attendance);
}

// GET /api/me/attendances — новые отметки и история (у записей истории activityId: null).
export function listAttendances() {
  const state = load();
  const past = data.history.filter(item => item.attended).map(item => ({
    id: item.id, activityId: null, sessionId: null, title: item.title, art: 'squares', color: 'history',
    startsAt: item.startsAt, building: '', room: null, checkedInAt: item.endsAt,
  }));
  return ok([...state.attendances, ...past].sort((a, b) => new Date(b.startsAt) - new Date(a.startsAt)));
}

// GET /api/me/suggestions — клубы по интересам для «Что дальше»
export function getSuggestions() {
  const state = load();
  const interests = state.interests.map(normalize);
  return ok(data.clubs.filter(club => interests.includes(normalize(club.topic))));
}

// ---------- Аналитика (specs/analytics.md) ----------

// Посещением считается только отметка. Запись без отметки — «пропуск», если занятие прошло.
function visitLog(state) {
  const fromHistory = data.history.map(item => ({
    title: item.title, kind: item.kind, topic: item.topic, startsAt: item.startsAt,
    hours: item.hours ?? (new Date(item.endsAt) - new Date(item.startsAt)) / 3.6e6, attended: item.attended,
  }));
  const live = data.activities
    .filter(item => item.session && registrationFor(item, state))
    .map(item => {
      const attended = state.attendances.some(att => att.activityId === item.id);
      const passed = new Date(item.session.endsAt) < now();
      if (!attended && !passed) return null;
      return {
        title: item.title, kind: item.kind, topic: item.topic, startsAt: item.session.startsAt,
        hours: Math.min(16, (new Date(item.session.endsAt) - new Date(item.session.startsAt)) / 3.6e6), attended,
      };
    })
    .filter(Boolean);
  return [...fromHistory, ...live].sort((a, b) => new Date(a.startsAt) - new Date(b.startsAt));
}

const PERIODS = {
  month: { label: 'Месяц', from: () => addDays(todayKey(), -29) },
  semester: { label: 'Семестр', from: () => '2026-09-01' },
  all: { label: 'Всё время', from: () => '2000-01-01' },
};

// GET /api/me/stats?period=month|semester|all
export function getStats({ period = 'semester' } = {}) {
  const state = load();
  const today = todayKey();
  const from = (PERIODS[period] ?? PERIODS.semester).from();
  const log = visitLog(state).filter(item => dayKey(item.startsAt) >= from && dayKey(item.startsAt) <= today);
  const visits = log.filter(item => item.attended);

  const countBy = (list, key) => Object.entries(list.reduce((acc, item) => ({ ...acc, [item[key]]: (acc[item[key]] ?? 0) + 1 }), {}))
    .map(([id, count]) => ({ id, count }))
    .sort((a, b) => b.count - a.count);

  // Серия — недели подряд хотя бы с одним посещением. Текущая неделя без посещений серию не рвёт.
  const weeksWithVisits = new Set(visitLog(state).filter(item => item.attended).map(item => weekStart(dayKey(item.startsAt))));
  let streak = 0;
  let cursor = weekStart(today);
  if (!weeksWithVisits.has(cursor)) cursor = addDays(cursor, -7);
  while (weeksWithVisits.has(cursor)) { streak += 1; cursor = addDays(cursor, -7); }

  // Тепловая карта: последние 15 недель, все действия по дням, а не только посещения —
  // больше одного посещения в день почти не бывает. Считаем посещения, записи, сданные задания,
  // заявки ментору и на перезачёт, отзывы.
  const heatWeeks = 15;
  const heatFrom = addDays(weekStart(today), -7 * (heatWeeks - 1));
  const days = {};
  const mark = iso => {
    if (!iso) return;
    const key = dayKey(iso);
    if (key >= heatFrom && key <= today) days[key] = (days[key] ?? 0) + 1;
  };
  visitLog(state).filter(item => item.attended).forEach(item => mark(item.startsAt));
  state.registrations.forEach(item => mark(item.createdAt));
  Object.values(state.submissions).forEach(item => mark(item?.submittedAt));
  [...state.mentorRequests, ...state.creditApps, ...state.feedback].forEach(item => mark(item?.createdAt ?? item?.submittedAt));

  const monthStart = `${today.slice(0, 7)}-01`;
  const monthVisits = visitLog(state).filter(item => item.attended && dayKey(item.startsAt) >= monthStart).length;

  const kinds = countBy(visits, 'kind').map(item => ({ ...item, title: data.categories.find(cat => cat.id === item.id)?.short ?? item.id }));
  const achievements = [
    { id: 'first-hack', title: 'Первый хакатон', done: visits.some(item => item.kind === 'hackathon') },
    { id: 'design-5', title: '5 встреч по дизайну', done: visits.filter(item => item.topic === 'Дизайн').length >= 5 },
    { id: 'streak-4', title: 'Серия 4 недели', done: streak >= 4 },
    { id: 'three-kinds', title: 'Курс, митап и хакатон', done: kinds.length >= 3 },
  ];

  return ok({
    period, periodLabel: PERIODS[period]?.label, from, to: today,
    visits: visits.length,
    hours: Math.round(visits.reduce((sum, item) => sum + item.hours, 0)),
    planned: log.length,
    streakWeeks: streak,
    byTopic: countBy(visits, 'topic').map(item => ({ topic: item.id, count: item.count })),
    byKind: kinds,
    heatmap: { from: heatFrom, weeks: heatWeeks, days },
    goal: { target: 4, done: monthVisits },
    achievements,
    isDemo: true,
  });
}

// ---------- Рекомендации (specs/recommendations.md) ----------
// Правило без ML, то же, что на сервере (backend/internal/service/recommendations.go):
// интересы через словарь + история + сроки + популярность − скрытые темы, затем разнообразие тем
// и запасная подборка. У каждой карточки есть причины, первая — самая весомая.
// Только в моке: причина «Для студентов института» (институтские ограничения не подтверждены).

const REC = { interest: 3, extraInterest: 0.5, historyCap: 2, hiddenTopic: 1.5, maxPerTopic: 2, exploreMinLimit: 4 };
const round2 = value => Math.round(value * 100) / 100;

// Лучшее совпадение каждого интереса с тегами карточки, сильнейшие первыми.
function matchInterests(interests, tags) {
  return interests
    .map(label => {
      const dictionary = { [normalize(label)]: 1, ...data.interestTags[label] };
      const weight = Math.max(0, ...Object.entries(dictionary).filter(([tag]) => tags.includes(normalize(tag))).map(([, w]) => w));
      return { label, weight };
    })
    .filter(match => match.weight > 0)
    .sort((a, b) => b.weight - a.weight);
}

function recommend(state, { exclude = [], limit = Infinity } = {}) {
  const attended = data.history.filter(item => item.attended).slice().reverse();
  const hiddenTopics = state.hidden.map(id => data.activities.find(item => item.id === id)?.topic).filter(Boolean);
  const personal = state.interests.length > 0 || attended.length > 0;
  const byScore = (a, b) => b.score - a.score;
  const relevant = [];
  const others = [];

  data.activities
    .filter(item => !item.hiddenInCatalog && isUpcoming(item))
    .filter(item => !registrationFor(item, state))
    .filter(item => !state.hidden.includes(item.id) && !exclude.includes(item.id))
    .filter(item => !['closed', 'unknown'].includes(accessOf(item, state).status))
    .forEach(item => {
      const tags = [normalize(item.topic), ...item.tags.map(normalize)];
      const reasons = matchInterests(state.interests, tags).map((match, i) => ({
        type: 'interest',
        weight: round2(REC.interest * match.weight * (i ? REC.extraInterest : 1)),
        text: match.weight < 1 ? `Близко к интересу «${match.label}»` : `Вы выбрали интерес «${match.label}»`,
      }));
      if (state.fromMisis && item.institutes?.includes(state.institute)) reasons.push({ type: 'institute', weight: 2, text: `Для студентов ${instituteById(state.institute).short}` });
      const seen = attended.filter(past => past.tags.some(tag => tags.includes(normalize(tag))) || normalize(past.topic) === normalize(item.topic));
      if (seen.length) reasons.push({ type: 'history', weight: Math.min(REC.historyCap, seen.length * 1.5), text: `Вы были на «${seen[0].title}»` });
      const isRelevant = reasons.length > 0;
      const days = item.deadline ? diffDays(dayKey(item.deadline), todayKey()) : null;
      if (days !== null && days >= 0 && days <= 7) reasons.push({ type: 'deadline', weight: 1.2, text: `Заявки до ${shortDate(item.deadline)}` });
      const startsIn = item.session ? (new Date(item.session.startsAt) - now()) / DAY_MS : null;
      if (startsIn !== null && startsIn >= 0 && startsIn <= 7) reasons.push({ type: 'soon', weight: 0.6, text: 'Уже на этой неделе' });
      if (item.popularity >= 0.85) reasons.push({ type: 'popular', weight: 0.5, text: 'Популярно у участников ITAM' });
      if (!reasons.length) reasons.push(personal
        ? { type: 'explore', weight: 0.1, text: 'Новое направление для вас' }
        : { type: 'soon', weight: 0.1, text: 'Предстоящее событие' });
      const penalty = hiddenTopics.filter(topic => topic === item.topic).length * REC.hiddenTopic;
      const score = round2(reasons.reduce((sum, reason) => sum + reason.weight, 0) + (item.popularity ?? 0) * 0.5 - penalty);
      if (score <= 0) return;
      const rec = { activity: viewActivity(item, state), score, reasons: reasons.sort((a, b) => b.weight - a.weight) };
      (isRelevant ? relevant : others).push(rec);
    });

  // Не больше двух карточек одной темы впереди остальных.
  const counts = {};
  const deferred = [];
  const diverse = [];
  for (const rec of relevant.sort(byScore)) {
    const topic = normalize(rec.activity.topic);
    if (topic && (counts[topic] ?? 0) >= REC.maxPerTopic) { deferred.push(rec); continue; }
    counts[topic] = (counts[topic] ?? 0) + 1;
    diverse.push(rec);
  }
  const result = [...diverse, ...deferred, ...others.sort(byScore)];
  // Если совпадения заняли всю подборку, последнее место — новому направлению.
  if (personal && limit >= REC.exploreMinLimit && relevant.length >= limit && others.length) result[limit - 1] = others[0];
  return result.slice(0, limit);
}

// GET /api/me/recommendations?limit=
export function getRecommendations({ limit = 6 } = {}) {
  return ok(recommend(load(), { limit }));
}

// GET /api/activities/:id/similar — похожее по тегам, без учёта профиля.
export function getSimilar(id, { limit = 3 } = {}) {
  const state = load();
  const base = data.activities.find(item => item.id === id);
  if (!base) return ok([]);
  const baseTags = new Set([normalize(base.topic), ...base.tags.map(normalize)]);
  const list = data.activities
    .filter(item => item.id !== id && !item.hiddenInCatalog && isUpcoming(item))
    .map(item => {
      const shared = [normalize(item.topic), ...item.tags.map(normalize)].filter(tag => baseTags.has(tag));
      return { activity: viewActivity(item, state), score: new Set(shared).size };
    })
    .filter(item => item.score > 0)
    .sort((a, b) => b.score - a.score || byStart(a.activity, b.activity))
    .slice(0, limit)
    .map(item => item.activity);
  return ok(list);
}

// POST /api/me/recommendations/:activityId/feedback { action: 'not_interested' | 'undo' }
export function sendRecommendationFeedback(activityId, action = 'not_interested') {
  const state = load();
  state.hidden = state.hidden.filter(id => id !== activityId);
  if (action === 'not_interested') state.hidden.push(activityId);
  save(state);
  return ok({ ok: true });
}

// ---------- Учёба: курсы ITAM Education ----------
// Курс объединяет уроки (активности с courseId) и задания. Запись на курс
// добавляет все его уроки в расписание, а дедлайны заданий — в полосу дедлайнов.

function courseLessons(courseId, state) {
  return data.activities.filter(item => item.courseId === courseId).map(item => viewActivity(item, state)).sort(byStart);
}

function homeworkView(hw, state) {
  const course = courseRef(hw.courseId);
  const enrolled = state.enrollments.includes(hw.courseId);
  const submission = state.submissions[hw.id] ?? (enrolled && hw.demoStatus ? hw.demoStatus : null);
  const overdue = Boolean(hw.deadline && new Date(hw.deadline) < now() && !submission);
  return { ...hw, demoStatus: undefined, course, enrolled, submission, status: submission?.status ?? (overdue ? 'overdue' : 'open') };
}

function openHomework(state) {
  return edu.homeworks
    .filter(hw => state.enrollments.includes(hw.courseId))
    .map(hw => homeworkView(hw, state))
    .filter(hw => hw.status === 'open')
    .sort((a, b) => new Date(a.deadline ?? '2100-01-01') - new Date(b.deadline ?? '2100-01-01'));
}

function viewCourse(course, state) {
  const lessons = courseLessons(course.id, state);
  const enrolled = state.enrollments.includes(course.id);
  const nextLesson = lessons.find(isUpcoming) ?? null;
  const attended = course.pastLessons.filter(item => data.history.find(h => h.id === item.historyId)?.attended).length
    + lessons.filter(item => item.viewer.attendance).length;
  return {
    ...course, kind: 'course', enrolled, nextLesson,
    progress: { attended, done: course.pastLessons.length + lessons.filter(item => !isUpcoming(item)).length, total: course.lessonsTotal },
  };
}

// GET /api/courses/:id — курс с уроками и заданиями
export function getCourse(id) {
  const course = edu.courses.find(item => item.id === id);
  if (!course) return fail('NOT_FOUND', 'Курс не найден');
  const state = load();
  const view = viewCourse(course, state);
  const past = course.pastLessons.map(item => {
    const h = data.history.find(x => x.id === item.historyId);
    return { title: item.title, startsAt: item.startsAt, past: true, attended: h ? h.attended : null };
  });
  const homeworks = edu.homeworks.filter(hw => hw.courseId === id).map(hw => homeworkView(hw, state));
  return ok({ ...view, lessons: courseLessons(id, state), pastLessons: past, homeworks, platformUrl: `${edu.platformUrl}/c/2026/autumn/${id}` });
}

// POST /api/courses/:id/enrollment
export function enroll(courseId) {
  const course = edu.courses.find(item => item.id === courseId);
  if (!course) return fail('NOT_FOUND', 'Курс не найден');
  if (!course.enrollmentOpen) return fail('CLOSED', 'Набор на курс закрыт');
  const state = load();
  if (!state.enrollments.includes(courseId)) state.enrollments.push(courseId);
  save(state);
  return ok({ courseId, enrolled: true });
}

// DELETE /api/courses/:id/enrollment
export function leaveCourse(courseId) {
  const state = load();
  state.enrollments = state.enrollments.filter(id => id !== courseId);
  save(state);
  return ok({ courseId, enrolled: false });
}

// GET /api/me/courses — мои курсы с прогрессом, ближайшим уроком и открытыми заданиями
export function listMyCourses() {
  const state = load();
  return ok(edu.courses.filter(course => state.enrollments.includes(course.id)).map(course => ({
    ...viewCourse(course, state),
    openHomework: openHomework(state).filter(hw => hw.courseId === course.id).length,
  })));
}

// GET /api/homeworks/:id
export function getHomework(id) {
  const hw = edu.homeworks.find(item => item.id === id);
  return hw ? ok(homeworkView(hw, load())) : fail('NOT_FOUND', 'Задание не найдено');
}

// POST /api/homeworks/:id/submissions { answer }
export function submitHomework(id, { answer }) {
  const hw = edu.homeworks.find(item => item.id === id);
  if (!hw) return fail('NOT_FOUND', 'Задание не найдено');
  if (!String(answer ?? '').trim()) return fail('EMPTY', 'Добавьте ответ или ссылку');
  const state = load();
  if (!state.enrollments.includes(hw.courseId)) return fail('NOT_ENROLLED', 'Сначала запишитесь на курс');
  state.submissions[id] = { status: 'submitted', answer: String(answer).trim(), submittedAt: new Date().toISOString() };
  save(state);
  return ok(homeworkView(hw, state));
}

// ---------- Перезачёт предметов ----------

const CREDIT_STATUS = {
  draft: 'Черновик', review: 'На рассмотрении', changes: 'Нужны правки', approved: 'Принято', rejected: 'Отклонено',
};

// GET /api/credits/options — типы, соревнования (в том числе хакатоны из ваших посещений) и правила
export function getCreditOptions() {
  const attendedHacks = data.history.filter(item => item.attended && item.kind === 'hackathon').map(item => item.title);
  return ok({
    types: edu.credits.types,
    fromVisits: attendedHacks,
    competitions: [...new Set([...attendedHacks, ...edu.credits.competitions])],
    rules: edu.credits.rules,
    statuses: CREDIT_STATUS,
  });
}

// GET /api/credits — мои заявки
export function listCreditApplications() {
  const state = load();
  return ok(state.creditApps.slice().sort((a, b) => new Date(b.updatedAt) - new Date(a.updatedAt)).map(app => ({ ...app, statusLabel: CREDIT_STATUS[app.status] })));
}

// GET /api/credits/:id
export function getCreditApplication(id) {
  const app = load().creditApps.find(item => item.id === id);
  return app ? ok({ ...app, statusLabel: CREDIT_STATUS[app.status] }) : fail('NOT_FOUND', 'Заявка не найдена');
}

// POST /api/credits (новая) или PUT /api/credits/:id; submit: true отправляет комиссии
export function saveCreditApplication(draft, { submit = false } = {}) {
  const state = load();
  if (submit) {
    const missing = [];
    if (!draft.type) missing.push('тип достижения');
    if (!String(draft.competition ?? '').trim()) missing.push('соревнование');
    if (!String(draft.result ?? '').trim()) missing.push('результат');
    if (!draft.proofs?.length) missing.push('подтверждение');
    if (missing.length) return fail('INVALID', `Заполните: ${missing.join(', ')}`);
  }
  const app = {
    id: draft.id ?? `cr-${Date.now().toString(36)}`,
    type: draft.type ?? null,
    competition: String(draft.competition ?? '').trim(),
    result: String(draft.result ?? '').trim(),
    contribution: String(draft.contribution ?? '').trim(),
    proofs: draft.proofs ?? [],
    semester: 'Осень 2026',
    status: submit ? 'review' : 'draft',
    comment: submit ? 'Заявка у комиссии. Ответ придёт сюда и в бот.' : '',
    updatedAt: new Date().toISOString(),
  };
  state.creditApps = [app, ...state.creditApps.filter(item => item.id !== app.id)];
  save(state);
  return ok({ ...app, statusLabel: CREDIT_STATUS[app.status] });
}

// ---------- Менторская программа ----------

// GET /api/mentors?q=&direction=
export function listMentors({ query = '', direction = '' } = {}) {
  return ok(edu.mentors
    .filter(m => !direction || m.directions.includes(direction))
    .filter(m => matches([m.name, m.role, m.about, m.audience, m.experience, m.directions.join(' '), m.topics.join(' ')].join(' '), query))
    .sort((a, b) => Number(b.accepting) - Number(a.accepting)));
}

// GET /api/mentors/program
export function getMentorProgram() {
  return ok(edu.mentorProgram);
}

// GET /api/mentors/:id
export function getMentor(id) {
  const mentor = edu.mentors.find(item => item.id === id);
  return mentor ? ok(mentor) : fail('NOT_FOUND', 'Ментор не найден');
}

// POST /api/mentor-requests { mentorId | null, goal, details }
export function sendMentorRequest({ mentorId = null, goal, details }) {
  if (!edu.mentorProgram.goals.includes(goal)) return fail('INVALID', 'Выберите, с чем нужна помощь');
  if (String(details ?? '').trim().length < 10) return fail('INVALID', 'Опишите запрос хотя бы парой предложений');
  const mentor = mentorId ? edu.mentors.find(item => item.id === mentorId) : null;
  if (mentorId && !mentor) return fail('NOT_FOUND', 'Ментор не найден');
  if (mentor && !mentor.accepting) return fail('CLOSED', 'Ментор сейчас не принимает заявки');
  const state = load();
  const request = {
    id: `mr-${Date.now().toString(36)}`, mentorId, mentorName: mentor?.name ?? null, goal, details: String(details).trim(),
    status: 'review', statusLabel: 'У координатора', createdAt: new Date().toISOString(),
  };
  state.mentorRequests = [request, ...state.mentorRequests];
  save(state);
  return ok(request);
}

// GET /api/me/mentor-requests
export function listMentorRequests() {
  return ok(load().mentorRequests);
}

// ---------- Планы ----------
// «В планы» — сохранить событие без записи, как в ITAM.Bot. Для внешних событий это
// единственный способ увидеть их в расписании: записываются они у организатора.

// PUT /api/me/plans/:activityId
export function addToPlans(activityId) {
  if (!data.activities.some(item => item.id === activityId)) return fail('NOT_FOUND', 'Событие не найдено');
  const state = load();
  if (!state.plans.includes(activityId)) state.plans.push(activityId);
  save(state);
  return ok({ activityId, planned: true });
}

// DELETE /api/me/plans/:activityId
export function removeFromPlans(activityId) {
  const state = load();
  state.plans = state.plans.filter(id => id !== activityId);
  save(state);
  return ok({ activityId, planned: false });
}

// ---------- Обратная связь и апелляции ----------

// POST /api/feedback { type: 'idea' | 'bug' | 'appeal', text, subject? }
export function sendFeedback({ type, text, subject = null }) {
  if (!['idea', 'bug', 'appeal'].includes(type)) return fail('INVALID', 'Выберите тип обращения');
  if (String(text ?? '').trim().length < 5) return fail('INVALID', 'Напишите пару слов');
  const state = load();
  const item = { id: `fb-${Date.now().toString(36)}`, type, subject, text: String(text).trim(), createdAt: new Date().toISOString() };
  state.feedback.push(item);
  save(state);
  return ok(item);
}

// ---- Только для демо ----

export const isMock = true;

export function getDemoCheckinCode(activityId) {
  return data.activities.find(item => item.id === activityId)?.session?.checkinCode ?? null;
}

export function resetDemo() {
  memory = null;
  try {
    localStorage.removeItem(STORAGE_KEY);
  } catch {
    // ничего
  }
  return ok({ ok: true });
}

// ---------- Уведомления (specs/notifications.md) ----------
// В демо настройка только запоминается: сообщения отправляет сервер через бота.

// GET /api/me/notifications
export function getNotificationSettings() {
  return ok({ enabled: load().notifications, available: false, recent: [] });
}

// PUT /api/me/notifications { enabled }
export function setNotifications(enabled) {
  const state = load();
  state.notifications = Boolean(enabled);
  save(state);
  return getNotificationSettings();
}
