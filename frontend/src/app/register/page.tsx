import type { Metadata } from 'next';
import Link from 'next/link';
import { RegisterForm } from '@/client/auth-forms';
import { AuthShell } from '@/components/auth-shell';
import { nextPath } from '@/lib/next-path';

export const metadata: Metadata = {
  title: 'Create account',
  description: 'Create an account to post, reply and react.',
  alternates: { canonical: '/register' },
};

export default async function RegisterPage({ searchParams }: PageProps<'/register'>) {
  const next = await nextPath((await searchParams).next);
  return (
    <AuthShell>
      <h1 className="title mb-6">Create account</h1>
      <div>
        <RegisterForm next={next} />
      </div>
      <p className="mt-4">
        Only looking around?{' '}
        <Link prefetch={false} className="link" href={`/login?next=${encodeURIComponent(next)}`}>
          Use the demo account
        </Link>
      </p>
    </AuthShell>
  );
}
