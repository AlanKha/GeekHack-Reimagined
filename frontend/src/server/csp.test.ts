import { expect, it } from 'vitest';
import { THEME_SCRIPT } from '@/lib/theme-script';
import { contentSecurityPolicy, inspectInlineScripts } from './csp';

const page = (...scripts: string[]) => scripts.map((body) => `<script>${body}</script>`).join('');

it('allows the theme script and Next payloads that are pure data', () => {
  const { hashes, blocked } = inspectInlineScripts(
    page(
      THEME_SCRIPT,
      '(self.__next_f=self.__next_f||[]).push([0])',
      'self.__next_f.push([1,"1:\\"$Sreact.fragment\\"\\n"])',
      '(globalThis["TURBOPACK"] || (globalThis["TURBOPACK"] = [])).push({"runtimeModuleIds":[1]});',
    ),
  );
  expect(blocked).toEqual([]);
  expect(hashes).toHaveLength(4);
  expect(contentSecurityPolicy(hashes, true)).not.toContain('unsafe');
});

it.each([
  'alert(1)',
  'self.__next_f.push([1,""]);alert(1)',
  'self.__next_f.push(alert(1))',
  'self.__next_f.push([1,""],alert(1))',
  `${THEME_SCRIPT};alert(1)`,
])('leaves %s blocked', (body) => {
  expect(inspectInlineScripts(page(body))).toEqual({ hashes: [], blocked: [body] });
});
