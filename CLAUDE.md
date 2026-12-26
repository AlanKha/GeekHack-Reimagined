# GeekHack Reimagined

- `backend/`: Go API (Gin, GORM, PostgreSQL 16, optional Redis). Layout and decisions: `backend/README.md`.
- `frontend/`: Next.js site (React server components, Tailwind).
- `docs/openapi.yaml` is the contract. Change it first, then run `npm run gen:api` in `frontend/`.

## Commands

`make dev`, `make test`, `make lint`, `make e2e`, `make lighthouse`. Narrower:

- `cd backend && go test ./internal/server`
- `cd frontend && npm test`, `npm run lint`, `npm run typecheck`

## Things to know

- Database tests use `tests.NewStore(t)`: a real Postgres, not SQLite, cleaned up automatically.
- Counters change in the same transaction as the rows they count. `DB.CheckInvariants` verifies them.
- Authentication is an opaque session token, not a JWT. The API accepts only `Authorization: Bearer`; the site holds the
  token in an HttpOnly cookie.
- Public pages are cached without a user. Never render anything about the viewer in them; load it on the client.
- Keyset colours live in `frontend/src/styles/keysets.css`, names in `src/lib/keysets.ts`, sources in `docs/keysets.md`.
- Publish only measured numbers, with their conditions (`docs/performance.md`).
