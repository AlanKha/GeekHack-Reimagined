import type { Author, Post, Thread } from './api/types';
import { postHref, withPage } from './pagination';

const person = ({ username }: Author, site: string) => ({
  '@type': 'Person',
  name: username,
  url: `${site}/u/${username}`,
});

const likes = (post: Post) => ({
  '@type': 'InteractionCounter',
  interactionType: 'https://schema.org/LikeAction',
  userInteractionCount: Object.values(post.reactions).reduce((sum, value) => sum + value, 0),
});

/** https://developers.google.com/search/docs/appearance/structured-data/discussion-forum */
export function threadJsonLd(thread: Thread, posts: readonly Post[], page: number, site: string) {
  const opening = posts.find((post) => post.post_number === 1);
  return {
    '@context': 'https://schema.org',
    '@type': 'DiscussionForumPosting',
    '@id': `${site}/t/${thread.id}`,
    url: `${site}${withPage(`/t/${thread.id}`, page)}`,
    headline: thread.title,
    text: opening?.content ?? thread.excerpt,
    author: person(thread.author, site),
    datePublished: thread.created_at,
    ...(opening?.edited_at && { dateModified: opening.edited_at }),
    articleSection: thread.category.name,
    commentCount: thread.reply_count,
    interactionStatistic: [
      ...(opening ? [likes(opening)] : []),
      {
        '@type': 'InteractionCounter',
        interactionType: 'https://schema.org/CommentAction',
        userInteractionCount: thread.reply_count,
      },
    ],
    comment: posts
      .filter((post) => post.post_number > 1 && !post.deleted)
      .map((post) => ({
        '@type': 'Comment',
        url: `${site}${postHref(thread.id, post.post_number)}`,
        text: post.content,
        author: person(post.author, site),
        datePublished: post.created_at,
        interactionStatistic: likes(post),
      })),
  };
}
