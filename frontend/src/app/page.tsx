import { Suspense } from 'react';
import { fetchCategories } from '@/lib/api/server';
import CategoryCard from '@/components/forum/CategoryCard';
import { Skeleton } from '@/components/common/Skeleton';
import { Keyboard, Zap, Users, MessageSquare } from 'lucide-react';

export const dynamic = 'force-dynamic';
export const revalidate = 300;

function CategoriesSkeleton() {
  return (
    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      {Array.from({ length: 6 }).map((_, i) => (
        <Skeleton key={i} className="h-40 rounded-2xl" />
      ))}
    </div>
  );
}

async function CategoryList() {
  const data = await fetchCategories();
  const categories = data?.data || [];

  if (categories.length === 0) {
    return (
      <div className="text-center py-16">
        <div className="inline-flex items-center justify-center w-16 h-16 rounded-2xl bg-surface-800/50 mb-4">
          <MessageSquare className="w-8 h-8 text-surface-500" />
        </div>
        <h3 className="text-lg font-medium text-surface-300 mb-2">
          No categories yet
        </h3>
        <p className="text-surface-500">Check back soon for discussions.</p>
      </div>
    );
  }

  return (
    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      {categories.map((category, index) => (
        <div
          key={category.id}
          className="animate-fade-in-up"
          style={{ animationDelay: `${index * 100}ms` }}
        >
          <CategoryCard category={category} />
        </div>
      ))}
    </div>
  );
}

const stats = [
  { label: 'Active Members', value: '12K+', icon: Users },
  { label: 'Discussions', value: '45K+', icon: MessageSquare },
  { label: 'Keyboards Built', value: '8K+', icon: Keyboard },
];

export default function Home() {
  return (
    <div className="space-y-12">
      {/* Hero section */}
      <section className="relative py-12 lg:py-20">
        {/* Background decoration */}
        <div className="absolute inset-0 overflow-hidden pointer-events-none">
          <div className="absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 w-[600px] h-[600px] bg-gradient-to-r from-primary-500/10 via-transparent to-accent-500/10 rounded-full blur-3xl" />
        </div>

        <div className="relative text-center max-w-4xl mx-auto">
          {/* Badge */}
          <div className="inline-flex items-center gap-2 px-4 py-2 rounded-full bg-primary-500/10 border border-primary-500/20 text-primary-400 text-sm font-medium mb-6">
            <Zap className="w-4 h-4" />
            <span>The #1 Mechanical Keyboard Community</span>
          </div>

          {/* Main heading */}
          <h1 className="text-4xl sm:text-5xl lg:text-6xl font-bold text-surface-100 mb-6 tracking-tight">
            Welcome to{' '}
            <span className="relative">
              <span className="bg-gradient-to-r from-primary-400 via-primary-300 to-accent-400 bg-clip-text text-transparent">
                GeekHack
              </span>
              <span className="absolute -inset-1 bg-gradient-to-r from-primary-500/20 to-accent-500/20 blur-xl -z-10" />
            </span>
          </h1>

          {/* Subtitle */}
          <p className="text-lg sm:text-xl text-surface-400 max-w-2xl mx-auto mb-10 leading-relaxed">
            Discover the latest mechanical keyboards, share your custom builds,
            join group buys, and connect with fellow enthusiasts in the premier
            keyboard community.
          </p>

          {/* CTA buttons */}
          <div className="flex flex-col sm:flex-row items-center justify-center gap-4 mb-12">
            <a
              href="/auth/register"
              className="keycap inline-flex items-center gap-2 px-6 py-3 rounded-xl bg-gradient-to-r from-primary-500 to-primary-600 text-white font-medium shadow-lg shadow-primary-500/25 hover:shadow-primary-500/40 transition-all"
            >
              <Keyboard className="w-5 h-5" />
              Join the Community
            </a>
            <a
              href="/categories"
              className="inline-flex items-center gap-2 px-6 py-3 rounded-xl border border-surface-700 text-surface-300 font-medium hover:bg-surface-800/50 hover:border-surface-600 transition-all"
            >
              Browse Discussions
            </a>
          </div>

          {/* Stats */}
          <div className="flex flex-wrap items-center justify-center gap-8 lg:gap-12">
            {stats.map((stat) => (
              <div key={stat.label} className="flex items-center gap-3">
                <div className="flex items-center justify-center w-10 h-10 rounded-lg bg-surface-800/50 text-primary-400">
                  <stat.icon className="w-5 h-5" />
                </div>
                <div className="text-left">
                  <div className="text-xl font-bold text-surface-100 font-mono">
                    {stat.value}
                  </div>
                  <div className="text-xs text-surface-500">{stat.label}</div>
                </div>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* Categories section */}
      <section className="space-y-6">
        <div className="flex items-end justify-between">
          <div>
            <h2 className="text-2xl font-bold text-surface-100 mb-2">
              Forum Categories
            </h2>
            <p className="text-surface-400">
              Explore discussions across different topics
            </p>
          </div>
          <a
            href="/categories"
            className="hidden sm:inline-flex items-center gap-1 text-sm font-medium text-primary-400 hover:text-primary-300 transition-colors"
          >
            View all
            <span aria-hidden="true">→</span>
          </a>
        </div>

        <Suspense fallback={<CategoriesSkeleton />}>
          <CategoryList />
        </Suspense>
      </section>
    </div>
  );
}
