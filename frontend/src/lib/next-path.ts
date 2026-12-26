import 'server-only';
import { headers } from 'next/headers';
import { safeRedirect } from './redirect';

/** Where to go after logging in: `?next=`, or else the page on this site the visitor came from. */
export async function nextPath(next: unknown): Promise<string> {
  if (typeof next === 'string') return safeRedirect(next);
  const incoming = await headers();
  try {
    const from = new URL(incoming.get('referer') ?? '');
    if (from.host !== incoming.get('host')) return '/';
    return safeRedirect(from.pathname + from.search);
  } catch {
    return '/';
  }
}
