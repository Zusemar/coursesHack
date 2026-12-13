import test from 'node:test';
import assert from 'node:assert/strict';
import { checkinOptions, parseCheckinQR } from './checkin.js';
import * as mock from './api/mock-api.js';

test('выбор учитывает окончание занятия, границу 14 суток и близость к текущему моменту', () => {
  const hour = 3600_000;
  const now = Date.parse('2026-12-13T12:00:00Z');
  const session = (id, start, end) => ({
    id, startsAt: new Date(now + start * hour).toISOString(), endsAt: new Date(now + end * hour).toISOString(),
  });
  const items = [
    session('far-future', 1000, 1002), session('old', -338, -337),
    session('boundary', -337, -336), session('recent', -4, -2),
    session('soon', 1, 2), session('current', -1, 1),
  ];
  assert.deepEqual(checkinOptions(items, now).map(item => item.id),
    ['current', 'soon', 'recent', 'boundary', 'far-future']);
  assert.ok(!checkinOptions(items, now + 1).some(item => item.id === 'boundary'));
});

test('сервер принимает QR второй сессии и ручной код с ведущими нулями через один маршрут', async t => {
  const old = globalThis.location;
  t.after(() => { globalThis.location = old; });
  globalThis.location = { search: '?api=server' };
  const api = await import('./api/index.js');
  const calls = [];
  t.mock.method(globalThis, 'fetch', async (path, { method, body }) => {
    calls.push([path, method, body]);
    if (method === 'GET') return Response.json([]);
    if (JSON.parse(body).code === '111111') return Response.json({ code: 'WRONG_CODE', message: 'Неверный код' }, { status: 409 });
    return Response.json({ activityId: 'event', sessionId: 'second' });
  });
  const manual = { sessionId: 'second', code: '001234' };
  await api.checkIn(parseCheckinQR('itam-checkin:second:001234'));
  await api.checkIn({ ...manual, userId: 99 });
  assert.deepEqual(await api.listAttendances(), []);
  assert.deepEqual(await api.listCheckinOptions(), []);
  assert.deepEqual(calls, [
    ['/api/checkins', 'POST', JSON.stringify(manual)],
    ['/api/checkins', 'POST', JSON.stringify(manual)],
    ['/api/me/attendances', 'GET', undefined],
    ['/api/me/checkin-options', 'GET', undefined],
  ]);
  await assert.rejects(api.checkIn({ ...manual, code: '111111' }), { code: 'WRONG_CODE', status: 409 });
  for (const value of ['itam-checkin:x:1234', 'itam-checkin:x:123456:extra', 'wrong:x:123456', 'itam-checkin:../x:123456']) {
    assert.equal(parseCheckinQR(value), null);
  }
});

test('демо проверяет шесть цифр и не дублирует посещение урока курса', async () => {
  const payload = { sessionId: 'frontend-start-4', code: mock.getDemoCheckinCode('frontend-start') };
  assert.match(payload.code, /^\d{6}$/);
  assert.ok((await mock.listCheckinOptions()).some(item => item.id === payload.sessionId));
  const visit = await mock.checkIn(payload);
  assert.ok(!(await mock.listCheckinOptions()).some(item => item.id === payload.sessionId));
  assert.deepEqual(await mock.checkIn(payload), visit);
  await assert.rejects(mock.checkIn({ ...payload, code: '1190' }), { code: 'WRONG_CODE' });
});

test('ответ сканера сохраняется при синхронном закрытии камеры', async t => {
  const previous = globalThis.Telegram;
  t.after(() => { globalThis.Telegram = previous; });
  const listeners = new Set();
  const qr = 'itam-checkin:lesson-4:000123';
  globalThis.Telegram = { WebApp: {
    initData: 'test', platform: 'android',
    onEvent: (_, fn) => listeners.add(fn),
    offEvent: (_, fn) => listeners.delete(fn),
    showScanQrPopup: (_, cb) => cb(qr),
    closeScanQrPopup: () => listeners.forEach(fn => fn()),
  } };
  const { canScanQr, scanQr } = await import('./telegram.js');
  assert.ok(canScanQr);
  assert.equal(await scanQr('QR'), qr);
  assert.equal(listeners.size, 0);
});
