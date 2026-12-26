'use client';

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from 'react';
import type { MyReactions, ReactionType } from '@/lib/api/types';
import { useViewer } from './viewer';

type Mine = Readonly<Record<number, ReactionType | undefined>>;
type ThreadState = {
  mine: Mine;
  setMine: (postId: number, type: ReactionType | null) => void;
};

const Context = createContext<ThreadState>({ mine: {}, setMine: () => {} });
export const useThread = () => useContext(Context);

/** Loads which reactions are the viewer's own, once for all posts, and tells the API of the view. */
export function ThreadProvider({ threadId, children }: { threadId: number; children: ReactNode }) {
  const { me } = useViewer();
  const viewerId = me?.id;
  const [loaded, setLoaded] = useState<{ viewerId?: number; mine: Mine }>({ mine: {} });

  useEffect(() => {
    navigator.sendBeacon?.(`/api/threads/${threadId}/view`);
  }, [threadId]);

  useEffect(() => {
    if (!viewerId) return;
    const abort = new AbortController();
    fetch(`/api/threads/${threadId}/my-reactions`, { signal: abort.signal })
      .then((response) => (response.ok ? (response.json() as Promise<MyReactions>) : null))
      .then((body) => {
        if (!body) return;
        const mine = Object.fromEntries(body.data.map((entry) => [entry.post_id, entry.type]));
        setLoaded({ viewerId, mine });
      })
      .catch(() => {
        // Reactions still work, they just do not show which ones are yours.
      });
    return () => abort.abort();
  }, [threadId, viewerId]);

  const setMine = useCallback((postId: number, type: ReactionType | null) => {
    setLoaded((current) => ({
      ...current,
      mine: { ...current.mine, [postId]: type ?? undefined },
    }));
  }, []);

  const mine = loaded.viewerId === viewerId ? loaded.mine : EMPTY;
  const value = useMemo(() => ({ mine, setMine }), [mine, setMine]);
  return <Context value={value}>{children}</Context>;
}

const EMPTY: Mine = {};
