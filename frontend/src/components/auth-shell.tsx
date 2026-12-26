import type { ReactNode } from 'react';
import { Keyboard } from './keyboard';

/** The form on one side, the visitor's own board on the other. */
export function AuthShell({ children }: { children: ReactNode }) {
  return (
    <div className="bleed auth">
      <div className="auth-form">{children}</div>
      <div className="desk ks-pick auth-desk">
        <Keyboard />
      </div>
    </div>
  );
}
