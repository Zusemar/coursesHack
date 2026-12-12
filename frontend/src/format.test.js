import test from 'node:test';
import assert from 'node:assert/strict';
import { calendarDate, internshipTerm } from './format.js';

test('Стажировки показывают только сроки программы', () => {
  assert.equal(internshipTerm({ deadline: null, expiresAt: '2026-12-26T10:00:00Z' }), 'Срок подачи не указан');
  assert.equal(internshipTerm({ startsOn: '2027-02-01' }), 'Старт 1 февр');
  assert.equal(internshipTerm({ deadlineOn: '2026-12-31', startsOn: '2027-02-01' }), 'Заявки до 31 дек');
  assert.equal(internshipTerm({ deadline: '2026-12-30T22:00:00Z' }), 'Заявки до 31 дек');
  assert.match(calendarDate('2027-01-31'), /^31 января 2027/);
});
