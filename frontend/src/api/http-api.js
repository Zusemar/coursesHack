import { ApiError } from './mock-api.js';
import { addDays } from '../format.js';

async function request(path, { method = 'GET', body } = {}) {
  const headers = { Accept: 'application/json' };
  const initData = globalThis.Telegram?.WebApp?.initData;
  if (initData) headers.Authorization = `tma ${initData}`;
  if (body !== undefined) headers['Content-Type'] = 'application/json';

  let response;
  try {
    response = await fetch(path, { method, headers, body: JSON.stringify(body) });
  } catch {
    throw new ApiError('UNAVAILABLE', 'Сервер временно недоступен');
  }
  const data = await response.json().catch(() => undefined);
  if (!response.ok || data === undefined) {
    const error = new ApiError(data?.code ?? 'UNAVAILABLE', data?.message ?? 'Не удалось получить данные');
    error.status = response.status;
    throw error;
  }
  return data;
}

const activityPath = id => `/api/activities/${encodeURIComponent(id)}`;
const coursePath = id => `/api/courses/${encodeURIComponent(id)}`;
const savedPath = id => `${activityPath(id)}/saved/me`;
const enrollmentPath = id => `${coursePath(id)}/enrollment`;

export const getMe = () => request('/api/me');
export const listInstitutes = () => request('/api/institutes');
export const listInterestOptions = () => request('/api/interest-options');
export const setInterests = interests => request('/api/me/interests', { method: 'PUT', body: { interests } });
export const advanceOnboarding = interests => request('/api/me/onboarding/step', { method: 'PUT', body: { step: 'interests', interests } });
export const completeOnboarding = ({ interests, fromMisis, university, institute, group }) => request('/api/me/onboarding', {
  method: 'PUT', body: { interests, fromMisis, university, institute, group },
});
export const skipOnboarding = () => request('/api/me/onboarding', {
  method: 'PUT', body: { skip: true },
});
export const updateEducation = ({ fromMisis, university, institute, group }) => request('/api/me/education', {
  method: 'PUT', body: { fromMisis, university, institute, group },
});

export const getHome = () => request('/api/home');
export const getRecommendations = ({ limit = 6 } = {}) => request(`/api/me/recommendations?${new URLSearchParams({ limit })}`);
export const sendRecommendationFeedback = (id, action) => request(`/api/me/recommendations/${encodeURIComponent(id)}/feedback`, {
  method: 'POST', body: { action },
});

export function getCatalog({ query = '', category = '', scope = '' } = {}) {
  const params = new URLSearchParams({ q: query, category, scope });
  return request(`/api/catalog?${params}`);
}

export const getActivity = id => request(activityPath(id));
export const getSimilar = (id, { limit = 3 } = {}) => request(`${activityPath(id)}/similar?limit=${encodeURIComponent(limit)}`);
export const getClub = id => request(`/api/clubs/${encodeURIComponent(id)}`);
const homeworkPath = id => `/api/homeworks/${encodeURIComponent(id)}`;
export const getHomework = id => request(homeworkPath(id));
export const submitHomework = (id, { answer }) =>
  request(`${homeworkPath(id)}/submissions`, { method: 'POST', body: { answer } });
export const getCourse = id => request(coursePath(id));
export const register = id => request(`${activityPath(id)}/registrations`, { method: 'POST' });
export const cancelRegistration = id => request(`${activityPath(id)}/registrations/me`, { method: 'DELETE' });
export const enroll = id => request(enrollmentPath(id), { method: 'POST' });
export const leaveCourse = id => request(enrollmentPath(id), { method: 'DELETE' });
export const listMyCourses = () => request('/api/me/courses');
export const getNotificationSettings = () => request('/api/me/notifications');
export const setNotifications = enabled => request('/api/me/notifications', { method: 'PUT', body: { enabled } });
export const getStats =({ period = 'semester' } = {}) => request(`/api/me/stats?${new URLSearchParams({ period })}`);
export const getCalendar = ({ from, to }) => request(`/api/me/calendar?${new URLSearchParams({ from, to })}`);

export async function getCalendarWindow({ from, to }) {
  const requests = [];
  for (let start = from; start <= to; start = addDays(start, 31)) {
    const end = addDays(start, 30);
    requests.push(getCalendar({ from: start, to: end < to ? end : to }));
  }
  const [first, ...rest] = await Promise.all(requests);
  if (!rest.length) return first;

  // Сессия может пересекать границу двух запросов. Порядок окон совпадает с порядком дат.
  const unique = items => Array.from(new Map(items.map(item => [item.id, item])).values());
  const windows = [first, ...rest];
  return {
    items: unique(windows.flatMap(window => window.items)),
    deadlines: unique(windows.flatMap(window => window.deadlines)),
    next: first.next,
  };
}

export async function addToPlans(id) {
  const { activityId } = await request(savedPath(id), { method: 'PUT' });
  return { activityId, planned: true };
}

export async function removeFromPlans(id) {
  await request(savedPath(id), { method: 'DELETE' });
  return { activityId: id, planned: false };
}

export const analyticsAccess = () => request('/api/me/analytics-access');

export async function recordSignal(entity, id, action) {
  const initData = globalThis.Telegram?.WebApp?.initData;
  if (!initData) return;
  await fetch(`/api/me/analytics/${entity}/${encodeURIComponent(id)}/${action}`, {
    method: 'POST', headers: { Authorization: `tma ${initData}` }, keepalive: true,
  });
}

export async function analyticsCSV(from, to) {
  const initData = globalThis.Telegram?.WebApp?.initData;
  const response = await fetch(`/api/directorate/analytics/export?${new URLSearchParams({ from, to })}`, {
    headers: { Authorization: `tma ${initData}`, Accept: 'text/csv' }, cache: 'no-store',
  });
  if (!response.ok || !response.headers.get('content-type')?.startsWith('text/csv')) {
    throw new Error(response.status === 403 ? 'Нет доступа к отчёту' : 'Не удалось получить CSV. Проверьте период.');
  }
  return response.blob();
}

export const getMentorProgram = () => request('/api/mentors/program');
export const listMentors = ({ query = '', direction = '' } = {}) =>
  request(`/api/mentors?${new URLSearchParams({ q: query, direction })}`);
export const getMentor = id => request(`/api/mentors/${encodeURIComponent(id)}`);
export const sendMentorRequest = ({ mentorId = null, goal, details }) =>
  request('/api/mentor-requests', { method: 'POST', body: { mentorId, goal, details } });
export const listMentorRequests = () => request('/api/me/mentor-requests');
export const sendFeedback = ({ type, text, subject = null }) => request('/api/feedback', { method: 'POST', body: { type, subject, text } });

export const sendAnalytics = (from, to) =>
  request(`/api/directorate/analytics/send?${new URLSearchParams({ from, to })}`, { method: 'POST' });

export const listCheckinOptions = () => request('/api/me/checkin-options');
export const checkIn = ({ sessionId, code }) => request('/api/checkins', { method: 'POST', body: { sessionId, code } });
export const listAttendances = () => request('/api/me/attendances');

const creditsPath = '/api/me/credit-applications';
const creditPath = id => `${creditsPath}/${encodeURIComponent(id)}`;
export const getCreditOptions = () => request('/api/credits/options');
export const listCreditApplications = () => request(creditsPath);
export const getCreditApplication = id => request(creditPath(id));
// Черновик без id создаётся POST, существующий обновляется PUT; submit: true отправляет комиссии.
export function saveCreditApplication({ id, type, competition, result, contribution, proofs }, { submit = false } = {}) {
  const body = {
    type: type || null, competition: competition ?? '', result: result ?? '', contribution: contribution ?? '', proofs: proofs ?? [], submit,
  };
  return id ? request(creditPath(id), { method: 'PUT', body }) : request(creditsPath, { method: 'POST', body });
}
