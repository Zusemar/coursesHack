import test from 'node:test';
import assert from 'node:assert/strict';
import { checkinOptions, parseCheckinQR } from './checkin.js';
import * as mock from './api/mock-api.js';

test('ручной выбор исключает планы, внешние и уже посещённые занятия', () => {
  const item = { id: 'first', mine: true, external: false, status: 'registered' };
  const second = { ...item, id: 'second' };
  assert.deepEqual(checkinOptions([item, { ...item, status: 'planned' }, { ...item, external: true },
    { ...item, status: 'attended' }, { ...item, mine: false }, second]), [item, second]);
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
  assert.deepEqual(calls, [
    ['/api/checkins', 'POST', JSON.stringify(manual)],
    ['/api/checkins', 'POST', JSON.stringify(manual)],
    ['/api/me/attendances', 'GET', undefined],
  ]);
  await assert.rejects(api.checkIn({ ...manual, code: '111111' }), { code: 'WRONG_CODE', status: 409 });
  for (const value of ['itam-checkin:x:1234', 'itam-checkin:x:123456:extra', 'wrong:x:123456', 'itam-checkin:../x:123456']) {
    assert.equal(parseCheckinQR(value), null);
  }
});

test('демо проверяет шесть цифр и не дублирует посещение урока курса', async () => {
  const payload = { sessionId: 'frontend-start-4', code: mock.getDemoCheckinCode('frontend-start') };
  assert.match(payload.code, /^\d{6}$/);
  const visit = await mock.checkIn(payload);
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
