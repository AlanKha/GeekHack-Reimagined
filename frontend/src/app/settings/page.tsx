import type { Metadata } from 'next';
import { SignatureForm } from '@/client/signature-form';
import { Outage } from '@/components/outage';
import type { Me } from '@/lib/api/types';
import { getAs, requireToken } from '@/lib/require-session';

export const metadata: Metadata = {
  title: 'Settings',
  description: 'Your account settings.',
  robots: { index: false },
};

export default async function SettingsPage() {
  const token = await requireToken('/settings');
  const me = await getAs<Me>(token, '/api/me', '/settings');
  if (!me.ok) return <Outage message={me.error.message} />;
  return (
    <div className="w-full max-w-xl pt-10">
      <h1 className="title mb-6">Settings</h1>
      <div>
        <dl className="mb-5 grid grid-cols-[auto_1fr] gap-x-6 gap-y-1 border-b border-line pb-5">
          <dt className="text-soft">Username</dt>
          <dd className="break-all">{me.data.username}</dd>
          <dt className="text-soft">Email</dt>
          <dd className="break-all">{me.data.email}</dd>
        </dl>
        <SignatureForm signature={me.data.signature} />
      </div>
    </div>
  );
}
