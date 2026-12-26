import Link from 'next/link';
import type { Thread } from '@/lib/api/types';
import { count } from '@/lib/format';
import { Avatar } from './avatar';
import { CategoryMark } from './category-mark';
import { Time } from './time';

type Props = {
  threads: readonly Thread[];
  /** Off where every thread is in the same category, or by the same person. */
  showCategory?: boolean;
  showAuthor?: boolean;
  labelledBy: string;
};

export function ThreadList({ threads, showCategory = true, showAuthor = true, labelledBy }: Props) {
  return (
    <ol aria-labelledby={labelledBy} className="isolate">
      {threads.map((thread) => (
        <li key={thread.id} className="thread-row">
          {showAuthor && <Avatar username={thread.author.username} />}
          <div className="min-w-0">
            <h3 className="text-[1.0625rem] leading-snug font-semibold">
              <Link prefetch={false} href={`/t/${thread.id}`} data-nav="">
                {thread.title}
              </Link>
            </h3>
            <p className="mt-0.5 line-clamp-1 text-[0.9375rem] text-soft max-sm:hidden">
              {thread.excerpt}
            </p>
            <p className="mt-1 flex flex-wrap items-center gap-x-3 text-sm text-soft">
              {thread.pinned && <strong className="font-semibold text-ink">Pinned</strong>}
              {thread.locked && <strong className="font-semibold text-ink">Locked</strong>}
              {showCategory && (
                <Link
                  prefetch={false}
                  href={`/c/${thread.category.slug}`}
                  className="inline-flex min-h-6 items-center gap-1.5 font-medium text-ink underline-offset-3 hover:underline"
                >
                  <CategoryMark slug={thread.category.slug} small />
                  {thread.category.name}
                </Link>
              )}
              {showAuthor && <span>{thread.author.username}</span>}
              <span>
                <Time iso={thread.last_activity_at} />
                {thread.reply_count > 0 && (
                  <span className="max-sm:hidden"> by {thread.last_poster}</span>
                )}
              </span>
            </p>
          </div>
          <p className="thread-replies">
            {count(thread.reply_count)}{' '}
            <span>{thread.reply_count === 1 ? 'reply' : 'replies'}</span>
          </p>
        </li>
      ))}
    </ol>
  );
}
