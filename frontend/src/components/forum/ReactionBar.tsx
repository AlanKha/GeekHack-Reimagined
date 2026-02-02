import { Heart, ThumbsUp, Angry } from 'lucide-react';
import { cn } from '../../lib/utils/cn';
import type { PostSummary } from '../../lib/api/schemas';
import { useReactToPost } from '../../lib/api/hooks';
import { useAuth } from '../../lib/store/useAuth';
import Button from '../common/Button';

interface ReactionBarProps {
  post: PostSummary;
  className?: string;
}

export default function ReactionBar({ post, className }: ReactionBarProps) {
  const { user } = useAuth();
  const { mutate: reactToPost, isPending } = useReactToPost();

  const handleReaction = (reactionType: 'like' | 'love' | 'angry') => {
    if (!user) return;
    reactToPost({ post_id: post.id, reaction_type: reactionType });
  };

  return (
    <div className={cn('flex items-center gap-3', className)}>
      {/* Like button */}
      <Button
        variant="ghost"
        size="sm"
        onClick={() => handleReaction('like')}
        disabled={!user || isPending}
        className="h-8 gap-1 px-2 text-neutral-600 hover:text-blue-600 dark:text-neutral-400"
      >
        <ThumbsUp className="h-4 w-4" />
        <span>{post.like_count}</span>
      </Button>

      {/* Love button */}
      <Button
        variant="ghost"
        size="sm"
        onClick={() => handleReaction('love')}
        disabled={!user || isPending}
        className="h-8 gap-1 px-2 text-neutral-600 hover:text-red-600 dark:text-neutral-400"
      >
        <Heart className="h-4 w-4" />
      </Button>

      {/* Angry button */}
      <Button
        variant="ghost"
        size="sm"
        onClick={() => handleReaction('angry')}
        disabled={!user || isPending}
        className="h-8 gap-1 px-2 text-neutral-600 hover:text-orange-600 dark:text-neutral-400"
      >
        <Angry className="h-4 w-4" />
      </Button>

      {/* Total reaction count */}
      {post.reaction_count > 0 && (
        <span className="ml-2 text-xs text-neutral-500">
          {post.reaction_count} reactions
        </span>
      )}

      {!user && (
        <span className="ml-2 text-xs text-neutral-500">Login to react</span>
      )}
    </div>
  );
}
