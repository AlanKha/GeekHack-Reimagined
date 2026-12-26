import 'server-only';
import { headers } from 'next/headers';
import { cache } from 'react';
import { CLIENT_IP_HEADER } from '@/lib/client-ip';
import { env } from '@/lib/env';
import type {
  ApiErrorBody,
  Category,
  PostPage,
  SearchPage,
  Stats,
  Thread,
  ThreadPage,
  ThreadSort,
  User,
} from './types';

export const PER_PAGE = 20;
const TIMEOUT_MS = 8_000;

export type ApiFailure = Omit<ApiErrorBody, 'code'> & {
  /** `unreachable` means there was no usable answer: refused, timed out, or not JSON. */
  code: ApiErrorBody['code'] | 'unreachable';
  status: number;
  retryAfter?: number;
};

export type ApiResult<T> = { ok: true; data: T } | { ok: false; error: ApiFailure };

/** Cache tags. Every write in app/actions.ts expires the ones it touches. */
export const tags = {
  categories: 'categories',
  threads: 'threads',
  stats: 'stats',
  posts: 'posts',
  thread: (id: number | string) => `thread:${id}`,
  user: (username: string) => `user:${username.toLowerCase()}`,
};

async function request<T>(path: string, init: RequestInit): Promise<ApiResult<T>> {
  let response: Response;
  try {
    response = await fetch(`${env.apiUrl}${path}`, {
      ...init,
      signal: AbortSignal.timeout(TIMEOUT_MS),
    });
  } catch {
    return {
      ok: false,
      error: { code: 'unreachable', status: 0, message: 'The forum server is not answering.' },
    };
  }

  if (response.status === 204) return { ok: true, data: undefined as T };

  const body: unknown = await response.json().catch(() => null);
  if (response.ok && body !== null) return { ok: true, data: body as T };

  const error = (body as { error?: ApiErrorBody } | null)?.error;
  const retryAfter = Number.parseInt(response.headers.get('retry-after') ?? '', 10);
  return {
    ok: false,
    error: {
      code: error?.code ?? (response.status === 429 ? 'rate_limited' : 'unreachable'),
      message: error?.message ?? 'The forum server gave an answer we could not read.',
      fields: error?.fields,
      status: response.status,
      ...(retryAfter > 0 && { retryAfter }),
    },
  };
}

/**
 * Public, cached, and the same for everybody. `null` when the API says 404; throws on an outage.
 * The secret without a client IP says "rendering for everyone", which no single visitor is
 * rate-limited for.
 */
async function read<T>(path: string, cacheTags: string[], revalidate = 60): Promise<T | null> {
  const result = await request<T>(path, {
    headers: env.proxySecret ? { 'X-Proxy-Secret': env.proxySecret } : {},
    next: { tags: cacheTags, revalidate },
  });
  if (result.ok) return result.data;
  if (result.error.status === 404 || result.error.status === 400) return null;
  throw new Error(`API ${path}: ${result.error.status} ${result.error.message}`);
}

/** On behalf of one visitor and never cached. */
export async function callAs<T>(
  method: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE',
  path: string,
  { token, body }: { token?: string; body?: unknown } = {},
): Promise<ApiResult<T>> {
  const incoming = await headers();
  const outgoing = new Headers({ Accept: 'application/json' });
  if (token) outgoing.set('Authorization', `Bearer ${token}`);
  if (body !== undefined) outgoing.set('Content-Type', 'application/json');
  const ip = incoming.get(CLIENT_IP_HEADER);
  if (ip && env.proxySecret) {
    outgoing.set('X-Client-IP', ip);
    outgoing.set('X-Proxy-Secret', env.proxySecret);
  }
  return request<T>(path, {
    method,
    headers: outgoing,
    body: body === undefined ? undefined : JSON.stringify(body),
    cache: 'no-store',
  });
}

const segment = encodeURIComponent;

export const getCategories = cache(async () => {
  const result = await read<{ data: readonly Category[] }>(
    '/api/categories',
    [tags.categories],
    60,
  );
  return result?.data ?? [];
});

export const getThreads = cache(
  (page: number, sort: ThreadSort = 'active', category?: string, perPage = PER_PAGE) => {
    const query = new URLSearchParams({ sort, page: `${page}`, per_page: `${perPage}` });
    if (category) query.set('category', category);
    return read<ThreadPage>(`/api/threads?${query}`, [tags.threads]);
  },
);

export const getThread = cache((id: string) =>
  read<Thread>(`/api/threads/${segment(id)}`, [tags.thread(id)], 300),
);

export const getPosts = cache((id: string, page: number) =>
  read<PostPage>(
    `/api/threads/${segment(id)}/posts?page=${page}&per_page=${PER_PAGE}`,
    [tags.thread(id), tags.posts],
    300,
  ),
);

export const getUser = cache((username: string) =>
  read<User>(`/api/users/${segment(username)}`, [tags.user(username)]),
);

export const getUserThreads = cache((username: string, page: number) =>
  read<ThreadPage>(`/api/users/${segment(username)}/threads?page=${page}&per_page=${PER_PAGE}`, [
    tags.user(username),
    tags.threads,
  ]),
);

export const getStats = cache(() => read<Stats>('/api/stats', [tags.stats], 300));

export function search(q: string, page: number, category?: string) {
  const query = new URLSearchParams({ q, page: `${page}`, per_page: `${PER_PAGE}` });
  if (category) query.set('category', category);
  return callAs<SearchPage>('GET', `/api/search?${query}`);
}
