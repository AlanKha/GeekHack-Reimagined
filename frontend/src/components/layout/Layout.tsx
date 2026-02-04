'use client';

import { useEffect } from 'react';
import { useAuth } from '../../lib/store/useAuth';
import { useUI } from '../../lib/store/useUI';
import Header from './Header';
import Sidebar from './Sidebar';

interface LayoutProps {
  children: React.ReactNode;
}

export default function Layout({ children }: LayoutProps) {
  const { hydrate } = useAuth();
  const { darkMode, setDarkMode } = useUI();

  // Initialize auth state and dark mode on mount
  useEffect(() => {
    hydrate();

    // Check system preference for dark mode
    const mediaQuery = window.matchMedia('(prefers-color-scheme: dark)');
    if (!localStorage.getItem('ui-storage')) {
      setDarkMode(mediaQuery.matches);
    }

    // Apply dark mode class
    if (darkMode) {
      document.documentElement.classList.add('dark');
    } else {
      document.documentElement.classList.remove('dark');
    }
  }, [hydrate, setDarkMode, darkMode]);

  return (
    <div className="min-h-screen bg-surface-950 noise-overlay">
      {/* Background gradient effects */}
      <div className="fixed inset-0 pointer-events-none overflow-hidden">
        {/* Top-left glow */}
        <div className="absolute -top-40 -left-40 w-80 h-80 bg-primary-500/10 rounded-full blur-3xl" />
        {/* Bottom-right glow */}
        <div className="absolute -bottom-40 -right-40 w-96 h-96 bg-accent-500/5 rounded-full blur-3xl" />
        {/* Grid pattern */}
        <div className="absolute inset-0 grid-pattern opacity-30" />
      </div>

      {/* Main content */}
      <div className="relative z-10">
        <Header />
        <div className="flex">
          <Sidebar />
          <main className="flex-1 min-h-[calc(100vh-4rem)]">
            <div className="container mx-auto max-w-6xl px-4 py-8">
              {children}
            </div>
          </main>
        </div>
      </div>
    </div>
  );
}
