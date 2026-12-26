'use client';

import Link from 'next/link';
import type { ComponentProps, ReactNode } from 'react';
import { useFormStatus } from 'react-dom';
import type { FormState } from '@/lib/form-state';

/** A submit button. While pending it stays focusable, so keyboard users keep their place. */
export function Submit({
  children,
  pendingLabel,
  className = 'btn-primary',
}: {
  children: ReactNode;
  pendingLabel: string;
  className?: string;
}) {
  const { pending } = useFormStatus();
  return (
    <button
      type="submit"
      className={`btn ${className}`}
      aria-disabled={pending}
      onClick={(event) => pending && event.preventDefault()}
    >
      {pending ? pendingLabel : children}
    </button>
  );
}

/** The live region is always there, because some screen readers ignore ones that appear late. */
export function FormMessage({ state }: { state: FormState }) {
  return (
    <div role={state.status === 'error' ? 'alert' : 'status'}>
      {state.message && (
        <p
          className={`rounded-md border-l-4 bg-raised px-3 py-2 ${
            state.status === 'error' ? 'border-danger text-danger' : 'border-edge'
          }`}
        >
          {state.message}
          {state.loggedOut && (
            <>
              {' '}
              <Link
                prefetch={false}
                href="/login"
                target="_blank"
                className="font-semibold underline underline-offset-3"
              >
                Open the log in page in a new tab
              </Link>
              . Your text stays here.
            </>
          )}
        </p>
      )}
    </div>
  );
}

export function FieldError({ id, message }: { id: string; message?: string }) {
  if (!message) return null;
  return (
    <p id={id} className="mt-1.5 text-sm font-medium text-danger">
      {message}
    </p>
  );
}

type FieldProps = Omit<ComponentProps<'input'>, 'id'> & {
  name: string;
  label: string;
  hint?: string;
  error?: string;
};

export function Field({ name, label, hint, error, ...input }: FieldProps) {
  const described = [hint && `${name}-hint`, error && `${name}-error`].filter(Boolean).join(' ');
  return (
    <div>
      <label htmlFor={name} className="mb-1.5 block font-medium">
        {label}
      </label>
      <input
        {...input}
        id={name}
        name={name}
        className="field"
        aria-invalid={error ? true : undefined}
        aria-describedby={described || undefined}
      />
      {hint && (
        <p id={`${name}-hint`} className="mt-1.5 text-sm text-soft">
          {hint}
        </p>
      )}
      <FieldError id={`${name}-error`} message={error} />
    </div>
  );
}
