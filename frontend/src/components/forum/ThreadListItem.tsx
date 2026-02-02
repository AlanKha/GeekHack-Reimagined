import { memo } from 'react';
import Link from 'next/link';
import { ThreadSummary } from '@/lib/api/schemas';

interface ThreadListItemProps {
  thread: ThreadSummary;
}

const ThreadListItem = ({ thread }: ThreadListItemProps) => {
  return (
    <div className="p-4 bg-white dark:bg-neutral-800 rounded-lg shadow-md">
      <div className="flex justify-between items-center">
        <Link
          href={`/thread/${thread.id}`}
          className="text-lg font-semibold text-blue-500 hover:underline"
        >
          {thread.title}
        </Link>
        <div className="text-sm text-neutral-500 dark:text-neutral-400">
          <span>{thread.reply_count} replies</span>
          <span className="mx-2">|</span>
          <span>{thread.views} views</span>
        </div>
      </div>
      <div className="text-sm text-neutral-500 dark:text-neutral-400 mt-2">
        <span>Last post by {thread.last_post_user}</span>
        <span className="mx-2">|</span>
        <span>{new Date(thread.last_activity).toLocaleString()}</span>
      </div>
    </div>
  );
};

// Memoize to prevent unnecessary re-renders in lists
export default memo(ThreadListItem);
