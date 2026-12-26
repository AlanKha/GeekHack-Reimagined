import type { components, operations } from './schema';

type Schemas = components['schemas'];

export type ApiErrorBody = Schemas['Error']['error'];
export type ApiErrorCode = ApiErrorBody['code'];
export type Author = Schemas['Author'];
export type Category = Schemas['Category'];
export type Me = Schemas['Me'];
export type ModerationEntry = Schemas['ModerationEntry'];
export type ModerationPage = Schemas['ModerationPage'];
export type MyReactions =
  operations['listMyReactions']['responses'][200]['content']['application/json'];
export type Post = Schemas['Post'];
export type PostPage = Schemas['PostPage'];
export type ReactionCounts = Schemas['ReactionCounts'];
export type ReactionType = Schemas['ReactionType'];
export type Role = Schemas['Role'];
export type SearchPage = Schemas['SearchPage'];
export type Session = Schemas['Session'];
export type Stats = Schemas['Stats'];
export type Thread = Schemas['Thread'];
export type ThreadPage = Schemas['ThreadPage'];
export type ThreadSort = NonNullable<
  NonNullable<operations['listThreads']['parameters']['query']>['sort']
>;
export type User = Schemas['User'];
