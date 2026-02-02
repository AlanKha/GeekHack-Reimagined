'use client';

import Link from 'next/link';
import { Home, Users, MessageSquare, TrendingUp, Settings } from 'lucide-react';
import { useAuth } from '../../lib/store/useAuth';
import { useUI } from '../../lib/store/useUI';
import { cn } from '../../lib/utils/cn';

const navigation = [
  { name: 'Home', href: '/', icon: Home },
  { name: 'Categories', href: '/categories', icon: MessageSquare },
  { name: 'Popular', href: '/popular', icon: TrendingUp },
  { name: 'Users', href: '/users', icon: Users },
];

const moderationNavigation = [
  { name: 'Moderation Logs', href: '/mod/logs', icon: Settings },
];

export default function Sidebar() {
  const { user } = useAuth();
  const { sidebarOpen } = useUI();
  const canModerate = user?.role === 'moderator' || user?.role === 'admin';

  return (
    <>
      {/* Mobile backdrop */}
      {sidebarOpen && (
        <div className="fixed inset-0 z-40 bg-neutral-900/50 lg:hidden" />
      )}

      {/* Sidebar */}
      <aside
        className={cn(
          'fixed inset-y-0 left-0 z-50 w-64 transform bg-white transition-transform duration-200 ease-in-out dark:bg-neutral-950 lg:static lg:translate-x-0',
          sidebarOpen ? 'translate-x-0' : '-translate-x-full',
        )}
      >
        <div className="flex h-full flex-col border-r border-neutral-200 dark:border-neutral-800">
          {/* Navigation */}
          <nav className="flex-1 px-4 py-6">
            <div className="space-y-1">
              {navigation.map((item) => (
                <Link
                  key={item.name}
                  href={item.href}
                  className="flex items-center gap-3 rounded-md px-3 py-2 text-sm font-medium text-neutral-700 hover:bg-neutral-100 hover:text-neutral-900 dark:text-neutral-200 dark:hover:bg-neutral-800 dark:hover:text-neutral-100"
                >
                  <item.icon className="h-5 w-5" />
                  {item.name}
                </Link>
              ))}
            </div>

            {/* Moderation section */}
            {canModerate && (
              <div className="mt-8">
                <h3 className="px-3 text-xs font-semibold uppercase tracking-wider text-neutral-500 dark:text-neutral-400">
                  Moderation
                </h3>
                <div className="mt-2 space-y-1">
                  {moderationNavigation.map((item) => (
                    <Link
                      key={item.name}
                      href={item.href}
                      className="flex items-center gap-3 rounded-md px-3 py-2 text-sm font-medium text-neutral-700 hover:bg-neutral-100 hover:text-neutral-900 dark:text-neutral-200 dark:hover:bg-neutral-800 dark:hover:text-neutral-100"
                    >
                      <item.icon className="h-5 w-5" />
                      {item.name}
                    </Link>
                  ))}
                </div>
              </div>
            )}
          </nav>

          {/* Footer */}
          <div className="border-t border-neutral-200 p-4 dark:border-neutral-800">
            <div className="text-xs text-neutral-500 dark:text-neutral-400">
              GeekHack Reimagined
            </div>
          </div>
        </div>
      </aside>
    </>
  );
}
