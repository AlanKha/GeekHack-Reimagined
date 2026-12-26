# Load tests

[k6](https://k6.io) scripts that call the Go API the way the site does.

```sh
brew install k6
cd backend && PROXY_SECRET=load go run ./cmd/dev -bench   # large generated dataset
make load                                                 # read.js, in another terminal
make load SCRIPT=mixed.js                                 # adds writers; changes the database
```

- `read.js`: each visit opens home, a category and a thread. 30% go on to the last page of a long thread, 25% search.
- `mixed.js`: the same readers plus 60 members who post, reply, edit and react. Half the replies hit one thread.
- `capacity.js` with `capped.sh`: finds the limit of a 1 CPU, 512 MB API.
- `original/`: the comparison with the version before the rewrite. See [docs/performance.md](../docs/performance.md).

`RATE` (visits started per second, default 20), `DURATION` (default 1m), `MEMBERS` and `API_URL` can be overridden.

Rate limits stay on. Each visit sends its own `X-Client-IP`, which the API trusts only because `PROXY_SECRET`
matches. k6 exits non-zero if a p95 limit is exceeded, more than 0.1% of requests fail, or it could not start every visit on time.

Results from a laptop running the client, the API and Postgres together show regressions, not production capacity.
Quote a number only with the machine, dataset, rate and commit it came from.
