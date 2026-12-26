'use client';

import { useId, useState, useTransition, type RefObject } from 'react';
import { idle, type FormState } from '@/lib/form-state';
import { FormMessage } from './form-parts';

type Props = {
  ref: RefObject<HTMLDialogElement | null>;
  title: string;
  body: string;
  action: () => Promise<FormState>;
};

export function ConfirmDelete({ ref, title, body, action }: Props) {
  const id = useId();
  const [state, setState] = useState(idle);
  const [pending, startTransition] = useTransition();
  return (
    <dialog ref={ref} className="panel" aria-labelledby={id} onClose={() => setState(idle)}>
      <h2 id={id} className="text-lg font-semibold">
        {title}
      </h2>
      <p className="mt-2 mb-4">{body}</p>
      <FormMessage state={state} />
      <div className="mt-5 flex justify-end gap-2">
        <button type="button" className="btn" onClick={() => ref.current?.close()}>
          Cancel
        </button>
        <button
          type="button"
          className="btn btn-danger"
          disabled={pending}
          onClick={() =>
            startTransition(async () => {
              const result = await action();
              setState(result ?? idle);
              if (!result || result.status === 'ok') ref.current?.close();
            })
          }
        >
          Delete
        </button>
      </div>
    </dialog>
  );
}
