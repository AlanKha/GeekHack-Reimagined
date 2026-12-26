import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { KEYSETS } from './keysets';

const css = readFileSync(new URL('../styles/keysets.css', import.meta.url), 'utf8');

function colours(id: string): Record<string, string> {
  const rule = [...css.matchAll(/([^{}]+)\{([^}]*)\}/g)].find(([, selector = '']) =>
    selector.split(',').some((part) => part.trim().endsWith(`.ks-${id}`)),
  );
  return Object.fromEntries(
    [...(rule?.[2] ?? '').matchAll(/--([\w-]+):\s*(#[0-9a-f]{6})/g)].map((m) => [m[1], m[2]]),
  );
}

function channel(hex: string, at: number): number {
  const c = parseInt(hex.slice(at, at + 2), 16) / 255;
  return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
}

function luminance(hex: string): number {
  return 0.2126 * channel(hex, 1) + 0.7152 * channel(hex, 3) + 0.0722 * channel(hex, 5);
}

// A colour missing from the CSS gives NaN, which fails the comparison below.
function contrast(a = '', b = ''): number {
  const [x, y] = [luminance(a), luminance(b)];
  return (Math.max(x, y) + 0.05) / (Math.min(x, y) + 0.05);
}

describe.each(KEYSETS.map((set) => set.id))('keyset %s', (id) => {
  const set = colours(id);

  // WCAG AA for body text. The picker lets a visitor put any set behind the home page heading.
  it.each([
    ['desk', 'on-desk'],
    ['face', 'ink'],
  ] as const)('%s and %s are readable together', (background, text) => {
    expect(contrast(set[background], set[text])).toBeGreaterThanOrEqual(4.5);
  });
});
