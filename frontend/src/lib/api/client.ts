import { QueryClient, useMutation, useQuery } from '@tanstack/react-query';

// For client-side (browser): always use localhost since browser can't resolve Docker hostnames
// For server-side: use the Docker internal hostname if available
const getApiBase = () => {
  if (typeof window !== 'undefined') {
    // Client-side: browser needs localhost
    return 'http://localhost:8080/api';
  }
  // Server-side: can use Docker hostname
  return process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080/api';
};

const API_BASE = getApiBase();

export class ApiError extends Error {
  constructor(
    message: string,
    public status: number,
    public statusText: string,
    public body?: unknown,
  ) {
    super(message);
    this.name = 'ApiError';
  }
}

export const buildQueryString = (
  params:
    | Record<string, string | number | boolean | undefined | null>
    | undefined,
): string => {
  if (!params) return '';
  const searchParams = new URLSearchParams();
  for (const key in params) {
    if (Object.prototype.hasOwnProperty.call(params, key)) {
      const value = params[key];
      if (value !== undefined && value !== null) {
        searchParams.set(key, String(value));
      }
    }
  }
  const query = searchParams.toString();
  return query ? `?${query}` : '';
};

export const apiFetch = async <T>(
  path: string,
  init: RequestInit = {},
): Promise<T> => {
  const token =
    typeof window !== 'undefined' ? localStorage.getItem('sessionToken') : null;

  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(init.headers as Record<string, string> | undefined),
  };

  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }

  try {
    const response = await fetch(`${API_BASE}${path}`, {
      ...init,
      headers,
      credentials: 'include',
    });

    const contentType = response.headers.get('content-type');
    const body = contentType?.includes('application/json')
      ? await response.json()
      : await response.text();

    if (!response.ok) {
      const errorBody = body as { error?: string };
      throw new ApiError(
        errorBody?.error || response.statusText,
        response.status,
        response.statusText,
        body,
      );
    }

    return body as T;
  } catch (error) {
    if (error instanceof ApiError) {
      throw error;
    }
    // Handle network errors or other unexpected issues
    throw new Error(
      error instanceof Error ? error.message : 'An unknown error occurred',
    );
  }
};

// eslint-disable-next-line @typescript-eslint/no-unused-vars
export const createApi = (_queryClient: QueryClient) => ({
  useQuery: <T>(key: string[], fn: () => Promise<T>, options = {}) =>
    useQuery({ queryKey: key, queryFn: fn, ...options }),

  useMutation: <T, V>(
    fn: (data: V) => Promise<T>,
    options: {
      onSuccess?: (data: T, variables: V, context: unknown) => void;
    } = {},
  ) => {
    const mutation = useMutation({
      mutationFn: fn,
      ...options,
      onSuccess: (data: T, variables: V, context: unknown) => {
        if (options.onSuccess) {
          options.onSuccess(data, variables, context);
        }
      },
    });
    return mutation;
  },
});
