import { createHash } from 'node:crypto';
import { THEME_SCRIPT } from '@/lib/theme-script';

/*
 * Why hashes, and why here.
 *
 * Next.js puts inline scripts (the React Server Components payload) in every page, so a strict
 * CSP needs a nonce or a hash for each. A nonce has to differ on every response, which forces
 * every page to render on every request and throws the page cache away. `experimental.sri` keeps
 * the cache but only covers external files, not these inline scripts.
 *
 * So the finished HTML is inspected on its way out. Same bytes, same hashes: cached pages stay
 * cached. Hashing whatever is there would also bless an injected script, so a script is only
 * hashed when it is exactly our theme script or one of Next's loader calls whose argument parses
 * as pure JSON, that is, data without code. Anything else stays blocked.
 */

const SCRIPT = /<script\b([^>]*)>([\s\S]*?)<\/script>/gi;

const LOADER_CALLS = [
  'self.__next_f.push(',
  '(self.__next_f=self.__next_f||[]).push(',
  '(globalThis["TURBOPACK"] || (globalThis["TURBOPACK"] = [])).push(',
];

function isTrusted(body: string): boolean {
  if (body === THEME_SCRIPT) return true;
  const call = LOADER_CALLS.find((prefix) => body.startsWith(prefix));
  if (!call) return false;
  try {
    JSON.parse(body.slice(call.length).replace(/\);?$/, ''));
    return true;
  } catch {
    return false;
  }
}

export function inspectInlineScripts(html: string): { hashes: string[]; blocked: string[] } {
  const hashes = new Set<string>();
  const blocked: string[] = [];
  for (const [, attributes = '', body = ''] of html.matchAll(SCRIPT)) {
    // JSON-LD is a data block. Browsers never run it and CSP does not apply to it.
    if (/\ssrc=/i.test(attributes) || /type="application\/ld\+json"/i.test(attributes)) continue;
    if (isTrusted(body)) {
      hashes.add(`'sha256-${createHash('sha256').update(body).digest('base64')}'`);
    } else {
      blocked.push(body);
    }
  }
  return { hashes: [...hashes], blocked };
}

export function contentSecurityPolicy(scriptHashes: string[], https: boolean): string {
  return [
    "default-src 'none'",
    ["script-src 'self'", ...scriptHashes].join(' '),
    "style-src 'self'",
    "img-src 'self' data:",
    "font-src 'self'",
    "connect-src 'self'",
    "manifest-src 'self'",
    "form-action 'self'",
    "base-uri 'none'",
    "frame-ancestors 'none'",
    ...(https ? ['upgrade-insecure-requests'] : []),
  ].join('; ');
}
