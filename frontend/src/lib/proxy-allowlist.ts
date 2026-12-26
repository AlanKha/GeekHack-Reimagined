export type ProxyTarget = { path: string; auth: boolean };

/**
 * Everything the browser may ask the API for directly. All other calls go through Server
 * Components or Server Actions, so this stays a list and never becomes an open proxy.
 */
const ROUTES: readonly { method: string; pattern: RegExp; auth: boolean }[] = [
  { method: 'GET', pattern: /^me$/, auth: true },
  { method: 'GET', pattern: /^threads\/[1-9]\d{0,17}\/my-reactions$/, auth: true },
  // Markdown source, for the edit box and for quoting.
  { method: 'GET', pattern: /^posts\/[1-9]\d{0,17}$/, auth: false },
  { method: 'POST', pattern: /^threads\/[1-9]\d{0,17}\/view$/, auth: false },
];

export function matchProxy(method: string, segments: readonly string[]): ProxyTarget | null {
  const path = segments.join('/');
  const route = ROUTES.find((entry) => entry.method === method && entry.pattern.test(path));
  return route ? { path: `/api/${path}`, auth: route.auth } : null;
}
