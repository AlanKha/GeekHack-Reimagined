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

  // Generate a consistent color from the username
  const getGradient = (name: string) => {
    const hash = name
      .split('')
      .reduce((acc, char) => char.charCodeAt(0) + acc, 0);
    const gradients = [
      'from-primary-500 to-primary-600',
      'from-accent-500 to-accent-600',
      'from-emerald-500 to-emerald-600',
      'from-amber-500 to-amber-600',
      'from-rose-500 to-rose-600',
      'from-violet-500 to-violet-600',
    ];
    return gradients[hash % gradients.length];
  };

  if (!src) {
    const initial =
      fallback?.charAt(0)?.toUpperCase() ||
      alt?.charAt(0)?.toUpperCase() ||
      '?';
    const gradient = getGradient(fallback || alt || 'user');

    return (
      <div
        className={cn(
          'inline-flex items-center justify-center rounded-xl font-semibold text-white bg-gradient-to-br shadow-lg',
          gradient,
          sizes[size],
          textSizes[size],
          className,
        )}
      >
        {initial}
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
        'inline-block rounded-xl object-cover',
        sizes[size],
        className,
      )}
      unoptimized
    />
  );
}
