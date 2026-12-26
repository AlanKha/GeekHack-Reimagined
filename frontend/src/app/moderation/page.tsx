import type { Metadata } from 'next';
import { notFound } from 'next/navigation';
import { Empty } from '@/components/empty';
import { Outage } from '@/components/outage';
import { PageHead } from '@/components/page-head';
import { Pagination } from '@/components/pagination';
import { Time } from '@/components/time';
import type { ModerationEntry, ModerationPage } from '@/lib/api/types';
import { parsePage, withPage } from '@/lib/pagination';
import { getAs, requireToken } from '@/lib/require-session';

export const metadata: Metadata = {
  title: 'Moderation log',
  description: 'What moderators did, newest first.',
  robots: { index: false },
};

const ACTIONS: Record<ModerationEntry['action'], string> = {
  lock: 'locked',
  unlock: 'unlocked',
  pin: 'pinned',
  unpin: 'unpinned',
  edit_thread: 'edited',
  delete_thread: 'deleted',
  edit_post: 'edited',
  delete_post: 'deleted',
  ban: 'banned',
  unban: 'unbanned',
};

export default async function ModerationLogPage({ searchParams }: PageProps<'/moderation'>) {
  const page = parsePage((await searchParams).page);
  if (!page) notFound();
  const here = withPage('/moderation', page);
  const token = await requireToken(here);
  const log = await getAs<ModerationPage>(token, `/api/moderation/log?page=${page}`, here);

  if (!log.ok) {
    if (log.error.status !== 403) return <Outage message={log.error.message} />;
    return (
      <Empty title="This page is for moderators">
        Your account can read and post, but not moderate.
      </Empty>
    );
  }

  return (
    <>
      <PageHead title="Moderation log">
        <p className="mt-1 text-soft">What moderators did, newest first.</p>
      </PageHead>
      {log.data.data.length > 0 ? (
        <ol className="panel divide-y divide-line">
          {log.data.data.map((entry) => (
            <li key={entry.id} className="flex items-baseline justify-between gap-4 px-4 py-2.5">
              <p className="min-w-0">
                <strong className="font-semibold">{entry.moderator}</strong> {ACTIONS[entry.action]}{' '}
                <span className="font-medium">{entry.target}</span>
                {entry.reason && <span className="block text-sm text-soft">{entry.reason}</span>}
              </p>
              <Time iso={entry.created_at} className="tnum shrink-0 text-sm text-soft" />
            </li>
          ))}
        </ol>
      ) : (
        <Empty title="Nothing has been moderated yet" />
      )}
      <div className="mt-5">
        <Pagination path="/moderation" page={page} total={log.data.total_pages} />
      </div>
    </>
  );
}
