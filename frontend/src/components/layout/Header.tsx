'use client';

import Link from 'next/link';
import { Search, Menu, Sun, Moon, LogOut, Keyboard } from 'lucide-react';
import { useAuth } from '../../lib/store/useAuth';
import { useUI } from '../../lib/store/useUI';
import Button from '../common/Button';
import Avatar from '../common/Avatar';

interface HeaderProps {
  children?: React.ReactNode;
}

export default function Header({ children }: HeaderProps) {
  const { user, logout } = useAuth();
  const { darkMode, toggleDarkMode, toggleSidebar } = useUI();

  return (
    <header className="sticky top-0 z-50 w-full border-b border-surface-800/50 bg-surface-950/80 backdrop-blur-xl">
      {/* Decorative top accent line */}
      <div className="absolute top-0 left-0 right-0 h-[1px] bg-gradient-to-r from-transparent via-primary-500/50 to-transparent" />

      <div className="container mx-auto flex h-16 items-center justify-between px-4">
        {/* Left side */}
        <div className="flex items-center gap-4">
          <Button
            variant="ghost"
            size="sm"
            onClick={toggleSidebar}
            className="lg:hidden"
          >
            <Menu className="h-5 w-5" />
          </Button>

          <Link href="/" className="flex items-center gap-3 group">
            {/* Logo mark */}
            <div className="relative flex items-center justify-center w-10 h-10 rounded-lg bg-gradient-to-br from-primary-500 to-accent-500 shadow-lg shadow-primary-500/20 group-hover:shadow-primary-500/40 transition-shadow">
              <Keyboard className="w-5 h-5 text-white" />
              <div className="absolute inset-0 rounded-lg bg-white/10" />
            </div>

            {/* Logo text */}
            <div className="hidden sm:block">
              <span className="text-xl font-bold tracking-tight text-surface-100 font-mono">
                GEEK<span className="text-primary-400">HACK</span>
              </span>
              <div className="text-[10px] uppercase tracking-[0.2em] text-surface-500 -mt-1">
                Reimagined
              </div>
            </div>
          </Link>
        </div>

        {/* Center - Search */}
        <div className="hidden flex-1 max-w-xl mx-8 md:flex">
          <div className="relative w-full group">
            <Search className="absolute left-4 top-1/2 h-4 w-4 -translate-y-1/2 text-surface-500 group-focus-within:text-primary-400 transition-colors" />
            <input
              type="text"
              placeholder="Search keyboards, builds, group buys..."
              className="w-full rounded-xl border border-surface-700/50 bg-surface-900/50 py-2.5 pl-11 pr-4 text-sm text-surface-200 placeholder:text-surface-500 focus:border-primary-500/50 focus:outline-none focus:ring-2 focus:ring-primary-500/20 transition-all"
            />
            <div className="absolute right-3 top-1/2 -translate-y-1/2 hidden sm:flex items-center gap-1">
              <kbd className="px-1.5 py-0.5 text-[10px] font-mono font-medium text-surface-500 bg-surface-800 rounded border border-surface-700">
                ⌘
              </kbd>
              <kbd className="px-1.5 py-0.5 text-[10px] font-mono font-medium text-surface-500 bg-surface-800 rounded border border-surface-700">
                K
              </kbd>
            </div>
          </div>
        </div>

        {/* Right side */}
        <div className="flex items-center gap-2">
          {/* Dark mode toggle */}
          <Button
            variant="ghost"
            size="sm"
            onClick={toggleDarkMode}
            className="h-9 w-9 p-0 rounded-lg hover:bg-surface-800"
          >
            {darkMode ? (
              <Sun className="h-4 w-4 text-surface-400 hover:text-primary-400 transition-colors" />
            ) : (
              <Moon className="h-4 w-4 text-surface-400 hover:text-primary-400 transition-colors" />
            )}
          </Button>

          {/* Search button for mobile */}
          <Button
            variant="ghost"
            size="sm"
            className="h-9 w-9 p-0 rounded-lg md:hidden hover:bg-surface-800"
          >
            <Search className="h-4 w-4 text-surface-400" />
          </Button>

          {/* User menu */}
          {user ? (
            <div className="flex items-center gap-2">
              <Link
                href={`/u/${user.username}`}
                className="flex items-center gap-2 rounded-lg px-3 py-2 text-sm font-medium text-surface-300 hover:bg-surface-800 hover:text-surface-100 transition-colors"
              >
                <Avatar
                  src={user.avatar_url}
                  alt={user.username}
                  fallback={user.username}
                  size="sm"
                />
                <span className="hidden sm:inline">{user.username}</span>
              </Link>

              <Button
                variant="ghost"
                size="sm"
                onClick={logout}
                className="h-9 w-9 p-0 rounded-lg hover:bg-surface-800"
                title="Logout"
              >
                <LogOut className="h-4 w-4 text-surface-400 hover:text-danger transition-colors" />
              </Button>
            </div>
          ) : (
            <div className="flex items-center gap-2">
              <Link href="/auth/login">
                <Button
                  variant="ghost"
                  size="sm"
                  className="text-surface-300 hover:text-surface-100"
                >
                  Login
                </Button>
              </Link>
              <Link href="/auth/register">
                <Button
                  size="sm"
                  className="bg-gradient-to-r from-primary-500 to-primary-600 hover:from-primary-400 hover:to-primary-500 text-white shadow-lg shadow-primary-500/20 hover:shadow-primary-500/30 transition-all"
                >
                  Register
                </Button>
              </Link>
            </div>
          )}
        </div>
      </div>

      {children}
    </header>
  );
}
