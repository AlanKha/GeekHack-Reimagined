import { expect, it } from 'vitest';
import { matchProxy } from './proxy-allowlist';

it('passes on the four calls the browser needs', () => {
  expect(matchProxy('GET', ['me'])).toEqual({ path: '/api/me', auth: true });
  expect(matchProxy('GET', ['threads', '7', 'my-reactions'])?.auth).toBe(true);
  expect(matchProxy('GET', ['posts', '7'])?.path).toBe('/api/posts/7');
  expect(matchProxy('POST', ['threads', '7', 'view'])?.path).toBe('/api/threads/7/view');
});

it.each([
  ['PATCH', ['me']],
  ['POST', ['me']],
  ['POST', ['auth', 'login']],
  ['GET', ['moderation', 'log']],
  ['GET', ['threads', '7', 'view']],
  ['DELETE', ['posts', '7']],
  ['GET', ['posts', '..', 'me']],
  ['GET', ['posts/7/../../metrics']],
  ['GET', ['posts', '7?x=1']],
  ['GET', ['posts', '-1']],
  ['GET', ['me', '']],
  ['GET', []],
])('refuses %s %j', (method, segments) => expect(matchProxy(method, segments)).toBeNull());
