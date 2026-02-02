import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import * as api from './endpoints';
import type {
  CreateThreadRequest,
  CreatePostRequest,
  LoginRequest,
  RegisterRequest,
  ReactionRequest,
} from './schemas';

// Categories
export const useCategories = () =>
  useQuery({
    queryKey: ['categories'],
    queryFn: api.getCategories,
    staleTime: 5 * 60 * 1000, // 5 minutes
  });

export const useCategory = (slug: string, page = 1, perPage = 25) =>
  useQuery({
    queryKey: ['category', slug, page, perPage],
    queryFn: () => api.getCategoryBySlug(slug, { page, per_page: perPage }),
    enabled: !!slug,
  });

// Threads
export const useThreads = (params?: {
  page?: number;
  perPage?: number;
  categoryId?: number;
}) =>
  useQuery({
    queryKey: ['threads', params],
    queryFn: () =>
      api.getThreads({
        page: params?.page || 1,
        per_page: params?.perPage || 25,
        category_id: params?.categoryId,
      }),
    enabled: params?.categoryId !== undefined || params?.page !== undefined,
  });

export const useThread = (id: number, page = 1, perPage = 25) =>
  useQuery({
    queryKey: ['thread', id, page, perPage],
    queryFn: () => api.getThread(id, { page, per_page: perPage }),
    enabled: !!id,
  });

export const useCreateThread = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (data: CreateThreadRequest) => api.createThread(data),
    onSuccess: (data, variables) => {
      queryClient.invalidateQueries({ queryKey: ['threads'] });
      if (variables.category_id) {
        queryClient.invalidateQueries({
          queryKey: ['category', variables.category_id],
        });
      }
    },
  });
};

export const useUpdateThread = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({
      id,
      data,
    }: {
      id: number;
      data: Partial<CreateThreadRequest>;
    }) => api.updateThread(id, data),
    onSuccess: (updatedThread, { id }) => {
      queryClient.setQueryData(['thread', id], updatedThread);
      queryClient.invalidateQueries({ queryKey: ['threads'] });
    },
  });
};

export const useDeleteThread = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (id: number) => api.deleteThread(id),
    onSuccess: (_, id) => {
      queryClient.removeQueries({ queryKey: ['thread', id] });
      queryClient.invalidateQueries({ queryKey: ['threads'] });
    },
  });
};

// Posts
export const useCreatePost = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (data: CreatePostRequest) => api.createPost(data),
    onSuccess: (data) => {
      queryClient.invalidateQueries({ queryKey: ['thread', data.thread_id] });
      queryClient.invalidateQueries({ queryKey: ['threads'] });
    },
  });
};

export const useUpdatePost = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ id, content }: { id: number; content: string }) =>
      api.updatePost(id, content),
    onSuccess: (updatedPost) => {
      queryClient.invalidateQueries({
        queryKey: ['thread', updatedPost.thread_id],
      });
    },
  });
};

export const useDeletePost = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (post: { id: number; thread_id: number }) =>
      api.deletePost(post.id),
    onSuccess: (_, post) => {
      queryClient.invalidateQueries({ queryKey: ['thread', post.thread_id] });
      queryClient.invalidateQueries({ queryKey: ['threads'] });
    },
  });
};

// Reactions
export const useReactToPost = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (data: ReactionRequest) => api.reactToPost(data),
    onSuccess: (data, variables) => {
      queryClient.invalidateQueries({
        queryKey: ['thread', variables.post_id],
      });
    },
  });
};

export const useRemoveReaction = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (post: { id: number; thread_id: number }) =>
      api.removeReaction(post.id),
    onSuccess: (_, post) => {
      queryClient.invalidateQueries({ queryKey: ['thread', post.thread_id] });
    },
  });
};

// Users
export const useUserProfile = (username: string) =>
  useQuery({
    queryKey: ['user', username],
    queryFn: () => api.getUserProfile(username),
    enabled: !!username,
  });

export const useUserThreads = (username: string, page = 1, perPage = 25) =>
  useQuery({
    queryKey: ['user-threads', username, page, perPage],
    queryFn: () => api.getUserThreads(username, { page, per_page: perPage }),
    enabled: !!username,
  });

export const useUserPosts = (username: string, page = 1, perPage = 25) =>
  useQuery({
    queryKey: ['user-posts', username, page, perPage],
    queryFn: () => api.getUserPosts(username, { page, per_page: perPage }),
    enabled: !!username,
  });

// Search
export const useSearch = (
  query: string,
  params?: {
    page?: number;
    perPage?: number;
    type?: 'threads' | 'posts' | 'users';
  },
) =>
  useQuery({
    queryKey: ['search', query, params],
    queryFn: () =>
      api.search(query, {
        page: params?.page || 1,
        per_page: params?.perPage || 25,
        type: params?.type,
      }),
    enabled: !!query.trim(),
  });

// Forum stats
export const useForumStats = () =>
  useQuery({
    queryKey: ['forum-stats'],
    queryFn: api.getForumStats,
    staleTime: 10 * 60 * 1000, // 10 minutes
  });

// Auth mutations
export const useLogin = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (data: LoginRequest) => api.login(data),
    onSuccess: (response) => {
      // Store the token and user data
      localStorage.setItem('sessionToken', response.token);
      queryClient.setQueryData(['auth', 'me'], response.user);
    },
  });
};

export const useRegister = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (data: RegisterRequest) => api.register(data),
    onSuccess: (response) => {
      localStorage.setItem('sessionToken', response.token);
      queryClient.setQueryData(['auth', 'me'], response.user);
    },
  });
};

export const useLogout = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => api.logout(),
    onSuccess: () => {
      localStorage.removeItem('sessionToken');
      queryClient.removeQueries({ queryKey: ['auth'] });
      queryClient.clear(); // Clear all cached data
    },
  });
};

export const useMe = () =>
  useQuery({
    queryKey: ['auth', 'me'],
    queryFn: api.me,
    retry: false,
    staleTime: 10 * 60 * 1000, // 10 minutes
  });
