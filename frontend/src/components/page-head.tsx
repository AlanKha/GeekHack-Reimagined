import type { ReactNode } from 'react';

export function PageHead({
  title,
  children,
  action,
}: {
  title: ReactNode;
  children?: ReactNode;
  action?: ReactNode;
}) {
  return (
    <div className="mt-10 mb-6 flex flex-wrap items-end justify-between gap-x-6 gap-y-3">
      <div className="min-w-0 flex-1 basis-48">
        <h1 className="title">{title}</h1>
        {children}
      </div>
      {action}
    </div>
  );
}
