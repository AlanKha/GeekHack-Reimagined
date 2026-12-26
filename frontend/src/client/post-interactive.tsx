'use client';

import { useActionState, useEffect, useRef, useState, type ReactNode } from 'react';
import { deletePost, editPost } from '@/app/actions';
import type { Post, ReactionCounts } from '@/lib/api/types';
import { idle } from '@/lib/form-state';
import { quotePost } from '@/lib/quote';
import { ConfirmDelete } from './confirm-dialog';
import { Editor } from './editor';
import { FormMessage, Submit } from './form-parts';
import { Reactions } from './reactions';
import { isModerator, useViewer } from './viewer';

type Props = {
  id: number;
  number: number;
  threadId: number;
  author: string;
  reactions: ReactionCounts;
  locked: boolean;
  /** The rendered body and signature, from the server. */
  children: ReactNode;
};

/** The markdown source is not in the page, because most readers never edit or quote. */
async function fetchSource(postId: number): Promise<string> {
  const response = await fetch(`/api/posts/${postId}`);
  if (!response.ok) throw new Error(`Post ${postId}: ${response.status}`);
  return ((await response.json()) as Post).content;
}

export function PostInteractive(props: Props) {
  const { id, number, threadId, author, reactions, locked, children } = props;
  const { me } = useViewer();
  const [source, setSource] = useState<string | null>(null);
  const [error, setError] = useState('');
  const dialog = useRef<HTMLDialogElement>(null);
  const editButton = useRef<HTMLButtonElement>(null);

  const moderator = isModerator(me);
  const own = me?.username === author;
  const mayEdit = moderator || (own && !locked);
  const mayReply = me && !locked;

  const withSource = async (done: (content: string) => void) => {
    setError('');
    try {
      done(await fetchSource(id));
    } catch {
      setError('The post could not be loaded. Try again.');
    }
  };

  const quote = () =>
    withSource((content) => {
      const field = document.querySelector<HTMLTextAreaElement>('#reply');
      if (!field) return;
      const before = field.value.trimEnd();
      field.value = `${before}${before && '\n\n'}${quotePost({ content, author, threadId, number })}`;
      field.focus();
      field.setSelectionRange(field.value.length, field.value.length);
      field.scrollIntoView({ block: 'center' });
    });

  if (source !== null) {
    return (
      <EditForm
        postId={id}
        source={source}
        onDone={() => {
          setSource(null);
          requestAnimationFrame(() => editButton.current?.focus());
        }}
      />
    );
  }

  return (
    <>
      {children}
      <div className="mt-4 flex max-w-[42rem] flex-wrap items-center justify-between gap-x-4 gap-y-2">
        <Reactions postId={id} threadId={threadId} counts={reactions} />
        {me && (
          <div className="-mx-1.5 flex">
            {mayReply && (
              <button type="button" className="quiet" onClick={quote}>
                Quote
              </button>
            )}
            {mayEdit && (
              <button
                ref={editButton}
                type="button"
                className="quiet"
                onClick={() => withSource(setSource)}
              >
                Edit
              </button>
            )}
            {mayEdit && number > 1 && (
              <button type="button" className="quiet" onClick={() => dialog.current?.showModal()}>
                Delete
              </button>
            )}
          </div>
        )}
      </div>
      <p role="alert" className="text-sm text-danger">
        {error}
      </p>
      {mayEdit && number > 1 && (
        <ConfirmDelete
          ref={dialog}
          title={`Delete post ${number}?`}
          body="A note that the post was deleted stays in its place. This cannot be undone."
          action={() => deletePost(id, threadId, author)}
        />
      )}
    </>
  );
}

function EditForm({
  postId,
  source,
  onDone,
}: {
  postId: number;
  source: string;
  onDone: () => void;
}) {
  const [state, action] = useActionState(editPost, idle);
  useEffect(() => {
    if (state.status === 'ok') onDone();
  }, [state, onDone]);
  return (
    <form action={action} className="space-y-3">
      <input type="hidden" name="post_id" value={postId} />
      <Editor
        id={`edit-${postId}`}
        label="Message"
        defaultValue={state.values?.content ?? source}
        error={state.fields?.content}
        autoFocus
      />
      <FormMessage state={state} />
      <div className="flex gap-2">
        <Submit pendingLabel="Saving">Save changes</Submit>
        <button type="button" className="btn" onClick={onDone}>
          Cancel
        </button>
      </div>
    </form>
  );
}
