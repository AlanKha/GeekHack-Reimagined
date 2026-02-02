'use client';

import { useState } from 'react';
import { useCreatePost } from '@/lib/api/hooks';
import Button from '@/components/common/Button';

interface CreatePostProps {
  threadId: number;
}

export const CreatePost = ({ threadId }: CreatePostProps) => {
  const [content, setContent] = useState('');
  const createPostMutation = useCreatePost();

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    createPostMutation.mutate({ thread_id: threadId, content });
    setContent('');
  };

  return (
    <form onSubmit={handleSubmit} className="mt-6">
      <textarea
        value={content}
        onChange={(e) => setContent(e.target.value)}
        className="w-full p-2 border rounded-md bg-white dark:bg-neutral-800 border-neutral-300 dark:border-neutral-700"
        placeholder="Write a reply..."
        rows={4}
      />
      <div className="mt-2 flex justify-end">
        <Button type="submit" disabled={createPostMutation.isPending}>
          {createPostMutation.isPending ? 'Replying...' : 'Reply'}
        </Button>
      </div>
    </form>
  );
};
