/**
 * Example: How to implement lazy loading for heavy components
 *
 * Use this pattern for components that:
 * - Are not immediately visible (modals, tabs, accordions)
 * - Have large dependencies (rich text editors, charts)
 * - Are rarely used on a page
 *
 * Benefits:
 * - Smaller initial bundle size
 * - Faster page load
 * - Better performance metrics (Lighthouse score)
 *
 * Example usage:
 *
 * ```tsx
 * import { lazy, Suspense } from 'react';
 * import { Skeleton } from '@/components/common/Skeleton';
 *
 * // Lazy load heavy components - they'll only be downloaded when needed
 * const RichTextEditor = lazy(() => import('@/components/RichTextEditor'));
 * const CommentSection = lazy(() => import('@/components/CommentSection'));
 *
 * export const MyComponent = () => {
 *   return (
 *     <div>
 *       <Suspense fallback={<Skeleton className="h-64 w-full" />}>
 *         <RichTextEditor />
 *       </Suspense>
 *     </div>
 *   );
 * };
 * ```
 *
 * In Next.js app router, route-level code splitting is automatic for each page.tsx.
 */

export {};
