import { memo } from 'react';
import Link from 'next/link';
import { MessageSquare, Eye, Clock, User } from 'lucide-react';
import { ThreadSummary } from '@/lib/api/schemas';
import { formatRelativeTime } from '@/lib/utils/time';

interface ThreadListItemProps {
  thread: ThreadSummary;
}

const ThreadListItem = ({ thread }: ThreadListItemProps) => {
  return (
    <Link
      href={`/t/${thread.id}`}
      className="group block relative overflow-hidden rounded-xl border border-surface-800/50 bg-surface-900/30 p-4 transition-all duration-200 hover:border-primary-500/30 hover:bg-surface-800/50"
    >
      {/* Hover glow */}
      <div className="absolute inset-0 bg-gradient-to-r from-primary-500/5 to-transparent opacity-0 group-hover:opacity-100 transition-opacity" />

      <div className="relative flex items-start gap-4">
        {/* Thread info */}
        <div className="flex-1 min-w-0">
          <h3 className="text-base font-medium text-surface-100 group-hover:text-primary-400 transition-colors line-clamp-1 mb-2">
            {thread.title}
          </h3>

          {/* Meta info */}
          <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-surface-500">
            {/* Reply count */}
            <div className="flex items-center gap-1">
              <MessageSquare className="w-3.5 h-3.5" />
              <span>
                <span className="font-medium text-surface-400">
                  {thread.reply_count}
                </span>{' '}
                replies
              </span>
            </div>

            {/* View count */}
            <div className="flex items-center gap-1">
              <Eye className="w-3.5 h-3.5" />
              <span>
                <span className="font-medium text-surface-400">
                  {thread.views || 0}
                </span>{' '}
                views
              </span>
            </div>

            {/* Last activity */}
            {thread.last_activity && (
              <div className="flex items-center gap-1">
                <Clock className="w-3.5 h-3.5" />
                <span>{formatRelativeTime(thread.last_activity)}</span>
              </div>
            )}
          </div>
        </div>

        {/* Last poster info */}
        {thread.last_post_user && (
          <div className="hidden sm:flex items-center gap-2 text-xs text-surface-500">
            <div className="flex items-center justify-center w-8 h-8 rounded-lg bg-surface-800 text-surface-400">
              <User className="w-4 h-4" />
            </div>
            <div className="text-right">
              <div className="text-surface-400 font-medium">
                {thread.last_post_user}
              </div>
              <div className="text-surface-600">last post</div>
            </div>
          </div>
        )}

        {/* Arrow indicator */}
        <div className="flex items-center justify-center w-8 h-8 rounded-lg bg-surface-800/50 text-surface-600 group-hover:bg-primary-500/20 group-hover:text-primary-400 transition-all opacity-0 group-hover:opacity-100">
          <span>→</span>
        </div>
      </div>
    </Link>
  );
};

export default memo(ThreadListItem);
