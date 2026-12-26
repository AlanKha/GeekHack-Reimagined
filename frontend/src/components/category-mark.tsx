import { keysetClass } from '@/lib/keysets';

/** A single cap on its desk mat, in the category's colours. */
export function CategoryMark({ slug, small = false }: { slug: string; small?: boolean }) {
  return (
    <span
      aria-hidden="true"
      className={`mark-tile ${keysetClass(slug)}`}
      data-small={small || undefined}
    />
  );
}
