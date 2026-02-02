'use client';

import { useCategories } from '../../lib/api/hooks';
import CategoryCard from '../../components/forum/CategoryCard';
import { Skeleton } from '../../components/common/Skeleton';

export default function CategoryListPage() {
  const { data, isLoading, error } = useCategories();

  if (isLoading) {
    return (
      <div className="space-y-6">
        <div>
          <h1 className="text-2xl font-bold text-neutral-900 dark:text-neutral-100">
            Forum Categories
          </h1>
          <p className="mt-2 text-neutral-600 dark:text-neutral-400">
            Discover discussions across different topics
          </p>
        </div>

        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {Array.from({ length: 6 }).map((_, i) => (
            <Skeleton key={i} className="h-32" />
          ))}
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="text-center py-12">
        <div className="text-red-600 dark:text-red-400">
          Failed to load categories: {error.message}
        </div>
      </div>
    );
  }

  const categories = data?.data || [];

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-neutral-900 dark:text-neutral-100">
          Forum Categories
        </h1>
        <p className="mt-2 text-neutral-600 dark:text-neutral-400">
          Discover discussions across different topics
        </p>
      </div>

      {categories.length === 0 ? (
        <div className="text-center py-12">
          <div className="text-neutral-500 dark:text-neutral-400">
            No categories available yet.
          </div>
        </div>
      ) : (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {categories.map((category) => (
            <CategoryCard key={category.id} category={category} />
          ))}
        </div>
      )}
    </div>
  );
}
