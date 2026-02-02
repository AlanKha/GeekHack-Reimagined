import type { UserProfile } from '../api/schemas';

export type Role = 'user' | 'moderator' | 'admin';

export const canModerate = (user: UserProfile | null): boolean => {
  if (!user) return false;
  return user.role === 'moderator' || user.role === 'admin';
};

export const isAdmin = (user: UserProfile | null): boolean => {
  if (!user) return false;
  return user.role === 'admin';
};

export const canEditPost = (
  user: UserProfile | null,
  postUserId: number,
): boolean => {
  if (!user) return false;
  // Users can edit their own posts, moderators and admins can edit any post
  return user.id === postUserId || canModerate(user);
};

export const canDeletePost = (
  user: UserProfile | null,
  postUserId: number,
): boolean => {
  if (!user) return false;
  // Users can delete their own posts, moderators and admins can delete any post
  return user.id === postUserId || canModerate(user);
};

export const canEditThread = (
  user: UserProfile | null,
  threadUserId: number,
): boolean => {
  if (!user) return false;
  // Users can edit their own threads, moderators and admins can edit any thread
  return user.id === threadUserId || canModerate(user);
};

export const canDeleteThread = (
  user: UserProfile | null,
  threadUserId: number,
): boolean => {
  if (!user) return false;
  // Users can delete their own threads, moderators and admins can delete any thread
  return user.id === threadUserId || canModerate(user);
};

export const canLockThread = (user: UserProfile | null): boolean => {
  return canModerate(user);
};

export const canPinThread = (user: UserProfile | null): boolean => {
  return canModerate(user);
};

export const canViewModerationLogs = (user: UserProfile | null): boolean => {
  return canModerate(user);
};
