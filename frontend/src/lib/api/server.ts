/**
 * Server-side API utilities for SSR/ISR
 * These functions run on the server and don't use localStorage
 */

import type {
  CategorySummary,
  ThreadSummary,
  ThreadDetail,
  PostSummary,
  PaginatedResponse,
} from './schemas';

const API_BASE = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080/api';

/**
 * Server-side fetch wrapper with error handling
 */
async function serverFetch<T>(
  path: string,
  options: { revalidate?: number | false } = {},
): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    next: { revalidate: options.revalidate ?? 60 },
    headers: {
      'Content-Type': 'application/json',
    },
  });

  if (!res.ok) {
    throw new Error(`Failed to fetch ${path}: ${res.status} ${res.statusText}`);
  }

  return res.json();
}

/**
 * Fetch all categories (SSR)
 */
export async function fetchCategories(): Promise<
  PaginatedResponse<CategorySummary>
> {
  return serverFetch<PaginatedResponse<CategorySummary>>('/categories', {
    revalidate: 300, // 5 minutes - categories change rarely
  });
}

/**
 * Fetch category by slug with threads (ISR)
 */
export async function fetchCategoryBySlug(
  slug: string,
  page: number = 1,
  perPage: number = 20,
): Promise<{
  category: CategorySummary;
  threads: PaginatedResponse<ThreadSummary>;
}> {
  const params = new URLSearchParams({
    page: String(page),
    per_page: String(perPage),
  });
  return serverFetch(`/categories/${slug}?${params}`, {
    revalidate: 60, // 1 minute
  });
}

/**
 * Fetch thread by ID with posts (ISR)
 */
export async function fetchThread(
  id: number,
  page: number = 1,
  perPage: number = 20,
): Promise<{
  thread: ThreadDetail;
  posts: PaginatedResponse<PostSummary>;
}> {
  const params = new URLSearchParams({
    page: String(page),
    per_page: String(perPage),
  });
  return serverFetch(`/threads/${id}?${params}`, {
    revalidate: 30, // 30 seconds - threads are more dynamic
  });
}
