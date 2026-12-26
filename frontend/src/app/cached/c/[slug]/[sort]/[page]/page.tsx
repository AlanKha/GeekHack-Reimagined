import type { Metadata } from 'next';
import Link from 'next/link';
import { notFound } from 'next/navigation';
import { Breadcrumb } from '@/components/breadcrumb';
import { Desk } from '@/components/desk';
import { Empty } from '@/components/empty';
import { Pagination } from '@/components/pagination';
import { ThreadList } from '@/components/thread-list';
import { getCategories, getThreads } from '@/lib/api/server';
import type { ThreadSort } from '@/lib/api/types';
import { plural } from '@/lib/format';
import { parsePage, withPage } from '@/lib/pagination';
import { OG_IMAGE } from '@/lib/site';

type Props = { params: Promise<{ slug: string; sort: string; page: string }> };

const SORTS = [
  ['active', 'Latest activity'],
  ['new', 'Newest'],
  ['top', 'Most reactions'],
] as const satisfies readonly (readonly [ThreadSort, string])[];

export const generateStaticParams = () => [];

async function load({ params }: Props) {
  const { slug, sort: rawSort, page: rawPage } = await params;
  const page = parsePage(rawPage);
  const sort = SORTS.find(([value]) => value === rawSort)?.[0];
  // The full list is already cached for the home page, so this needs no request of its own.
  const category = (await getCategories()).find((entry) => entry.slug === slug);
  if (!category || !page || !sort) notFound();
  return { category, page, sort, path: listPath(slug, sort) };
}

const listPath = (slug: string, sort: ThreadSort) =>
  `/c/${slug}${sort === 'active' ? '' : `?sort=${sort}`}`;

export async function generateMetadata(props: Props): Promise<Metadata> {
  const { category, page, path } = await load(props);
  const url = withPage(path, page);
  const title = page > 1 ? `${category.name}, page ${page}` : category.name;
  return {
    title,
    description: category.description,
    alternates: { canonical: url },
    openGraph: { url, title, description: category.description, images: [OG_IMAGE] },
  };
}

export default async function CategoryPage(props: Props) {
  const { category, page, sort, path } = await load(props);
  const threads = await getThreads(page, sort, category.slug);
  if (!threads || (page > 1 && threads.data.length === 0)) notFound();

  return (
    <>
      <Desk slug={category.slug}>
        <Breadcrumb items={[{ href: '/', name: 'Forum' }]} />
        <h1 id="threads" className="title">
          {category.name}
        </h1>
        <p className="mt-2 max-w-lg text-lg leading-snug">{category.description}</p>
        <p className="tnum mt-3 text-sm">
          {plural(category.thread_count, 'thread')}, {plural(category.post_count, 'post')}
        </p>
      </Desk>
      <div className="mt-6 mb-2 flex flex-wrap items-center justify-between gap-x-6 gap-y-2">
        <nav aria-label="Sort threads" className="-mx-2.5 flex flex-wrap gap-1">
          {SORTS.map(([value, label]) => (
            <Link
              key={value}
              prefetch={false}
              href={listPath(category.slug, value)}
              aria-current={value === sort ? 'true' : undefined}
              className="quiet aria-[current]:bg-raised aria-[current]:font-semibold aria-[current]:text-ink"
            >
              {label}
            </Link>
          ))}
        </nav>
        <Link
          prefetch={false}
          href={`/new?category=${category.slug}`}
          data-key="n"
          className="btn btn-primary"
        >
          New thread
        </Link>
      </div>
      {threads.data.length > 0 ? (
        <>
          <h2 className="sr-only">Threads</h2>
          <ThreadList threads={threads.data} showCategory={false} labelledBy="threads" />
        </>
      ) : (
        <Empty title="No threads here yet">Start the first one.</Empty>
      )}
      <div className="mt-8">
        <Pagination path={path} page={page} total={threads.total_pages} />
      </div>
    </>
  );
}
