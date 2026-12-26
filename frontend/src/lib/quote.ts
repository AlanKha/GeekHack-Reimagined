import { postHref } from './pagination';

/** Markdown for quoting a post. Nested quotes are dropped, so threads do not turn into onions. */
export function quotePost(
  post: { content: string; author: string; threadId: number; number: number },
  limit = 1200,
): string {
  let text = post.content
    .split('\n')
    .filter((line) => !/^\s{0,3}>/.test(line))
    .join('\n')
    .trim()
    .replace(/\n{3,}/g, '\n\n');
  if (text.length > limit) text = `${text.slice(0, limit).trimEnd()}…`;
  const heading = `**${post.author.replace(/_/g, '\\_')}** in [#${post.number}](${postHref(post.threadId, post.number)}):`;
  return `${[heading, '', ...text.split('\n')].map((line) => `> ${line}`.trimEnd()).join('\n')}\n\n`;
}
