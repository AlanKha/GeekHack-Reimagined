import type { MetadataRoute } from 'next';
import { getCategories, getThreads } from '@/lib/api/server';
import { env } from '@/lib/env';

// Rendered per request from cached API reads, so a build never needs the API.
export const dynamic = 'force-dynamic';

const PER_PAGE = 100;
const MAX_PAGES = 20;

/** Categories and the 2,000 threads with the latest activity. */
export default async function sitemap(): Promise<MetadataRoute.Sitemap> {
  const [categories, first] = await Promise.all([
    getCategories(),
    getThreads(1, 'active', undefined, PER_PAGE),
  ]);
  const rest = await Promise.all(
    Array.from({ length: Math.min(first?.total_pages ?? 1, MAX_PAGES) - 1 }, (_, index) =>
      getThreads(index + 2, 'active', undefined, PER_PAGE),
    ),
  );
  const threads = [first, ...rest].flatMap((page) => page?.data ?? []);
  return [
    { url: `${env.siteUrl}/`, lastModified: threads[0]?.last_activity_at },
    ...categories.map((category) => ({
      url: `${env.siteUrl}/c/${category.slug}`,
      lastModified: category.latest_thread?.last_activity_at,
    })),
    ...threads.map((thread) => ({
      url: `${env.siteUrl}/t/${thread.id}`,
      lastModified: thread.last_activity_at,
    })),
  ];
}
