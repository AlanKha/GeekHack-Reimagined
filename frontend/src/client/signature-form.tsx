'use client';

import { useActionState } from 'react';
import { saveSignature } from '@/app/actions';
import { idle } from '@/lib/form-state';
import { Field, FormMessage, Submit } from './form-parts';

export function SignatureForm({ signature }: { signature: string }) {
  const [state, action] = useActionState(saveSignature, idle);
  return (
    <form action={action} className="space-y-4">
      <Field
        name="signature"
        label="Signature"
        maxLength={200}
        hint="One line of plain text under every post you write, up to 200 characters."
        defaultValue={state.values?.signature ?? signature}
        error={state.fields?.signature}
      />
      <FormMessage state={state} />
      <Submit pendingLabel="Saving">Save signature</Submit>
    </form>
  );
}
