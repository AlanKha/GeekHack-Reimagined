'use client';

import { formatDate } from '../../lib/utils/time';
import type { PostSummary } from '../../lib/api/schemas';
import Avatar from '../common/Avatar';
import ReactionBar from '@/components/forum/ReactionBar';
import ReactMarkdown from 'react-markdown';
import rehypeSanitize from 'rehype-sanitize';
import { Clock, Edit3, Hash, AlertTriangle } from 'lucide-react';

interface PostItemProps {
  post: PostSummary;
  canModerate?: boolean;
}

export default function PostItem({ post, canModerate }: PostItemProps) {
  if (post.is_deleted && !canModerate) {
    return (
      <article className="rounded-xl border border-surface-800/30 bg-surface-900/20 p-6">
        <div className="flex items-center justify-center gap-3 text-surface-500">
          <AlertTriangle className="w-5 h-5" />
          <span className="text-sm">This post has been deleted.</span>
        </div>
      </article>
    );
  }

  return (
    <article
      id={`post-${post.id}`}
      className="group relative rounded-xl border border-surface-800/50 bg-surface-900/30 overflow-hidden transition-colors hover:border-surface-700/50"
    >
      {/* Post header bar */}
      <div className="flex items-center justify-between px-5 py-3 bg-surface-800/30 border-b border-surface-800/50">
        <div className="flex items-center gap-3">
          {/* Post number badge */}
          <div className="flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-surface-800/50 text-xs font-mono text-surface-400">
            <Hash className="w-3 h-3" />
            {post.post_number}
          </div>

          {/* Timestamp */}
          <div className="flex items-center gap-1.5 text-xs text-surface-500">
            <Clock className="w-3 h-3" />
            <time dateTime={post.created_at}>
              {formatDate(post.created_at)}
            </time>
          </div>
        </div>

        {/* Edited indicator */}
        {post.edited_at && (
          <div className="flex items-center gap-1.5 text-xs text-surface-600">
            <Edit3 className="w-3 h-3" />
            <span>edited {formatDate(post.edited_at)}</span>
          </div>
        )}
      </div>

      {/* Post content area */}
      <div className="flex flex-col md:flex-row">
        {/* User sidebar */}
        <aside className="flex-shrink-0 p-5 md:w-40 md:border-r md:border-surface-800/30 bg-surface-800/10">
          <div className="flex md:flex-col items-center md:items-center gap-3 md:text-center">
            <Avatar
              src={post.user_avatar}
              alt={post.username}
              fallback={post.username}
              size="lg"
              className="ring-2 ring-surface-800 ring-offset-2 ring-offset-surface-900"
            />
            <div>
              <div className="font-medium text-surface-200 group-hover:text-primary-400 transition-colors">
                {post.username}
              </div>
              <div className="text-xs text-surface-500 mt-0.5">Member</div>
            </div>
          </div>
        </aside>

        {/* Post content */}
        <div className="flex-1 p-5">
          {post.is_deleted ? (
            <div className="flex items-center gap-3 p-4 rounded-lg bg-surface-800/30 text-surface-500">
              <AlertTriangle className="w-5 h-5 text-yellow-500/70" />
              <em>This post has been deleted by a moderator.</em>
            </div>
          ) : (
            <div className="prose prose-invert prose-sm max-w-none text-surface-300 leading-relaxed">
              <ReactMarkdown rehypePlugins={[rehypeSanitize]}>
                {post.content}
              </ReactMarkdown>
            </div>
          )}

          {/* Reactions */}
          {!post.is_deleted && (
            <div className="mt-5 pt-4 border-t border-surface-800/30">
              <ReactionBar post={post} />
            </div>
          )}
        </div>
      </div>
    </article>
  );
}
