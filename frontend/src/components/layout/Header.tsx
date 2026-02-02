'use client';

import Link from 'next/link';
import { Search, Menu, Sun, Moon, LogOut } from 'lucide-react';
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
    <header className="sticky top-0 z-50 w-full border-b border-neutral-200 bg-white/80 backdrop-blur-md dark:border-neutral-800 dark:bg-neutral-950/80">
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

          <Link
            href="/"
            className="text-xl font-bold text-neutral-900 dark:text-neutral-100"
          >
            GeekHack
          </Link>
        </div>

        {/* Center - Search */}
        <div className="hidden flex-1 max-w-md mx-8 md:flex">
          <div className="relative w-full">
            <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-neutral-500" />
            <input
              type="text"
              placeholder="Search forums..."
              className="w-full rounded-md border border-neutral-200 bg-neutral-50 py-2 pl-10 pr-4 text-sm focus:border-violet-500 focus:outline-none focus:ring-1 focus:ring-violet-500 dark:border-neutral-800 dark:bg-neutral-900 dark:text-neutral-100"
            />
          </div>
        </div>

        {/* Right side */}
        <div className="flex items-center gap-2">
          {/* Dark mode toggle */}
          <Button
            variant="ghost"
            size="sm"
            onClick={toggleDarkMode}
            className="h-9 w-9 p-0"
          >
            {darkMode ? (
              <Sun className="h-4 w-4" />
            ) : (
              <Moon className="h-4 w-4" />
            )}
          </Button>

          {/* Search button for mobile */}
          <Button variant="ghost" size="sm" className="h-9 w-9 p-0 md:hidden">
            <Search className="h-4 w-4" />
          </Button>

          {/* User menu */}
          {user ? (
            <div className="flex items-center gap-2">
              <Link
                href={`/u/${user.username}`}
                className="flex items-center gap-2 rounded-md px-3 py-2 text-sm font-medium text-neutral-700 hover:bg-neutral-100 dark:text-neutral-200 dark:hover:bg-neutral-800"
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
                className="h-9 w-9 p-0"
                title="Logout"
              >
                <LogOut className="h-4 w-4" />
              </Button>
            </div>
          ) : (
            <div className="flex items-center gap-2">
              <Link href="/auth/login">
                <Button variant="ghost" size="sm">
                  Login
                </Button>
              </Link>
              <Link href="/auth/register">
                <Button size="sm">Register</Button>
              </Link>
            </div>
          )}
        </div>
      </div>

      {children}
    </header>
  );
}
