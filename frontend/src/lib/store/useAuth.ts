import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import type { UserProfile } from '../api/schemas';
import * as api from '../api/endpoints';

interface AuthState {
  user: UserProfile | null;
  token: string | null;
  isLoading: boolean;
  error: string | null;

  // Actions
  login: (email: string, password: string) => Promise<void>;
  register: (
    username: string,
    email: string,
    password: string,
  ) => Promise<void>;
  logout: () => void;
  hydrate: () => Promise<void>;
  clearError: () => void;
}

export const useAuth = create<AuthState>()(
  persist(
    (set) => ({
      user: null,
      token: null,
      isLoading: false,
      error: null,

      login: async (email: string, password: string) => {
        set({ isLoading: true, error: null });
        try {
          const response = await api.login({ email, password });
          set({
            user: response.user,
            token: response.token,
            isLoading: false,
          });

          // Store token in localStorage for API requests
          localStorage.setItem('sessionToken', response.token);
        } catch (error) {
          set({
            error: error instanceof Error ? error.message : 'Login failed',
            isLoading: false,
          });
          throw error;
        }
      },

      register: async (username: string, email: string, password: string) => {
        set({ isLoading: true, error: null });
        try {
          const response = await api.register({ username, email, password });
          set({
            user: response.user,
            token: response.token,
            isLoading: false,
          });

          localStorage.setItem('sessionToken', response.token);
        } catch (error) {
          set({
            error:
              error instanceof Error ? error.message : 'Registration failed',
            isLoading: false,
          });
          throw error;
        }
      },

      logout: () => {
        localStorage.removeItem('sessionToken');
        api.logout().catch(() => {
          // Ignore logout errors, we're clearing local state anyway
        });
        set({
          user: null,
          token: null,
          error: null,
        });
      },

      hydrate: async () => {
        const token = localStorage.getItem('sessionToken');
        if (!token) {
          set({ token: null, user: null });
          return;
        }

        set({ isLoading: true, token });
        try {
          const user = await api.me();
          set({ user, isLoading: false });
        } catch {
          // Token is invalid, clear it
          localStorage.removeItem('sessionToken');
          set({
            user: null,
            token: null,
            isLoading: false,
            error: 'Session expired',
          });
        }
      },

      clearError: () => set({ error: null }),
    }),
    {
      name: 'auth-storage',
      partialize: (state) => ({
        token: state.token,
        user: state.user,
      }),
    },
  ),
);
