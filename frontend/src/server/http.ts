import { createHash } from 'node:crypto';
import { Server, type IncomingMessage, type ServerResponse } from 'node:http';
import { brotliCompressSync, constants, gzipSync } from 'node:zlib';
import { CLIENT_IP_HEADER } from '@/lib/client-ip';
import { env } from '@/lib/env';
import { contentSecurityPolicy, inspectInlineScripts } from './csp';

/*
 * The one place that touches Node's HTTP server. Next has no hook that sees finished HTML, and a
 * custom server would give up `output: 'standalone'`, so instrumentation.ts installs this at
 * startup. It does two jobs:
 *
 * 1. Adds the Content-Security-Policy to HTML responses (see csp.ts), then compresses them.
 *    Both results are remembered per document, so a cached page costs one hash and one lookup.
 * 2. Records the caller's IP in a header that callers cannot forge, for the API's rate limits.
 */

type Prepared = { csp: string; plain: Buffer; br?: Buffer; gzip?: Buffer };

const MAX_REMEMBERED = 300;
const remembered = new Map<string, Prepared>();

function prepare(plain: Buffer): Prepared {
  const key = createHash('sha256').update(plain).digest('base64');
  let entry = remembered.get(key);
  if (!entry) {
    const { hashes, blocked } = inspectInlineScripts(plain.toString('utf8'));
    for (const body of blocked) {
      console.warn(`CSP: refused to allow an unrecognised inline script: ${body.slice(0, 120)}`);
    }
    entry = { csp: contentSecurityPolicy(hashes, env.isHttps), plain };
    if (remembered.size >= MAX_REMEMBERED) {
      remembered.delete(remembered.keys().next().value as string);
    }
  } else {
    remembered.delete(key); // Re-inserted below, which keeps the map in least-recently-used order.
  }
  remembered.set(key, entry);
  return entry;
}

function encode(entry: Prepared, accepts: string): [body: Buffer, encoding?: 'br' | 'gzip'] {
  if (/\bbr\b/.test(accepts)) {
    entry.br ??= brotliCompressSync(entry.plain, {
      params: {
        [constants.BROTLI_PARAM_QUALITY]: 6,
        [constants.BROTLI_PARAM_SIZE_HINT]: entry.plain.length,
      },
    });
    return [entry.br, 'br'];
  }
  if (/\bgzip\b/.test(accepts)) {
    entry.gzip ??= gzipSync(entry.plain);
    return [entry.gzip, 'gzip'];
  }
  return [entry.plain];
}

/** The address of the caller, counting `hops` trusted proxies in front of this server. */
export function clientIp(req: IncomingMessage, hops: number): string {
  const socket = req.socket.remoteAddress?.replace(/^::ffff:/, '') ?? '';
  if (hops < 1) return socket;
  const forwarded = String(req.headers['x-forwarded-for'] ?? '')
    .split(',')
    .map((part) => part.trim())
    .filter(Boolean);
  return forwarded.at(-hops) ?? socket;
}

function mayBeDocument(req: IncomingMessage): boolean {
  const { pathname } = new URL(req.url ?? '/', 'http://localhost');
  return (
    !req.headers.rsc &&
    !req.headers['next-action'] &&
    !/^\/(?:_next|api|og)\//.test(pathname) &&
    !/\.\w+$/.test(pathname)
  );
}

type AnyArgs = readonly unknown[];
const callbackIn = (args: AnyArgs) =>
  args.find((arg): arg is () => void => typeof arg === 'function');

/**
 * Holds an HTML response back until it is complete, then sends it with its policy. Anything that
 * turns out not to be HTML is passed through untouched.
 */
function finishHtml(req: IncomingMessage, res: ServerResponse): void {
  const accepts = String(req.headers['accept-encoding'] ?? '');
  // Next would otherwise compress the body before it reaches us.
  delete req.headers['accept-encoding'];

  const send = {
    writeHead: res.writeHead.bind(res) as (...args: AnyArgs) => ServerResponse,
    flushHeaders: res.flushHeaders.bind(res),
    write: res.write.bind(res) as (...args: AnyArgs) => boolean,
    end: res.end.bind(res) as (...args: AnyArgs) => ServerResponse,
  };
  const chunks: Buffer[] = [];
  let mode: 'undecided' | 'hold' | 'pass' = 'undecided';

  const holding = () => {
    if (mode === 'undecided') {
      mode = String(res.getHeader('content-type') ?? '').startsWith('text/html') ? 'hold' : 'pass';
    }
    return mode === 'hold';
  };

  const collect = ([chunk, encoding]: AnyArgs) => {
    if (typeof chunk === 'string') {
      const charset = typeof encoding === 'string' ? (encoding as BufferEncoding) : 'utf8';
      chunks.push(Buffer.from(chunk, charset));
    } else if (chunk instanceof Uint8Array) {
      chunks.push(Buffer.from(chunk));
    }
  };

  const held = {
    writeHead(...args: AnyArgs) {
      const headers = args.find((arg) => typeof arg === 'object' && arg !== null) ?? {};
      if (mode !== 'pass') {
        for (const [name, value] of Object.entries(headers)) res.setHeader(name, value);
      }
      if (!holding()) return send.writeHead(...args);
      res.statusCode = Number(args[0]);
      return res;
    },
    flushHeaders() {
      if (!holding()) send.flushHeaders();
    },
    write(...args: AnyArgs) {
      if (!holding()) return send.write(...args);
      collect(args);
      const done = callbackIn(args);
      if (done) process.nextTick(done);
      return true;
    },
    end(...args: AnyArgs) {
      if (!holding()) return send.end(...args);
      collect(args);
      mode = 'pass';
      const done = callbackIn(args);
      // HEAD and 304 responses have no body, and a 304 keeps the policy the browser stored.
      if (chunks.length === 0) return send.end(done);

      const entry = prepare(Buffer.concat(chunks));
      const [body, encoding] = encode(entry, accepts);
      res.setHeader('Content-Security-Policy', entry.csp);
      res.setHeader('Content-Length', body.length);
      if (encoding) res.setHeader('Content-Encoding', encoding);
      return send.end(body, done);
    },
  };
  Object.assign(res, held);
}

let installed = false;

export function installHttpHooks(): void {
  if (installed) return;
  installed = true;
  const emit = Server.prototype.emit;
  Server.prototype.emit = function (this: Server, event: string, ...args: unknown[]) {
    if (event === 'request') {
      const [req, res] = args as [IncomingMessage, ServerResponse];
      req.headers[CLIENT_IP_HEADER] = clientIp(req, env.trustedProxyHops);
      if (process.env.NODE_ENV === 'production' && mayBeDocument(req)) finishHtml(req, res);
    }
    return Reflect.apply(emit, this, [event, ...args]);
  } as typeof emit;
}
