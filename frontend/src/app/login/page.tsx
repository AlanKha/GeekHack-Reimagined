import type { Metadata } from 'next';
import Link from 'next/link';
import { DemoForm, LoginForm } from '@/client/auth-forms';
import { AuthShell } from '@/components/auth-shell';
import { nextPath } from '@/lib/next-path';

export const metadata: Metadata = {
  title: 'Log in',
  description: 'Log in to post, reply and react, or look around with the demo account.',
  alternates: { canonical: '/login' },
};

export default async function LoginPage({ searchParams }: PageProps<'/login'>) {
  const query = await searchParams;
  const next = await nextPath(query.next);
  return (
    <AuthShell>
      <h1 className="title mb-6">Log in</h1>
      {query.expired && (
        <p role="status" className="mb-4 rounded-md border-l-4 border-edge bg-raised px-3 py-2">
          Your session has ended. Log in again to carry on.
        </p>
      )}
      <div>
        <DemoForm next={next} />
        <p className="mt-2 text-sm text-soft">
          Shared by everyone who tries this site, so anything can be posted from it.
        </p>
        <hr className="my-5 border-line" />
        <LoginForm next={next} />
      </div>
      <p className="mt-4">
        New here?{' '}
        <Link prefetch={false} className="link" href={`/register?next=${encodeURIComponent(next)}`}>
          Register
        </Link>
      </p>
    </AuthShell>
  );
}
