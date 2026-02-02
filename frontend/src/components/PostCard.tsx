import { memo } from 'react';
import Link from 'next/link';

import { PostSummary } from '@/lib/api/schemas';

interface PostCardProps {
  post: PostSummary;
}

const PostCard = ({ post }: PostCardProps) => {
  const formattedDate = new Date(post.created_at).toLocaleDateString();

  return (
    <div className="bg-surface border border-outline rounded-lg p-4">
      <div className="flex items-start gap-4">
        {/* Vote buttons */}
        <div className="flex flex-col items-center space-y-1">
          <button className="text-neutral-500 hover:text-brand-500">
            <svg
              className="w-5 h-5"
              fill="none"
              stroke="currentColor"
              viewBox="0 0 24 24"
            >
              <path
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth={2}
                d="M5 15l7-7 7 7"
              />
            </svg>
          </button>
          <span className="font-bold text-sm">{post.like_count}</span>
          <button className="text-neutral-500 hover:text-blue-500">
            <svg
              className="w-5 h-5"
              fill="none"
              stroke="currentColor"
              viewBox="0 0 24 24"
            >
              <path
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth={2}
                d="M19 9l-7 7-7-7"
              />
            </svg>
          </button>
        </div>

        {/* Post content */}
        <div className="flex-1">
          <p className="text-xs text-neutral-500 dark:text-neutral-400 mb-2">
            Posted by{' '}
            <Link className="hover:underline" href={`/u/${post.username}`}>
              {post.username}
            </Link>{' '}
            on {formattedDate}
          </p>

          <div className="prose prose-sm dark:prose-invert max-w-none">
            {post.content}
          </div>

          {post.edited_at && (
            <p className="text-xs text-neutral-400 mt-2">
              (edited {new Date(post.edited_at).toLocaleDateString()})
            </p>
          )}

          <div className="flex items-center space-x-4 mt-3 text-sm text-neutral-500">
            <span className="flex items-center gap-1">
              <svg
                className="w-4 h-4"
                fill="none"
                stroke="currentColor"
                viewBox="0 0 24 24"
              >
                <path
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  strokeWidth={2}
                  d="M4.318 6.318a4.5 4.5 0 000 6.364L12 20.364l7.682-7.682a4.5 4.5 0 00-6.364-6.364L12 7.636l-1.318-1.318a4.5 4.5 0 00-6.364 0z"
                />
              </svg>
              {post.reaction_count} reactions
            </span>
          </div>
        </div>
      </div>
    </div>
  );
};

// Memoize to prevent unnecessary re-renders when parent re-renders
export default memo(PostCard);
