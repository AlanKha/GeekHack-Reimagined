import { fullTime, shortTime } from '@/lib/time';

/** Relative time. client/site-behaviour.tsx keeps the text current. */
export function Time({ iso, className }: { iso: string; className?: string }) {
  return (
    <time dateTime={iso} title={fullTime(iso)} data-short="" className={className}>
      {shortTime(iso)}
    </time>
  );
}
