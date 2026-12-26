import { redirect } from 'next/navigation';
import type { NextRequest } from 'next/server';
import { callAs } from '@/lib/api/server';
import { safeRedirect } from '@/lib/redirect';
import { endSession, getToken } from '@/lib/session';

/** Asks the API again before clearing anything, so linking here cannot log somebody out. */
export async function GET(request: NextRequest) {
  const next = safeRedirect(request.nextUrl.searchParams.get('next'));
  const token = await getToken();
  if (token) {
    const me = await callAs('GET', '/api/me', { token });
    if (me.ok) redirect(next);
    if (me.error.status === 401) await endSession();
  }
  redirect(`/login?expired=1&next=${encodeURIComponent(next)}`);
}
