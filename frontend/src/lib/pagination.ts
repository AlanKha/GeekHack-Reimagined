export type PageItem = number | 'gap';

/** First, last, current and its neighbours. A gap always hides at least two pages. */
export function pageItems(current: number, total: number): PageItem[] {
  const wanted = [...new Set([1, current - 1, current, current + 1, total])]
    .filter((page) => page >= 1 && page <= total)
    .sort((a, b) => a - b);
  const items: PageItem[] = [];
  let previous = 0;
  for (const page of wanted) {
    if (page - previous === 2) items.push(page - 1);
    else if (page - previous > 2) items.push('gap');
    items.push(page);
    previous = page;
  }
  return items;
}

/** Tombstones keep their number, so a post's page follows from its number alone. */
export const pageOfPost = (postNumber: number, perPage: number) =>
  Math.max(1, Math.ceil(postNumber / perPage));

export function postHref(threadId: number | string, postNumber: number, perPage = 20): string {
  const page = pageOfPost(postNumber, perPage);
  return `/t/${threadId}${page > 1 ? `?page=${page}` : ''}#post-${postNumber}`;
}

/** Page numbers from a URL. Anything that is not a positive whole number means "not found". */
export function parsePage(value: string | string[] | undefined): number | null {
  if (value === undefined) return 1;
  return typeof value === 'string' && /^[1-9]\d{0,5}$/.test(value) ? Number(value) : null;
}

export function withPage(path: string, page: number): string {
  if (page <= 1) return path;
  return `${path}${path.includes('?') ? '&' : '?'}page=${page}`;
}
