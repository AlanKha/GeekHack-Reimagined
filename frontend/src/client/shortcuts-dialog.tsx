'use client';

import { useSyncExternalStore, type Ref } from 'react';

const KEY = 'shortcuts';
const CHANGED = 'shortcuts-changed';

export function shortcutsEnabled(): boolean {
  try {
    return localStorage.getItem(KEY) !== 'off';
  } catch {
    return true;
  }
}

function setShortcuts(on: boolean) {
  try {
    localStorage.setItem(KEY, on ? 'on' : 'off');
  } catch {
    // Storage is blocked. The choice cannot be kept, so leave shortcuts as they are.
  }
  window.dispatchEvent(new Event(CHANGED));
}

function subscribe(listener: () => void) {
  window.addEventListener(CHANGED, listener);
  window.addEventListener('storage', listener);
  return () => {
    window.removeEventListener(CHANGED, listener);
    window.removeEventListener('storage', listener);
  };
}

const SHORTCUTS = [
  ['/', 'Search'],
  ['j', 'Next thread or post'],
  ['k', 'Previous thread or post'],
  ['n', 'New thread'],
  ['r', 'Write a reply'],
  ['?', 'This list'],
] as const;

export function ShortcutsDialog({ ref }: { ref: Ref<HTMLDialogElement> }) {
  const enabled = useSyncExternalStore(subscribe, shortcutsEnabled, () => true);
  return (
    <dialog ref={ref} id="shortcuts" className="panel" aria-labelledby="shortcuts-title">
      <h2 id="shortcuts-title" className="heading">
        Keyboard shortcuts
      </h2>
      <dl className="mt-4 grid grid-cols-[auto_1fr] items-center gap-x-4 gap-y-2">
        {SHORTCUTS.map(([key, label]) => (
          <div key={key} className="contents">
            <dt>
              <kbd className="kbd">{key}</kbd>
            </dt>
            <dd>{label}</dd>
          </div>
        ))}
      </dl>
      <label className="mt-5 flex min-h-8 items-center gap-2.5 border-t border-line pt-4">
        <input
          type="checkbox"
          className="size-4.5 accent-ink"
          checked={enabled}
          onChange={(event) => setShortcuts(event.target.checked)}
        />
        Use single-key shortcuts
      </label>
      <form method="dialog" className="mt-4 flex justify-end">
        <button className="btn">Close</button>
      </form>
    </dialog>
  );
}

export function ShortcutsButton() {
  return (
    <button
      type="button"
      className="quiet -mx-1.5"
      onClick={() => document.querySelector<HTMLDialogElement>('#shortcuts')?.showModal()}
    >
      Keyboard shortcuts
    </button>
  );
}
