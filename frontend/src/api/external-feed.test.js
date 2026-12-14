import test from 'node:test';
import assert from 'node:assert/strict';
import { createFeed } from './external-feed.js';

const event = {
  id: 'ext-abcdef', kind: 'meetup', type: 'event', external: true, isDemo: false,
  title: 'ParserUnique', eyebrow: 'Встреча', organizer: 'confcal', tags: [],
  externalUrl: 'https://example.org/meetup',
  session: { id: 'ext-abcdef-1', startsAt: '2099-12-02T10:00:00Z', endsAt: '2099-12-02T12:00:00Z' },
};
const catalog = items => Response.json({ sections: [{ items }] });

test('один публичный запрос на параллельные чтения, без дублей и серверных демо', async t => {
  let now = 0;
  let snapshot;
  const request = t.mock.method(globalThis, 'fetch', async () => catalog([
    event, event, { ...event, id: 'ext-demo', isDemo: true },
    { ...event, id: 'manual' }, { ...event, id: 'ext-private', external: false },
    { ...event, id: 'ext-invalid', externalUrl: 'javascript:void(0)' },
  ]));
  const refresh = createFeed(items => { snapshot = items; }, () => now);
  assert.deepEqual(await Promise.all([refresh(), refresh()]), [false, false]);
  assert.deepEqual(snapshot, [event]);
  now += 299_999;
  await refresh();
  assert.equal(request.mock.callCount(), 1);
  const [url, options] = request.mock.calls[0].arguments;
  assert.equal(url, '/api/catalog?scope=external');
  assert.equal(options.credentials, 'omit');
  assert.equal(new Headers(options.headers).has('authorization'), false);
  now++;
  request.mock.mockImplementation(async () => catalog([]));
  await refresh();
  assert.deepEqual(snapshot, []);
});

test('после ошибки сохраняется последняя выдача, повтор через 15 секунд', async t => {
  let now = 0;
  let snapshot = [];
  const request = t.mock.method(globalThis, 'fetch', async () => new Response(null, { status: 503 }));
  const refresh = createFeed(items => { snapshot = items; }, () => now);
  assert.equal(await refresh(), true);
  assert.deepEqual(snapshot, []);
  request.mock.mockImplementation(async () => catalog([event]));
  now += 14_999;
  assert.equal(await refresh(), true);
  assert.equal(request.mock.callCount(), 1);
  now++;
  assert.equal(await refresh(), false);
  now += 300_000;
  request.mock.mockImplementation(async () => { throw new Error('offline'); });
  assert.equal(await refresh(), true);
  assert.deepEqual(snapshot, [event]);
});

test('смешанный режим сохраняет демо, добавляет поиск, карточку и локальный план', async t => {
  const request = t.mock.method(globalThis, 'fetch', async () => catalog([event]));
  const original = globalThis.location;
  t.after(() => {
    if (original === undefined) delete globalThis.location;
    else globalThis.location = original;
  });
  globalThis.location = { search: '' };
  const demo = await import('./index.js?demo');
  const before = await demo.getCatalog();
  assert.equal(request.mock.callCount(), 0);
  globalThis.location.search = '?api=http';
  const api = await import('./index.js?hybrid');
  t.after(() => api.replaceImportedActivities([]));
  assert.equal(api.isMock, true);
  assert.equal((await api.getActivity(event.id)).title, event.title);
  const after = await api.getCatalog();
  assert.deepEqual(after.counts, { ...before.counts, meetup: before.counts.meetup + 1 });
  const result = await api.getCatalog({ query: event.title, scope: 'external' });
  assert.deepEqual(result.sections.flatMap(section => section.items.map(item => item.id)), [event.id]);
  assert.equal((await api.getCatalog({ query: event.title, scope: 'misis' })).sections.length, 0);
  await api.addToPlans(event.id);
  assert.equal((await api.getActivity(event.id)).viewer.planned, true);
  const calendar = await api.getCalendarWindow({ from: '2099-12-01', to: '2099-12-03' });
  assert.ok(calendar.items.some(item => item.activityId === event.id && item.mine && item.status === 'planned'));
  await api.removeFromPlans(event.id);
  assert.equal(request.mock.callCount(), 1);
});

test('в Telegram гибридный режим подтверждает профиль один раз и отправляет только действия с импортом', async t => {
  const { location, Telegram } = globalThis;
  t.after(() => {
    if (location === undefined) delete globalThis.location;
    else globalThis.location = location;
    if (Telegram === undefined) delete globalThis.Telegram;
    else globalThis.Telegram = Telegram;
  });
  globalThis.location = { search: '?api=http' };
  globalThis.Telegram = { WebApp: { initData: 'fixture' } };
  const requests = [];
  t.mock.method(globalThis, 'fetch', async (url, opts) => {
    requests.push([url, opts.headers.Authorization]);
    return Response.json({});
  });
  const api = await import('./index.js?signals');
  await api.createSignalTracker(false).record('activity', event.id, 'view');
  const tracker = api.createSignalTracker(true);
  tracker.start();
  await tracker.record('app','catalog','open');
  await tracker.record('course', 'demo', 'view');
  await tracker.record('activity', 'mock', 'outbound');
  for (const action of ['impression', 'view', 'save', 'outbound']) await tracker.record('activity', event.id, action);
  assert.deepEqual(requests, ['/api/me', '/api/me/analytics/app/catalog/open', ...['impression', 'view', 'save', 'outbound'].map(action =>
    '/api/me/analytics/activity/' + event.id + '/' + action)].map(url => [url, 'tma fixture']));
});
