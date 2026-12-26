import Link from 'next/link';
import { PostInteractive } from '@/client/post-interactive';
import type { Post as PostData } from '@/lib/api/types';
import { renderMarkdown } from '@/lib/markdown';
import { postHref } from '@/lib/pagination';
import { Avatar } from './avatar';
import { RoleLabel } from './role-label';
import { Time } from './time';

export function Post({ post, locked }: { post: PostData; locked: boolean }) {
  const { author, post_number: number } = post;
  const titleId = `post-${number}-title`;
  const title = (
    <h2 id={titleId} className="sr-only">
      Post {number} by {author.username}
    </h2>
  );

  if (post.deleted) {
    return (
      <article
        id={`post-${number}`}
        aria-labelledby={titleId}
        tabIndex={-1}
        data-nav=""
        className="post py-5 text-sm text-soft"
      >
        {title}
        <p>Post #{number} was deleted.</p>
      </article>
    );
  }

  return (
    <article
      id={`post-${number}`}
      aria-labelledby={titleId}
      tabIndex={-1}
      data-nav=""
      className="post post-grid"
    >
      {title}
      <Avatar username={author.username} />
      <div className="post-head">
        <Link
          prefetch={false}
          href={`/u/${author.username}`}
          className="inline-flex min-h-6 items-center text-base font-semibold break-all text-ink underline-offset-3 hover:underline"
        >
          {author.username}
        </Link>
        <RoleLabel role={author.role} />
        <Time iso={post.created_at} />
        {post.edited_at && (
          <span>
            edited <Time iso={post.edited_at} />
          </span>
        )}
        <a
          href={postHref(post.thread_id, number)}
          className="tnum ml-auto inline-flex min-h-6 min-w-6 items-center justify-end hover:text-ink hover:underline"
        >
          <span className="sr-only">Link to post </span>#{number}
        </a>
      </div>
      <div className="post-body">
        <PostInteractive
          id={post.id}
          number={number}
          threadId={post.thread_id}
          author={author.username}
          reactions={post.reactions}
          locked={locked}
        >
          <div
            className="content"
            dangerouslySetInnerHTML={{ __html: renderMarkdown(post.content) }}
          />
          {post.author_signature && (
            <p className="mt-5 max-w-[42rem] text-sm text-soft italic">
              <span className="sr-only">Signature: </span>
              {post.author_signature}
            </p>
          )}
        </PostInteractive>
      </div>
    </article>
  );
}
