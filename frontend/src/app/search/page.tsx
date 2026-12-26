import type { Metadata } from 'next';
import Link from 'next/link';
import { notFound } from 'next/navigation';
import { Avatar } from '@/components/avatar';
import { Empty } from '@/components/empty';
import { Outage } from '@/components/outage';
import { PageHead } from '@/components/page-head';
import { Pagination } from '@/components/pagination';
import { Time } from '@/components/time';
import { search } from '@/lib/api/server';
import { waitTime } from '@/lib/form-state';
import { plural } from '@/lib/format';
import { parsePage, postHref } from '@/lib/pagination';

const queryOf = (value: string | string[] | undefined) =>
  (typeof value === 'string' ? value : '').trim().slice(0, 100);

export async function generateMetadata({ searchParams }: PageProps<'/search'>): Promise<Metadata> {
  const q = queryOf((await searchParams).q);
  return {
    title: q ? `Search: ${q}` : 'Search',
    description: 'Search every thread and post.',
    robots: { index: false },
  };
}

export default async function SearchPage({ searchParams }: PageProps<'/search'>) {
  const query = await searchParams;
  const q = queryOf(query.q);
  const page = parsePage(query.page);
  if (!page) notFound();

  if (q.length < 2) {
    return (
      <>
        <PageHead title="Search" />
        <Empty title="Type at least two characters in the search box">
          It looks through titles and posts.
        </Empty>
      </>
    );
  }

  const result = await search(q, page);
  if (!result.ok) {
    const { code, message, retryAfter } = result.error;
    return code === 'rate_limited' ? (
      <Empty title="That was a lot of searching">
        {retryAfter
          ? `You can search again in ${waitTime(retryAfter)}.`
          : 'Wait a minute, then try again.'}
      </Empty>
    ) : (
      <Outage message={message} />
    );
  }

  const { data: hits, total, total_pages: totalPages } = result.data;
  return (
    <>
      <PageHead title={<>Results for “{q}”</>}>
        <p role="status" className="mt-1 text-soft">
          {plural(total, 'thread')} found
        </p>
      </PageHead>
      {hits.length > 0 ? (
        <ol className="divide-y divide-line">
          {hits.map(({ thread, post_number: number, snippet }) => (
            <li key={thread.id} className="flex gap-4 py-5">
              <Avatar username={thread.author.username} />
              <div className="min-w-0">
                <h2 className="text-[1.0625rem] leading-snug font-semibold">
                  <Link
                    prefetch={false}
                    href={number > 1 ? postHref(thread.id, number) : `/t/${thread.id}`}
                    data-nav=""
                    className="hover:underline hover:underline-offset-3"
                  >
                    {thread.title}
                  </Link>
                </h2>
                <p className="mt-1 max-w-3xl">
                  {snippet.map((part, index) =>
                    part.match ? (
                      <mark key={index} className="rounded-xs bg-mark px-0.5 text-ink">
                        {part.text}
                      </mark>
                    ) : (
                      part.text
                    ),
                  )}
                </p>
                <p className="mt-1 text-sm text-soft">
                  {thread.category.name}, {plural(thread.reply_count, 'reply', 'replies')},{' '}
                  <Time iso={thread.last_activity_at} />
                </p>
              </div>
            </li>
          ))}
        </ol>
      ) : (
        <Empty title="Nothing matches">Try fewer words, or a different spelling.</Empty>
      )}
      <div className="mt-8">
        <Pagination path={`/search?q=${encodeURIComponent(q)}`} page={page} total={totalPages} />
      </div>
    </>
  );
}
