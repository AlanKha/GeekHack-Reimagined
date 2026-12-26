import type { Metadata } from 'next';
import Link from 'next/link';
import { notFound } from 'next/navigation';
import { BoardStage } from '@/client/home-board';
import { CategoryMark } from '@/components/category-mark';
import { Empty } from '@/components/empty';
import { Keyboard } from '@/components/keyboard';
import { Pagination } from '@/components/pagination';
import { ThreadList } from '@/components/thread-list';
import { getCategories, getThreads } from '@/lib/api/server';
import type { Category } from '@/lib/api/types';
import { count } from '@/lib/format';
import { parsePage, withPage } from '@/lib/pagination';
import { OG_IMAGE, SITE_DESCRIPTION, SITE_NAME } from '@/lib/site';

type Props = { params: Promise<{ page: string }> };

// Nothing is rendered at build time, so building needs no API. The first visit fills the cache.
export const generateStaticParams = () => [];

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const page = parsePage((await params).page) ?? 1;
  return {
    title: page > 1 ? `Active threads, page ${page}` : { absolute: SITE_NAME },
    description: SITE_DESCRIPTION,
    alternates: { canonical: withPage('/', page) },
    openGraph: {
      url: withPage('/', page),
      title: SITE_NAME,
      description: SITE_DESCRIPTION,
      images: [OG_IMAGE],
    },
  };
}

export default async function HomePage({ params }: Props) {
  const page = parsePage((await params).page);
  if (!page) notFound();
  const [categories, threads] = await Promise.all([getCategories(), getThreads(page)]);
  if (!threads || (page > 1 && threads.data.length === 0)) notFound();

  return (
    <>
      {page === 1 ? <Hero /> : <h1 className="title mt-10">Active threads, page {page}</h1>}
      <div className="home-grid">
        {page === 1 && categories.length > 0 && <CategoryNav categories={categories} />}
        <div className="min-w-0">
          <div className="mb-2 flex items-center justify-between gap-4">
            <h2 id="threads" className="heading">
              Active threads
            </h2>
            <Link prefetch={false} href="/new" data-key="n" className="btn btn-primary">
              New thread
            </Link>
          </div>
          {threads.data.length > 0 ? (
            <ThreadList threads={threads.data} labelledBy="threads" />
          ) : (
            <Empty title="No threads yet">Start the first one.</Empty>
          )}
          <div className="mt-8">
            <Pagination path="/" page={page} total={threads.total_pages} />
          </div>
        </div>
      </div>
    </>
  );
}

function Hero() {
  return (
    <section aria-label="Introduction" className="bleed desk hero ks-pick">
      <div className="shell hero-inner">
        <div className="relative z-1">
          <h1>Keyboards, discussed at length.</h1>
          <p className="mt-4 max-w-sm text-lg leading-snug">
            Builds, switches, keycaps and group buys. Go on, press a key.
          </p>
          <div className="if-guest mt-6 flex flex-wrap gap-2.5">
            <Link prefetch={false} href="/login" className="desk-button desk-button-solid">
              Try the demo account
            </Link>
          </div>
        </div>
        <BoardStage>
          <Keyboard />
        </BoardStage>
      </div>
    </section>
  );
}

function CategoryNav({ categories }: { categories: readonly Category[] }) {
  return (
    <nav aria-label="Categories" className="category-nav">
      <ul>
        {categories.map((category) => (
          <li key={category.id}>
            <Link prefetch={false} href={`/c/${category.slug}`}>
              <CategoryMark slug={category.slug} />
              <span className="flex-1">{category.name}</span>
              <span className="tnum text-sm font-normal text-soft max-lg:hidden">
                {count(category.thread_count)}
                <span className="sr-only"> threads</span>
              </span>
            </Link>
          </li>
        ))}
      </ul>
    </nav>
  );
}
