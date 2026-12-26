'use client';

import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useEffect, useRef, useTransition } from 'react';
import { logOut } from '@/app/actions';
import { Avatar } from '@/components/avatar';
import { isModerator, syncViewer, useViewer } from './viewer';

const item = 'block w-full rounded px-3 py-2 text-left hover:bg-raised';

export function AccountMenu() {
  const { me } = useViewer();
  const router = useRouter();
  const menu = useRef<HTMLDivElement>(null);
  const [pending, startTransition] = useTransition();

  useEffect(() => {
    const element = menu.current;
    const close = (event: Event) => {
      if (event.target instanceof Element && event.target.closest('a')) element?.hidePopover();
    };
    element?.addEventListener('click', close);
    return () => element?.removeEventListener('click', close);
  }, [me]);

  // Same size as the button, so nothing moves when the name arrives.
  if (!me) return <span className="block h-11 w-11" />;

  return (
    <>
      <button
        type="button"
        popoverTarget="account-menu"
        className="account-button grid size-11 place-items-center"
      >
        <Avatar username={me.username} />
        <span className="sr-only">Account menu</span>
      </button>
      <div ref={menu} id="account-menu" popover="auto" className="account-menu panel">
        <p className="border-b border-line px-3 py-2 text-sm text-soft">
          Logged in as <strong className="text-ink">{me.username}</strong>
        </p>
        <nav aria-label="Account" className="p-1">
          <Link prefetch={false} className={item} href={`/u/${me.username}`}>
            Your profile
          </Link>
          <Link prefetch={false} className={item} href="/settings">
            Settings
          </Link>
          {isModerator(me) && (
            <Link prefetch={false} className={item} href="/moderation">
              Moderation log
            </Link>
          )}
          <button
            type="button"
            className={item}
            disabled={pending}
            onClick={() =>
              startTransition(async () => {
                await logOut();
                menu.current?.hidePopover();
                syncViewer();
                router.refresh();
              })
            }
          >
            Log out
          </button>
        </nav>
      </div>
    </>
  );
}
