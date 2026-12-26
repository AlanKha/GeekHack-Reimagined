'use client';

import { useActionState, useEffect, useRef } from 'react';
import { setBan } from '@/app/actions';
import type { Role } from '@/lib/api/types';
import { idle } from '@/lib/form-state';
import { Field, FormMessage, Submit } from './form-parts';
import { isModerator, useViewer } from './viewer';

type Props = { username: string; role: Role; banned: boolean };

export function BanTools({ username, role, banned }: Props) {
  const { me } = useViewer();
  const dialog = useRef<HTMLDialogElement>(null);
  const [state, action] = useActionState(setBan, idle);

  useEffect(() => {
    if (state.status === 'ok') dialog.current?.close();
  }, [state]);

  const allowed = me?.role === 'admin' ? role !== 'admin' : isModerator(me) && role === 'user';
  if (!allowed || me?.username === username) return null;

  const verb = banned ? 'Unban' : 'Ban';
  return (
    <>
      <button type="button" className="quiet" onClick={() => dialog.current?.showModal()}>
        {verb} {username}
      </button>
      <dialog ref={dialog} className="panel" aria-labelledby="ban-title">
        <h2 id="ban-title" className="text-lg font-semibold">
          {verb} {username}?
        </h2>
        <p className="mt-2 mb-4">
          {banned
            ? 'They will be able to log in and post again.'
            : 'They are logged out everywhere at once and cannot log in. Their posts stay.'}
        </p>
        <form action={action} className="space-y-4">
          <input type="hidden" name="username" value={username} />
          <input type="hidden" name="banned" value={String(!banned)} />
          <Field
            name="reason"
            label="Reason"
            required
            maxLength={500}
            hint="Kept in the moderation log."
            defaultValue={state.values?.reason}
            error={state.fields?.reason}
          />
          {state.status === 'error' && <FormMessage state={state} />}
          <div className="flex justify-end gap-2">
            <button type="button" className="btn" onClick={() => dialog.current?.close()}>
              Cancel
            </button>
            <Submit className={banned ? 'btn-primary' : 'btn-danger'} pendingLabel="Saving">
              {verb}
            </Submit>
          </div>
        </form>
      </dialog>
    </>
  );
}
