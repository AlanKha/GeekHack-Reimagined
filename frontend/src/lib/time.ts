const DAY = 86_400_000;
const zone = { timeZone: 'UTC' } as const;
const dayMonth = new Intl.DateTimeFormat('en-GB', { day: 'numeric', month: 'short', ...zone });
const monthYear = new Intl.DateTimeFormat('en-GB', { month: 'short', year: 'numeric', ...zone });
const full = new Intl.DateTimeFormat('en-GB', { dateStyle: 'medium', timeStyle: 'short', ...zone });

/** "now", "12m", "5h", "3d", then "14 Mar", then "Mar 2024". */
export function shortTime(iso: string, now = Date.now()): string {
  const date = new Date(iso);
  const age = now - date.getTime();
  if (age < 60_000) return 'now';
  if (age < 3_600_000) return `${Math.floor(age / 60_000)}m`;
  if (age < DAY) return `${Math.floor(age / 3_600_000)}h`;
  if (age < 7 * DAY) return `${Math.floor(age / DAY)}d`;
  return age < 300 * DAY ? dayMonth.format(date) : monthYear.format(date);
}

export const fullTime = (iso: string) => `${full.format(new Date(iso))} UTC`;
export const joinedDate = (iso: string) => monthYear.format(new Date(iso));
