'use client';

import { useActionState } from 'react';
import { logIn, logInAsDemo, register } from '@/app/actions';
import { idle } from '@/lib/form-state';
import { Field, FormMessage, Submit } from './form-parts';

const Next = ({ value }: { value: string }) => <input type="hidden" name="next" value={value} />;

export function DemoForm({ next }: { next: string }) {
  const [state, action] = useActionState(logInAsDemo, idle);
  return (
    <form action={action} className="space-y-3">
      <Next value={next} />
      <FormMessage state={state} />
      <Submit className="w-full" pendingLabel="Logging in">
        Use demo account
      </Submit>
    </form>
  );
}

export function LoginForm({ next }: { next: string }) {
  const [state, action] = useActionState(logIn, idle);
  return (
    <form action={action} className="space-y-4">
      <Next value={next} />
      <Field
        name="email"
        label="Email"
        type="email"
        autoComplete="username"
        required
        defaultValue={state.values?.email}
        error={state.fields?.email}
      />
      <Field
        name="password"
        label="Password"
        type="password"
        autoComplete="current-password"
        required
        error={state.fields?.password}
      />
      <FormMessage state={state} />
      <Submit className="btn-primary w-full" pendingLabel="Logging in">
        Log in
      </Submit>
    </form>
  );
}

export function RegisterForm({ next }: { next: string }) {
  const [state, action] = useActionState(register, idle);
  return (
    <form action={action} className="space-y-4">
      <Next value={next} />
      <Field
        name="username"
        label="Username"
        autoComplete="username"
        autoCapitalize="none"
        spellCheck={false}
        required
        minLength={3}
        maxLength={24}
        pattern="[A-Za-z0-9_\-]{3,24}"
        hint="3 to 24 letters, numbers, - or _. It also picks the colours of your keycap."
        defaultValue={state.values?.username}
        error={state.fields?.username}
      />
      <Field
        name="email"
        label="Email"
        type="email"
        autoComplete="email"
        required
        maxLength={254}
        hint="Used to log in and never shown. No email is sent."
        defaultValue={state.values?.email}
        error={state.fields?.email}
      />
      <Field
        name="password"
        label="Password"
        type="password"
        autoComplete="new-password"
        required
        minLength={8}
        maxLength={72}
        hint="At least 8 characters."
        error={state.fields?.password}
      />
      <FormMessage state={state} />
      <Submit className="btn-primary w-full" pendingLabel="Creating account">
        Create account
      </Submit>
    </form>
  );
}
