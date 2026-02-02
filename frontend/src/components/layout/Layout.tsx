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
    <div className="min-h-screen bg-neutral-50 dark:bg-neutral-950">
      <Header />
      <div className="flex">
        <Sidebar />
        <main className="flex-1 lg:ml-0">
          <div className="container mx-auto max-w-7xl px-4 py-6">
            {children}
          </div>
        </main>
      </div>
    </div>
  );
}
