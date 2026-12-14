import assert from 'node:assert/strict';
import test from 'node:test';
import { completeOnboarding, getMe, updateEducation, GROUP_PATTERN } from './mock-api.js';

test('группа с буквами сохраняется при первом входе и в профиле', async () => {
  const user = await completeOnboarding({ fromMisis: true, group: 'БПМ-23-РК-1' });
  assert.equal(user.group, 'БПМ-23-РК-1');
  await updateEducation({ fromMisis: true, group: ' бпм 23_рк–2 ' });
  assert.equal((await getMe()).group, 'БПМ-23-РК-2');
});

test('последний номер группы обязателен и содержит до трёх цифр', () => {
  for (const group of ['МПМ-26-1', 'БИВТ-25-4-8', 'БПМ-23-РК-123']) assert.match(group, GROUP_PATTERN);
  for (const group of ['БПМ-23-РК', 'БПМ-23-РК-1000', 'БПМ-23-РК-1-2']) assert.doesNotMatch(group, GROUP_PATTERN);
});
