import assert from 'node:assert/strict';
import test from 'node:test';
import { addToPlans, getCalendar, getCatalog, removeFromPlans } from './http-api.js';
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
