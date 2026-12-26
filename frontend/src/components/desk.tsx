import type { ReactNode } from 'react';
import { keysetClass } from '@/lib/keysets';
import { Keyboard } from './keyboard';

/** The full-width band on top of category and thread pages, with a board peeking in. */
export function Desk({ slug, children }: { slug: string; children: ReactNode }) {
  return (
    <div className={`bleed desk ${keysetClass(slug)}`}>
      <div className="shell desk-inner">
        <div className="desk-text">{children}</div>
        <Keyboard className="desk-peek" />
      </div>
    </div>
  );
}
