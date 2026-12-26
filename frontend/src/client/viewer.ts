'use client';

import { useSyncExternalStore } from 'react';
import type { Me } from '@/lib/api/types';

export type Viewer =
  { status: 'loading'; me: null } | { status: 'guest'; me: null } | { status: 'member'; me: Me };

const LOADING: Viewer = { status: 'loading', me: null };
const GUEST: Viewer = { status: 'guest', me: null };

let viewer: Viewer = LOADING;
/** The gh_viewer cookie that `viewer` was loaded for. */
let loadedFor: string | null = null;
const listeners = new Set<() => void>();

function set(next: Viewer) {
  viewer = next;
  document.documentElement.dataset.viewer = next.status === 'guest' ? 'out' : 'in';
  listeners.forEach((listener) => listener());
}

const hint = () => /(?:^|; )gh_viewer=([^;]*)/.exec(document.cookie)?.[1] ?? '';

/**
 * Called after every navigation. Guests never cost a request: without the hint cookie there is
 * nobody to look up. Logging in, logging out and expiry all change the cookie.
 */
export function syncViewer(): void {
  const name = hint();
  if (name === loadedFor) return;
  loadedFor = name;
  if (!name) return set(GUEST);
  set(LOADING);
  fetch('/api/me')
    .then(async (response) => {
      if (loadedFor !== name) return;
      if (response.ok) return set({ status: 'member', me: (await response.json()) as Me });
      set(GUEST);
      // A 401 cleared the cookies. After an outage they are still there, so try again next time.
      loadedFor = response.status === 401 ? '' : null;
    })
    .catch(() => {
      loadedFor = null;
      set(GUEST);
    });
}

export function useViewer(): Viewer {
  return useSyncExternalStore(
    (listener) => {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
    () => viewer,
    () => LOADING,
  );
}

export const isModerator = (me: Me | null) => me?.role === 'moderator' || me?.role === 'admin';
