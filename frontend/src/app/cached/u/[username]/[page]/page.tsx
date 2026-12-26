import type { Metadata } from 'next';
import { notFound } from 'next/navigation';
import { BanTools } from '@/client/ban-tools';
import { Avatar } from '@/components/avatar';
import { Empty } from '@/components/empty';
import { Pagination } from '@/components/pagination';
import { RoleLabel } from '@/components/role-label';
import { ThreadList } from '@/components/thread-list';
import { getUser, getUserThreads } from '@/lib/api/server';
import { keycapFor } from '@/lib/avatar';
import { count } from '@/lib/format';
import { parsePage, withPage } from '@/lib/pagination';
import { OG_IMAGE } from '@/lib/site';
import { joinedDate } from '@/lib/time';

type Props = { params: Promise<{ username: string; page: string }> };

export const generateStaticParams = () => [];

async function load({ params }: Props) {
  const { username, page: rawPage } = await params;
  const page = parsePage(rawPage);
  const user = page && (await getUser(username));
  if (!user) notFound();
  return { user, page, path: `/u/${user.username}` };
}

export async function generateMetadata(props: Props): Promise<Metadata> {
  const { user, page, path } = await load(props);
  const url = withPage(path, page);
  const description = `Threads started by ${user.username}, member since ${joinedDate(user.joined_at)}.`;
  return {
    title: page > 1 ? `${user.username}, page ${page}` : user.username,
    description,
    alternates: { canonical: url },
    openGraph: { type: 'profile', url, title: user.username, description, images: [OG_IMAGE] },
  };
}

export default async function UserPage(props: Props) {
  const { user, page, path } = await load(props);
  const threads = await getUserThreads(user.username, page);
  if (!threads || (page > 1 && threads.data.length === 0)) notFound();

  const facts = [
    ['Joined', joinedDate(user.joined_at)],
    ['Posts', count(user.post_count)],
    ['Threads', count(user.thread_count)],
    ['Reactions received', count(user.reputation)],
    ['Keyset', `GMK ${keycapFor(user.username).keyset.name}`],
  ];

  return (
    <>
      <div className="pt-10">
        <div className="flex items-center gap-5">
          <Avatar username={user.username} large />
          <div className="min-w-0 flex-1">
            <h1 className="title break-all">{user.username}</h1>
            <RoleLabel role={user.role} />
            {user.banned && <p className="font-medium text-danger">Banned</p>}
            {user.signature && <p className="mt-1 text-soft">{user.signature}</p>}
          </div>
          <BanTools username={user.username} role={user.role} banned={user.banned} />
        </div>
        <dl className="mt-7 flex flex-wrap gap-x-10 gap-y-4 border-y border-line py-5">
          {facts.map(([label, value]) => (
            <div key={label}>
              <dt className="text-sm text-soft">{label}</dt>
              <dd className="tnum text-lg font-semibold">{value}</dd>
            </div>
          ))}
        </dl>
      </div>
      <h2 id="threads" className="heading mt-10 mb-2">
        Threads by {user.username}
      </h2>
      {threads.data.length > 0 ? (
        <ThreadList threads={threads.data} showAuthor={false} labelledBy="threads" />
      ) : (
        <Empty title="No threads started yet" />
      )}
      <div className="mt-8">
        <Pagination path={path} page={page} total={threads.total_pages} />
      </div>
    </>
  );
}
