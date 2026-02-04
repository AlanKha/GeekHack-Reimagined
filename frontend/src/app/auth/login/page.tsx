'use client';

import { useState } from 'react';
import { useRouter } from 'next/navigation';
import Link from 'next/link';
import { Eye, EyeOff, Keyboard, ArrowLeft } from 'lucide-react';
import { useLogin } from '@/lib/api/hooks';
import Button from '@/components/common/Button';
import { Alert, AlertDescription, AlertTitle } from '@/components/Alert';

export default function LoginPage() {
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [showPassword, setShowPassword] = useState(false);
  const loginMutation = useLogin();
  const router = useRouter();

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    loginMutation.mutate(
      { email, password },
      {
        onSuccess: () => {
          router.push('/');
        },
      },
    );
  };

  return (
    <div className="min-h-screen flex items-center justify-center bg-surface-950 px-4 relative overflow-hidden">
      {/* Background effects */}
      <div className="absolute inset-0 pointer-events-none">
        <div className="absolute top-1/4 left-1/4 w-96 h-96 bg-primary-500/10 rounded-full blur-3xl" />
        <div className="absolute bottom-1/4 right-1/4 w-96 h-96 bg-accent-500/10 rounded-full blur-3xl" />
        <div className="absolute inset-0 grid-pattern opacity-20" />
      </div>

      <div className="w-full max-w-md relative z-10">
        {/* Logo */}
        <div className="text-center mb-8">
          <Link href="/" className="inline-flex items-center gap-3 group mb-6">
            <div className="flex items-center justify-center w-12 h-12 rounded-xl bg-gradient-to-br from-primary-500 to-accent-500 shadow-lg shadow-primary-500/30 group-hover:shadow-primary-500/50 transition-shadow">
              <Keyboard className="w-6 h-6 text-white" />
            </div>
            <span className="text-2xl font-bold tracking-tight text-surface-100 font-mono">
              GEEK<span className="text-primary-400">HACK</span>
            </span>
          </Link>
          <h1 className="text-3xl font-bold text-surface-100 mb-2">
            Welcome back
          </h1>
          <p className="text-surface-400">
            Sign in to continue your keyboard journey
          </p>
        </div>

        {/* Login card */}
        <div className="relative rounded-2xl border border-surface-800/50 bg-surface-900/50 backdrop-blur-xl p-8 shadow-2xl">
          {/* Card glow effect */}
          <div className="absolute inset-0 rounded-2xl bg-gradient-to-b from-primary-500/5 to-transparent pointer-events-none" />

          <form onSubmit={handleSubmit} className="relative space-y-5">
            {loginMutation.error && (
              <Alert variant="destructive">
                <AlertTitle>Login Failed</AlertTitle>
                <AlertDescription>
                  {loginMutation.error.message || 'Invalid email or password.'}
                </AlertDescription>
              </Alert>
            )}

            {/* Email field */}
            <div>
              <label
                htmlFor="email"
                className="block text-sm font-medium text-surface-300 mb-2"
              >
                Email address
              </label>
              <input
                id="email"
                type="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                required
                className="w-full rounded-xl border border-surface-700/50 bg-surface-800/50 px-4 py-3 text-sm text-surface-100 placeholder:text-surface-500 focus:border-primary-500/50 focus:outline-none focus:ring-2 focus:ring-primary-500/20 transition-all"
                placeholder="you@example.com"
              />
            </div>

            {/* Password field */}
            <div>
              <label
                htmlFor="password"
                className="block text-sm font-medium text-surface-300 mb-2"
              >
                Password
              </label>
              <div className="relative">
                <input
                  id="password"
                  type={showPassword ? 'text' : 'password'}
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  required
                  className="w-full rounded-xl border border-surface-700/50 bg-surface-800/50 px-4 py-3 pr-12 text-sm text-surface-100 placeholder:text-surface-500 focus:border-primary-500/50 focus:outline-none focus:ring-2 focus:ring-primary-500/20 transition-all"
                  placeholder="Enter your password"
                />
                <button
                  type="button"
                  onClick={() => setShowPassword(!showPassword)}
                  className="absolute inset-y-0 right-0 flex items-center pr-4 text-surface-500 hover:text-surface-300 transition-colors"
                >
                  {showPassword ? (
                    <EyeOff className="h-4 w-4" />
                  ) : (
                    <Eye className="h-4 w-4" />
                  )}
                </button>
              </div>
            </div>

            {/* Submit button */}
            <Button
              type="submit"
              loading={loginMutation.isPending}
              disabled={!email || !password}
              className="w-full py-3"
            >
              Sign in
            </Button>
          </form>

          {/* Register link */}
          <div className="mt-6 pt-6 border-t border-surface-800/50 text-center">
            <p className="text-sm text-surface-400">
              Don&apos;t have an account?{' '}
              <Link
                href="/auth/register"
                className="font-medium text-primary-400 hover:text-primary-300 transition-colors"
              >
                Create one
              </Link>
            </p>
          </div>
        </div>

        {/* Back link */}
        <div className="mt-6 text-center">
          <Link
            href="/"
            className="inline-flex items-center gap-2 text-sm text-surface-500 hover:text-surface-300 transition-colors"
          >
            <ArrowLeft className="w-4 h-4" />
            Back to forum
          </Link>
        </div>
      </div>
    </div>
  );
}
