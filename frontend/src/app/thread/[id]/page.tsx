'use client';

import { useThread } from '@/lib/api/hooks';
import { useParams } from 'next/navigation';
import PostCard from '@/components/PostCard';
import { Skeleton } from '@/components/common/Skeleton';
import { Alert, AlertDescription, AlertTitle } from '@/components/Alert';
import Pagination from '@/components/common/Pagination';
import { useState } from 'react';
import { CreatePost } from '@/components/CreatePost';
import { ApiError } from '@/lib/api/client';

export default function ThreadPage() {
  const params = useParams();
  const id = Number(params.id);
  const [page, setPage] = useState(1);
  const { data, error, isLoading } = useThread(id, page);

  if (isLoading) {
    return (
      <div className="space-y-4">
        <Skeleton className="h-8 w-3/4" />
        <div className="space-y-4">
          {[...Array(5)].map((_, i) => (
            <Skeleton key={i} className="h-24 w-full" />
          ))}
        </div>
      </div>
    );
  }

  if (error) {
    if (error instanceof ApiError && error.status === 404) {
      return (
        <Alert variant="destructive">
          <AlertTitle>Not Found</AlertTitle>
          <AlertDescription>
            The thread you are looking for does not exist.
          </AlertDescription>
        </Alert>
      );
    }

    return (
      <Alert variant="destructive">
        <AlertTitle>Error</AlertTitle>
        <AlertDescription>
          {error.message ||
            'Could not load the thread. Please try again later.'}
        </AlertDescription>
      </Alert>
    );
  }

  if (!data) {
    return null;
  }

  const { thread, posts } = data;

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-3xl font-bold">{thread.title}</h1>
      </div>

      <div className="space-y-4">
        {posts.data.map((post) => (
          <PostCard key={post.id} post={post} />
        ))}
      </div>

      <Pagination
        currentPage={posts.page}
        totalPages={posts.total_pages}
        onPageChange={setPage}
      />

      <CreatePost threadId={thread.id} />
    </div>
  );
}
