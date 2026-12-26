package database

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// invariants lists every denormalized value that disagrees with the base
// tables. An empty result means the counters are correct. "Visible" means that
// neither the post nor its thread is deleted.
const invariants = `
WITH visible AS MATERIALIZED (
	SELECT p.id, p.thread_id, t.category_id, p.author_id, p.post_number, p.created_at,
	       p.like_count + p.love_count + p.laugh_count + p.thock_count AS reactions
	FROM posts p JOIN threads t ON t.id = p.thread_id
	WHERE p.deleted_at IS NULL AND t.deleted_at IS NULL
), post_reactions AS (
	SELECT post_id,
	       count(*) FILTER (WHERE type = 'like')  AS likes,
	       count(*) FILTER (WHERE type = 'love')  AS loves,
	       count(*) FILTER (WHERE type = 'laugh') AS laughs,
	       count(*) FILTER (WHERE type = 'thock') AS thocks
	FROM reactions GROUP BY post_id
)
SELECT format('post %s: reaction counts differ from reactions', p.id)
FROM posts p LEFT JOIN post_reactions r ON r.post_id = p.id
WHERE (p.like_count, p.love_count, p.laugh_count, p.thock_count)
   IS DISTINCT FROM (coalesce(r.likes, 0), coalesce(r.loves, 0), coalesce(r.laughs, 0), coalesce(r.thocks, 0))
UNION ALL
SELECT format('post %s: deleted but still has reactions', p.id)
FROM posts p JOIN post_reactions r ON r.post_id = p.id WHERE p.deleted_at IS NOT NULL
UNION ALL
SELECT format('reaction by user %s on post %s: wrong thread_id', r.user_id, r.post_id)
FROM reactions r JOIN posts p ON p.id = r.post_id WHERE r.thread_id <> p.thread_id
UNION ALL
SELECT format('thread %s: last_post_number %s, but posts are numbered %s to %s with %s rows',
              t.id, t.last_post_number, n.first, n.last, n.posts)
FROM threads t
LEFT JOIN (SELECT thread_id, min(post_number) AS first, max(post_number) AS last, count(*) AS posts FROM posts GROUP BY thread_id) n
       ON n.thread_id = t.id
WHERE (n.first, n.last, n.posts) IS DISTINCT FROM (1, t.last_post_number, t.last_post_number::bigint)
UNION ALL
SELECT format('thread %s: replies %s, want %s; reactions %s, want %s',
              t.id, t.reply_count, v.posts - 1, t.reaction_count, v.reactions)
FROM threads t
JOIN (SELECT thread_id, count(*) AS posts, sum(reactions) AS reactions FROM visible GROUP BY thread_id) v ON v.thread_id = t.id
WHERE t.reply_count <> v.posts - 1 OR t.reaction_count <> v.reactions
UNION ALL
SELECT format('thread %s: last activity or last poster is not that of post %s', t.id, v.id)
FROM threads t
JOIN (SELECT DISTINCT ON (thread_id) * FROM visible ORDER BY thread_id, post_number DESC) v ON v.thread_id = t.id
WHERE t.last_activity_at <> greatest(t.created_at, v.created_at) OR t.last_poster_id <> v.author_id
UNION ALL
SELECT format('user %s: posts %s, want %s; reputation %s, want %s; threads %s, want %s',
              u.id, u.post_count, coalesce(v.posts, 0), u.reputation, coalesce(v.reactions, 0), u.thread_count, coalesce(o.threads, 0))
FROM users u
LEFT JOIN (SELECT author_id, count(*) AS posts, sum(reactions) AS reactions FROM visible GROUP BY author_id) v ON v.author_id = u.id
LEFT JOIN (SELECT author_id, count(*) AS threads FROM threads WHERE deleted_at IS NULL GROUP BY author_id) o ON o.author_id = u.id
WHERE (u.post_count, u.reputation, u.thread_count)
   IS DISTINCT FROM (coalesce(v.posts, 0), coalesce(v.reactions, 0), coalesce(o.threads, 0))
UNION ALL
SELECT format('category %s: threads %s, want %s; posts %s, want %s',
              c.id, c.thread_count, coalesce(o.threads, 0), c.post_count, coalesce(v.posts, 0))
FROM categories c
LEFT JOIN (SELECT category_id, count(*) AS posts FROM visible GROUP BY category_id) v ON v.category_id = c.id
LEFT JOIN (SELECT category_id, count(*) AS threads FROM threads WHERE deleted_at IS NULL GROUP BY category_id) o ON o.category_id = c.id
WHERE (c.thread_count, c.post_count) IS DISTINCT FROM (coalesce(o.threads, 0), coalesce(v.posts, 0))
UNION ALL
SELECT format('user %s: banned but has sessions', u.id)
FROM users u WHERE u.banned_at IS NOT NULL AND EXISTS (SELECT 1 FROM sessions s WHERE s.user_id = u.id)
LIMIT 50`

// CheckInvariants recomputes every counter from the base tables and returns an
// error that describes the first mismatches. It reads whole tables: it is for
// tests, seeds and maintenance, not for requests.
func (db *DB) CheckInvariants(ctx context.Context) error {
	tx, err := db.sql.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `SET LOCAL statement_timeout = 0`); err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, invariants)
	if err != nil {
		return fmt.Errorf("check invariants: %w", err)
	}
	defer rows.Close()
	var problems []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return err
		}
		problems = append(problems, p)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(problems) > 0 {
		return fmt.Errorf("database invariants violated:\n  %s", strings.Join(problems, "\n  "))
	}
	return nil
}
