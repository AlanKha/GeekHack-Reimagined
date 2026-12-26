import 'server-only';
import { cookies } from 'next/headers';
import { env } from './env';
import type { Session } from './api/types';

const SESSION = 'gh_session';

/**
 * The username, readable by scripts. It decides what the cached header looks like before the
 * session is confirmed and grants nothing: the API only trusts the HttpOnly session token.
 */
const VIEWER_HINT = 'gh_viewer';

const base = () => ({ path: '/', sameSite: 'lax' as const, secure: env.isHttps });

export async function getToken(): Promise<string | undefined> {
  return (await cookies()).get(SESSION)?.value || undefined;
}

export async function startSession(session: Session): Promise<void> {
  const jar = await cookies();
  const expires = new Date(session.expires_at);
  jar.set(SESSION, session.token, { ...base(), httpOnly: true, expires });
  jar.set(VIEWER_HINT, session.user.username, { ...base(), expires });
}

export async function endSession(): Promise<void> {
  const jar = await cookies();
  jar.set(SESSION, '', { ...base(), httpOnly: true, maxAge: 0 });
  jar.set(VIEWER_HINT, '', { ...base(), maxAge: 0 });
}
