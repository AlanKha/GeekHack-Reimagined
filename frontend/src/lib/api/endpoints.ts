import { apiFetch, buildQueryString } from './client';
import type {
  CategorySummary,
  ThreadSummary,
  ThreadDetail,
  PostSummary,
  UserProfile,
  ForumStats,
  PaginatedResponse,
  CreateThreadRequest,
  CreatePostRequest,
  LoginRequest,
  RegisterRequest,
  ReactionRequest,
} from './schemas';

// Auth endpoints
export const login = (data: LoginRequest) =>
  apiFetch<{ token: string; user: UserProfile }>('/auth/login', {
    method: 'POST',
    body: JSON.stringify(data),
  });

export const register = (data: RegisterRequest) =>
  apiFetch<{ token: string; user: UserProfile }>('/auth/register', {
    method: 'POST',
    body: JSON.stringify(data),
  });

export const me = () => apiFetch<UserProfile>('/auth/me');

export const logout = () => apiFetch('/auth/logout', { method: 'POST' });

// Categories
export const getCategories = () =>
  apiFetch<PaginatedResponse<CategorySummary>>('/categories');

export const getCategoryBySlug = (
  slug: string,
  params?: { page?: number; per_page?: number },
) => {
  const query = buildQueryString(params);
  return apiFetch<{
    category: CategorySummary;
    threads: PaginatedResponse<ThreadSummary>;
  }>(`/categories/${slug}${query}`);
};

// Threads
export const getThreads = (params?: {
  page?: number;
  per_page?: number;
  category_id?: number;
}) => {
  const query = buildQueryString(params);
  return apiFetch<PaginatedResponse<ThreadSummary>>(`/threads${query}`);
};

export const getThread = (
  id: number,
  params?: { page?: number; per_page?: number },
) => {
  const query = buildQueryString(params);
  return apiFetch<{
    thread: ThreadDetail;
    posts: PaginatedResponse<PostSummary>;
  }>(`/threads/${id}${query}`);
};

export const createThread = (data: CreateThreadRequest) =>
  apiFetch<{ id: number; slug: string }>('/threads', {
    method: 'POST',
    body: JSON.stringify(data),
  });

export const updateThread = (id: number, data: Partial<CreateThreadRequest>) =>
  apiFetch<ThreadDetail>(`/threads/${id}`, {
    method: 'PUT',
    body: JSON.stringify(data),
  });

export const deleteThread = (id: number) =>
  apiFetch(`/threads/${id}`, { method: 'DELETE' });

// Posts
export const createPost = (data: CreatePostRequest) =>
  apiFetch<PostSummary>('/posts', {
    method: 'POST',
    body: JSON.stringify(data),
  });

export const updatePost = (id: number, content: string) =>
  apiFetch<PostSummary>(`/posts/${id}`, {
    method: 'PUT',
    body: JSON.stringify({ content }),
  });

export const deletePost = (id: number) =>
  apiFetch(`/posts/${id}`, { method: 'DELETE' });

// Reactions
export const reactToPost = (data: ReactionRequest) =>
  apiFetch('/reactions', {
    method: 'POST',
    body: JSON.stringify(data),
  });

export const removeReaction = (postId: number) =>
  apiFetch(`/reactions/${postId}`, { method: 'DELETE' });

// Users
export const getUserProfile = (username: string) =>
  apiFetch<UserProfile>(`/users/${username}`);

export const getUserThreads = (
  username: string,
  params?: { page?: number; per_page?: number },
) => {
  const query = buildQueryString(params);
  return apiFetch<PaginatedResponse<ThreadSummary>>(
    `/users/${username}/threads${query}`,
  );
};

export const getUserPosts = (
  username: string,
  params?: { page?: number; per_page?: number },
) => {
  const query = buildQueryString(params);
  return apiFetch<PaginatedResponse<PostSummary>>(
    `/users/${username}/posts${query}`,
  );
};

// Search
export const search = (
  query: string,
  params?: {
    page?: number;
    per_page?: number;
    type?: 'threads' | 'posts' | 'users';
  },
) => {
  const allParams = { q: query, ...params };
  const queryString = buildQueryString(allParams);
  return apiFetch<{
    threads: PaginatedResponse<ThreadSummary>;
    posts: PaginatedResponse<PostSummary>;
    users: PaginatedResponse<UserProfile>;
  }>(`/search${queryString}`);
};

// Forum stats
export const getForumStats = () => apiFetch<ForumStats>('/stats');
