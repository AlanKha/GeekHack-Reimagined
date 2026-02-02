'use client';

import { formatDate } from '../../lib/utils/time';
import type { PostSummary } from '../../lib/api/schemas';
import Avatar from '../common/Avatar';
import ReactionBar from '@/components/forum/ReactionBar';
import ReactMarkdown from 'react-markdown';
import rehypeSanitize from 'rehype-sanitize';

interface PostItemProps {
  post: PostSummary;
  canModerate?: boolean;
}

export default function PostItem({ post, canModerate }: PostItemProps) {
  if (post.is_deleted && !canModerate) {
    return (
      <article className="grid grid-cols-1 gap-4 border-b border-neutral-200 py-6 dark:border-neutral-800 md:grid-cols-12">
        <div className="md:col-span-12">
          <div className="rounded-lg bg-neutral-50 p-4 text-center text-neutral-500 dark:bg-neutral-900">
            This post has been deleted.
          </div>
        </div>
      </article>
    );
  }

  return (
    <article
      id={`post-${post.id}`}
      className="grid grid-cols-1 gap-4 border-b border-neutral-200 py-6 last:border-b-0 dark:border-neutral-800 md:grid-cols-12"
    >
      {/* User info sidebar */}
      <aside className="md:col-span-3 lg:col-span-2">
        <div className="flex items-center gap-3 md:flex-col md:items-center md:text-center">
          <Avatar
            src={post.user_avatar}
            alt={post.username}
            fallback={post.username}
            size="lg"
            className="md:mb-2"
          />
          <div>
            <div className="font-medium text-neutral-900 dark:text-neutral-100">
              {post.username}
            </div>
            {/* You could add user role, post count, etc. here */}
          </div>
        </div>
      </aside>

      {/* Post content */}
      <div className="md:col-span-9 lg:col-span-10">
        {/* Post header */}
        <header className="mb-3 flex items-center justify-between border-b border-neutral-100 pb-2 dark:border-neutral-800">
          <div className="flex items-center gap-2 text-sm text-neutral-600 dark:text-neutral-400">
            <span className="font-medium">#{post.post_number}</span>
            <span>•</span>
            <time dateTime={post.created_at}>
              {formatDate(post.created_at)}
            </time>
          </div>
          {post.edited_at && (
            <div className="text-xs text-neutral-500">
              edited {formatDate(post.edited_at)}
            </div>
          )}
        </header>

        {/* Post content */}
        {post.is_deleted ? (
          <div className="mb-4 rounded-lg bg-neutral-50 p-4 text-neutral-500 dark:bg-neutral-900">
            <em>This post has been deleted by a moderator.</em>
          </div>
        ) : (
          <div className="prose prose-neutral max-w-none dark:prose-invert">
            <ReactMarkdown rehypePlugins={[rehypeSanitize]}>
              {post.content}
            </ReactMarkdown>
          </div>
        )}

        {/* Reactions and actions */}
        {!post.is_deleted && <ReactionBar post={post} className="mt-4" />}
      </div>
    </article>
  );
}
