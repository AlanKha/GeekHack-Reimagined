import { ButtonHTMLAttributes } from 'react';
import { cn } from '../../lib/utils/cn';

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?:
    | 'primary'
    | 'secondary'
    | 'default'
    | 'outline'
    | 'ghost'
    | 'danger';
  size?: 'sm' | 'md' | 'lg';
  loading?: boolean;
}

export default function Button({
  variant = 'primary',
  size = 'md',
  loading,
  className,
  children,
  disabled,
  ...props
}: ButtonProps) {
  const baseClasses = cn(
    'relative inline-flex items-center justify-center font-medium rounded-xl',
    'transition-all duration-200 ease-out',
    'focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 focus-visible:ring-offset-2 focus-visible:ring-offset-surface-950',
    'disabled:opacity-50 disabled:cursor-not-allowed disabled:pointer-events-none',
  );

  const sizeClasses = {
    sm: 'px-3 py-1.5 text-sm gap-1.5',
    md: 'px-4 py-2 text-sm gap-2',
    lg: 'px-6 py-3 text-base gap-2',
  };

  const variantClasses = {
    primary: cn(
      'bg-gradient-to-r from-primary-500 to-primary-600 text-white',
      'shadow-lg shadow-primary-500/20',
      'hover:from-primary-400 hover:to-primary-500 hover:shadow-primary-500/30',
      'active:from-primary-600 active:to-primary-700',
    ),
    secondary: cn(
      'bg-surface-800 text-surface-200',
      'border border-surface-700',
      'hover:bg-surface-700 hover:text-surface-100',
      'active:bg-surface-900',
    ),
    default: cn(
      'bg-gradient-to-r from-primary-500 to-primary-600 text-white',
      'shadow-lg shadow-primary-500/20',
      'hover:from-primary-400 hover:to-primary-500',
      'active:from-primary-600 active:to-primary-700',
    ),
    outline: cn(
      'border border-surface-700 bg-transparent text-surface-300',
      'hover:bg-surface-800/50 hover:border-surface-600 hover:text-surface-200',
      'active:bg-surface-900',
    ),
    ghost: cn(
      'bg-transparent text-surface-400',
      'hover:bg-surface-800/50 hover:text-surface-200',
      'active:bg-surface-900',
    ),
    danger: cn(
      'bg-gradient-to-r from-red-500 to-red-600 text-white',
      'shadow-lg shadow-red-500/20',
      'hover:from-red-400 hover:to-red-500 hover:shadow-red-500/30',
      'active:from-red-600 active:to-red-700',
    ),
  };

  return (
    <button
      className={cn(
        baseClasses,
        sizeClasses[size],
        variantClasses[variant],
        className,
      )}
      disabled={loading || disabled}
      {...props}
    >
      {loading && <span className="spinner mr-2" />}
      {children}
    </button>
  );
}
