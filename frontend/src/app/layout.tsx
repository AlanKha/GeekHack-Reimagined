import type { Metadata, Viewport } from 'next';
import localFont from 'next/font/local';
import Link from 'next/link';
import type { ReactNode } from 'react';
import { AccountMenu } from '@/client/account-menu';
import { ShortcutsButton } from '@/client/shortcuts-dialog';
import { SiteBehaviour } from '@/client/site-behaviour';
import { ThemeToggle } from '@/client/theme-toggle';
import { env } from '@/lib/env';
import { OG_IMAGE, SITE_DESCRIPTION, SITE_NAME } from '@/lib/site';
import { THEME_SCRIPT } from '@/lib/theme-script';
import '@/styles/globals.css';

const text = localFont({
  src: '../fonts/text.woff2',
  variable: '--font-text',
  weight: '200 900',
  display: 'swap',
});

const display = localFont({
  src: '../fonts/display.woff2',
  variable: '--font-wide',
  weight: '760',
  display: 'swap',
});

export function generateMetadata(): Metadata {
  return {
    metadataBase: new URL(env.siteUrl),
    title: { default: SITE_NAME, template: `%s · ${SITE_NAME}` },
    description: SITE_DESCRIPTION,
    applicationName: SITE_NAME,
    openGraph: { siteName: SITE_NAME, type: 'website', locale: 'en', images: [OG_IMAGE] },
    twitter: { card: 'summary_large_image' },
    formatDetection: { telephone: false, email: false, address: false },
  };
}

export const viewport: Viewport = {
  themeColor: [
    { media: '(prefers-color-scheme: light)', color: '#ffffff' },
    { media: '(prefers-color-scheme: dark)', color: '#0e0f11' },
  ],
};

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="en" className={`${text.variable} ${display.variable}`} suppressHydrationWarning>
      <head>
        <script dangerouslySetInnerHTML={{ __html: THEME_SCRIPT }} />
      </head>
      <body>
        <a
          href="#main"
          className="sr-only focus:not-sr-only focus:absolute focus:z-10 focus:m-2 focus:rounded focus:bg-plate focus:px-4 focus:py-2"
        >
          Skip to content
        </a>
        <SiteHeader />
        <main id="main" tabIndex={-1} className="page">
          {children}
        </main>
        <SiteFooter />
        <SiteBehaviour />
      </body>
    </html>
  );
}

function SiteHeader() {
  return (
    <header className="site-bar">
      <div className="shell site-header">
        <Link prefetch={false} href="/" className="site-name">
          GeekHack<span className="max-sm:sr-only"> Reimagined</span>
        </Link>
        <form action="/search" role="search" className="site-search">
          <label htmlFor="site-search" className="sr-only">
            Search
          </label>
          <input
            id="site-search"
            type="search"
            name="q"
            required
            minLength={2}
            maxLength={100}
            placeholder="Search threads and posts"
            className="field"
          />
          <kbd aria-hidden="true" className="kbd">
            /
          </kbd>
        </form>
        <ThemeToggle />
        <div>
          <nav aria-label="Account" className="if-guest">
            <ul className="flex items-center gap-0.5 sm:gap-2">
              <li>
                <Link
                  prefetch={false}
                  href="/login"
                  className="quiet min-h-10 text-[0.9375rem] max-sm:px-2"
                >
                  Log in
                </Link>
              </li>
              <li>
                <Link
                  prefetch={false}
                  href="/register"
                  className="btn btn-primary min-h-10 max-sm:px-3 max-sm:text-sm"
                >
                  Create account
                </Link>
              </li>
            </ul>
          </nav>
          <div className="if-member">
            <AccountMenu />
          </div>
        </div>
      </div>
    </header>
  );
}

function SiteFooter() {
  return (
    <footer className="border-t border-line py-8 text-sm text-soft">
      <div className="shell flex flex-wrap items-center justify-between gap-x-8 gap-y-3">
        <p className="max-w-2xl">
          A portfolio project inspired by{' '}
          <a className="link" href="https://geekhack.org" rel="noopener">
            geekhack.org
          </a>{' '}
          and not affiliated with it. The members and posts here are made up. Colours pay tribute to
          GMK keysets and the people who designed them.
        </p>
        <ShortcutsButton />
      </div>
    </footer>
  );
}
