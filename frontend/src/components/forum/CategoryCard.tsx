import Link from 'next/link';
import { MessageSquare, Users, Clock } from 'lucide-react';
import { formatRelativeTime } from '../../lib/utils/time';
import type { CategorySummary } from '../../lib/api/schemas';

interface CategoryCardProps {
  category: CategorySummary;
}

export default function CategoryCard({ category }: CategoryCardProps) {
  return (
    <Link
      href={`/c/${category.slug}`}
      className="group block relative overflow-hidden rounded-2xl border border-surface-800/50 bg-surface-900/50 backdrop-blur-sm p-5 transition-all duration-300 hover:border-primary-500/30 hover:bg-surface-800/50 card-hover gradient-border"
    >
      {/* Glow effect on hover */}
      <div className="absolute inset-0 bg-gradient-to-br from-primary-500/5 to-transparent opacity-0 group-hover:opacity-100 transition-opacity duration-300" />

      <div className="relative">
        {/* Category header */}
        <div className="flex items-start justify-between gap-4 mb-3">
          <div className="flex-1 min-w-0">
            <h3 className="text-lg font-semibold text-surface-100 group-hover:text-primary-400 transition-colors truncate">
              {category.name}
            </h3>
            <p className="mt-1 text-sm text-surface-400 line-clamp-2 leading-relaxed">
              {category.description}
            </p>
          </div>

          {/* Category icon placeholder - decorative */}
          <div className="flex-shrink-0 w-10 h-10 rounded-xl bg-gradient-to-br from-primary-500/20 to-accent-500/20 flex items-center justify-center">
            <MessageSquare className="w-5 h-5 text-primary-400" />
          </div>
        </div>

        {/* Stats row */}
        <div className="flex items-center gap-4 mt-4 pt-4 border-t border-surface-800/50">
          {/* Thread count */}
          <div className="flex items-center gap-1.5 text-surface-400">
            <MessageSquare className="w-3.5 h-3.5" />
            <span className="text-xs">
              <span className="font-medium text-surface-300">
                {category.thread_count}
              </span>{' '}
              threads
            </span>
          </div>

          {/* Post count */}
          <div className="flex items-center gap-1.5 text-surface-400">
            <Users className="w-3.5 h-3.5" />
            <span className="text-xs">
              <span className="font-medium text-surface-300">
                {category.post_count}
              </span>{' '}
              posts
            </span>
          </div>

          {/* Last activity */}
          {category.last_activity &&
            category.last_activity !== '0001-01-01T00:00:00Z' && (
              <div className="flex items-center gap-1.5 text-surface-500 ml-auto">
                <Clock className="w-3.5 h-3.5" />
                <span className="text-xs">
                  {formatRelativeTime(category.last_activity)}
                </span>
              </div>
            )}
        </div>
      </div>

      {/* Animated arrow indicator */}
      <div className="absolute right-4 top-1/2 -translate-y-1/2 opacity-0 group-hover:opacity-100 group-hover:translate-x-0 translate-x-2 transition-all duration-300">
        <div className="w-8 h-8 rounded-lg bg-primary-500/20 flex items-center justify-center">
          <span className="text-primary-400 text-lg">→</span>
        </div>
      </div>
    </Link>
  );
}
