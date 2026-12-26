import type { ApiFailure } from './api/server';

export type FormState = {
  status: 'idle' | 'error' | 'ok';
  message?: string;
  fields?: Record<string, string>;
  /** What the visitor typed, so a failed submit never loses it, with or without JavaScript. */
  values?: Record<string, string>;
  loggedOut?: boolean;
};

export const idle: FormState = { status: 'idle' };

export function waitTime(seconds: number): string {
  if (seconds < 90) return `${seconds} ${seconds === 1 ? 'second' : 'seconds'}`;
  const minutes = Math.ceil(seconds / 60);
  if (minutes < 90) return `${minutes} minutes`;
  return `${Math.ceil(minutes / 60)} hours`;
}

/** Turns an API failure into something the person looking at the form can act on. */
export function explain(error: ApiFailure, values?: Record<string, string>): FormState {
  const state: FormState = { status: 'error', message: error.message, values };
  switch (error.code) {
    case 'unauthenticated':
      return {
        ...state,
        loggedOut: true,
        message: 'Your session has ended. Log in again, then submit this once more.',
      };
    case 'rate_limited':
      return {
        ...state,
        message: error.retryAfter
          ? `That was too quick. You can try again in ${waitTime(error.retryAfter)}.`
          : 'That was too quick. Wait a minute, then try again.',
      };
    case 'internal':
    case 'unreachable':
      return {
        ...state,
        message: 'The forum server is not answering, so nothing was saved. Try again in a moment.',
      };
    default:
      return { ...state, ...(error.fields && { fields: { ...error.fields } }) };
  }
}
