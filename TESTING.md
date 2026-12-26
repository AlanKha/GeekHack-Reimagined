# Testing

Run from the repository root. None of it needs Docker.

| Command | Covers |
| --- | --- |
| `make test` | Go unit and integration tests with the race detector; Vitest for the site |
| `make lint` | gofmt, vet, staticcheck, govulncheck, ESLint, TypeScript, OpenAPI |
| `make e2e` | Playwright against a production build with its own API and database, on desktop and mobile |
| `make lighthouse` | Lighthouse budgets, three runs per page |
| `make load` | k6; see [loadtest/README.md](loadtest/README.md) |

**Go.** Tests sit beside the code and use a real Postgres that starts by itself. Call `tests.NewStore(t)` for an empty,
migrated database that cleans up after itself. Set `TEST_DATABASE_URL` to use another server. Responses are checked
against `docs/openapi.yaml`, so change the contract first.

**Site.** Pure functions have tests in `frontend/src/lib/*.test.ts`. One of them checks that every keyset has readable
text. Anything that needs a page belongs in `frontend/e2e`.
