import { KEYSETS } from './keysets';
import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { applyReaction } from '@/client/reactions';
import { keycapFor } from './avatar';
import { explain } from './form-state';
import { serializeJsonLd } from './json-ld';
import { pageItems, parsePage, postHref } from './pagination';
import { quotePost } from './quote';
import { shortTime } from './time';

describe('keycap avatars', () => {
  it('gives a username the same cap every time, on every server', () => {
    // Fixed values on purpose: changing the hash would repaint everybody's avatar.
    expect(['demo', 'switchmod', 'topre_fan'].map((n) => keycapFor(n).keyset.id)).toEqual([
      'hyperfuse',
      'serika',
      'metropolis',
    ]);
    expect(keycapFor('demo').keyset).toBe(keycapFor('DEMO').keyset);
    expect(
      ['topre_fan', 'BeigeBoxer', 'demo', '40percent', '___'].map((n) => keycapFor(n).legend),
    ).toEqual(['TF', 'BB', 'De', '40', '?']);
  });

  it('spreads names over every keyset', () => {
    const used = new Set(Array.from({ length: 500 }, (_, i) => keycapFor(`user${i}`).keyset.id));
    expect(used.size).toBe(KEYSETS.length);
  });
});

describe('pagination', () => {
  it('shows the ends, the neighbours and gaps of two or more', () => {
    expect(pageItems(1, 1)).toEqual([1]);
    expect(pageItems(1, 9)).toEqual([1, 2, 'gap', 9]);
    expect(pageItems(4, 9)).toEqual([1, 2, 3, 4, 5, 'gap', 9]);
    expect(pageItems(5, 9)).toEqual([1, 'gap', 4, 5, 6, 'gap', 9]);
    expect(pageItems(9, 9)).toEqual([1, 'gap', 8, 9]);
  });

  it('links a post to the page it is on', () => {
    expect(postHref(7, 20)).toBe('/t/7#post-20');
    expect(postHref(7, 21)).toBe('/t/7?page=2#post-21');
  });

  it('accepts only positive whole page numbers', () => {
    expect(parsePage(undefined)).toBe(1);
    expect(parsePage('12')).toBe(12);
    for (const bad of ['0', '-1', '1.5', '1e3', 'x', '', ['1', '2']])
      expect(parsePage(bad)).toBeNull();
  });
});

it('replaces, removes and adds a reaction without counting anybody twice', () => {
  const counts = { like: 1, love: 0, laugh: 0, thock: 4 };
  const liked = applyReaction({ counts, mine: 'thock' }, 'like');
  expect(liked).toEqual({ counts: { like: 2, love: 0, laugh: 0, thock: 3 }, mine: 'like' });
  expect(applyReaction(liked, null).counts).toEqual({ like: 1, love: 0, laugh: 0, thock: 3 });
});

it('tells people how long to wait and keeps what they typed', () => {
  const state = explain(
    { code: 'rate_limited', status: 429, message: '', retryAfter: 42 },
    { content: 'hi' },
  );
  expect(state.message).toContain('42 seconds');
  expect(state.values).toEqual({ content: 'hi' });
});

it('cannot be broken out of a script element', () => {
  const json = serializeJsonLd({ title: '</script><script>alert(1)</script>' });
  expect(json).not.toContain('<');
  expect(JSON.parse(json)).toEqual({ title: '</script><script>alert(1)</script>' });
});

it('quotes a post without the quotes inside it', () => {
  const quote = quotePost({
    content: '> old\n\nnew\nlines',
    author: 'a_b',
    threadId: 7,
    number: 21,
  });
  expect(quote).toBe('> **a\\_b** in [#21](/t/7?page=2#post-21):\n>\n> new\n> lines\n\n');
});

it('shortens times', () => {
  const now = Date.parse('2026-06-15T12:00:00Z');
  const at = (iso: string) => shortTime(iso, now);
  expect(at('2026-06-15T11:59:30Z')).toBe('now');
  expect(at('2026-06-15T10:00:00Z')).toBe('2h');
  expect(at('2026-06-12T10:00:00Z')).toBe('3d');
  expect(at('2026-03-14T10:00:00Z')).toBe('14 Mar');
  expect(at('2024-03-14T10:00:00Z')).toBe('Mar 2024');
});

it('has colours for every keyset', () => {
  const css = readFileSync(new URL('../styles/keysets.css', import.meta.url), 'utf8');
  for (const { id } of KEYSETS) {
    expect(css).toContain(`.ks-${id},`);
    expect(css).toContain(`:root[data-keyset='${id}'] .ks-pick`);
  }
});
