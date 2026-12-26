import { keycapFor } from '@/lib/avatar';

/** Decorative: the username is always written next to it, or on the control around it. */
export function Avatar({ username, large = false }: { username: string; large?: boolean }) {
  const { legend, keyset } = keycapFor(username);
  return (
    <span aria-hidden="true" className={`avatar ks-${keyset.id}`} data-large={large || undefined}>
      {legend}
    </span>
  );
}
