import { Suspense } from 'react';
import { fetchCategories } from '@/lib/api/server';
import CategoryCard from '@/components/forum/CategoryCard';
import { Skeleton } from '@/components/common/Skeleton';

// Use dynamic rendering to avoid build-time data fetching
export const dynamic = 'force-dynamic';
export const revalidate = 300; // ISR: revalidate every 5 minutes

function CategoriesSkeleton() {
  return (
    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      {Array.from({ length: 6 }).map((_, i) => (
        <Skeleton key={i} className="h-32" />
      ))}
    </div>
  );
}

async function CategoryList() {
  const data = await fetchCategories();
  const categories = data?.data || [];

  if (categories.length === 0) {
    return (
      <div className="text-center py-12">
        <div className="text-neutral-500 dark:text-neutral-400">
          No categories available yet.
        </div>
      </div>
    );
  }

  return (
    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      {categories.map((category) => (
        <CategoryCard key={category.id} category={category} />
      ))}
    </div>
  );
}

export default function Home() {
  return (
    <div className="space-y-8">
      {/* Hero section */}
      <div className="text-center py-12">
        <h1 className="text-4xl font-bold text-neutral-900 dark:text-neutral-100 mb-4">
          Welcome to GeekHack Reimagined
        </h1>
        <p className="text-xl text-neutral-600 dark:text-neutral-400 max-w-2xl mx-auto">
          The premier destination for keyboard enthusiasts. Discover the latest
          mechanical keyboards, share your builds, and connect with fellow
          enthusiasts.
        </p>
      </div>

      {/* Categories section */}
      <div className="space-y-6">
        <div>
          <h2 className="text-2xl font-bold text-neutral-900 dark:text-neutral-100">
            Forum Categories
          </h2>
          <p className="mt-2 text-neutral-600 dark:text-neutral-400">
            Discover discussions across different topics
          </p>
        </div>

        <Suspense fallback={<CategoriesSkeleton />}>
          <CategoryList />
        </Suspense>
      </div>
    </div>
  );
}
