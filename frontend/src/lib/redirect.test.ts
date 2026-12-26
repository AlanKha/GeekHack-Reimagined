import { expect, it } from 'vitest';
import { safeRedirect } from './redirect';

it.each(['/', '/t/5?page=2#post-23', '/c/switches?sort=new', '/new?category=builds'])(
  'allows %s',
  (path) => expect(safeRedirect(path)).toBe(path),
);

it.each([
  'https://evil.example',
  '//evil.example',
  '///evil.example',
  '/\\evil.example',
  '/\t/evil.example',
  '/\n/evil.example',
  '/./\\evil.example',
  '/..//evil.example',
  'javascript:alert(1)',
  'evil.example',
  '',
  ' /t/1',
  '/login?next=/login',
  '/api/me',
  null,
  ['/t/1'],
])('refuses %j', (value) => expect(safeRedirect(value)).toBe('/'));
