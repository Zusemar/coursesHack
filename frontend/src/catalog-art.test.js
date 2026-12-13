import test from 'node:test';
import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { clubLogoUrl, courseCover } from './catalog-art.js';
import { education } from './api/mock-education.js';
import { mockData } from './api/mock-data.js';

const asset = path => readFile(new URL(`../${path}`, import.meta.url));

test('в каталоге используются локальные обложки и логотипы', async () => {
  const courses = education.courses.filter(course => course.cover);
  assert.equal(courses.length, 11);
  for (const { id, cover } of courses) {
    assert.equal(courseCover(id), cover);
    assert.match(cover, /^\.\/assets\/catalog\/[a-z0-9-]+\.webp$/);
    assert.equal((await asset(cover)).toString('ascii', 8, 12), 'WEBP');
  }
  assert.equal(mockData.clubs.length, 7);
  for (const { id } of mockData.clubs) {
    const path = clubLogoUrl(id);
    assert.match(path, /^\.\/assets\/catalog\/[a-zA-Z]+\.svg$/);
    assert.match((await asset(path)).toString(), /<svg\b/);
  }
  assert.equal(clubLogoUrl('unknown'), '');
  assert.equal(courseCover('gamedesign'), '');
});
