import Link from 'next/link';

export function Breadcrumb({ items }: { items: readonly { href: string; name: string }[] }) {
  return (
    <nav aria-label="Breadcrumb" className="mb-3 text-sm font-medium">
      <ol className="flex flex-wrap items-center gap-x-2 ">
        {items.map((item, index) => (
          <li key={item.href} className="flex items-center gap-x-2">
            {index > 0 && <span aria-hidden="true">/</span>}
            <Link
              prefetch={false}
              href={item.href}
              className="inline-flex min-h-6 items-center underline-offset-3 hover:underline"
            >
              {item.name}
            </Link>
          </li>
        ))}
      </ol>
    </nav>
  );
}
