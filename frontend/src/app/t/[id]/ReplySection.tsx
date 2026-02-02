'use client';

import { useState } from 'react';
import { useRouter } from 'next/navigation';
import Link from 'next/link';
import { useAuth } from '@/lib/store/useAuth';
import { createPost } from '@/lib/api/endpoints';
import Button from '@/components/common/Button';

interface ReplySectionProps {
  threadId: number;
  isLocked: boolean;
}

export default function ReplySection({
  threadId,
  isLocked,
}: ReplySectionProps) {
  const { user } = useAuth();
  const router = useRouter();
  const [content, setContent] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async () => {
    if (!content.trim()) return;

    setIsSubmitting(true);
    setError(null);

    try {
      await createPost({ thread_id: threadId, content: content.trim() });
      setContent('');
      router.refresh(); // Refresh SSR data
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to post reply');
    } finally {
      setIsSubmitting(false);
    }
  };

  if (!user) {
    return (
      <div className="text-center py-8 rounded-lg border border-neutral-200 bg-white dark:border-neutral-800 dark:bg-neutral-900">
        <div className="text-neutral-600 dark:text-neutral-400 mb-4">
          Please log in to reply to this thread
        </div>
        <div className="flex items-center justify-center gap-2">
          <Link href="/auth/login">
            <Button variant="secondary">Login</Button>
          </Link>
          <Link href="/auth/register">
            <Button>Register</Button>
          </Link>
        </div>
      </div>
    );
  }

  if (isLocked) {
    return (
      <div className="text-center py-8 rounded-lg border border-neutral-200 bg-white dark:border-neutral-800 dark:bg-neutral-900">
        <div className="text-neutral-500 dark:text-neutral-400">
          This thread is locked and no longer accepts replies.
        </div>
      </div>
    );
  }

  return (
    <div className="rounded-lg border border-neutral-200 bg-white p-6 dark:border-neutral-800 dark:bg-neutral-900">
      <h3 className="text-lg font-semibold text-neutral-900 dark:text-neutral-100 mb-4">
        Reply to this thread
      </h3>
      <div className="space-y-4">
        {error && (
          <div className="p-3 rounded-md bg-red-50 text-red-700 dark:bg-red-900/20 dark:text-red-400">
            {error}
          </div>
        )}
        <textarea
          value={content}
          onChange={(e) => setContent(e.target.value)}
          className="w-full min-h-[120px] rounded-md border border-neutral-200 bg-neutral-50 p-3 text-sm focus:border-brand-500 focus:outline-none focus:ring-1 focus:ring-brand-500 dark:border-neutral-700 dark:bg-neutral-800 dark:text-neutral-100"
          placeholder="Write your reply... Markdown supported"
          disabled={isSubmitting}
        />
        <div className="flex justify-end">
          <Button
            onClick={handleSubmit}
            disabled={isSubmitting || !content.trim()}
          >
            {isSubmitting ? 'Posting...' : 'Post Reply'}
          </Button>
        </div>
      </div>
    </div>
  );
}
