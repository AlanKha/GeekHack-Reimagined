'use client';

import { useRouter } from 'next/navigation';
import { useOptimistic, useState, useTransition } from 'react';
import { react } from '@/app/actions';
import type { ReactionCounts, ReactionType } from '@/lib/api/types';
import { useThread } from './thread-context';
import { useViewer } from './viewer';

const REACTIONS = [
  ['like', 'Like', '👍'],
  ['love', 'Love', '❤️'],
  ['laugh', 'Laugh', '😂'],
  ['thock', 'Thock', '⌨️'],
] as const satisfies readonly (readonly [ReactionType, string, string])[];

type State = { counts: ReactionCounts; mine: ReactionType | null };

/** One reaction per person: pressing another replaces it, pressing the same one takes it back. */
export function applyReaction({ counts, mine }: State, next: ReactionType | null): State {
  const updated = { ...counts };
  if (mine) updated[mine] = Math.max(0, updated[mine] - 1);
  if (next) updated[next] += 1;
  return { counts: updated, mine: next };
}

export function Reactions({
  postId,
  threadId,
  counts,
}: {
  postId: number;
  threadId: number;
  counts: ReactionCounts;
}) {
  const router = useRouter();
  const viewer = useViewer();
  const { mine, setMine } = useThread();
  const [error, setError] = useState('');
  const [, startTransition] = useTransition();
  // Falls back to the confirmed state by itself when the action below fails.
  const [shown, showOptimistic] = useOptimistic<State, ReactionType | null>(
    { counts, mine: mine[postId] ?? null },
    applyReaction,
  );

  const press = (type: ReactionType) => {
    if (viewer.status === 'guest') {
      router.push(`/login?next=${encodeURIComponent(location.pathname + location.search)}`);
      return;
    }
    const next = shown.mine === type ? null : type;
    startTransition(async () => {
      showOptimistic(next);
      setError('');
      try {
        const result = await react(postId, threadId, next);
        startTransition(() => {
          if (result.ok) setMine(postId, next);
          else setError(result.state.message ?? 'That did not work. Try again.');
        });
      } catch {
        startTransition(() => setError('No connection, so your reaction was not saved.'));
      }
    });
  };

  return (
    <div>
      <div role="group" aria-label="Reactions" className="flex flex-wrap gap-1.5">
        {REACTIONS.map(([type, label, emoji]) => (
          <button
            key={type}
            type="button"
            className="reaction"
            title={label}
            aria-pressed={shown.mine === type}
            onClick={() => press(type)}
          >
            <span aria-hidden="true">{emoji}</span>
            <span className="sr-only">{label}</span>
            {shown.counts[type] > 0 && <span className="tnum"> {shown.counts[type]}</span>}
          </button>
        ))}
      </div>
      <p role="alert" className="text-sm text-danger">
        {error}
      </p>
    </div>
  );
}
