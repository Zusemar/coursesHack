import { ApiError } from './mock-api.js';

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
export const listInterestOptions = () => request('/api/interest-options');
export const setInterests = interests => request('/api/me/interests', { method: 'PUT', body: { interests } });

export function getCatalog({ query = '', category = '', scope = '' } = {}) {
  const params = new URLSearchParams({ q: query, category, scope });
  return request(`/api/catalog?${params}`);
}

export const getActivity = id => request(activityPath(id));
export const getSimilar = (id, { limit = 3 } = {}) => request(`${activityPath(id)}/similar?limit=${encodeURIComponent(limit)}`);
export const getClub = id => request(`/api/clubs/${encodeURIComponent(id)}`);
export const getCourse = id => request(coursePath(id));
export const register = id => request(`${activityPath(id)}/registrations`, { method: 'POST' });
export const cancelRegistration = id => request(`${activityPath(id)}/registrations/me`, { method: 'DELETE' });
export const enroll = id => request(enrollmentPath(id), { method: 'POST' });
export const leaveCourse = id => request(enrollmentPath(id), { method: 'DELETE' });
export const listMyCourses = () => request('/api/me/courses');
export const getCalendar = ({ from, to }) => request(`/api/me/calendar?${new URLSearchParams({ from, to })}`);

export async function addToPlans(id) {
  const { activityId } = await request(savedPath(id), { method: 'PUT' });
  return { activityId, planned: true };
}

export async function removeFromPlans(id) {
  await request(savedPath(id), { method: 'DELETE' });
  return { activityId: id, planned: false };
}
