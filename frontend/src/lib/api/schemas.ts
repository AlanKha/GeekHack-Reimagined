import { z } from 'zod';

// Base schemas matching your backend DTOs
export const UserProfileSchema = z.object({
  id: z.number(),
  username: z.string(),
  avatar_url: z.string().optional(),
  signature: z.string().optional(),
  role: z.enum(['user', 'moderator', 'admin']),
  joined_at: z.string().datetime(),
  last_seen: z.string().datetime(),
  post_count: z.number(),
  thread_count: z.number(),
  reputation_score: z.number(),
  is_active: z.boolean(),
});

export const CategorySummarySchema = z.object({
  id: z.number(),
  name: z.string(),
  description: z.string(),
  slug: z.string(),
  thread_count: z.number(),
  post_count: z.number(),
  last_activity: z.string().datetime(),
  display_order: z.number(),
  is_active: z.boolean(),
});

export const ThreadSummarySchema = z.object({
  id: z.number(),
  title: z.string(),
  user_id: z.number(),
  username: z.string(),
  category_id: z.number(),
  category_name: z.string(),
  views: z.number(),
  post_count: z.number(),
  reply_count: z.number(),
  locked: z.boolean(),
  pinned: z.boolean(),
  last_activity: z.string().datetime(),
  last_post_user_id: z.number(),
  last_post_user: z.string(),
  created_at: z.string().datetime(),
});

export const ThreadDetailSchema = ThreadSummarySchema.extend({
  content: z.string(),
});

export const PostSummarySchema = z.object({
  id: z.number(),
  content: z.string(),
  user_id: z.number(),
  username: z.string(),
  user_avatar: z.string().optional(),
  thread_id: z.number(),
  post_number: z.number(),
  reaction_count: z.number(),
  like_count: z.number(),
  created_at: z.string().datetime(),
  edited_at: z.string().datetime().optional(),
  is_deleted: z.boolean(),
});

export const PaginatedResponseSchema = <T extends z.ZodTypeAny>(
  itemSchema: T,
) =>
  z.object({
    data: z.array(itemSchema),
    page: z.number(),
    per_page: z.number(),
    total: z.number(),
    total_pages: z.number(),
    has_next: z.boolean(),
    has_prev: z.boolean(),
  });

export const ForumStatsSchema = z.object({
  total_users: z.number(),
  total_threads: z.number(),
  total_posts: z.number(),
  online_users: z.number(),
  newest_user: z.string(),
  popular_thread: z.string(),
});

// API Request schemas
export const CreateThreadSchema = z.object({
  title: z.string().min(1),
  content: z.string().min(1),
  category_id: z.number(),
});

export const CreatePostSchema = z.object({
  content: z.string().min(1),
  thread_id: z.number(),
});

export const LoginSchema = z.object({
  email: z.string().email(),
  password: z.string().min(1),
});

export const RegisterSchema = z.object({
  username: z.string().min(3),
  email: z.string().email(),
  password: z.string().min(6),
});

export const ReactionSchema = z.object({
  post_id: z.number(),
  reaction_type: z.enum(['like', 'love', 'angry']),
});

// Inferred types
export type UserProfile = z.infer<typeof UserProfileSchema>;
export type CategorySummary = z.infer<typeof CategorySummarySchema>;
export type ThreadSummary = z.infer<typeof ThreadSummarySchema>;
export type ThreadDetail = z.infer<typeof ThreadDetailSchema>;
export type PostSummary = z.infer<typeof PostSummarySchema>;
export type ForumStats = z.infer<typeof ForumStatsSchema>;
export type PaginatedResponse<T> = {
  data: T[];
  page: number;
  per_page: number;
  total: number;
  total_pages: number;
  has_next: boolean;
  has_prev: boolean;
};

// Request types
export type CreateThreadRequest = z.infer<typeof CreateThreadSchema>;
export type CreatePostRequest = z.infer<typeof CreatePostSchema>;
export type LoginRequest = z.infer<typeof LoginSchema>;
export type RegisterRequest = z.infer<typeof RegisterSchema>;
export type ReactionRequest = z.infer<typeof ReactionSchema>;
