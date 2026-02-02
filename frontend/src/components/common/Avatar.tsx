import Image from 'next/image';
import { cn } from '../../lib/utils/cn';

export interface AvatarProps {
  size?: 'sm' | 'md' | 'lg' | 'xl';
  src?: string;
  alt?: string;
  fallback?: string;
  className?: string;
}

export default function Avatar({
  className,
  size = 'md',
  src,
  alt,
  fallback,
}: AvatarProps) {
  const sizes = {
    sm: 'h-8 w-8',
    md: 'h-10 w-10',
    lg: 'h-12 w-12',
    xl: 'h-16 w-16',
  } as const;

  const textSizes = {
    sm: 'text-xs',
    md: 'text-sm',
    lg: 'text-base',
    xl: 'text-lg',
  } as const;

  if (!src) {
    return (
      <div
        className={cn(
          'inline-flex items-center justify-center rounded-full bg-neutral-100 dark:bg-neutral-800',
          sizes[size],
          textSizes[size],
          className,
        )}
      >
        {fallback || alt?.charAt(0)?.toUpperCase() || '?'}
      </div>
    );
  }

  const px = size === 'sm' ? 32 : size === 'md' ? 40 : size === 'lg' ? 48 : 64;
  return (
    <Image
      src={src as string}
      alt={alt || 'Avatar'}
      width={px}
      height={px}
      className={cn(
        'inline-block rounded-full object-cover',
        sizes[size],
        className,
      )}
      unoptimized
    />
  );
}
