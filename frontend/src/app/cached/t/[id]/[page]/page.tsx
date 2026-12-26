import type { Metadata } from 'next';
import Link from 'next/link';
import { notFound } from 'next/navigation';
import { ReplyForm } from '@/client/reply-form';
import { ThreadProvider } from '@/client/thread-context';
import { ThreadTools } from '@/client/thread-tools';
import { Breadcrumb } from '@/components/breadcrumb';
import { Desk } from '@/components/desk';
import { Pagination } from '@/components/pagination';
import { Post } from '@/components/post';
import { Time } from '@/components/time';
import { getPosts, getThread } from '@/lib/api/server';
import { env } from '@/lib/env';
import { plural } from '@/lib/format';
import { serializeJsonLd } from '@/lib/json-ld';
import { parsePage, withPage } from '@/lib/pagination';
import { threadJsonLd } from '@/lib/thread-json-ld';

type Props = { params: Promise<{ id: string; page: string }> };

export const generateStaticParams = () => [];

async function load({ params }: Props) {
  const { id, page: rawPage } = await params;
  const page = parsePage(rawPage);
  if (!page || !/^[1-9]\d{0,17}$/.test(id)) notFound();
  const [thread, posts] = await Promise.all([getThread(id), getPosts(id, page)]);
  if (!thread || !posts || posts.data.length === 0) notFound();
  return { thread, posts, page, path: `/t/${thread.id}` };
}

export async function generateMetadata(props: Props): Promise<Metadata> {
  const { thread, page, path } = await load(props);
  const url = withPage(path, page);
  const title = page > 1 ? `${thread.title}, page ${page}` : thread.title;
  return {
    title,
    description: thread.excerpt,
    alternates: { canonical: url },
    openGraph: {
      type: 'article',
      url,
      title,
      description: thread.excerpt,
      publishedTime: thread.created_at,
      authors: [thread.author.username],
      images: [{ url: `/og/t/${thread.id}`, width: 1200, height: 630, alt: thread.title }],
    },
  };
}

export default async function ThreadPage(props: Props) {
  const { thread, posts, page, path } = await load(props);
  const pagination = { path, page, total: posts.total_pages };

  return (
    <>
      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{
          __html: serializeJsonLd(threadJsonLd(thread, posts.data, page, env.siteUrl)),
        }}
      />
      <Desk slug={thread.category.slug}>
        <Breadcrumb
          items={[
            { href: '/', name: 'Forum' },
            { href: `/c/${thread.category.slug}`, name: thread.category.name },
          ]}
        />
        <h1 className="title">{thread.title}</h1>
        <p className="tnum mt-3 flex flex-wrap gap-x-4 text-[0.9375rem]">
          {thread.pinned && <strong className="font-semibold">Pinned</strong>}
          {thread.locked && <strong className="font-semibold">Locked</strong>}
          <span>{plural(thread.reply_count, 'reply', 'replies')}</span>
          <span>{plural(thread.view_count, 'view')}</span>
        </p>
      </Desk>
      <ThreadTools
        thread={{
          id: thread.id,
          title: thread.title,
          locked: thread.locked,
          pinned: thread.pinned,
          reply_count: thread.reply_count,
        }}
        author={thread.author.username}
        category={thread.category.slug}
      />
      {page > 1 && (
        <div className="mt-4">
          <Pagination {...pagination} label="Pages, top" />
        </div>
      )}
      <div className="thread-grid">
        <div className="min-w-0">
          <ThreadProvider threadId={thread.id}>
            <div>
              {posts.data.map((post) => (
                <Post key={post.id} post={post} locked={thread.locked} />
              ))}
            </div>
          </ThreadProvider>
          <div className="mt-4">
            <Pagination {...pagination} />
          </div>
          <section id="write" aria-label="Write a reply" className="mt-10 max-w-[42rem]">
            {thread.locked ? (
              <p className="rounded-2xl bg-raised px-5 py-5">
                This thread is locked, so it takes no new replies.
              </p>
            ) : (
              <>
                <p className="if-guest rounded-2xl bg-raised px-5 py-5">
                  <Link
                    prefetch={false}
                    className="link font-medium"
                    href={`/login?next=${encodeURIComponent(withPage(path, page))}`}
                  >
                    Log in to reply
                  </Link>
                </p>
                <div className="if-member">
                  <ReplyForm threadId={thread.id} />
                </div>
              </>
            )}
          </section>
        </div>
        <aside aria-label="About this thread" className="thread-aside">
          <dl className="space-y-4 py-7 text-[0.9375rem]">
            <div>
              <dt className="text-sm text-soft">Started by</dt>
              <dd className="font-semibold">{thread.author.username}</dd>
            </div>
            <div>
              <dt className="text-sm text-soft">Last post</dt>
              <dd className="font-semibold">
                {thread.last_poster}, <Time iso={thread.last_activity_at} />
              </dd>
            </div>
          </dl>
          {!thread.locked && (
            <a href="#write" className="btn w-full">
              Jump to reply
            </a>
          )}
        </aside>
      </div>
    </>
  );
}
