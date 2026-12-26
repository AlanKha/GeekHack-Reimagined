'use client';

import { startTransition } from 'react';

export default function ErrorPage({
  error,
  retry,
}: {
  error: Error & { digest?: string };
  retry: () => void;
}) {
  return (
    <div className="max-w-xl pt-16" role="alert">
      <h1 className="title">This page could not be loaded</h1>
      <p className="mt-2 mb-6 text-soft">
        The forum server is not answering properly. It may be restarting, so wait a moment and try
        again.
      </p>
      <button type="button" className="btn btn-primary" onClick={() => startTransition(retry)}>
        Try again
      </button>
      {error.digest && <p className="mt-6 text-sm text-soft">Error reference: {error.digest}</p>}
    </div>
  );
}
