'use server';

import { revalidateTag, updateTag } from 'next/cache';
import { redirect } from 'next/navigation';
import { callAs, tags, type ApiFailure } from '@/lib/api/server';
import type { Me, Post, ReactionCounts, ReactionType, Session, Thread } from '@/lib/api/types';
import { explain, type FormState } from '@/lib/form-state';
import { renderMarkdown } from '@/lib/markdown';
import { postHref } from '@/lib/pagination';
import { safeRedirect } from '@/lib/redirect';
import { endSession, getToken, startSession } from '@/lib/session';

/*
 * Server Actions are public endpoints and TypeScript is not there at runtime, so arguments are
 * treated as untrusted. Permissions are the API's job: it checks the token on every call.
 */

const text = (form: FormData, name: string) => {
  const value = form.get(name);
  return typeof value === 'string' ? value : '';
};

const id = (value: unknown): number => {
  const number = Number(value);
  if (!Number.isSafeInteger(number) || number < 1) throw new Error('Invalid id');
  return number;
};

const SIGNED_OUT: ApiFailure = {
  code: 'unauthenticated',
  status: 401,
  message: 'You are not logged in.',
};

/** An authenticated call. Whatever the call was, a 401 also clears the dead session. */
async function call<T>(method: 'POST' | 'PUT' | 'PATCH' | 'DELETE', path: string, body?: unknown) {
  const token = await getToken();
  const result = token
    ? await callAs<T>(method, path, { token, body })
    : ({ ok: false, error: SIGNED_OUT } as const);
  if (!result.ok && result.error.status === 401) await endSession();
  return result;
}

const expire = (...names: string[]) => names.forEach((name) => updateTag(name));

/** New, removed or edited posts change every list, the category counts and the totals. */
const expireLists = () => expire(tags.threads, tags.categories, tags.stats);

// Accounts

async function openSession(
  path: string,
  body: Record<string, string>,
  next: string,
  values: Record<string, string>,
): Promise<FormState> {
  const result = await callAs<Session>('POST', path, { body });
  if (!result.ok) {
    const state = explain(result.error, values);
    // Here a 401 means a wrong password, not an ended session.
    return result.error.code === 'unauthenticated'
      ? { ...state, loggedOut: false, message: result.error.message }
      : state;
  }
  await startSession(result.data);
  if (path.endsWith('/register')) expire(tags.stats, tags.user(result.data.user.username));
  redirect(safeRedirect(next));
}

export async function logIn(_: FormState, form: FormData): Promise<FormState> {
  const email = text(form, 'email').trim();
  const body = { email, password: text(form, 'password') };
  return openSession('/api/auth/login', body, text(form, 'next'), { email });
}

export async function logInAsDemo(_: FormState, form: FormData): Promise<FormState> {
  const body = { email: 'demo@example.com', password: 'keyboard-demo' };
  return openSession('/api/auth/login', body, text(form, 'next'), {});
}

export async function register(_: FormState, form: FormData): Promise<FormState> {
  const values = { username: text(form, 'username').trim(), email: text(form, 'email').trim() };
  const body = { ...values, password: text(form, 'password') };
  return openSession('/api/auth/register', body, text(form, 'next'), values);
}

export async function logOut(): Promise<void> {
  const token = await getToken();
  if (token) await callAs('POST', '/api/auth/logout', { token });
  await endSession();
}

export async function saveSignature(_: FormState, form: FormData): Promise<FormState> {
  const signature = text(form, 'signature');
  const result = await call<Me>('PATCH', '/api/me', { signature });
  if (!result.ok) return explain(result.error, { signature });
  // The signature is printed under every post its owner ever wrote.
  expire(tags.user(result.data.username), tags.posts);
  return {
    status: 'ok',
    message: 'Signature saved.',
    values: { signature: result.data.signature },
  };
}

// Threads and posts

export async function createThread(_: FormState, form: FormData): Promise<FormState> {
  const values = {
    category: text(form, 'category'),
    title: text(form, 'title').trim(),
    content: text(form, 'content'),
  };
  const result = await call<Thread>('POST', '/api/threads', {
    category_slug: values.category,
    title: values.title,
    content: values.content,
  });
  if (!result.ok) {
    const state = explain(result.error, values);
    const category = state.fields?.category_slug;
    return category ? { ...state, fields: { ...state.fields, category } } : state;
  }
  expireLists();
  expire(tags.thread(result.data.id), tags.user(result.data.author.username));
  redirect(`/t/${result.data.id}`);
}

export async function reply(_: FormState, form: FormData): Promise<FormState> {
  const threadId = id(form.get('thread_id'));
  const content = text(form, 'content');
  const result = await call<Post>('POST', `/api/threads/${threadId}/posts`, { content });
  if (!result.ok) return explain(result.error, { content });
  expireLists();
  expire(tags.thread(threadId), tags.user(result.data.author.username));
  redirect(postHref(threadId, result.data.post_number));
}

export async function editPost(_: FormState, form: FormData): Promise<FormState> {
  const content = text(form, 'content');
  const result = await call<Post>('PATCH', `/api/posts/${id(form.get('post_id'))}`, { content });
  if (!result.ok) return explain(result.error, { content });
  expire(tags.thread(result.data.thread_id));
  // The opening post is where a thread's excerpt comes from.
  if (result.data.post_number === 1) expire(tags.threads);
  return { status: 'ok' };
}

export async function deletePost(
  postId: number,
  threadId: number,
  author: string,
): Promise<FormState> {
  const result = await call('DELETE', `/api/posts/${id(postId)}`);
  if (!result.ok) return explain(result.error);
  expireLists();
  expire(tags.thread(id(threadId)), tags.user(String(author)));
  return { status: 'ok' };
}

export async function updateThread(
  threadId: number,
  change: { title?: string; locked?: boolean; pinned?: boolean },
): Promise<FormState> {
  const { title, locked, pinned } = change;
  const result = await call<Thread>('PATCH', `/api/threads/${id(threadId)}`, {
    title,
    locked,
    pinned,
  });
  if (!result.ok) return explain(result.error);
  expire(tags.thread(result.data.id), tags.threads, tags.categories);
  return { status: 'ok' };
}

export async function deleteThread(threadId: number, category: string): Promise<FormState> {
  const result = await call('DELETE', `/api/threads/${id(threadId)}`);
  if (!result.ok) return explain(result.error);
  expireLists();
  expire(tags.thread(threadId));
  redirect(`/c/${encodeURIComponent(category)}`);
}

export type ReactionResult = { ok: true; counts: ReactionCounts } | { ok: false; state: FormState };

export async function react(
  postId: number,
  threadId: number,
  type: ReactionType | null,
): Promise<ReactionResult> {
  const path = `/api/posts/${id(postId)}/reaction`;
  const result = type
    ? await call<ReactionCounts>('PUT', path, { type })
    : await call<ReactionCounts>('DELETE', path);
  if (!result.ok) return { ok: false, state: explain(result.error) };
  expire(tags.thread(id(threadId)));
  // Lists only use reactions for sorting, so they can catch up in the background.
  revalidateTag(tags.threads, 'max');
  return { ok: true, counts: result.data };
}

export async function preview(source: string): Promise<string> {
  // This costs CPU here rather than at the API, so it is for members and capped like a post.
  if (!(await getToken())) return '<p>Log in to see a preview.</p>';
  return renderMarkdown(String(source).slice(0, 20_000));
}

// Moderation

export async function setBan(_: FormState, form: FormData): Promise<FormState> {
  const username = text(form, 'username');
  const reason = text(form, 'reason').trim();
  const banned = text(form, 'banned') === 'true';
  const result = await call('PUT', `/api/users/${encodeURIComponent(username)}/ban`, {
    banned,
    reason,
  });
  if (!result.ok) return explain(result.error, { reason });
  expire(tags.user(username));
  return {
    status: 'ok',
    message: banned ? `${username} is banned.` : `${username} is no longer banned.`,
  };
}
