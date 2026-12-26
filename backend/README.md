# API

The Go API behind GeekHack Reimagined. [`docs/openapi.yaml`](../docs/openapi.yaml) is the contract, and
the tests check every response against it.

## Run

```sh
go run ./cmd/dev          # everything: embedded Postgres, migrations, demo data, API on :8080
go run ./cmd/api          # the API alone, against DATABASE_URL (applies pending migrations)
go test -race ./...       # starts its own Postgres; set TEST_DATABASE_URL to use another server
go test -bench . -run '^$' ./internal/ratelimit
```

None of these need Docker.

| Variable | Default | |
| --- | --- | --- |
| `DATABASE_URL` | required | Postgres URL |
| `PORT` | `8080` | |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `REDIS_URL` | none | Shares cache and rate limits between instances |
| `PROXY_SECRET` | none | Lets the web server pass on the visitor's address in `X-Client-IP` |
| `METRICS_TOKEN` | none | Protects `/metrics` |

A `.env` file is optional; see [`.env.example`](.env.example). Invalid settings stop the process with a
message naming each one.

Operational endpoints: `/healthz` (process is up), `/readyz` (database answers), `/metrics` (Prometheus).

## Packages

| | |
| --- | --- |
| `cmd/api`, `cmd/dev`, `cmd/seed` | Entry points |
| `internal/server` | Routes, middleware and handlers. The only package that knows HTTP |
| `internal/policy` | Who may do what. Pure functions |
| `internal/auth` | Session tokens and password hashing |
| `internal/ratelimit` | Token buckets in memory or Redis |
| `internal/cache` | Read-through cache in memory or Redis |
| `internal/gate` | Caps how many expensive operations run at once |
| `internal/views` | Buffered view counter |
| `internal/redisx` | Redis client that fails fast |
| `internal/database`, `internal/models` | Storage and API types; see [`docs/database.md`](../docs/database.md) |

A request passes through: request ID, metrics and log → panic recovery → security headers → 10 s
deadline → client rate limit → session → user rate limit → handler.

## Decisions

**Opaque session tokens, not JWTs.** Logging out or banning someone has to work immediately. That needs a
lookup per request either way, so a signed token would add key management and buy nothing. The database
holds only SHA-256 hashes; a slow hash is unnecessary for 256 random bits.

**Login gives nothing away.** An unknown email is checked against a decoy hash, so it takes as long and
answers the same as a wrong password. A ban is revealed only after the right password. Registration does
say when an email is taken; hiding that would require sending email, which this project does not do.

**bcrypt is limited to half the cores.** At cost 12 a login takes about 240 ms of CPU on an Apple M2. Excess
logins wait up to 5 seconds, then get a 429, while the rest of the API keeps running.

**At most 4 searches run at once.** A search costs tens of milliseconds of database CPU, other reads under one.
Without a cap, too many searches occupy the whole connection pool and every page waits. Excess ones wait 2 seconds,
then get a 429. Measurements: [`docs/performance.md`](../docs/performance.md).

**Rate limiter locks last nanoseconds.** The original held one global mutex while the handler ran, so the
API served one request at a time. In a benchmark of the limiter alone, with a 1 ms handler and 128 concurrent clients on an Apple M2 it managed
884 requests/s; this one does about 114,000, which is what 128 clients can ask for. Buckets are spread
over 64 locks and each is a single timestamp. With Redis the same algorithm runs as a Lua script.

**Redis is optional at every moment.** If it fails, limits and cache continue in process memory, and a
breaker skips it for 2 seconds at a time so an outage does not slow each request down. Limits never fail
open; during an outage each instance enforces them separately.

**Only two reads are cached**, the category list and the stats, for 30 seconds and until the next write.
Everything else is an index lookup. There are no ETags, because the only client is the web server, whose
fetch cache does not revalidate.

**Views are buffered.** One client counts once per thread per 30 minutes, and counts are written in a batch
every 5 seconds and at shutdown. A crash loses at most 5 seconds of views. Deduplication is per instance.

**Client addresses need proof.** `X-Client-IP` counts only with the right `X-Proxy-Secret`, otherwise anyone
could dodge the limits. IPv6 clients are grouped by /64. Requests that carry the secret but no address are
page renders shared by all visitors, and are exempt from the read limit.

**Moderation is audited by the policy, not by handlers.** `policy.On` returns deny, allow, or
allow-and-audit, and the store writes the log entry in the same transaction as the change. Moderators
acting on their own content are not logged, unless they delete a thread that others replied to.
Locking freezes a thread: only moderators can edit its title or posts.
