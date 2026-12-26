import Link from 'next/link';
import { pageItems, withPage } from '@/lib/pagination';

type Props = {
  path: string;
  page: number;
  total: number;
  /** Tells two of them on one page apart. */
  label?: string;
};

export function Pagination({ path, page, total, label = 'Pages' }: Props) {
  if (total <= 1) return null;
  return (
    <nav aria-label={label} className="flex flex-wrap items-center gap-1.5">
      {page > 1 && (
        <Link
          prefetch={false}
          rel="prev"
          className="page-link tnum"
          href={withPage(path, page - 1)}
        >
          Previous
        </Link>
      )}
      {pageItems(page, total).map((item, index) =>
        item === 'gap' ? (
          <span key={`gap-${index}`} aria-hidden="true" className="px-1 text-soft">
            …
          </span>
        ) : (
          <Link
            key={item}
            prefetch={false}
            className="page-link tnum"
            href={withPage(path, item)}
            aria-current={item === page ? 'page' : undefined}
          >
            <span className="sr-only">Page </span>
            {item}
          </Link>
        ),
      )}
      {page < total && (
        <Link
          prefetch={false}
          rel="next"
          className="page-link tnum"
          href={withPage(path, page + 1)}
        >
          Next
        </Link>
      )}
    </nav>
  );
}
