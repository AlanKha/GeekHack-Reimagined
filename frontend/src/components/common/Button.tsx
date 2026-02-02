import { ButtonHTMLAttributes } from 'react';

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'primary' | 'secondary' | 'default' | 'outline' | 'ghost';
  size?: 'sm' | 'md' | 'lg';
  loading?: boolean;
}

export default function Button({
  variant = 'primary',
  size = 'md',
  loading,
  ...props
}: ButtonProps) {
  const baseClasses =
    'rounded-md focus:outline-none transition-colors disabled:opacity-50';

  const sizeClasses = {
    sm: 'px-3 py-1.5 text-sm',
    md: 'px-4 py-2',
    lg: 'px-6 py-3 text-lg',
  };

  const variantClasses = {
    primary: 'bg-brand-500 text-white hover:bg-brand-600',
    secondary:
      'bg-neutral-200 text-neutral-800 hover:bg-neutral-300 dark:bg-neutral-700 dark:text-neutral-200 dark:hover:bg-neutral-600',
    default: 'bg-brand-500 text-white hover:bg-brand-600',
    outline:
      'border border-neutral-300 bg-transparent hover:bg-neutral-100 dark:border-neutral-600 dark:hover:bg-neutral-800',
    ghost: 'bg-transparent hover:bg-neutral-100 dark:hover:bg-neutral-800',
  };

  return (
    <button
      className={`${baseClasses} ${sizeClasses[size]} ${variantClasses[variant]} ${props.className || ''}`}
      disabled={loading || props.disabled}
      {...props}
    >
      {loading && <span className="spinner mr-2"></span>}
      {props.children}
    </button>
  );
}
