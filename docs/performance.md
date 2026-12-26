# Performance

## Against the original project

**21,081 page views/s against 184: about 114 times the throughput on the same limits.** The original is commit `1ff593f`,
the last one before the rewrite. Both ran in the same containers: API with 3 CPUs and 512 MB, Postgres with 2 CPUs and
2 GB, the same 50,000 threads and 990,376 visible posts, each copied into its own schema.

| Three alternating 30 s runs | Original | Now |
| --- | ---: | ---: |
| Page views/s | 184, 186, 183 | 21,430, 20,845, 21,081 |
| Requests/s, median | 295 | 42,162 |
| p95, median | 37 ms | 9.9 ms |
| Errors | 0 | 0 |
| API CPUs used of 3 | 0.16 | 2.2 |
| Page views/s with 1 API CPU, one 8 s run | 186 | 9,504 |

Why:

- The original's rate limiter took one global mutex and released it only after the request had finished, so the whole
  API answered one request at a time. More CPUs or connections change nothing.
- Every thread list ran `count(*)` over all matching threads. The totals are now counters kept in the same transaction.
- Lists are now kept as encoded JSON until the next write.

What the number does and does not say:

- It is throughput of browsing: 30% home, 30% a category page, 40% a thread. It is not how much faster one page loads.
- It counts page views, because the original needs 1.6 requests for one on average and this version 2.
- Search is left out: the original has none. So is the 100,000-post thread: the original loads all posts of a thread at
  once, and one request for this one took it past 512 MB and the kernel killed it.
- The load is closed-loop (`wrk`, 8 connections for the original, 96 now, near the best throughput of each) and read-only.
- 20,000 client addresses were simulated and no rate limit was reached. The original had its Redis cache.

To repeat it: build `backend/` of `1ff593f`, let it create its schema in a database named `orig`, run
`loadtest/original/convert.sh` in the Postgres container, then `wrk -s loadtest/original/views.lua` with `VERSION=orig` or
`new` and `SLUGS` set to the category slugs in id order.

## Capped run

**5,250 requests/s for 60 s with a p95 of 6 ms and a p99 of 35 ms**, search included, with the API limited to 1 CPU and
512 MB and Postgres to 2 CPUs and 2 GB. These are medians of three runs, all of which passed. The rewrite before this round
of work sustained 1,890 on the same setup, so it is 2.8 times that.

| Version | Page views/s | req/s | p95 ms | p99 ms | 429s | API / Postgres CPUs | |
| --- | ---: | ---: | ---: | ---: | ---: | --- | --- |
| now | 3,000 | 6,301 | 37.9 | 1,927 | 479 | 0.67 / 2.00 | fail |
| **now** | 2,500 | 5,252 | 34.9 | 685 | 208 | 0.68 / 1.86 | pass |
| **now** | 2,500 | 5,246 | 6.0 | 35 | 0 | 0.62 / 1.61 | pass |
| **now** | 2,500 | 5,247 | 3.4 | 23 | 0 | 0.64 / 1.61 | pass |
| before | 900 | 1,887 | 48.9 | 394 | 0 | 0.51 / 1.84 | pass |
| before | 900 | 1,891 | 36.6 | 128 | 0 | 0.50 / 1.84 | pass |
| before | 900 | 1,888 | 49.3 | 899 | 0 | 0.51 / 1.94 | pass |

All runs are 60 s, in order. "Before" was not tried above 900; Postgres was then at 1.84 to 1.94 of its 2 CPUs.

What changed: one search query was 89% of all database time. It now stops after 200 recent matches, checks threads
without a join, and does not trigger JIT compilation. Results are reused for 30 s, and the benchmark repeats its 103 words
and 5 phrases, so part of the gain is that cache. Thread lists are cached until the next write, rows are copied without
reflection, and markdown is stripped without running expressions that cannot match.

k6 runs in a container without limits next to the API, in a 7-CPU Linux VM (Colima, containerd) on an Apple M2. Earlier
runs with k6 on macOS gave 1,470 requests/s for the "before" version; above 3,000 the tunnel into the VM failed, which is
why both versions were measured again. An M2 core is faster than a typical shared cloud vCPU and the network was local,
so a small hosted server will manage less.

### The ceiling of one CPU

Requests/s from one capped CPU doing nothing but answering from memory, `wrk` with 128 connections:

| Server | 2-byte body | 7 KB body |
| --- | ---: | ---: |
| Go `net/http` | 120,759 | 78,531 |
| nginx | 227,503 | |
| Go, raw TCP, no HTTP parsing | 296,064 | 191,015 |

```sh
colima start -p ghbench --runtime containerd --cpu 7 --memory 6
loadtest/capped.sh up
loadtest/capped.sh run 2500 60
```

## Uncapped run on a shared laptop

_From before the search and caching work above._

**These numbers are provisional.** k6, the API and Postgres ran together on one Apple M2 (8 cores, 16 GB) over
loopback, with no CPU or memory limits, while browsers and other builds were running. They show how the parts behave
relative to each other. They are not production capacity.

With 1,000,000 posts, the API answered about **2,100 requests/s for 90 s, about 1,600 of them reading Postgres**. In
three runs the overall p95 was 13.5, 8.9 and 5.2 ms (median 8.9), with no errors and no dropped iterations. At 1,200
page views/s the run failed: 1,409 requests, 0.9%, got a 429 from the search limit.

### Method

- 25 December 2026. Release build of `cmd/api` (`-trimpath -ldflags="-s -w"`, Go 1.27.5, no race detector) from the
  uncommitted `finish-v1` working tree. In-memory cache and rate limiter, no Redis. Access log on, written to a file.
- PostgreSQL 16 from `cmd/dev -bench`, `shared_buffers` 512 MB, `fsync` and `synchronous_commit` on. Counted before
  the first run: 1,000,000 posts (9,624 deleted), 50,000 threads, 10,000 users, 395,016 reactions, 757 MB.
- k6 2.4.0, open model (`constant-arrival-rate`): page views start on schedule however slow the answers are. Each run
  starts a new API process and has 10 s of unmeasured warm-up at half rate.
- Rate limiting on. Each page view picks one of 20,000 client addresses, sent as `X-Client-IP` with the proxy secret.
- A run passes if p95 over all requests is under 100 ms, fewer than 0.1% of answers are not 200 (429 counts as an
  error), and k6 drops no iterations.

| Page views | Requests |
| --- | --- |
| 25% home | category list, stats, newest threads |
| 25% category | category, one of its first 20 pages in a random sort order |
| 35% thread | any of the 50,000 threads, a random page of it |
| 5% deep page | a random page of all threads, or of the 100,000-post thread |
| 10% search | one or two of 103 words, or a rare number; 15% also filter by category, 10% are a common phrase in a category |

There are no think times, and view beacons are left out because they are cheap and would inflate the total.

### Per endpoint at 1,000 page views/s

Median of the three 90 s runs, in ms. The last column is the lowest and highest p99 of the three.

| Endpoint | Answered from | req/s | p50 | p95 | p99 | p99 range |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| categories | app cache | 249 | 0.15 | 0.29 | 0.48 | 0–1 |
| stats | app cache | 249 | 0.10 | 0.18 | 0.30 | 0–1 |
| latest | Postgres | 249 | 0.71 | 1.88 | 16.27 | 6–29 |
| category | Postgres | 249 | 0.23 | 0.60 | 10.10 | 3–16 |
| category_threads | Postgres | 249 | 0.78 | 1.92 | 10.30 | 4–22 |
| thread | Postgres | 350 | 0.23 | 0.59 | 9.59 | 3–17 |
| posts | Postgres | 350 | 0.34 | 0.89 | 8.98 | 3–22 |
| threads_deep | Postgres | 25 | 3.95 | 9.03 | 22.88 | 11–46 |
| posts_deep | Postgres | 25 | 0.43 | 1.00 | 10.88 | 4–25 |
| search | Postgres | 76 | 13.19 | 44.58 | 380.30 | 37–710 |
| search_category | Postgres | 15 | 20.80 | 55.15 | 411.48 | 48–696 |
| search_phrase_cat | Postgres | 10 | 42.18 | 119.88 | 423.62 | 75–767 |

The app caches only `categories` and `stats`, for 30 s and until the next write, so in a read-only run nearly all of
those 500 requests/s are memory reads. "Postgres" means the API queried it; the data was mostly in Postgres's own
memory. The overall p95 hides search, which is 5% of requests: its p99 ranged from 37 to 710 ms.

### What limits it

Search. While overloaded at 700 page views/s, before the change below, sampling `pg_stat_activity` showed on average
18 of the API's 25 connections running the search ranking query, and goroutines for cheap reads waiting for a
connection. In the same run the API used 0.8 cores and Postgres 2.7. A 10 s CPU profile of the API was mostly system
calls, plus 10% in `database.plainText`, which strips markdown for search snippets.

The API now runs at most 4 searches at a time (`internal/gate`). Others wait up to 2 s and then get a 429.

**This made no measurable difference at 1,000 page views/s**, where both builds pass. Alternating 45 s runs gave a p95 of
6.5, 4.6 and 7.1 ms without the limit and 7.9, 21.8 and 5.8 ms with it. Its purpose is overload: without it, at 1,000
views/s on a busy machine, every read that needed Postgres slowed down (thread lists: p95 1,496 ms); with it, search
was refused and thread lists had a p95 of 15 ms. That comparison is not controlled, because the background load
differed, and needs repeating.

### Reads and writes together

One uncapped 60 s run of 800 page views/s with 300 members writing: **2,049 requests/s, about 90/s of them changing
content, p95 4.9 ms, p99 22.5 ms, no errors**. It created 2,041 replies and 213 threads, deleted 419 posts and set 2,041
reactions, with half of all replies going to one thread. Replies had a p95 of 2.7 ms. This run also sends view beacons,
which the read-only runs leave out. Afterwards `CheckInvariants` recomputed every counter from the base tables and found
no mismatch.

### Not measured yet

- Recovery after overload, and before/after for the search limit under controlled overload.
- Throughput with the cached endpoints left out of the mix. The 1,600 above is the uncached share of a mixed run.

### All runs

Every run of this mix, in order. Latencies in ms. "Other processes" is CPU outside the test, where 800% is the whole
machine. CPU columns are single samples, so short bursts between them are not visible.

| Start | Build | Views/s | req/s | p50 | p95 | p99 | Errors | Dropped views | Load avg before → during | Other processes before → during | Cores API / Postgres | |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 20:32:03 | no gate | 300 × 20s | 629 | 0.45 | 13.51 | 45.73 | 0 | 0 | 4.92 → 5.48 | 145% → 286% | 0.24 / 0.54 | pass |
| 20:32:34 | no gate | 500 × 20s | 1054 | 0.38 | 35.09 | 183.88 | 0 | 0 | 5.25 → 5.14 | 199% → 167% | 0.50 / 1.54 | pass |
| 20:33:06 | no gate | 700 × 20s | 1455 | 38.54 | 988.87 | 1645.82 | 0 | 150 | 5.71 → 19.52 | 362% → 90% | 0.84 / 2.86 | fail |
| 20:33:38 | no gate | 1000 × 20s | 2018 | 186.94 | 1332.46 | 2044.40 | 0 | 795 | 24.52 → 28.29 | 211% → 153% | 1.13 / 3.70 | fail |
| 20:34:24 | no gate, profiled | 700 × 40s | 1429 | 60.40 | 1036.17 | 1772.09 | 0 | 852 | 23.88 → 32.89 | 502% → 300% | 0.79 / 2.68 | fail |
| 20:36:23 | no gate | 600 × 30s | 1058 | 177.24 | 1632.66 | 2704.33 | 0 | 2921 | 17.92 → 23.89 | 587% → 260% | 0.58 / 1.78 | fail |
| 20:37:06 | gate | 600 × 30s | 1261 | 0.33 | 4.84 | 26.25 | 0 | 0 | 26.23 → 18.94 | 295% → 49% | 0.49 / 1.30 | pass |
| 20:37:50 | gate | 1000 × 25s | 2098 | 0.72 | 81.78 | 2028.25 | 429x441 | 0 | 15.49 → 14.93 | 141% → 310% | 1.12 / 3.21 | fail |
| 20:38:28 | gate | 1500 × 25s | 3149 | 1.39 | 137.97 | 2019.13 | 429x2660 | 0 | 15.61 → 17.54 | 238% → 194% | 1.32 / 2.16 | fail |
| 20:39:06 | gate | 2000 × 25s | 4134 | 192.63 | 1995.47 | 2042.45 | 429x4757 | 734 | 17.03 → 31.53 | 345% → 180% | 1.41 / 1.67 | fail |
| 20:39:45 | gate | 2500 × 25s | 5017 | 44.76 | 2000.22 | 2038.70 | 429x5401 | 2761 | 36.33 → 35.01 | 205% → 21% | 1.79 / 2.34 | fail |
| 20:40:30 | gate | 800 × 70s | 1678 | 0.43 | 46.27 | 1028.13 | 429x204 | 6 | 30.10 → 18.10 | 170% → 140% | 0.77 / 2.23 | fail |
| 20:41:53 | gate | 900 × 70s | 1889 | 0.45 | 14.68 | 78.85 | 0 | 0 | 18.53 → 13.00 | 126% → 83% | 0.98 / 2.78 | pass |
| 20:44:56 | gate | 1000 × 60s | 2102 | 0.31 | 9.06 | 29.90 | 0 | 0 | 4.63 → 5.65 | 26% → 185% | 0.70 / 1.85 | pass |
| 20:46:07 | gate | 1200 × 60s | 2521 | 0.42 | 32.15 | 2000.29 | 429x1409 | 0 | 5.92 → 7.23 | 37% → 54% | 0.95 / 3.37 | fail |
| 20:47:25 | gate, **final** | 1000 × 90s | 2099 | 0.39 | 13.47 | 111.72 | 0 | 0 | 12.91 → 11.74 | 382% → 32% | 0.78 / 2.20 | pass |
| 20:49:07 | gate, **final** | 1000 × 90s | 2098 | 0.30 | 8.91 | 31.30 | 0 | 0 | 11.33 → 8.03 | 83% → 15% | 0.62 / 1.67 | pass |
| 20:50:48 | gate, **final** | 1000 × 90s | 2097 | 0.28 | 5.17 | 20.79 | 0 | 0 | 9.08 → 6.38 | 14% → 10% | 0.60 / 1.62 | pass |
| 20:52:29 | no gate | 1000 × 45s | 2095 | 0.29 | 6.52 | 22.27 | 0 | 0 | 6.34 → 5.00 | 17% → 18% | 0.63 / 1.74 | pass |
| 20:53:25 | gate | 1000 × 45s | 2097 | 0.30 | 7.86 | 24.17 | 0 | 0 | 5.53 → 5.27 | 39% → 26% | 0.65 / 1.85 | pass |
| 20:54:21 | no gate | 1000 × 45s | 2102 | 0.28 | 4.60 | 19.87 | 0 | 0 | 4.94 → 3.91 | 20% → 12% | 0.61 / 1.63 | pass |
| 20:55:17 | gate | 1000 × 45s | 2101 | 0.41 | 21.82 | 573.01 | 0 | 0 | 3.59 → 5.65 | 13% → 11% | 0.94 / 2.82 | pass |
| 20:56:14 | no gate | 1000 × 45s | 2102 | 0.32 | 7.10 | 25.89 | 0 | 0 | 8.47 → 6.22 | 20% → 34% | 0.76 / 2.07 | pass |
| 20:57:10 | gate | 1000 × 45s | 2102 | 0.29 | 5.78 | 23.48 | 0 | 0 | 6.94 → 6.07 | 19% → 50% | 0.66 / 1.82 | pass |

`20:34:24` ran with pprof enabled. Two earlier runs with a slightly different search mix are not listed.
