import Link from 'next/link';
import { formatRelativeTime } from '../../lib/utils/time';
import type { CategorySummary } from '../../lib/api/schemas';

interface CategoryCardProps {
  category: CategorySummary;
}

export default function CategoryCard({ category }: CategoryCardProps) {
  return (
    <Link
      href={`/c/${category.slug}`}
      className="block rounded-lg border bg-white p-4 shadow-sm transition-shadow hover:shadow-md dark:border-neutral-800 dark:bg-neutral-900"
    >
      <div className="flex items-start justify-between">
        <div className="flex-1">
          <h3 className="font-semibold text-neutral-900 dark:text-neutral-100">
            {category.name}
          </h3>
          <p className="mt-1 text-sm text-neutral-600 line-clamp-2 dark:text-neutral-400">
            {category.description}
          </p>
          {category.last_activity && (
            <p className="mt-2 text-xs text-neutral-500 dark:text-neutral-500">
              Last activity {formatRelativeTime(category.last_activity)}
            </p>
          )}
        </div>
        <div className="ml-4 text-right text-xs text-neutral-500 dark:text-neutral-500">
          <div className="font-medium">{category.thread_count}</div>
          <div>threads</div>
          <div className="mt-1 font-medium">{category.post_count}</div>
          <div>posts</div>
        </div>
      </div>
    </Link>
  );
}
