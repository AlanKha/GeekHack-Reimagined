# Database

PostgreSQL 16. The schema is hand-written SQL in `backend/internal/database/migrations`, applied by goose under an
advisory lock, so several replicas can start at once. GORM handles simple reads and writes; anything where the plan or
the lock order matters is explicit SQL.

## Schema

| Table | Holds | Worth knowing |
| --- | --- | --- |
| `users` | accounts | unique on `lower(username)` and `lower(email)`; `post_count`, `thread_count`, `reputation` |
| `sessions` | logins | primary key is the SHA-256 of the token (`CHECK` on 32 bytes); the token itself is never stored |
| `categories` | sections, by `position` | `thread_count`, `post_count` |
| `threads` | title, excerpt, flags | `last_post_number`, `reply_count`, `reaction_count`, `view_count`, last activity and poster |
| `posts` | markdown, numbered in a thread | `UNIQUE (thread_id, post_number)`; one counter per reaction type |
| `reactions` | one per user per post | primary key `(post_id, user_id)`; carries `thread_id` |
| `moderation_log` | who did what, and why | the target is a text label, so it outlives renames and deletes |

**Deleting.** Threads are hidden with `deleted_at`. A deleted post becomes a tombstone: it keeps its number, its
reactions are removed, and queries blank its text. Both keep the original text in the table, so an erasure request
needs a separate job, which does not exist yet.

**Counters** cover visible posts in visible threads. They change in the same transaction as the rows they count, and
`DB.CheckInvariants` recomputes all of them from the base tables. The tests call it after a randomized workload of 24
concurrent workers, and after both seeds.

## Writes and locking

Every write takes row locks in one order: **thread, post, user (ascending id), category**. That rules out deadlocks
between them. Foreign key checks take `KEY SHARE`, which does not conflict with the `NO KEY UPDATE` locks used here.

- **Post numbers.** `CreatePost` locks the thread row, checks `locked`, takes `last_post_number + 1` and inserts. Writers
  to one thread queue; other threads are unaffected until the category update. The unique constraint is the backstop.
- **Timestamps** use `clock_timestamp()` after the lock is granted. `now()` is when the transaction began, so a writer
  that waited would look older than the post before it.
- **The category row** is the hottest, since every post in a category updates it. It is updated last, just before the
  commit. If that ever limits throughput, the next step is to queue deltas and fold them in periodically.
- **Reactions** hold the thread and post locks while they compare the stored reaction with the requested one, so a
  double click finds nothing left to do.

Connections set `statement_timeout` 10s (3s for search), `lock_timeout` 5s and an idle-in-transaction timeout. These are
startup parameters, so use a direct database URL, not a transaction-mode pooler such as PgBouncer. The pool is capped
at 25 connections per process.

## Indexes that need explaining

| Index | Why |
| --- | --- |
| `threads_active_idx`, `threads_new_idx`, `threads_top_idx` | One per sort order, matching its `ORDER BY` exactly, so `LIMIT` stops after one page. `id` at the end keeps ties stable |
| `threads_category_*_idx` | The same three with `(category_id, pinned DESC, ...)` in front, because pins come first only inside a category |
| `threads_author_idx` | Profile pages |
| `posts_thread_number_key` | The constraint, and also the paging index: page N is a range of numbers, not an `OFFSET` |
| `reactions_user_thread_idx` | "My reactions in this thread" without visiting every post in it. This is why `thread_id` is copied |
| `sessions_user_idx` | A ban revokes all sessions |
| `posts_content_tsv_idx`, `threads_title_tsv_idx` | GIN for search. `fastupdate = off` makes inserts a little slower so that searches never scan a pending list |

The thread indexes are partial (`WHERE deleted_at IS NULL`). The cost of having this many is that each reply rewrites
index entries for its thread; a forum reads its lists far more often. The latest thread per category reuses
`threads_category_active_idx` with two probes, pinned and unpinned, instead of adding an index.

Three foreign keys have no index on purpose: `posts.author_id`, `threads.last_poster_id` and
`moderation_log.moderator_id`. Users are never deleted and nothing looks rows up by them.

## Search

`websearch_to_tsquery` over generated `tsvector` columns: titles have weight A and bodies weight C. The result is the
best post per thread. Ranking needs every candidate row, so the number of candidates is capped:

1. Up to 500 matching titles, newest first.
2. Matches among the newest 5,000 posts, up to 500.
3. Only if step 2 found fewer than 200: up to 500 matches from the GIN index.

A search with fewer than 200 recent and 500 indexed matches is ranked in full, unless it has a phrase or a category
filter. Those are checked on up to 10,000 index matches, since GIN stores neither word positions nor categories.

Step 2 checks each thread in a scalar subquery. As a join, the planner read the whole window, reordered it by thread and
then applied the limit, so a common word returned 1,000 matches from the oldest threads instead of the newest posts. JIT
compilation is off for searches: it added up to 28 ms to queries that run in under 20.

What this gives up:

- For common words the total is a floor, not a count, and the best match may be an old post that was never considered.
- A rare phrase made of common words can be missed. Before the 10,000 cap, one such phrase took 2.25 s because Postgres
  had to verify 552,750 rows.
- All words must be in the title, or all in one post. A match split between the two is not found.

Snippets are built from text with the markdown removed. Matches are marked with two private-use characters that are
first stripped from the text, so a post cannot forge a highlight, and the API returns segments instead of HTML.

## Measurements

Apple M2 (8 cores, 16 GB), PostgreSQL 16.9 from embedded-postgres, `shared_buffers` 512 MB, warm cache. The data is the
bench seed: 1,000,000 posts (9,624 of them tombstones), 50,000 threads, 10,000 users, and one thread of 100,000 posts.
Its text is generated from a small vocabulary, so "common" is extreme: `switch` is in 57% of posts.

Time for the whole store call, all queries and round trips included, over 300 sequential runs. Other work was running
on the machine (load average 12 to 20), so read the p99 column as pessimistic. The search rows are from before the query was
reworked; [performance.md](performance.md) has the current throughput.

| Call | p50 ms | p99 ms |
| --- | ---: | ---: |
| Category list | 0.18 | 0.89 |
| Threads in a category, page 1 | 0.83 | 6.41 |
| Threads in a category, page 500 | 1.59 | 5.54 |
| 100k-post thread, page 1 | 0.27 | 0.90 |
| 100k-post thread, page 5,000 | 0.24 | 0.76 |
| Search `switch` (57% of posts) | 4.09 | 7.03 |
| Search `bootloader` (3%) | 10.90 | 30.09 |
| Search `gb1234` (35 posts) | 3.91 | 4.74 |
| Search `switch keycaps` | 8.27 | 18.70 |
| Same, in one category | 34.91 | 87.67 |
| Search phrase `"switch keycaps"` | 47.37 | 151.19 |
| Search phrase with one match, all words common | 51.69 | 116.59 |
| Same, in one category | 71.92 | 1027.22 |

Reproduce the data with `go run ./cmd/dev -bench` in `backend/`; the first run seeds it.

### Category list

```text
Sort  (cost=24.71..24.73 rows=8 width=162) (actual time=0.059..0.060 rows=8 loops=1)
  Sort Key: c."position"
  Sort Method: quicksort  Memory: 26kB
  Buffers: shared hit=86
  ->  Nested Loop Left Join  (cost=2.61..24.59 rows=8 width=162) (actual time=0.013..0.057 rows=8 loops=1)
        Buffers: shared hit=86
        ->  Nested Loop Left Join  (cost=2.32..19.71 rows=8 width=159) (actual time=0.011..0.047 rows=8 loops=1)
              Buffers: shared hit=62
              ->  Seq Scan on categories c  (cost=0.00..1.08 rows=8 width=100) (actual time=0.001..0.002 rows=8 loops=1)
                    Buffers: shared hit=1
              ->  Limit  (cost=2.32..2.32 rows=1 width=59) (actual time=0.005..0.005 rows=1 loops=8)
                    Buffers: shared hit=61
                    ->  Sort  (cost=2.32..2.32 rows=2 width=59) (actual time=0.005..0.005 rows=1 loops=8)
                          Sort Key: t.last_activity_at DESC, t.id DESC
                          Sort Method: quicksort  Memory: 25kB
                          Buffers: shared hit=61
                          ->  Nested Loop  (cost=0.41..2.31 rows=2 width=59) (actual time=0.003..0.004 rows=2 loops=8)
                                Buffers: shared hit=61
                                ->  Values Scan on "*VALUES*"  (cost=0.00..0.03 rows=2 width=1) (actual time=0.000..0.000 rows=2 loops=8)
                                ->  Limit  (cost=0.41..1.13 rows=1 width=59) (actual time=0.002..0.002 rows=1 loops=16)
                                      Buffers: shared hit=61
                                      ->  Index Scan using threads_category_active_idx on threads t  (cost=0.41..2236.27 rows=3125 width=59) (actual time=0.002..0.002 rows=1 loops=16)
                                            Index Cond: ((category_id = c.id) AND (pinned = "*VALUES*".column1))
                                            Buffers: shared hit=61
        ->  Memoize  (cost=0.30..2.51 rows=1 width=19) (actual time=0.001..0.001 rows=1 loops=8)
              Cache Key: t.last_poster_id
              Cache Mode: logical
              Hits: 0  Misses: 8  Evictions: 0  Overflows: 0  Memory Usage: 1kB
              Buffers: shared hit=24
              ->  Index Scan using users_pkey on users u  (cost=0.29..2.50 rows=1 width=19) (actual time=0.001..0.001 rows=1 loops=8)
                    Index Cond: (id = t.last_poster_id)
                    Buffers: shared hit=24
Planning:
  Buffers: shared hit=13
Planning Time: 0.133 ms
Execution Time: 0.074 ms
```

### Threads in a category, page 1

```text
Sort  (cost=64.82..64.87 rows=20 width=270) (actual time=0.093..0.094 rows=20 loops=1)
  Sort Key: t.pinned DESC, t.last_activity_at DESC, t.id DESC
  Sort Method: quicksort  Memory: 30kB
  Buffers: shared hit=186
  ->  Nested Loop  (cost=1.42..64.38 rows=20 width=270) (actual time=0.016..0.082 rows=20 loops=1)
        Buffers: shared hit=186
        ->  Nested Loop  (cost=1.13..58.21 rows=20 width=267) (actual time=0.015..0.064 rows=20 loops=1)
              Buffers: shared hit=126
              ->  Nested Loop  (cost=0.85..52.05 rows=20 width=251) (actual time=0.013..0.044 rows=20 loops=1)
                    Buffers: shared hit=66
                    ->  Nested Loop  (cost=0.70..50.30 rows=20 width=236) (actual time=0.010..0.035 rows=20 loops=1)
                          Buffers: shared hit=64
                          ->  Limit  (cost=0.41..1.05 rows=20 width=17) (actual time=0.006..0.008 rows=20 loops=1)
                                Buffers: shared hit=4
                                ->  Index Only Scan using threads_category_active_idx on threads t_1  (cost=0.41..399.90 rows=12678 width=17) (actual time=0.006..0.007 rows=20 loops=1)
                                      Index Cond: (category_id = 1)
                                      Heap Fetches: 0
                                      Buffers: shared hit=4
                          ->  Index Scan using threads_pkey on threads t  (cost=0.29..2.45 rows=1 width=236) (actual time=0.001..0.001 rows=1 loops=20)
                                Index Cond: (id = t_1.id)
                                Buffers: shared hit=60
                    ->  Memoize  (cost=0.14..0.16 rows=1 width=31) (actual time=0.000..0.000 rows=1 loops=20)
                          Cache Key: t.category_id
                          Cache Mode: logical
                          Hits: 19  Misses: 1  Evictions: 0  Overflows: 0  Memory Usage: 1kB
                          Buffers: shared hit=2
                          ->  Index Scan using categories_pkey on categories c  (cost=0.13..0.15 rows=1 width=31) (actual time=0.001..0.001 rows=1 loops=1)
                                Index Cond: (id = t.category_id)
                                Buffers: shared hit=2
              ->  Index Scan using users_pkey on users author  (cost=0.29..0.31 rows=1 width=24) (actual time=0.001..0.001 rows=1 loops=20)
                    Index Cond: (id = t.author_id)
                    Buffers: shared hit=60
        ->  Index Scan using users_pkey on users poster  (cost=0.29..0.31 rows=1 width=19) (actual time=0.001..0.001 rows=1 loops=20)
              Index Cond: (id = t.last_poster_id)
              Buffers: shared hit=60
Planning:
  Buffers: shared hit=29
Planning Time: 0.319 ms
Execution Time: 0.119 ms
```

Thread lists do use `OFFSET`, because the API has numbered pages. It skips index entries only, and the joins run for the
20 rows on the page. <details><summary>Page 500</summary>

```text
Sort  (cost=378.79..378.84 rows=20 width=270) (actual time=0.830..0.831 rows=20 loops=1)
  Sort Key: t.pinned DESC, t.last_activity_at DESC, t.id DESC
  Sort Method: quicksort  Memory: 30kB
  Buffers: shared hit=258
  ->  Nested Loop  (cost=316.93..378.36 rows=20 width=270) (actual time=0.765..0.820 rows=20 loops=1)
        Buffers: shared hit=258
        ->  Nested Loop  (cost=316.64..372.19 rows=20 width=267) (actual time=0.764..0.804 rows=20 loops=1)
              Buffers: shared hit=198
              ->  Hash Join  (cost=316.36..366.02 rows=20 width=251) (actual time=0.762..0.787 rows=20 loops=1)
                    Hash Cond: (t.category_id = c.id)
                    Buffers: shared hit=138
                    ->  Nested Loop  (cost=315.18..364.77 rows=20 width=236) (actual time=0.755..0.777 rows=20 loops=1)
                          Buffers: shared hit=137
                          ->  Limit  (cost=314.89..315.52 rows=20 width=17) (actual time=0.752..0.754 rows=20 loops=1)
                                Buffers: shared hit=77
                                ->  Index Only Scan using threads_category_active_idx on threads t_1  (cost=0.41..399.90 rows=12678 width=17) (actual time=0.005..0.547 rows=10000 loops=1)
                                      Index Cond: (category_id = 1)
                                      Heap Fetches: 0
                                      Buffers: shared hit=77
                          ->  Index Scan using threads_pkey on threads t  (cost=0.29..2.45 rows=1 width=236) (actual time=0.001..0.001 rows=1 loops=20)
                                Index Cond: (id = t_1.id)
                                Buffers: shared hit=60
                    ->  Hash  (cost=1.08..1.08 rows=8 width=31) (actual time=0.005..0.005 rows=8 loops=1)
                          Buckets: 1024  Batches: 1  Memory Usage: 9kB
                          Buffers: shared hit=1
                          ->  Seq Scan on categories c  (cost=0.00..1.08 rows=8 width=31) (actual time=0.003..0.003 rows=8 loops=1)
                                Buffers: shared hit=1
              ->  Index Scan using users_pkey on users author  (cost=0.29..0.31 rows=1 width=24) (actual time=0.001..0.001 rows=1 loops=20)
                    Index Cond: (id = t.author_id)
                    Buffers: shared hit=60
        ->  Index Scan using users_pkey on users poster  (cost=0.29..0.31 rows=1 width=19) (actual time=0.001..0.001 rows=1 loops=20)
              Index Cond: (id = t.last_poster_id)
              Buffers: shared hit=60
Planning:
  Buffers: shared hit=29
Planning Time: 0.286 ms
Execution Time: 0.850 ms
```

</details>

### Posts in the 100,000-post thread, page 1 and page 5,000

```text
Limit  (cost=0.72..18.98 rows=20 width=145) (actual time=0.004..0.025 rows=20 loops=1)
  Buffers: shared hit=67
  ->  Nested Loop  (cost=0.72..47834.39 rows=52379 width=145) (actual time=0.004..0.024 rows=20 loops=1)
        Buffers: shared hit=67
        ->  Index Scan using posts_thread_number_key on posts p  (cost=0.42..43690.71 rows=52379 width=265) (actual time=0.002..0.003 rows=20 loops=1)
              Index Cond: ((thread_id = 1) AND (post_number > 0) AND (post_number <= 20))
              Buffers: shared hit=10
        ->  Memoize  (cost=0.30..0.32 rows=1 width=29) (actual time=0.001..0.001 rows=1 loops=20)
              Cache Key: p.author_id
              Cache Mode: logical
              Hits: 1  Misses: 19  Evictions: 0  Overflows: 0  Memory Usage: 3kB
              Buffers: shared hit=57
              ->  Index Scan using users_pkey on users u  (cost=0.29..0.31 rows=1 width=29) (actual time=0.001..0.001 rows=1 loops=19)
                    Index Cond: (id = p.author_id)
                    Buffers: shared hit=57
Planning:
  Buffers: shared hit=6
Planning Time: 0.047 ms
Execution Time: 0.035 ms
```

```text
Limit  (cost=0.71..5.15 rows=1 width=145) (actual time=0.006..0.023 rows=20 loops=1)
  Buffers: shared hit=68
  ->  Nested Loop  (cost=0.71..5.15 rows=1 width=145) (actual time=0.005..0.022 rows=20 loops=1)
        Buffers: shared hit=68
        ->  Index Scan using posts_thread_number_key on posts p  (cost=0.42..2.65 rows=1 width=265) (actual time=0.003..0.005 rows=20 loops=1)
              Index Cond: ((thread_id = 1) AND (post_number > 99980) AND (post_number <= 100000))
              Buffers: shared hit=8
        ->  Index Scan using users_pkey on users u  (cost=0.29..2.50 rows=1 width=29) (actual time=0.001..0.001 rows=1 loops=20)
              Index Cond: (id = p.author_id)
              Buffers: shared hit=60
Planning:
  Buffers: shared hit=6
Planning Time: 0.756 ms
Execution Time: 0.032 ms
```

Page 5,000 with `LIMIT 20 OFFSET 99980` instead, for comparison:

```text
Limit  (cost=72334.97..72335.69 rows=1 width=145) (actual time=58.407..58.416 rows=20 loops=1)
  Buffers: shared hit=85360
  ->  Nested Loop  (cost=0.72..72334.97 rows=99686 width=145) (actual time=0.009..56.439 rows=100000 loops=1)
        Buffers: shared hit=85360
        ->  Index Scan using posts_thread_number_key on posts p  (cost=0.42..67025.07 rows=99686 width=265) (actual time=0.005..24.171 rows=100000 loops=1)
              Index Cond: (thread_id = 1)
              Buffers: shared hit=55486
        ->  Memoize  (cost=0.30..0.32 rows=1 width=29) (actual time=0.000..0.000 rows=1 loops=100000)
              Cache Key: p.author_id
              Cache Mode: logical
              Hits: 90042  Misses: 9958  Evictions: 0  Overflows: 0  Memory Usage: 1323kB
              Buffers: shared hit=29874
              ->  Index Scan using users_pkey on users u  (cost=0.29..0.31 rows=1 width=29) (actual time=0.001..0.001 rows=1 loops=9958)
                    Index Cond: (id = p.author_id)
                    Buffers: shared hit=29874
Planning:
  Buffers: shared hit=6
Planning Time: 0.100 ms
Execution Time: 58.440 ms
```

The range query has a redundant `LIMIT`. The planner treats `post_number` as independent of `thread_id` and expects
52,379 rows for page 1; without the `LIMIT` it hashed the whole users table and took 5.3 ms.

### Search

These plans are for the ranking query, which is most of the work. Snippets and thread details are two further queries.

<details><summary>Common word: <code>switch</code>, 567,477 matching posts. The index scan is "never executed"</summary>

```text
Sort  (cost=5829.60..5829.65 rows=20 width=222) (actual time=2.581..2.583 rows=20 loops=1)
  Sort Key: hits_1.rank DESC, hits_1.thread_id DESC
  Sort Method: quicksort  Memory: 29kB
  Buffers: shared hit=3385
  CTE titles
    ->  Limit  (cost=0.29..168.06 rows=1000 width=12) (actual time=0.002..0.463 rows=1000 loops=1)
          Buffers: shared hit=131
          ->  Index Scan Backward using threads_pkey on threads t  (cost=0.29..3750.89 rows=22355 width=12) (actual time=0.002..0.425 rows=1000 loops=1)
                Filter: ((deleted_at IS NULL) AND (title_tsv @@ '''switch'''::tsquery))
                Rows Removed by Filter: 1210
                Buffers: shared hit=131
  CTE recent
    ->  Limit  (cost=0.71..1030.60 rows=1000 width=237) (actual time=0.004..1.046 rows=1000 loops=1)
          Buffers: shared hit=3174
          ->  Nested Loop  (cost=0.71..5866.96 rows=5696 width=237) (actual time=0.004..1.009 rows=1000 loops=1)
                Buffers: shared hit=3174
                ->  Subquery Scan on p_1  (cost=0.42..1029.94 rows=5696 width=237) (actual time=0.002..0.405 rows=1000 loops=1)
                      Filter: (p_1.content_tsv @@ '''switch'''::tsquery)
                      Rows Removed by Filter: 754
                      Buffers: shared hit=174
                      ->  Limit  (cost=0.42..904.94 rows=10000 width=237) (actual time=0.002..0.267 rows=1754 loops=1)
                            Buffers: shared hit=174
                            ->  Index Scan Backward using posts_pkey on posts  (cost=0.42..89781.53 rows=992593 width=237) (actual time=0.002..0.204 rows=1754 loops=1)
                                  Filter: (deleted_at IS NULL)
                                  Rows Removed by Filter: 18
                                  Buffers: shared hit=174
                ->  Index Scan using threads_pkey on threads t_1  (cost=0.29..0.85 rows=1 width=8) (actual time=0.000..0.000 rows=1 loops=1000)
                      Index Cond: (id = p_1.thread_id)
                      Filter: (deleted_at IS NULL)
                      Buffers: shared hit=3000
  CTE indexed
    ->  Limit  (cost=3224.12..4275.64 rows=570 width=237) (actual time=0.062..0.062 rows=0 loops=1)
          ->  Nested Loop  (cost=3224.12..4275.64 rows=570 width=237) (actual time=0.062..0.062 rows=0 loops=1)
                ->  Subquery Scan on p_2  (cost=3223.83..3380.96 rows=570 width=237) (actual time=0.061..0.062 rows=0 loops=1)
                      Filter: (p_2.content_tsv @@ '''switch'''::tsquery)
                      ->  Limit  (cost=3223.83..3368.46 rows=1000 width=237) (actual time=0.061..0.062 rows=0 loops=1)
                            InitPlan 3 (returns $3)
                              ->  Aggregate  (cost=22.50..22.51 rows=1 width=8) (actual time=0.061..0.061 rows=1 loops=1)
                                    ->  CTE Scan on recent  (cost=0.00..20.00 rows=1000 width=0) (actual time=0.000..0.038 rows=1000 loops=1)
                            ->  Result  (cost=3201.32..84969.69 rows=565348 width=237) (actual time=0.061..0.061 rows=0 loops=1)
                                  One-Time Filter: ($3 < 1000)
                                  ->  Bitmap Heap Scan on posts posts_1  (cost=3201.32..84969.69 rows=565348 width=237) (never executed)
                                        Recheck Cond: ((content_tsv @@ '''switch'''::tsquery) AND (deleted_at IS NULL))
                                        ->  Bitmap Index Scan on posts_content_tsv_idx  (cost=0.00..3059.98 rows=565348 width=0) (never executed)
                                              Index Cond: (content_tsv @@ '''switch'''::tsquery)
                ->  Index Scan using threads_pkey on threads t_2  (cost=0.29..1.57 rows=1 width=8) (never executed)
                      Index Cond: (id = p_2.thread_id)
                      Filter: (deleted_at IS NULL)
  CTE hits
    ->  Hash Full Join  (cost=154.56..179.75 rows=1000 width=20) (actual time=1.687..2.324 rows=1036 loops=1)
          Hash Cond: (titles.thread_id = bodies.thread_id)
          Buffers: shared hit=3305
          ->  CTE Scan on titles  (cost=0.00..20.00 rows=1000 width=12) (actual time=0.002..0.547 rows=1000 loops=1)
                Buffers: shared hit=131
          ->  Hash  (cost=152.06..152.06 rows=200 width=20) (actual time=1.683..1.683 rows=38 loops=1)
                Buckets: 1024  Batches: 1  Memory Usage: 10kB
                Buffers: shared hit=3174
                ->  Subquery Scan on bodies  (cost=142.21..152.06 rows=200 width=20) (actual time=1.631..1.680 rows=38 loops=1)
                      Buffers: shared hit=3174
                      ->  Unique  (cost=142.21..150.06 rows=200 width=24) (actual time=1.630..1.678 rows=38 loops=1)
                            Buffers: shared hit=3174
                            ->  Sort  (cost=142.21..146.14 rows=1570 width=24) (actual time=1.630..1.650 rows=1000 loops=1)
                                  Sort Key: recent_1.thread_id, (ts_rank(recent_1.content_tsv, '''switch'''::tsquery, 1)) DESC, recent_1.post_number
                                  Sort Method: quicksort  Memory: 71kB
                                  Buffers: shared hit=3174
                                  ->  Result  (cost=0.00..58.88 rows=1570 width=24) (actual time=0.005..1.451 rows=1000 loops=1)
                                        Buffers: shared hit=3174
                                        ->  Append  (cost=0.00..39.25 rows=1570 width=52) (actual time=0.004..1.307 rows=1000 loops=1)
                                              Buffers: shared hit=3174
                                              ->  CTE Scan on recent recent_1  (cost=0.00..20.00 rows=1000 width=52) (actual time=0.004..1.209 rows=1000 loops=1)
                                                    Buffers: shared hit=3174
                                              ->  CTE Scan on indexed  (cost=0.00..11.40 rows=570 width=52) (actual time=0.062..0.062 rows=0 loops=1)
  ->  Nested Loop Left Join  (cost=72.18..175.12 rows=20 width=222) (actual time=2.555..2.578 rows=20 loops=1)
        Buffers: shared hit=3385
        ->  Aggregate  (cost=22.50..22.51 rows=1 width=8) (actual time=2.452..2.452 rows=1 loops=1)
              Buffers: shared hit=3305
              ->  CTE Scan on hits  (cost=0.00..20.00 rows=1000 width=0) (actual time=1.687..2.426 rows=1036 loops=1)
                    Buffers: shared hit=3305
        ->  Nested Loop Left Join  (cost=49.68..152.41 rows=20 width=221) (actual time=0.103..0.124 rows=20 loops=1)
              Buffers: shared hit=80
              ->  Limit  (cost=46.61..46.66 rows=20 width=20) (actual time=0.101..0.102 rows=20 loops=1)
                    ->  Sort  (cost=46.61..49.11 rows=1000 width=20) (actual time=0.101..0.101 rows=20 loops=1)
                          Sort Key: hits_1.rank DESC, hits_1.thread_id DESC
                          Sort Method: top-N heapsort  Memory: 26kB
                          ->  CTE Scan on hits hits_1  (cost=0.00..20.00 rows=1000 width=20) (actual time=0.000..0.037 rows=1036 loops=1)
              ->  Index Scan using posts_thread_number_key on posts p  (cost=3.07..5.29 rows=1 width=209) (actual time=0.001..0.001 rows=1 loops=20)
                    Index Cond: ((thread_id = hits_1.thread_id) AND (post_number = COALESCE((SubPlan 6), 1)))
                    Buffers: shared hit=80
                    SubPlan 6
                      ->  Index Scan using posts_pkey on posts posts_2  (cost=0.42..2.64 rows=1 width=4) (actual time=0.000..0.000 rows=0 loops=20)
                            Index Cond: (id = hits_1.post_id)
Planning:
  Buffers: shared hit=17
Planning Time: 0.283 ms
Execution Time: 2.618 ms
```

</details>

<details><summary>In between: <code>bootloader</code>, 30,884 matching posts</summary>

```text
Sort  (cost=3812.29..3812.34 rows=20 width=222) (actual time=9.140..9.142 rows=20 loops=1)
  Sort Key: hits_1.rank DESC, hits_1.thread_id DESC
  Sort Method: quicksort  Memory: 30kB
  Buffers: shared hit=6591
  CTE titles
    ->  Limit  (cost=870.92..873.17 rows=898 width=12) (actual time=0.417..0.469 rows=912 loops=1)
          Buffers: shared hit=778
          ->  Sort  (cost=870.92..873.17 rows=898 width=12) (actual time=0.417..0.436 rows=912 loops=1)
                Sort Key: t.id DESC
                Sort Method: quicksort  Memory: 60kB
                Buffers: shared hit=778
                ->  Bitmap Heap Scan on threads t  (cost=8.80..826.87 rows=898 width=12) (actual time=0.111..0.357 rows=912 loops=1)
                      Recheck Cond: ((title_tsv @@ '''bootload'''::tsquery) AND (deleted_at IS NULL))
                      Heap Blocks: exact=775
                      Buffers: shared hit=778
                      ->  Bitmap Index Scan on threads_title_tsv_idx  (cost=0.00..8.58 rows=898 width=0) (actual time=0.059..0.059 rows=912 loops=1)
                            Index Cond: (title_tsv @@ '''bootload'''::tsquery)
                            Buffers: shared hit=3
  CTE recent
    ->  Limit  (cost=0.71..1578.73 rows=293 width=237) (actual time=0.008..2.390 rows=317 loops=1)
          Buffers: shared hit=1854
          ->  Nested Loop  (cost=0.71..1578.73 rows=293 width=237) (actual time=0.008..2.378 rows=317 loops=1)
                Buffers: shared hit=1854
                ->  Subquery Scan on p_1  (cost=0.42..1029.94 rows=293 width=237) (actual time=0.007..2.155 rows=317 loops=1)
                      Filter: (p_1.content_tsv @@ '''bootload'''::tsquery)
                      Rows Removed by Filter: 9683
                      Buffers: shared hit=903
                      ->  Limit  (cost=0.42..904.94 rows=10000 width=237) (actual time=0.002..1.500 rows=10000 loops=1)
                            Buffers: shared hit=903
                            ->  Index Scan Backward using posts_pkey on posts  (cost=0.42..89781.53 rows=992593 width=237) (actual time=0.002..1.127 rows=10000 loops=1)
                                  Filter: (deleted_at IS NULL)
                                  Rows Removed by Filter: 104
                                  Buffers: shared hit=903
                ->  Index Scan using threads_pkey on threads t_1  (cost=0.29..1.87 rows=1 width=8) (actual time=0.001..0.001 rows=1 loops=317)
                      Index Cond: (id = p_1.thread_id)
                      Filter: (deleted_at IS NULL)
                      Buffers: shared hit=951
  CTE indexed
    ->  Limit  (cost=176.28..1137.68 rows=29 width=237) (actual time=3.924..4.992 rows=1000 loops=1)
          Buffers: shared hit=3831
          ->  Nested Loop  (cost=176.28..1137.68 rows=29 width=237) (actual time=3.924..4.956 rows=1000 loops=1)
                Buffers: shared hit=3831
                ->  Subquery Scan on p_2  (cost=175.99..1067.16 rows=29 width=237) (actual time=3.923..4.265 rows=1000 loops=1)
                      Filter: (p_2.content_tsv @@ '''bootload'''::tsquery)
                      Buffers: shared hit=831
                      ->  Limit  (cost=175.99..1054.66 rows=1000 width=237) (actual time=3.922..4.176 rows=1000 loops=1)
                            Buffers: shared hit=831
                            InitPlan 3 (returns $3)
                              ->  Aggregate  (cost=6.59..6.60 rows=1 width=8) (actual time=0.020..0.020 rows=1 loops=1)
                                    ->  CTE Scan on recent  (cost=0.00..5.86 rows=293 width=0) (actual time=0.000..0.012 rows=317 loops=1)
                            ->  Result  (cost=169.39..25752.90 rows=29116 width=237) (actual time=3.922..4.142 rows=1000 loops=1)
                                  One-Time Filter: ($3 < 1000)
                                  Buffers: shared hit=831
                                  ->  Bitmap Heap Scan on posts posts_1  (cost=169.39..25752.90 rows=29116 width=237) (actual time=3.902..4.041 rows=1000 loops=1)
                                        Recheck Cond: ((content_tsv @@ '''bootload'''::tsquery) AND (deleted_at IS NULL))
                                        Heap Blocks: exact=818
                                        Buffers: shared hit=831
                                        ->  Bitmap Index Scan on posts_content_tsv_idx  (cost=0.00..162.10 rows=29116 width=0) (actual time=1.942..1.942 rows=30590 loops=1)
                                              Index Cond: (content_tsv @@ '''bootload'''::tsquery)
                                              Buffers: shared hit=13
                ->  Index Scan using threads_pkey on threads t_2  (cost=0.29..2.43 rows=1 width=8) (actual time=0.001..0.001 rows=1 loops=1000)
                      Index Cond: (id = p_2.thread_id)
                      Filter: (deleted_at IS NULL)
                      Buffers: shared hit=3000
  CTE hits
    ->  Hash Full Join  (cost=31.60..54.20 rows=898 width=20) (actual time=8.579..8.792 rows=1561 loops=1)
          Hash Cond: (titles.thread_id = bodies.thread_id)
          Buffers: shared hit=6463
          ->  CTE Scan on titles  (cost=0.00..17.96 rows=898 width=12) (actual time=0.417..0.515 rows=912 loops=1)
                Buffers: shared hit=778
          ->  Hash  (cost=29.10..29.10 rows=200 width=20) (actual time=8.160..8.161 rows=661 loops=1)
                Buckets: 1024  Batches: 1  Memory Usage: 42kB
                Buffers: shared hit=5685
                ->  Subquery Scan on bodies  (cost=25.49..29.10 rows=200 width=20) (actual time=8.005..8.123 rows=661 loops=1)
                      Buffers: shared hit=5685
                      ->  Unique  (cost=25.49..27.10 rows=200 width=24) (actual time=8.004..8.088 rows=661 loops=1)
                            Buffers: shared hit=5685
                            ->  Sort  (cost=25.49..26.29 rows=322 width=24) (actual time=8.004..8.030 rows=1317 loops=1)
                                  Sort Key: recent_1.thread_id, (ts_rank(recent_1.content_tsv, '''bootload'''::tsquery, 1)) DESC, recent_1.post_number
                                  Sort Method: quicksort  Memory: 110kB
                                  Buffers: shared hit=5685
                                  ->  Result  (cost=0.00..12.08 rows=322 width=24) (actual time=0.009..7.838 rows=1317 loops=1)
                                        Buffers: shared hit=5685
                                        ->  Append  (cost=0.00..8.05 rows=322 width=52) (actual time=0.009..7.652 rows=1317 loops=1)
                                              Buffers: shared hit=5685
                                              ->  CTE Scan on recent recent_1  (cost=0.00..5.86 rows=293 width=52) (actual time=0.009..2.447 rows=317 loops=1)
                                                    Buffers: shared hit=1854
                                              ->  CTE Scan on indexed  (cost=0.00..0.58 rows=29 width=52) (actual time=3.925..5.157 rows=1000 loops=1)
                                                    Buffers: shared hit=3831
  ->  Nested Loop Left Join  (cost=65.13..168.07 rows=20 width=222) (actual time=9.101..9.137 rows=20 loops=1)
        Buffers: shared hit=6591
        ->  Aggregate  (cost=20.21..20.22 rows=1 width=8) (actual time=8.978..8.978 rows=1 loops=1)
              Buffers: shared hit=6463
              ->  CTE Scan on hits  (cost=0.00..17.96 rows=898 width=0) (actual time=8.580..8.940 rows=1561 loops=1)
                    Buffers: shared hit=6463
        ->  Nested Loop Left Join  (cost=44.92..147.66 rows=20 width=221) (actual time=0.123..0.157 rows=20 loops=1)
              Buffers: shared hit=128
              ->  Limit  (cost=41.86..41.91 rows=20 width=20) (actual time=0.119..0.121 rows=20 loops=1)
                    ->  Sort  (cost=41.86..44.10 rows=898 width=20) (actual time=0.119..0.120 rows=20 loops=1)
                          Sort Key: hits_1.rank DESC, hits_1.thread_id DESC
                          Sort Method: top-N heapsort  Memory: 26kB
                          ->  CTE Scan on hits hits_1  (cost=0.00..17.96 rows=898 width=20) (actual time=0.000..0.050 rows=1561 loops=1)
              ->  Index Scan using posts_thread_number_key on posts p  (cost=3.07..5.29 rows=1 width=209) (actual time=0.001..0.001 rows=1 loops=20)
                    Index Cond: ((thread_id = hits_1.thread_id) AND (post_number = COALESCE((SubPlan 6), 1)))
                    Buffers: shared hit=80
                    SubPlan 6
                      ->  Index Scan using posts_pkey on posts posts_2  (cost=0.42..2.64 rows=1 width=4) (actual time=0.001..0.001 rows=1 loops=20)
                            Index Cond: (id = hits_1.post_id)
                            Buffers: shared hit=48
Planning:
  Buffers: shared hit=17
Planning Time: 0.298 ms
Execution Time: 9.183 ms
```

</details>

<details><summary>Rare word: <code>gb1234</code>, 35 matching posts</summary>

```text
Sort  (cost=2667.92..2667.97 rows=20 width=222) (actual time=2.204..2.206 rows=20 loops=1)
  Sort Key: hits_1.rank DESC, hits_1.thread_id DESC
  Sort Method: quicksort  Memory: 30kB
  Buffers: shared hit=1210
  CTE titles
    ->  Limit  (cost=274.85..275.48 rows=250 width=12) (actual time=0.001..0.002 rows=0 loops=1)
          Buffers: shared hit=3
          ->  Sort  (cost=274.85..275.48 rows=250 width=12) (actual time=0.001..0.001 rows=0 loops=1)
                Sort Key: t.id DESC
                Sort Method: quicksort  Memory: 25kB
                Buffers: shared hit=3
                ->  Bitmap Heap Scan on threads t  (cost=5.40..264.89 rows=250 width=12) (actual time=0.001..0.001 rows=0 loops=1)
                      Recheck Cond: ((title_tsv @@ '''gb1234'''::tsquery) AND (deleted_at IS NULL))
                      Buffers: shared hit=3
                      ->  Bitmap Index Scan on threads_title_tsv_idx  (cost=0.00..5.34 rows=250 width=0) (actual time=0.001..0.001 rows=0 loops=1)
                            Index Cond: (title_tsv @@ '''gb1234'''::tsquery)
                            Buffers: shared hit=3
  CTE recent
    ->  Limit  (cost=0.71..1147.61 rows=50 width=237) (actual time=2.050..2.051 rows=0 loops=1)
          Buffers: shared hit=903
          ->  Nested Loop  (cost=0.71..1147.61 rows=50 width=237) (actual time=2.050..2.050 rows=0 loops=1)
                Buffers: shared hit=903
                ->  Subquery Scan on p_1  (cost=0.42..1029.94 rows=50 width=237) (actual time=2.050..2.050 rows=0 loops=1)
                      Filter: (p_1.content_tsv @@ '''gb1234'''::tsquery)
                      Rows Removed by Filter: 10000
                      Buffers: shared hit=903
                      ->  Limit  (cost=0.42..904.94 rows=10000 width=237) (actual time=0.002..1.441 rows=10000 loops=1)
                            Buffers: shared hit=903
                            ->  Index Scan Backward using posts_pkey on posts  (cost=0.42..89781.53 rows=992593 width=237) (actual time=0.002..1.081 rows=10000 loops=1)
                                  Filter: (deleted_at IS NULL)
                                  Rows Removed by Filter: 104
                                  Buffers: shared hit=903
                ->  Index Scan using threads_pkey on threads t_1  (cost=0.29..2.35 rows=1 width=8) (never executed)
                      Index Cond: (id = p_1.thread_id)
                      Filter: (deleted_at IS NULL)
  CTE indexed
    ->  Limit  (cost=33.98..1109.66 rows=5 width=237) (actual time=0.008..0.045 rows=35 loops=1)
          Buffers: shared hit=144
          ->  Nested Loop  (cost=33.98..1109.66 rows=5 width=237) (actual time=0.008..0.044 rows=35 loops=1)
                Buffers: shared hit=144
                ->  Subquery Scan on p_2  (cost=33.69..1097.12 rows=5 width=237) (actual time=0.006..0.018 rows=35 loops=1)
                      Filter: (p_2.content_tsv @@ '''gb1234'''::tsquery)
                      Buffers: shared hit=39
                      ->  Limit  (cost=33.69..1084.62 rows=1000 width=237) (actual time=0.006..0.015 rows=35 loops=1)
                            Buffers: shared hit=39
                            InitPlan 3 (returns $3)
                              ->  Aggregate  (cost=1.12..1.14 rows=1 width=8) (actual time=0.000..0.000 rows=1 loops=1)
                                    ->  CTE Scan on recent  (cost=0.00..1.00 rows=50 width=0) (actual time=0.000..0.000 rows=0 loops=1)
                            ->  Result  (cost=32.56..5248.31 rows=4963 width=237) (actual time=0.006..0.013 rows=35 loops=1)
                                  One-Time Filter: ($3 < 1000)
                                  Buffers: shared hit=39
                                  ->  Bitmap Heap Scan on posts posts_1  (cost=32.56..5248.31 rows=4963 width=237) (actual time=0.005..0.010 rows=35 loops=1)
                                        Recheck Cond: ((content_tsv @@ '''gb1234'''::tsquery) AND (deleted_at IS NULL))
                                        Heap Blocks: exact=35
                                        Buffers: shared hit=39
                                        ->  Bitmap Index Scan on posts_content_tsv_idx  (cost=0.00..31.31 rows=4963 width=0) (actual time=0.003..0.003 rows=35 loops=1)
                                              Index Cond: (content_tsv @@ '''gb1234'''::tsquery)
                                              Buffers: shared hit=4
                ->  Index Scan using threads_pkey on threads t_2  (cost=0.29..2.51 rows=1 width=8) (actual time=0.001..0.001 rows=1 loops=35)
                      Index Cond: (id = p_2.thread_id)
                      Filter: (deleted_at IS NULL)
                      Buffers: shared hit=105
  CTE hits
    ->  Hash Full Join  (cost=5.16..11.46 rows=250 width=20) (actual time=2.122..2.126 rows=31 loops=1)
          Hash Cond: (titles.thread_id = bodies.thread_id)
          Buffers: shared hit=1050
          ->  CTE Scan on titles  (cost=0.00..5.00 rows=250 width=12) (actual time=0.001..0.001 rows=0 loops=1)
                Buffers: shared hit=3
          ->  Hash  (cost=4.48..4.48 rows=55 width=20) (actual time=2.119..2.120 rows=31 loops=1)
                Buckets: 1024  Batches: 1  Memory Usage: 10kB
                Buffers: shared hit=1047
                ->  Subquery Scan on bodies  (cost=3.65..4.48 rows=55 width=20) (actual time=2.113..2.118 rows=31 loops=1)
                      Buffers: shared hit=1047
                      ->  Unique  (cost=3.65..3.93 rows=55 width=24) (actual time=2.112..2.115 rows=31 loops=1)
                            Buffers: shared hit=1047
                            ->  Sort  (cost=3.65..3.79 rows=55 width=24) (actual time=2.112..2.113 rows=35 loops=1)
                                  Sort Key: recent_1.thread_id, (ts_rank(recent_1.content_tsv, '''gb1234'''::tsquery, 1)) DESC, recent_1.post_number
                                  Sort Method: quicksort  Memory: 26kB
                                  Buffers: shared hit=1047
                                  ->  Result  (cost=0.00..2.06 rows=55 width=24) (actual time=2.059..2.109 rows=35 loops=1)
                                        Buffers: shared hit=1047
                                        ->  Append  (cost=0.00..1.38 rows=55 width=52) (actual time=2.059..2.103 rows=35 loops=1)
                                              Buffers: shared hit=1047
                                              ->  CTE Scan on recent recent_1  (cost=0.00..1.00 rows=50 width=52) (actual time=2.050..2.050 rows=0 loops=1)
                                                    Buffers: shared hit=903
                                              ->  CTE Scan on indexed  (cost=0.00..0.10 rows=5 width=52) (actual time=0.008..0.052 rows=35 loops=1)
                                                    Buffers: shared hit=144
  ->  Nested Loop Left Join  (cost=20.34..123.29 rows=20 width=222) (actual time=2.138..2.201 rows=20 loops=1)
        Buffers: shared hit=1210
        ->  Aggregate  (cost=5.62..5.63 rows=1 width=8) (actual time=2.130..2.130 rows=1 loops=1)
              Buffers: shared hit=1050
              ->  CTE Scan on hits  (cost=0.00..5.00 rows=250 width=0) (actual time=2.122..2.129 rows=31 loops=1)
                    Buffers: shared hit=1050
        ->  Nested Loop Left Join  (cost=14.72..117.45 rows=20 width=221) (actual time=0.008..0.070 rows=20 loops=1)
              Buffers: shared hit=160
              ->  Limit  (cost=11.65..11.70 rows=20 width=20) (actual time=0.004..0.006 rows=20 loops=1)
                    ->  Sort  (cost=11.65..12.28 rows=250 width=20) (actual time=0.004..0.005 rows=20 loops=1)
                          Sort Key: hits_1.rank DESC, hits_1.thread_id DESC
                          Sort Method: quicksort  Memory: 27kB
                          ->  CTE Scan on hits hits_1  (cost=0.00..5.00 rows=250 width=20) (actual time=0.000..0.001 rows=31 loops=1)
              ->  Index Scan using posts_thread_number_key on posts p  (cost=3.07..5.29 rows=1 width=209) (actual time=0.001..0.001 rows=1 loops=20)
                    Index Cond: ((thread_id = hits_1.thread_id) AND (post_number = COALESCE((SubPlan 6), 1)))
                    Buffers: shared hit=80
                    SubPlan 6
                      ->  Index Scan using posts_pkey on posts posts_2  (cost=0.42..2.64 rows=1 width=4) (actual time=0.001..0.001 rows=1 loops=20)
                            Index Cond: (id = hits_1.post_id)
                            Buffers: shared hit=80
Planning:
  Buffers: shared hit=17
Planning Time: 0.286 ms
Execution Time: 2.235 ms
```

</details>
