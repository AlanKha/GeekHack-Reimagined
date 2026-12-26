import type { Metadata } from 'next';
import Link from 'next/link';

export const metadata: Metadata = { title: 'Page not found', robots: { index: false } };

export default function NotFound() {
  return (
    <div className="max-w-xl pt-16">
      <h1 className="title">There is no page at this address</h1>
      <p className="mt-2 mb-6 text-soft">
        The thread may have been deleted, or the link may have a typo in it.
      </p>
      <Link prefetch={false} href="/" className="btn btn-primary">
        Go to the active threads
      </Link>
    </div>
  );
}
