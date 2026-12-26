'use client';

import { useRef, useState, useTransition } from 'react';
import { deleteThread, updateThread } from '@/app/actions';
import type { Thread } from '@/lib/api/types';
import { idle } from '@/lib/form-state';
import { ConfirmDelete } from './confirm-dialog';
import { FormMessage } from './form-parts';
import { isModerator, useViewer } from './viewer';

type Props = {
  thread: Pick<Thread, 'id' | 'title' | 'locked' | 'pinned' | 'reply_count'>;
  author: string;
  category: string;
};

export function ThreadTools({ thread, author, category }: Props) {
  const { me } = useViewer();
  const [state, setState] = useState(idle);
  const [renaming, setRenaming] = useState(false);
  const [pending, startTransition] = useTransition();
  const dialog = useRef<HTMLDialogElement>(null);

  const moderator = isModerator(me);
  const own = me?.username === author;
  if (!moderator && !own) return null;

  const change = (update: Parameters<typeof updateThread>[1]) =>
    startTransition(async () => {
      const result = await updateThread(thread.id, update);
      setState(result);
      if (result.status === 'ok') setRenaming(false);
    });

  return (
    <div className="mt-3 space-y-3">
      <div role="group" aria-label="Manage thread" className="-mx-1.5 flex flex-wrap">
        {moderator && (
          <>
            <button
              type="button"
              className="quiet"
              disabled={pending}
              onClick={() => change({ locked: !thread.locked })}
            >
              {thread.locked ? 'Unlock thread' : 'Lock thread'}
            </button>
            <button
              type="button"
              className="quiet"
              disabled={pending}
              onClick={() => change({ pinned: !thread.pinned })}
            >
              {thread.pinned ? 'Unpin thread' : 'Pin thread'}
            </button>
          </>
        )}
        <button
          type="button"
          className="quiet"
          aria-expanded={renaming}
          onClick={() => setRenaming(!renaming)}
        >
          Rename
        </button>
        {(moderator || thread.reply_count === 0) && (
          <button type="button" className="quiet" onClick={() => dialog.current?.showModal()}>
            Delete thread
          </button>
        )}
      </div>
      {renaming && (
        <form
          className="flex flex-wrap items-end gap-2"
          action={(form) => change({ title: String(form.get('title') ?? '').trim() })}
        >
          <label className="min-w-0 flex-1 basis-64 font-medium">
            New title
            <input
              name="title"
              className="field mt-1.5 font-normal"
              defaultValue={thread.title}
              minLength={3}
              maxLength={140}
              required
              autoFocus
              aria-invalid={state.fields?.title ? true : undefined}
            />
          </label>
          <button className="btn btn-primary" disabled={pending}>
            Save title
          </button>
        </form>
      )}
      <FormMessage
        state={state.fields?.title ? { ...state, message: state.fields.title } : state}
      />
      <ConfirmDelete
        ref={dialog}
        title="Delete this thread?"
        body="The thread and all of its posts disappear from the forum. This cannot be undone."
        action={() => deleteThread(thread.id, category)}
      />
    </div>
  );
}
