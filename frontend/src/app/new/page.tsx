import type { Metadata } from 'next';
import { NewThreadForm } from '@/client/new-thread-form';
import { getCategories } from '@/lib/api/server';
import { requireToken } from '@/lib/require-session';

export const metadata: Metadata = {
  title: 'New thread',
  description: 'Start a new thread.',
  robots: { index: false },
};

export default async function NewThreadPage({ searchParams }: PageProps<'/new'>) {
  const { category } = await searchParams;
  const selected = typeof category === 'string' ? category : '';
  await requireToken(selected ? `/new?category=${encodeURIComponent(selected)}` : '/new');
  const categories = await getCategories();
  return (
    <div className="w-full max-w-3xl pt-10">
      <h1 className="title mb-6">New thread</h1>
      <div>
        <NewThreadForm
          categories={categories.map(({ slug, name }) => ({ slug, name }))}
          selected={categories.some(({ slug }) => slug === selected) ? selected : ''}
        />
      </div>
    </div>
  );
}
