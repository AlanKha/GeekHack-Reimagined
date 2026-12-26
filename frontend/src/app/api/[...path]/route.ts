import type { NextRequest } from 'next/server';
import { callAs } from '@/lib/api/server';
import { matchProxy } from '@/lib/proxy-allowlist';
import { endSession, getToken } from '@/lib/session';

const failure = (status: number, code: string, message: string) =>
  Response.json({ error: { code, message } }, { status });

async function handle(request: NextRequest, context: { params: Promise<{ path: string[] }> }) {
  const { path } = await context.params;
  const target = matchProxy(request.method, path);
  if (!target) return failure(404, 'not_found', 'There is nothing here.');

  const site = request.headers.get('sec-fetch-site');
  if (site && site !== 'same-origin') {
    return failure(403, 'forbidden', 'Only this site may call this address.');
  }

  const token = target.auth ? await getToken() : undefined;
  if (target.auth && !token) {
    await endSession();
    return failure(401, 'unauthenticated', 'You are not logged in.');
  }

  const result = await callAs<unknown>(request.method as 'GET' | 'POST', target.path, { token });
  if (!result.ok) {
    if (result.error.status === 401) await endSession();
    return failure(result.error.status || 502, result.error.code, result.error.message);
  }
  const init = { headers: { 'Cache-Control': 'private, no-store' } };
  return result.data === undefined
    ? new Response(null, { ...init, status: 204 })
    : Response.json(result.data, init);
}

export { handle as GET, handle as POST };
