import type { Role } from '@/lib/api/types';

const LABELS: Partial<Record<Role, string>> = { moderator: 'Moderator', admin: 'Admin' };

export function RoleLabel({ role }: { role: Role }) {
  const label = LABELS[role];
  return label ? (
    <span className="rounded-md bg-raised px-1.5 py-0.5 text-xs font-semibold text-ink">
      {label}
    </span>
  ) : null;
}
