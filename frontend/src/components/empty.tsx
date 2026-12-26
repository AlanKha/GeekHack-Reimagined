import type { ReactNode } from 'react';

export function Empty({ title, children }: { title: string; children?: ReactNode }) {
  return (
    <div className="rounded-2xl bg-raised px-5 py-14 text-center">
      <p className="text-lg font-semibold">{title}</p>
      {children && <div className="mt-1.5 text-soft">{children}</div>}
    </div>
  );
}
