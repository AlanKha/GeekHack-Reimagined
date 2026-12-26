import { KEYSETS } from './keysets';

export type Keycap = { legend: string; keyset: (typeof KEYSETS)[number] };

/** The same username always gets the same cap. Usernames are unique whatever their case. */
export function keycapFor(username: string): Keycap {
  const words = username
    .replace(/([a-z\d])([A-Z])/g, '$1 $2')
    .split(/[^A-Za-z\d]+/)
    .filter(Boolean);
  const [first = '?', second] = words;
  const legend = second
    ? `${first.charAt(0)}${second.charAt(0)}`.toUpperCase()
    : `${first.charAt(0).toUpperCase()}${first.charAt(1).toLowerCase()}`;

  // FNV-1a: tiny, stable across servers, and spreads similar names apart.
  let hash = 0x811c9dc5;
  for (const char of username.toLowerCase()) {
    hash = Math.imul(hash ^ (char.codePointAt(0) ?? 0), 0x01000193) >>> 0;
  }
  return { legend, keyset: KEYSETS[((hash ^ (hash >>> 15)) >>> 0) % KEYSETS.length]! };
}
