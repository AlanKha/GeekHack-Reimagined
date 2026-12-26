# GeekHack Reimagined

A keyboard forum, rebuilt to be fast and good to look at. Go API, Next.js site, PostgreSQL.

![Home page in the colours of GMK Serika, with a drawn keyboard whose keys can be pressed](docs/images/home.png)

An unaffiliated portfolio project. All members, threads and posts are invented.

## Measured

| | Result | Conditions |
| --- | --- | --- |
| Against the original version | **114 times the throughput**: 21,081 page views/s, was 184 | Browsing without search; same containers and data; API with 3 CPUs and 512 MB; median of three runs |
| API throughput with search | **5,250 requests/s**, p95 6 ms, p99 35 ms | 1,000,000 posts; API limited to 1 CPU and 512 MB, Postgres to 2 CPUs and 2 GB; read-only; median of three 60 s runs |
| Lighthouse | **100** for performance, accessibility, best practices and SEO | Simulated mid-range phone; home, category and thread pages, production build on localhost |
| Largest Contentful Paint | 0.8 to 0.9 s | Same runs |

These come from one Apple M2, not a hosted server. [docs/performance.md](docs/performance.md) has the method, every run
including the failed ones, and the commands to repeat them.

## Run it

Needs Go and Node 22 or later. No Docker and no database to install: the first start downloads Postgres.

```sh
make dev      # site on http://localhost:3000, API on :8080, filled with demo content
```

Press "Try the demo account" on the home page, or log in as a moderator with `mod@example.com` / `keyboard-demo`.

## What it does

- Threads, replies, quoting, markdown, reactions, full-text search, profiles and paging
- Moderation: lock, pin, delete and ban, with reasons kept in a log for moderators
- Twelve colour schemes taken from real GMK keysets, from Olivia to HyperFuse, with their designers credited
  ([docs/keysets.md](docs/keysets.md))
- Reading, paging and search work without JavaScript; light and dark themes; keyboard shortcuts

![The eight categories, each in the colours of a different keyset](docs/images/categories.png)

## How it works

```
browser ── Next.js (server components, cached pages) ── Go API ── PostgreSQL
                                                          └────── Redis (optional)
```

- **Public pages are cached without a user** and cleared by tag when something changes. What depends on the viewer
  loads afterwards, so a signed-in visitor gets the same fast page.
- **Deep pages cost the same as the first.** Posts are numbered within a thread, so page 5,000 is an index lookup rather
  than an `OFFSET`. [docs/database.md](docs/database.md) explains the schema, indexes and locking.
- **Sessions can be revoked.** Random tokens in an HttpOnly cookie, stored only as SHA-256 hashes, rather than JWTs.
  The browser never sees the API. [SECURITY.md](SECURITY.md) and [backend/README.md](backend/README.md) cover the rest.
- **One contract.** [docs/openapi.yaml](docs/openapi.yaml) generates the TypeScript types, and the Go tests check
  every response against it.

## Checks

```sh
make test         # Go tests with the race detector against real Postgres, and Vitest
make lint         # vet, staticcheck, govulncheck, ESLint, TypeScript, OpenAPI
make e2e          # Playwright on desktop and mobile, with axe accessibility checks
make lighthouse   # fails if a score or budget slips
```

CI is set up to run the same checks, plus CodeQL and OpenSSF Scorecard. More in [TESTING.md](TESTING.md).
[docs/deploy.md](docs/deploy.md) describes hosting.

[MIT licence](LICENSE)
