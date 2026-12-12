import assert from 'node:assert/strict';
import test from 'node:test';
import {
  addToPlans, advanceOnboarding, completeOnboarding, getCalendar, getCalendarWindow, getCatalog, getHome, listInstitutes,
  getNotificationSettings, getRecommendations, getStats, removeFromPlans, setNotifications, sendRecommendationFeedback, skipOnboarding, updateEducation,
} from './http-api.js';
import { lastEventDay } from '../format.js';

test('планы используют согласованные маршруты и сохраняют клиентскую форму', async t => {
  const previousTelegram = globalThis.Telegram;
  t.after(() => { globalThis.Telegram = previousTelegram; });
  globalThis.Telegram = { WebApp: { initData: 'signed-test-data' } };

  const calls = [];
  t.mock.method(globalThis, 'fetch', async (path, options) => {
    calls.push({ path, ...options });
    return options.method === 'PUT'
      ? Response.json({ activityId: 'external', savedAt: '2026-12-11T10:00:00Z' }, { status: 201 })
      : Response.json({ ok: true });
  });
  assert.deepEqual(await addToPlans('external'), { activityId: 'external', planned: true });
  assert.deepEqual(await removeFromPlans('external'), { activityId: 'external', planned: false });
  assert.deepEqual(calls.map(({ path, method, body }) => [path, method, body]), [
    ['/api/activities/external/saved/me', 'PUT', undefined],
    ['/api/activities/external/saved/me', 'DELETE', undefined],
  ]);
  assert.ok(calls.every(({ headers }) => headers.Authorization === 'tma signed-test-data'));
});

test('ошибка сохранения сохраняет статус и код HTTP', async t => {
  t.mock.method(globalThis, 'fetch', async () =>
    Response.json({ code: 'AUTH_REQUIRED', message: 'Откройте Mini App в Telegram' }, { status: 401 }));
  await assert.rejects(addToPlans('external'), { status: 401, code: 'AUTH_REQUIRED' });
});

test('поиск передаёт q, category и scope', async t => {
  const fetch = t.mock.method(globalThis, 'fetch', async () => Response.json({ sections: [] }));
  await getCatalog({ query: 'Go & SQL', category: 'course', scope: 'misis' });
  const [path] = fetch.mock.calls[0].arguments;
  const params = new URL(path, 'http://localhost').searchParams;
  assert.deepEqual(Object.fromEntries(params), { q: 'Go & SQL', category: 'course', scope: 'misis' });
});

test('календарь передаёт диапазон и Telegram initData, сохраняя ответ API', async t => {
  const previousTelegram = globalThis.Telegram;
  t.after(() => { globalThis.Telegram = previousTelegram; });
  globalThis.Telegram = { WebApp: { initData: 'signed-test-data' } };

  const payload = { items: [], deadlines: [], next: null };
  const fetch = t.mock.method(globalThis, 'fetch', async () => Response.json(payload));
  assert.deepEqual(await getCalendar({ from: '2026-12-11', to: '2026-12-17' }), payload);
  const [path, options] = fetch.mock.calls[0].arguments;
  assert.equal(path, '/api/me/calendar?from=2026-12-11&to=2026-12-17');
  assert.equal(options.method, 'GET');
  assert.equal(options.body, undefined);
  assert.equal(options.headers.Authorization, 'tma signed-test-data');
});

test('московская полночь завершает событие в предыдущем дне', () => {
  assert.equal(lastEventDay('2026-12-11T21:00:00Z'), '2026-12-11');
  assert.equal(lastEventDay('2026-12-12T00:00:00+03:00'), '2026-12-11');
  assert.equal(lastEventDay('2026-12-11T21:00:00.001Z'), '2026-12-12');
  assert.equal(lastEventDay('2026-12-11T21:00:00.000001Z'), '2026-12-12');
});

test('сетка из шести недель разбивается на допустимые диапазоны без дублей', async t => {
  const first = { id: 'first' };
  const overlap = { id: 'overlap' };
  const last = { id: 'last' };
  const next = { id: 'upcoming' };
  const fetch = t.mock.method(globalThis, 'fetch', async path => Response.json(path.includes('from=2026-11-30')
    ? { items: [first, overlap], deadlines: [{ id: 'due1' }], next }
    : { items: [overlap, last], deadlines: [{ id: 'due2' }], next }));
  const calendar = await getCalendarWindow({ from: '2026-11-30', to: '2027-01-10' });
  assert.deepEqual(fetch.mock.calls.map(({ arguments: [path] }) => path), [
    '/api/me/calendar?from=2026-11-30&to=2026-12-30',
    '/api/me/calendar?from=2026-12-31&to=2027-01-10',
  ]);
  assert.deepEqual(calendar, { items: [first, overlap, last], deadlines: [{ id: 'due1' }, { id: 'due2' }], next });
});

test('главная и рекомендации используют серверные маршруты и команды скрытия и возврата', async t => {
  const previousTelegram = globalThis.Telegram;
  t.after(() => { globalThis.Telegram = previousTelegram; });
  globalThis.Telegram = { WebApp: { initData: 'signed-test-data' } };
  const home = { upcoming: null, recommendations: [] };
  const fetch = t.mock.method(globalThis, 'fetch', async (path, { method }) => {
    if (path === '/api/home') return Response.json(home);
    return Response.json(method === 'GET' ? [] : { ok: true });
  });
  assert.deepEqual(await getHome(), home);
  assert.deepEqual(await getRecommendations(), []);
  await sendRecommendationFeedback('id/one', 'not_interested');
  await sendRecommendationFeedback('id/one', 'undo');
  assert.deepEqual(fetch.mock.calls.map(({ arguments: [path, options] }) => [path, options.method, options.body]), [
    ['/api/home', 'GET', undefined],
    ['/api/me/recommendations?limit=6', 'GET', undefined],
    ['/api/me/recommendations/id%2Fone/feedback', 'POST', '{"action":"not_interested"}'],
    ['/api/me/recommendations/id%2Fone/feedback', 'POST', '{"action":"undo"}'],
  ]);
  assert.ok(fetch.mock.calls.every(({ arguments: [, options] }) => options.headers.Authorization === 'tma signed-test-data'));
});

test('HTTP-справочник институтов загружается с сервера', async t => {
  const institutes = [{ id: 'ikn', short: 'ИКН', title: 'Институт компьютерных наук' }];
  const fetch = t.mock.method(globalThis, 'fetch', async () => Response.json(institutes));
  const previousLocation = globalThis.location;
  t.after(() => { globalThis.location = previousLocation; });
  globalThis.location = { search: '?api=http' };
  const api = await import('./index.js');
  assert.equal(api.listInstitutes, listInstitutes);
  assert.deepEqual(await api.listInstitutes(), institutes);
  assert.equal(fetch.mock.calls[0].arguments[0], '/api/institutes');
  assert.equal(fetch.mock.calls[0].arguments[1].method, 'GET');
});

test('онбординг и профиль передают шаг, пропуск и данные об учёбе', async t => {
  const fetch = t.mock.method(globalThis, 'fetch', async () => Response.json({ onboardingStep: 'done' }));
  await advanceOnboarding(['Go']);
  await completeOnboarding({ interests: ['Go'], fromMisis: true, institute: 'ikn', group: 'БИВТ-25-15' });
  await skipOnboarding();
  await updateEducation({ fromMisis: true, institute: '', group: '' });
  await updateEducation({ fromMisis: false, university: 'МФТИ' });
  assert.deepEqual(fetch.mock.calls.map(({ arguments: [path, options] }) => [path, options.method, JSON.parse(options.body)]), [
    ['/api/me/onboarding/step', 'PUT', { step: 'interests', interests: ['Go'] }],
    ['/api/me/onboarding', 'PUT', { interests: ['Go'], fromMisis: true, institute: 'ikn', group: 'БИВТ-25-15' }],
    ['/api/me/onboarding', 'PUT', { skip: true }],
    ['/api/me/education', 'PUT', { fromMisis: true, institute: '', group: '' }],
    ['/api/me/education', 'PUT', { fromMisis: false, university: 'МФТИ' }],
  ]);
  assert.ok(fetch.mock.calls.every(({ arguments: [, options] }) => options.headers['Content-Type'] === 'application/json'));
});

test('ошибка онбординга допускает повтор с тем же выбором', async t => {
  const fetch = t.mock.method(globalThis, 'fetch', async () => {
    if (fetch.mock.callCount() === 0) throw new TypeError('Network error');
    return Response.json({ onboarded: true, interests: ['Go'] });
  });
  const input = { interests: ['Go'], fromMisis: true, institute: 'ikn', group: 'БИВТ-25-15' };
  await assert.rejects(completeOnboarding(input), { code: 'UNAVAILABLE' });
  assert.deepEqual(await completeOnboarding(input), { onboarded: true, interests: ['Go'] });
  assert.equal(fetch.mock.calls[0].arguments[1].body, fetch.mock.calls[1].arguments[1].body);
});

test('статистика запрашивает период и возвращает ответ API без изменений', async t => {
  const payload = { period: 'month', registrations: 1, courses: 0, saves: 2, byTopic: [], byKind: [], isDemo: false };
  const fetch = t.mock.method(globalThis, 'fetch', async () => Response.json(payload));
  assert.deepEqual(await getStats({ period: 'month' }), payload);
  assert.deepEqual(await getStats(), payload);
  assert.deepEqual(fetch.mock.calls.map(call => call.arguments[0]), ['/api/me/stats?period=month', '/api/me/stats?period=semester']);
});

test('уведомления читают и меняют настройку через /api/me/notifications', async t => {
  const payload = { enabled: true, available: true, recent: [] };
  const fetch = t.mock.method(globalThis, 'fetch', async () => Response.json(payload));
  assert.deepEqual(await getNotificationSettings(), payload);
  assert.deepEqual(await setNotifications(true), payload);
  const calls = fetch.mock.calls.map(({ arguments: [path, options] }) => [path, options.method, options.body]);
  assert.deepEqual(calls, [
    ['/api/me/notifications', 'GET', undefined],
    ['/api/me/notifications', 'PUT', '{"enabled":true}'],
  ]);
});
