import assert from 'node:assert/strict';
import test from 'node:test';
import { addToPlans, getCatalog, removeFromPlans } from './http-api.js';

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
