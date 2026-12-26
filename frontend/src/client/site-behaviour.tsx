'use client';

import { usePathname, useRouter, useSearchParams } from 'next/navigation';
import { Suspense, useCallback, useEffect, useRef, useState } from 'react';
import { shortTime } from '@/lib/time';
import { ShortcutsDialog, shortcutsEnabled } from './shortcuts-dialog';
import { syncViewer } from './viewer';

/** Runs `onNavigate` on load and after every client-side navigation. */
function NavigationWatcher({ onNavigate }: { onNavigate: () => void }) {
  const pathname = usePathname();
  const query = useSearchParams().toString();
  useEffect(onNavigate, [onNavigate, pathname, query]);
  return null;
}

/** Cached pages carry the relative times they were rendered with, so they are brought up to date. */
function refreshTimes() {
  for (const time of document.querySelectorAll<HTMLTimeElement>('time[data-short]')) {
    const node = time.firstChild;
    const text = shortTime(time.dateTime);
    if (node && node.nodeValue !== text) node.nodeValue = text;
  }
}

function internalLink(target: EventTarget | null): HTMLAnchorElement | null {
  const link = target instanceof Element ? target.closest('a') : null;
  if (!link || link.origin !== location.origin || link.target) return null;
  return link;
}

const isTyping = (target: EventTarget | null) =>
  target instanceof HTMLElement &&
  (target.isContentEditable || target.matches('input, textarea, select'));

/** j and k: the element after or before the focused one, or the first one on screen. */
function moveFocus(step: 1 | -1): boolean {
  const items = [...document.querySelectorAll<HTMLElement>('[data-nav]')];
  if (items.length === 0) return false;
  const focused = items.findIndex((item) => item.contains(document.activeElement));
  const onScreen = items.findIndex((item) => item.getBoundingClientRect().bottom > 0);
  const next = focused === -1 ? items[Math.max(onScreen, 0)] : items[focused + step];
  if (!next) return true;
  next.focus({ preventScroll: true });
  const { top, bottom } = next.getBoundingClientRect();
  if (top < 16 || bottom > innerHeight - 16) {
    next.scrollIntoView({ block: bottom - top > innerHeight * 0.6 ? 'start' : 'center' });
  }
  return true;
}

export function SiteBehaviour() {
  const router = useRouter();
  const [loading, setLoading] = useState(false);
  const dialog = useRef<HTMLDialogElement>(null);

  const onNavigate = useCallback(() => {
    setLoading(false);
    syncViewer();
    refreshTimes();
    const field = document.querySelector<HTMLInputElement>('#site-search');
    if (field && location.pathname === '/search') {
      field.value = new URLSearchParams(location.search).get('q') ?? '';
    }
  }, []);

  useEffect(() => {
    const timer = setInterval(refreshTimes, 30_000);

    // Fetch a page when somebody aims at its link, instead of all thirty links in view.
    const prefetched = new Set<string>();
    const onAim = (event: Event) => {
      const link = internalLink(event.target);
      if (!link || link.pathname.startsWith('/session')) return;
      const href = link.pathname + link.search;
      if (href === location.pathname + location.search || prefetched.has(href)) return;
      prefetched.add(href);
      setTimeout(() => prefetched.delete(href), 30_000);
      router.prefetch(href);
    };

    const onClick = (event: MouseEvent) => {
      const link = internalLink(event.target);
      if (!link || event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey) return;
      if (link.pathname + link.search !== location.pathname + location.search) setLoading(true);
    };

    const onKeyDown = (event: KeyboardEvent) => {
      if (event.metaKey || event.ctrlKey || event.altKey || event.isComposing) return;
      if (event.defaultPrevented || isTyping(event.target)) return;
      if (!shortcutsEnabled() || document.querySelector('dialog[open]')) return;

      const clickFirst = (selector: string) => {
        const element = document.querySelector<HTMLElement>(selector);
        element?.click();
        return Boolean(element);
      };
      const actions: Record<string, () => boolean> = {
        '/': () => {
          document.querySelector<HTMLInputElement>('#site-search')?.select();
          return true;
        },
        '?': () => {
          dialog.current?.showModal();
          return true;
        },
        j: () => moveFocus(1),
        k: () => moveFocus(-1),
        // Typing on the home page board must not leave the page.
        n: () => {
          const board = document.querySelector('.hero-board')?.getBoundingClientRect();
          return board && board.bottom > 0 ? false : clickFirst('[data-key="n"]');
        },
        r: () => {
          const field = document.querySelector<HTMLTextAreaElement>('#reply');
          field?.focus();
          return Boolean(field);
        },
      };
      if (actions[event.key]?.()) event.preventDefault();
    };

    document.addEventListener('pointerover', onAim, { passive: true });
    document.addEventListener('touchstart', onAim, { passive: true });
    document.addEventListener('focusin', onAim);
    document.addEventListener('click', onClick);
    document.addEventListener('keydown', onKeyDown);
    return () => {
      clearInterval(timer);
      document.removeEventListener('pointerover', onAim);
      document.removeEventListener('touchstart', onAim);
      document.removeEventListener('focusin', onAim);
      document.removeEventListener('click', onClick);
      document.removeEventListener('keydown', onKeyDown);
    };
  }, [router]);

  return (
    <>
      <Suspense>
        <NavigationWatcher onNavigate={onNavigate} />
      </Suspense>
      <div className="progress" data-active={loading} aria-hidden="true" />
      <ShortcutsDialog ref={dialog} />
    </>
  );
}
