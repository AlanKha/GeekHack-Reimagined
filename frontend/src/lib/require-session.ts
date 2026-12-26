import 'server-only';
import { redirect } from 'next/navigation';
import { callAs, type ApiResult } from './api/server';
import { getToken } from './session';

/** For pages that only make sense logged in. Returns the token or leaves for the log in page. */
export async function requireToken(here: string): Promise<string> {
  const token = await getToken();
  if (!token) redirect(`/login?next=${encodeURIComponent(here)}`);
  return token;
}

/** Pages cannot change cookies, so an expired session is cleared by a route handler. */
export async function getAs<T>(token: string, path: string, here: string): Promise<ApiResult<T>> {
  const result = await callAs<T>('GET', path, { token });
  if (!result.ok && result.error.status === 401) {
    redirect(`/session/expired?next=${encodeURIComponent(here)}`);
  }
  return result;
}
