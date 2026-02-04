'use client';

import Link from 'next/link';
import { usePathname } from 'next/navigation';
import {
  Home,
  Users,
  MessageSquare,
  TrendingUp,
  Settings,
  Keyboard,
  X,
} from 'lucide-react';
import { useAuth } from '../../lib/store/useAuth';
import { useUI } from '../../lib/store/useUI';
import { cn } from '../../lib/utils/cn';

const navigation = [
  { name: 'Home', href: '/', icon: Home },
  { name: 'Categories', href: '/categories', icon: MessageSquare },
  { name: 'Popular', href: '/popular', icon: TrendingUp },
  { name: 'Members', href: '/users', icon: Users },
];

const moderationNavigation = [
  { name: 'Mod Logs', href: '/mod/logs', icon: Settings },
];

export default function Sidebar() {
  const { user } = useAuth();
  const { sidebarOpen, toggleSidebar } = useUI();
  const pathname = usePathname();
  const canModerate = user?.role === 'moderator' || user?.role === 'admin';

  const isActive = (href: string) => {
    if (href === '/') return pathname === '/';
    return pathname.startsWith(href);
  };

  return (
    <>
      {/* Mobile backdrop */}
      {sidebarOpen && (
        <div
          className="fixed inset-0 z-40 bg-surface-950/80 backdrop-blur-sm lg:hidden"
          onClick={toggleSidebar}
        />
      )}

      {/* Sidebar */}
      <aside
        className={cn(
          'fixed inset-y-0 left-0 z-50 w-64 transform transition-transform duration-300 ease-out lg:static lg:translate-x-0',
          sidebarOpen ? 'translate-x-0' : '-translate-x-full',
        )}
      >
        <div className="flex h-full flex-col bg-surface-900/50 backdrop-blur-xl border-r border-surface-800/50">
          {/* Mobile header */}
          <div className="flex items-center justify-between p-4 lg:hidden border-b border-surface-800/50">
            <div className="flex items-center gap-2">
              <div className="flex items-center justify-center w-8 h-8 rounded-lg bg-gradient-to-br from-primary-500 to-accent-500">
                <Keyboard className="w-4 h-4 text-white" />
              </div>
              <span className="font-mono font-bold text-surface-100">
                GEEK<span className="text-primary-400">HACK</span>
              </span>
            </div>
            <button
              onClick={toggleSidebar}
              className="p-2 rounded-lg hover:bg-surface-800 text-surface-400"
            >
              <X className="w-5 h-5" />
            </button>
          </div>

          {/* Navigation */}
          <nav className="flex-1 px-3 py-6 overflow-y-auto">
            <div className="space-y-1">
              {navigation.map((item, index) => {
                const active = isActive(item.href);
                return (
                  <Link
                    key={item.name}
                    href={item.href}
                    onClick={() => sidebarOpen && toggleSidebar()}
                    className={cn(
                      'group flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium transition-all duration-200',
                      active
                        ? 'bg-primary-500/10 text-primary-400 shadow-lg shadow-primary-500/5'
                        : 'text-surface-400 hover:bg-surface-800/50 hover:text-surface-200',
                    )}
                    style={{
                      animationDelay: `${index * 50}ms`,
                    }}
                  >
                    <div
                      className={cn(
                        'flex items-center justify-center w-8 h-8 rounded-lg transition-all duration-200',
                        active
                          ? 'bg-primary-500/20 text-primary-400'
                          : 'bg-surface-800/50 text-surface-500 group-hover:bg-surface-700/50 group-hover:text-surface-300',
                      )}
                    >
                      <item.icon className="h-4 w-4" />
                    </div>
                    <span>{item.name}</span>
                    {active && (
                      <div className="ml-auto w-1.5 h-1.5 rounded-full bg-primary-400 animate-pulse" />
                    )}
                  </Link>
                );
              })}
            </div>

            {/* Moderation section */}
            {canModerate && (
              <div className="mt-8">
                <div className="px-3 mb-2">
                  <span className="text-[10px] font-semibold uppercase tracking-widest text-surface-600">
                    Moderation
                  </span>
                </div>
                <div className="space-y-1">
                  {moderationNavigation.map((item) => {
                    const active = isActive(item.href);
                    return (
                      <Link
                        key={item.name}
                        href={item.href}
                        onClick={() => sidebarOpen && toggleSidebar()}
                        className={cn(
                          'group flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium transition-all duration-200',
                          active
                            ? 'bg-accent-500/10 text-accent-400'
                            : 'text-surface-400 hover:bg-surface-800/50 hover:text-surface-200',
                        )}
                      >
                        <div
                          className={cn(
                            'flex items-center justify-center w-8 h-8 rounded-lg transition-all',
                            active
                              ? 'bg-accent-500/20 text-accent-400'
                              : 'bg-surface-800/50 text-surface-500 group-hover:bg-surface-700/50',
                          )}
                        >
                          <item.icon className="h-4 w-4" />
                        </div>
                        <span>{item.name}</span>
                      </Link>
                    );
                  })}
                </div>
              </div>
            )}
          </nav>

          {/* Footer */}
          <div className="p-4 border-t border-surface-800/50">
            <div className="flex items-center gap-3 px-3 py-2 rounded-xl bg-surface-800/30">
              <div className="flex items-center justify-center w-8 h-8 rounded-lg bg-gradient-to-br from-primary-500/20 to-accent-500/20">
                <Keyboard className="w-4 h-4 text-primary-400" />
              </div>
              <div className="flex-1 min-w-0">
                <div className="text-xs font-medium text-surface-300 truncate">
                  GeekHack Reimagined
                </div>
                <div className="text-[10px] text-surface-500">
                  v2.0 • Made with ⌨️
                </div>
              </div>
            </div>
          </div>
        </div>
      </aside>
    </>
  );
}
