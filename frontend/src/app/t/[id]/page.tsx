import { Suspense } from 'react';
import { notFound } from 'next/navigation';
import Link from 'next/link';
import { ArrowLeft, Pin, Lock, Users } from 'lucide-react';
import { fetchThread } from '@/lib/api/server';
import PostItem from '@/components/forum/PostItem';
import Badge from '@/components/common/Badge';
import { Skeleton } from '@/components/common/Skeleton';
import ThreadPagination from './ThreadPagination';
import ReplySection from './ReplySection';

// Use dynamic rendering to avoid build-time data fetching
export const dynamic = 'force-dynamic';
export const revalidate = 30; // ISR: revalidate every 30 seconds

interface PageProps {
  params: Promise<{ id: string }>;
  searchParams: Promise<{ page?: string }>;
}

export async function generateMetadata({ params }: PageProps) {
  const { id } = await params;
  try {
    const { thread } = await fetchThread(parseInt(id, 10));
    return {
      title: `${thread.title} - GeekHack Reimagined`,
      description: `Thread by ${thread.username} in ${thread.category_name}`,
    };
  } catch {
    return {
      title: 'Thread Not Found - GeekHack Reimagined',
    };
  }
}

function ThreadSkeleton() {
  return (
    <div className="space-y-6">
      <div className="flex items-center gap-2">
        <Skeleton className="h-6 w-6" />
        <Skeleton className="h-5 w-24" />
      </div>

      <div>
        <Skeleton className="h-8 w-96 mb-2" />
        <Skeleton className="h-4 w-64" />
      </div>

      <div className="space-y-6">
        {Array.from({ length: 5 }).map((_, i) => (
          <div
            key={i}
            className="border-b border-neutral-200 pb-6 dark:border-neutral-800"
          >
            <div className="flex gap-4">
              <Skeleton className="h-12 w-12 rounded-full" />
              <div className="flex-1 space-y-2">
                <Skeleton className="h-4 w-32" />
                <Skeleton className="h-20 w-full" />
              </div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

async function ThreadContent({ id, page }: { id: number; page: number }) {
  try {
    const { thread, posts } = await fetchThread(id, page);
    const postList = posts?.data || [];

    return (
      <div className="space-y-6">
        {/* Breadcrumb */}
        <div className="flex items-center gap-2 text-sm text-neutral-600 dark:text-neutral-400">
          <Link
            href={`/c/${thread.category_name.toLowerCase().replace(/\s+/g, '-')}`}
            className="flex items-center gap-1 hover:text-neutral-900 dark:hover:text-neutral-100"
          >
            <ArrowLeft className="h-4 w-4" />
            {thread.category_name}
          </Link>
        </div>

        {/* Thread header */}
        <div className="space-y-4">
          <div className="flex items-start justify-between">
            <div className="flex-1">
              <div className="flex items-center gap-2 mb-2">
                {thread.pinned && (
                  <Badge variant="default" className="gap-1">
                    <Pin className="h-3 w-3" />
                    Pinned
                  </Badge>
                )}
                {thread.locked && (
                  <Badge variant="secondary" className="gap-1">
                    <Lock className="h-3 w-3" />
                    Locked
                  </Badge>
                )}
              </div>

              <h1 className="text-2xl font-bold text-neutral-900 dark:text-neutral-100">
                {thread.title}
              </h1>

              <div className="mt-2 flex items-center gap-4 text-sm text-neutral-600 dark:text-neutral-400">
                <span>by {thread.username}</span>
                <span>•</span>
                <span className="flex items-center gap-1">
                  <Users className="h-4 w-4" />
                  {thread.post_count} posts
                </span>
                <span>•</span>
                <span>{thread.views} views</span>
              </div>
            </div>
          </div>
        </div>

        {/* Posts */}
        {postList.length === 0 ? (
          <div className="text-center py-12 rounded-lg border border-neutral-200 bg-white dark:border-neutral-800 dark:bg-neutral-900">
            <div className="text-neutral-500 dark:text-neutral-400">
              No posts in this thread yet.
            </div>
          </div>
        ) : (
          <>
            <div className="rounded-lg border border-neutral-200 bg-white dark:border-neutral-800 dark:bg-neutral-900">
              <div className="divide-y divide-neutral-200 dark:divide-neutral-800">
                {postList.map((post) => (
                  <PostItem key={post.id} post={post} canModerate={false} />
                ))}
              </div>
            </div>

            {/* Pagination */}
            {posts && posts.total_pages > 1 && (
              <ThreadPagination
                currentPage={page}
                totalPages={posts.total_pages}
                threadId={id}
              />
            )}
          </>
        )}

        {/* Reply section (client component) */}
        <ReplySection threadId={id} isLocked={thread.locked} />
      </div>
    );
  } catch {
    notFound();
  }
}

export default async function ThreadPage({ params, searchParams }: PageProps) {
  const { id } = await params;
  const resolvedSearchParams = await searchParams;
  const page = parseInt(resolvedSearchParams.page || '1', 10);
  const threadId = parseInt(id, 10);

  if (isNaN(threadId)) {
    notFound();
  }

  return (
    <Suspense fallback={<ThreadSkeleton />}>
      <ThreadContent id={threadId} page={page} />
    </Suspense>
  );
}
