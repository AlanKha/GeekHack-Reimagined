'use client';

import { useActionState } from 'react';
import { reply } from '@/app/actions';
import { idle } from '@/lib/form-state';
import { Editor } from './editor';
import { FormMessage, Submit } from './form-parts';

export function ReplyForm({ threadId }: { threadId: number }) {
  const [state, action] = useActionState(reply, idle);
  return (
    <form action={action} className="space-y-3">
      <input type="hidden" name="thread_id" value={threadId} />
      <Editor
        id="reply"
        label="Reply"
        defaultValue={state.values?.content}
        error={state.fields?.content}
      />
      <FormMessage state={state} />
      <Submit pendingLabel="Posting">Post reply</Submit>
    </form>
  );
}
