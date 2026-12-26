import type { NextConfig } from 'next';

/**
 * Public lists are cached per URL. Reading `searchParams` would make a page render on every
 * request, so `?page=` and `?sort=` are rewritten to path segments here and the pages under
 * app/(cached) only ever read `params`. Visitors never see the internal paths.
 */
const page = { type: 'query', key: 'page', value: '(?<page>[1-9][0-9]{0,5})' } as const;
const sort = { type: 'query', key: 'sort', value: '(?<sort>active|new|top)' } as const;

const nextConfig: NextConfig = {
  output: 'standalone',
  poweredByHeader: false,
  reactStrictMode: true,
  // Do not write AGENTS.md into the project.
  agentRules: false,
  experimental: { agentUpgrade: false },

  async rewrites() {
    return {
      beforeFiles: [
        { source: '/', has: [page], destination: '/cached/home/:page' },
        { source: '/', destination: '/cached/home/1' },
        { source: '/c/:slug', has: [sort, page], destination: '/cached/c/:slug/:sort/:page' },
        { source: '/c/:slug', has: [sort], destination: '/cached/c/:slug/:sort/1' },
        { source: '/c/:slug', has: [page], destination: '/cached/c/:slug/active/:page' },
        { source: '/c/:slug', destination: '/cached/c/:slug/active/1' },
        { source: '/t/:id', has: [page], destination: '/cached/t/:id/:page' },
        { source: '/t/:id', destination: '/cached/t/:id/1' },
        { source: '/u/:username', has: [page], destination: '/cached/u/:username/:page' },
        { source: '/u/:username', destination: '/cached/u/:username/1' },
      ],
      afterFiles: [],
      fallback: [],
    };
  },

  // The Content-Security-Policy is added per response in src/server/http.ts.
  async headers() {
    return [
      {
        source: '/:path*',
        headers: [
          { key: 'X-Content-Type-Options', value: 'nosniff' },
          { key: 'X-Frame-Options', value: 'DENY' },
          { key: 'Referrer-Policy', value: 'strict-origin-when-cross-origin' },
          { key: 'Cross-Origin-Opener-Policy', value: 'same-origin' },
          { key: 'Cross-Origin-Resource-Policy', value: 'same-origin' },
          {
            key: 'Permissions-Policy',
            value: 'camera=(), microphone=(), geolocation=(), payment=(), usb=()',
          },
          // Browsers ignore this over plain http, so it is safe on localhost.
          { key: 'Strict-Transport-Security', value: 'max-age=63072000; includeSubDomains' },
        ],
      },
    ];
  },
};

export default nextConfig;
