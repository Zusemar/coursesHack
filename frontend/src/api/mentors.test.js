import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import test from 'node:test';
import { education } from './mock-education.js';

test('профили ITAM совпадают с API и используют локальные фотографии', async () => {
  const directory = new URL('../../../backend/internal/httpapi/mentors.json', import.meta.url);
  const { mentors, program } = JSON.parse(await readFile(directory, 'utf8'));
  assert.deepEqual(education.mentorProgram, program);
  assert.deepEqual(education.mentors, mentors);
  assert.equal(new Set(mentors.map(m => m.id)).size, 35);
  for (const mentor of mentors) {
    assert.equal(mentor.photo, `./assets/mentors/${mentor.id}.webp`);
    const bytes = await readFile(new URL(`../../${mentor.photo}`, import.meta.url));
    assert.equal(bytes.toString('ascii', 8, 12), 'WEBP');
    assert.ok(mentor.links.every(link => link.url.startsWith('https://')));
    assert.doesNotMatch(mentor.about, /(?:прикрепить|оформить) ссылку/);
  }
});
