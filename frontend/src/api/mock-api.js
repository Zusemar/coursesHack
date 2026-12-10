// Моковая реализация API. Все методы асинхронные и возвращают те же формы,
// что ожидаются от бэкенда. Состояние участника хранится в localStorage.

import { mockData as data } from './mock-data.js';
import { dayKey, addDays, weekStart, todayKey, diffDays, shortDate } from '../format.js';

const STORAGE_KEY = 'itam.courses.demo.v3';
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
  return { registrations: [], attendances: [], interests: [...data.user.interests], hidden: [] };
}

function load() {
  try {
    const stored = JSON.parse(localStorage.getItem(STORAGE_KEY));
    if (stored?.registrations && stored?.attendances && stored?.interests) return { hidden: [], ...stored };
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

function viewActivity(activity, state = load()) {
  const registration = state.registrations.find(item => item.activityId === activity.id) ?? null;
  const attendance = state.attendances.find(item => item.activityId === activity.id) ?? null;
  return { ...activity, session: viewSession(activity.session, registration), viewer: { registration, attendance } };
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
  return ok({ ...base, interests: state.interests });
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
  const newEvents = activities.filter(item => item.type === 'event' && !item.hiddenInCatalog && isUpcoming(item)).slice(0, 4);
  return ok({
    upcoming,
    featured,
    services: data.services,
    newEvents,
    recommendations: recommend(state).slice(0, 6),
    hasPreferences: state.interests.length > 0 || data.history.length > 0,
    campus: data.campus,
  });
}

// GET /api/catalog?q=&category=course|hackathon|internship|meetup|club
// Ответ: секции по категориям в фиксированном порядке и счётчики для чипов.
export function getCatalog({ query = '', category = '' } = {}) {
  const state = load();
  const activities = data.activities
    .filter(item => !item.hiddenInCatalog && isUpcoming(item))
    .filter(item => matches([item.title, item.description, item.level, item.topic, item.organizer, categoryTitle(item.kind), item.tags.join(' ')].join(' '), query))
    .map(item => viewActivity(item, state))
    .sort(byStart);
  const clubs = data.clubs.filter(club => matches([club.title, club.about, club.summary, 'клуб', club.tags.join(' ')].join(' '), query));

  const byCategory = id => (id === 'club' ? clubs : activities.filter(item => item.kind === id));
  const counts = Object.fromEntries(data.categories.map(item => [item.id, byCategory(item.id).length]));
  const sections = data.categories
    .filter(item => !category || item.id === category)
    .map(item => ({ id: item.id, title: item.title, items: byCategory(item.id) }))
    .filter(section => section.items.length);
  return ok({ categories: data.categories, counts, sections, teamFinder: data.teamFinder });
}

// GET /api/activities/:id
export function getActivity(id) {
  const activity = data.activities.find(item => item.id === id);
  return activity ? ok({ ...viewActivity(activity), teamFinder: activity.kind === 'hackathon' ? data.teamFinder : null }) : fail('NOT_FOUND', 'Занятие не найдено');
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
  const inRange = (startIso, endIso) => dayKey(startIso) <= to && dayKey(endIso) >= from;

  const items = data.activities
    .filter(item => item.session && item.kind !== 'internship')
    .map(item => viewActivity(item, state))
    .filter(item => inRange(item.session.startsAt, item.session.endsAt))
    .filter(item => item.viewer.registration || !item.hiddenInCatalog)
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
      mine: Boolean(item.viewer.registration),
      status: item.viewer.attendance ? 'attended' : item.viewer.registration ? 'registered' : null,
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
      id: `${item.id}-deadline`, activityId: item.id, title: item.title, kind: item.kind, date: item.deadline,
      mine: state.registrations.some(reg => reg.activityId === item.id),
    }));

  const next = data.activities
    .filter(item => item.session)
    .map(item => viewActivity(item, state))
    .filter(item => item.viewer.registration && !item.viewer.attendance && isUpcoming(item))
    .sort(byStart)[0] ?? null;

  return ok({ items: [...items, ...past].sort((a, b) => new Date(a.startsAt) - new Date(b.startsAt)), deadlines, next });
}

// POST /api/checkins { sessionId, code } или { qrPayload }
export function checkIn({ activityId, code }) {
  const activity = data.activities.find(item => item.id === activityId);
  if (!activity?.session) return fail('NOT_FOUND', 'Занятие не найдено');
  const state = load();
  if (!state.registrations.some(item => item.activityId === activityId)) return fail('NOT_REGISTERED', 'Сначала запишись на занятие');
  const existing = state.attendances.find(item => item.activityId === activityId);
  if (existing) return ok(existing);
  if (String(code).trim() !== activity.session.checkinCode) return fail('WRONG_CODE', 'Код не подошёл. Проверь его у организатора');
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
  const live = state.registrations
    .map(reg => data.activities.find(item => item.id === reg.activityId))
    .filter(item => item?.session)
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

  // Тепловая карта: последние 15 недель, посещения по дням.
  const heatWeeks = 15;
  const heatFrom = addDays(weekStart(today), -7 * (heatWeeks - 1));
  const days = {};
  visitLog(state).filter(item => item.attended).forEach(item => {
    const key = dayKey(item.startsAt);
    if (key >= heatFrom) days[key] = (days[key] ?? 0) + 1;
  });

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
// Простое правило без ML: интересы + история посещений + сроки + популярность − скрытое.
// У каждой карточки есть причины, первая — самая весомая. Бэкенд может отдавать тот же формат.

function recommend(state, { exclude = [] } = {}) {
  const interests = state.interests.map(normalize);
  const attended = data.history.filter(item => item.attended).slice().reverse();
  const hiddenTopics = state.hidden.map(id => data.activities.find(item => item.id === id)?.topic).filter(Boolean);
  const coldStart = !interests.length && !attended.length;

  return data.activities
    .filter(item => !item.hiddenInCatalog && isUpcoming(item))
    .filter(item => !state.registrations.some(reg => reg.activityId === item.id))
    .filter(item => !state.hidden.includes(item.id) && !exclude.includes(item.id))
    .map(item => {
      const tags = [normalize(item.topic), ...item.tags.map(normalize)];
      const reasons = [];
      const interest = state.interests.find(value => tags.includes(normalize(value)));
      if (interest) reasons.push({ type: 'interest', weight: 3, text: `Вы выбрали интерес «${interest}»` });
      const seen = attended.find(past => past.tags.some(tag => tags.includes(normalize(tag))) || normalize(past.topic) === normalize(item.topic));
      if (seen) reasons.push({ type: 'history', weight: 2, text: `Вы были на «${seen.title}»` });
      const days = item.deadline ? diffDays(dayKey(item.deadline), todayKey()) : null;
      if (days !== null && days >= 0 && days <= 7) reasons.push({ type: 'deadline', weight: 1.2, text: `Заявки до ${shortDate(item.deadline)}` });
      const startsIn = item.session ? (new Date(item.session.startsAt) - now()) / DAY_MS : null;
      if (startsIn !== null && startsIn >= 0 && startsIn <= 7) reasons.push({ type: 'soon', weight: 0.6, text: 'Уже на этой неделе' });
      if (item.popularity >= 0.85) reasons.push({ type: 'popular', weight: 0.5 + (coldStart ? 1 : 0), text: 'Популярно у участников ITAM' });
      const penalty = hiddenTopics.filter(topic => topic === item.topic).length * 1.5;
      const score = reasons.reduce((sum, reason) => sum + reason.weight, 0) + item.popularity * 0.5 - penalty;
      return { activity: viewActivity(item, state), score: Math.round(score * 100) / 100, reasons: reasons.sort((a, b) => b.weight - a.weight) };
    })
    .filter(item => item.reasons.length && item.score > 0.8)
    .sort((a, b) => b.score - a.score);
}

// GET /api/me/recommendations?limit=
export function getRecommendations({ limit = 6 } = {}) {
  return ok(recommend(load()).slice(0, limit));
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
