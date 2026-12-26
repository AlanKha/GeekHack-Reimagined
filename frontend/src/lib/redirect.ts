const HERE = 'http://here.invalid';

/**
 * Returns a path on this site, or `fallback`. Anything that a browser could read as another
 * origin (`//evil.com`, `/\evil.com`, `https:evil.com`, control characters) is refused.
 */
export function safeRedirect(value: unknown, fallback = '/'): string {
  if (typeof value !== 'string' || value.length > 512) return fallback;
  if (!value.startsWith('/') || /[\\\u0000-\u0020\u007f]/.test(value)) return fallback;
  let url: URL;
  try {
    url = new URL(value, HERE);
  } catch {
    return fallback;
  }
  if (url.origin !== HERE || url.pathname.startsWith('//')) return fallback;
  // Going back to these after logging in would loop or show raw data.
  if (/^\/(?:login|register|session|api|_next|cached)(?:\/|$)/.test(url.pathname)) return fallback;
  return `${url.pathname}${url.search}${url.hash}`;
}
