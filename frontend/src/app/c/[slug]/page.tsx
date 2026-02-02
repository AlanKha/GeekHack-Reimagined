import { Suspense } from 'react';
import { notFound } from 'next/navigation';
import { fetchCategoryBySlug } from '@/lib/api/server';
import ThreadListItem from '@/components/forum/ThreadListItem';
import { Skeleton } from '@/components/common/Skeleton';
import CategoryPagination from './CategoryPagination';

// Use dynamic rendering to avoid build-time data fetching
export const dynamic = 'force-dynamic';
export const revalidate = 60; // ISR: revalidate every minute

interface PageProps {
  params: Promise<{ slug: string }>;
  searchParams: Promise<{ page?: string }>;
}

export async function generateMetadata({ params }: PageProps) {
  const { slug } = await params;
  try {
    const { category } = await fetchCategoryBySlug(slug);
    return {
      title: `${category.name} - GeekHack Reimagined`,
      description: category.description,
    };
  } catch {
    return {
      title: 'Category Not Found - GeekHack Reimagined',
    };
  }
}

function ThreadsSkeleton() {
  return (
    <div className="space-y-2">
      {[...Array(10)].map((_, i) => (
        <Skeleton key={i} className="h-16 w-full" />
      ))}
    </div>
  );
}

async function CategoryContent({ slug, page }: { slug: string; page: number }) {
  try {
    const { category, threads } = await fetchCategoryBySlug(slug, page);

    return (
      <div className="space-y-6">
        <div>
          <h1 className="text-3xl font-bold text-neutral-900 dark:text-neutral-100">
            {category.name}
          </h1>
          <p className="text-neutral-500 dark:text-neutral-400">
            {category.description}
          </p>
        </div>

        {threads.data.length === 0 ? (
          <div className="text-center py-12">
            <div className="text-neutral-500 dark:text-neutral-400">
              No threads in this category yet.
            </div>
          </div>
        ) : (
          <>
            <div className="space-y-2">
              {threads.data.map((thread) => (
                <ThreadListItem key={thread.id} thread={thread} />
              ))}
            </div>

            <CategoryPagination
              currentPage={threads.page}
              totalPages={threads.total_pages}
              slug={slug}
            />
          </>
        )}
      </div>
    );
  } catch {
    notFound();
  }
}

export default async function CategoryPage({
  params,
  searchParams,
}: PageProps) {
  const { slug } = await params;
  const resolvedSearchParams = await searchParams;
  const page = parseInt(resolvedSearchParams.page || '1', 10);

  return (
    <Suspense fallback={<ThreadsSkeleton />}>
      <CategoryContent slug={slug} page={page} />
    </Suspense>
  );
}
