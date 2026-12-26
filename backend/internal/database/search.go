package database

import (
	"context"
	"database/sql"
	"strings"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
)

// These caps bound the cost of a search however common its words are.
const (
	// searchWindow is how many of the newest posts are checked directly.
	searchWindow = 5_000
	// searchCandidates is how many matching posts from each source, and how many
	// matching titles, are ranked.
	searchCandidates = 500
	// searchEnough recent matches, ten pages of them, make the index unnecessary.
	searchEnough = 200
	// searchScan is how many index matches are read when a phrase or a category
	// still has to be checked against each of them.
	searchScan = 10_000
)

// searchRank returns one row per thread on the page, best first, and always at
// least one row so that the total survives a page past the end.
//
//	$1 query, $2 category id or 0, $3 window, $4 candidates, $5 index matches to read,
//	$6 limit, $7 offset, $8 the query as a tsquery with phrases loosened to AND,
//	$9 recent matches that are enough
//
// A word found in most posts would otherwise mean ranking hundreds of thousands
// of rows, and the index would first have to list them all. "recent" walks back
// from the newest post and finds enough of such words, so "indexed" never runs.
// For anything rarer "indexed" reads the GIN index and stops at the cap. A query
// with few matches is therefore ranked in full; beyond that, results are recent
// posts, plus a sample of older ones if the recent ones are few.
//
// The thread is checked in a scalar subquery and not a join. A join lets the
// planner read the whole window, or all threads, before LIMIT applies, and even
// to reorder it, so that the candidates are no longer the newest matches.
//
// GIN stores no word positions, so a phrase is verified by reading the row. For
// a rare phrase of common words that could mean reading most of the table before
// LIMIT is satisfied. "indexed" therefore looks up the loosened query, which the
// index answers alone, and verifies the phrase on at most $5 rows.
//
// websearch_to_tsquery is repeated because the planner folds it to a constant
// and can then estimate selectivity, which it cannot do through a CTE.
const searchRank = `
WITH titles AS MATERIALIZED (
	SELECT t.id AS thread_id, ts_rank(t.title_tsv, websearch_to_tsquery('english', $1)) AS rank
	FROM threads t
	WHERE t.title_tsv @@ websearch_to_tsquery('english', $1) AND t.deleted_at IS NULL
	  AND ($2 = 0 OR t.category_id = $2)
	ORDER BY t.id DESC
	LIMIT $4
), recent AS MATERIALIZED (
	SELECT p.id, p.thread_id, p.post_number,
	       ts_rank(p.content_tsv, websearch_to_tsquery('english', $1), 1) AS rank -- 1: damp long posts
	FROM (
		SELECT id, thread_id, post_number, content_tsv
		FROM posts WHERE deleted_at IS NULL
		ORDER BY id DESC LIMIT $3
	) p
	WHERE p.content_tsv @@ websearch_to_tsquery('english', $1)
	  AND (SELECT t.deleted_at IS NULL AND ($2 = 0 OR t.category_id = $2) FROM threads t WHERE t.id = p.thread_id)
	LIMIT $4
), indexed AS MATERIALIZED (
	SELECT p.id, p.thread_id, p.post_number,
	       ts_rank(p.content_tsv, websearch_to_tsquery('english', $1), 1) AS rank
	FROM (
		SELECT id, thread_id, post_number, content_tsv
		FROM posts
		WHERE content_tsv @@ $8::tsquery AND deleted_at IS NULL
		  AND (SELECT count(*) FROM recent) < $9
		LIMIT $5
	) p
	WHERE p.content_tsv @@ websearch_to_tsquery('english', $1)
	  AND (SELECT t.deleted_at IS NULL AND ($2 = 0 OR t.category_id = $2) FROM threads t WHERE t.id = p.thread_id)
	LIMIT $4
), bodies AS (
	SELECT DISTINCT ON (thread_id) thread_id, id AS post_id, rank
	FROM (SELECT * FROM recent UNION ALL SELECT * FROM indexed) matched
	ORDER BY thread_id, rank DESC, post_number -- also drops posts found both ways
), hits AS MATERIALIZED (
	SELECT thread_id, bodies.post_id, coalesce(titles.rank, 0) + coalesce(bodies.rank, 0) AS rank
	FROM titles FULL JOIN bodies USING (thread_id)
), page AS (
	SELECT * FROM hits ORDER BY rank DESC, thread_id DESC LIMIT $6 OFFSET $7
)
SELECT total.n, page.thread_id, p.post_number, p.content, page.post_id IS NOT NULL AS in_body
FROM (SELECT count(*) AS n FROM hits) total
LEFT JOIN page ON true
LEFT JOIN posts p ON p.thread_id = page.thread_id
                 AND p.post_number = coalesce((SELECT post_number FROM posts WHERE id = page.post_id), 1)
ORDER BY page.rank DESC, page.thread_id DESC`

// ts_headline marks matches with these private-use characters. They are removed
// from the text first, so nothing a user writes can be mistaken for a marker.
const (
	matchStart = "\uE000"
	matchStop  = "\uE001"
)

var stripMarkers = strings.NewReplacer(matchStart, "", matchStop, "")

const headlineOptions = `StartSel=` + matchStart + `, StopSel=` + matchStop +
	`, MaxFragments=2, MaxWords=24, MinWords=10, FragmentDelimiter=" … "`

type rankedHit struct {
	threadID   int64
	postNumber int
	text       string
	inBody     bool
}

func (db *DB) Search(ctx context.Context, query, categorySlug string, p models.PageRequest) (models.Page[models.SearchHit], error) {
	var none models.Page[models.SearchHit]
	query = strings.ReplaceAll(query, "\x00", " ") // Postgres text cannot hold NUL

	var categoryID int64
	if categorySlug != "" {
		if err := db.sql.QueryRowContext(ctx, `SELECT id FROM categories WHERE slug = $1`, categorySlug).Scan(&categoryID); err != nil {
			return none, mapError(err)
		}
	}
	// There are never more hits than candidates, so later pages are empty.
	limit, offset := p.PerPage, 3*searchCandidates
	if inRange(p, offset) {
		offset = p.Offset()
	}

	tx, err := db.sql.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return none, err
	}
	defer func() { _ = tx.Rollback() }()
	total, ranked, err := rankHits(ctx, tx, query, categoryID, limit, offset)
	if err != nil {
		return none, err
	}
	snippets, err := headlines(ctx, tx, query, ranked)
	if err != nil {
		return none, err
	}
	if err := tx.Commit(); err != nil {
		return none, err
	}

	ids := make([]int64, len(ranked))
	for i, h := range ranked {
		ids[i] = h.threadID
	}
	threads, err := db.threadsByID(ctx, ids)
	if err != nil {
		return none, err
	}
	hits := make([]models.SearchHit, 0, len(ranked))
	for i, h := range ranked {
		if t, ok := threads[h.threadID]; ok { // it may have been deleted a moment ago
			hits = append(hits, models.SearchHit{Thread: t, PostNumber: h.postNumber, Snippet: snippets[i]})
		}
	}
	return models.NewPage(hits, p, total), nil
}

func rankHits(ctx context.Context, tx *sql.Tx, query string, categoryID int64, limit, offset int) (total int, hits []rankedHit, err error) {
	// Estimates for text queries are poor when words are correlated, and the
	// planner may gamble on a sequential scan that never fills the LIMIT. The
	// index has a known worst case, so rule the scan out. Custom plans, because
	// the right plan depends on the words. Compiling a query costs more than running it.
	if _, err := tx.ExecContext(ctx, `
		SELECT set_config('enable_seqscan', 'off', true),
		       set_config('jit', 'off', true),
		       set_config('plan_cache_mode', 'force_custom_plan', true),
		       set_config('statement_timeout', '3s', true)`); err != nil {
		return 0, nil, err
	}
	var parsed, loose string
	err = tx.QueryRowContext(ctx, `
		SELECT q::text, regexp_replace(q::text, '<(-|\d+)>', '&', 'g')
		FROM websearch_to_tsquery('english', $1) q`, query).Scan(&parsed, &loose)
	if err != nil {
		return 0, nil, err
	}
	if parsed == "" { // nothing but stop words or punctuation
		return 0, nil, nil
	}
	scan := searchCandidates
	if categoryID != 0 || loose != parsed {
		scan = searchScan
	}
	rows, err := tx.QueryContext(ctx, searchRank, query, categoryID, searchWindow, searchCandidates, scan, limit, offset, loose, searchEnough)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var threadID, number sql.NullInt64
		var content sql.NullString
		var inBody sql.NullBool
		if err := rows.Scan(&total, &threadID, &number, &content, &inBody); err != nil {
			return 0, nil, err
		}
		if threadID.Valid {
			hits = append(hits, rankedHit{threadID.Int64, int(number.Int64), stripMarkers.Replace(plainText(content.String)), inBody.Bool})
		}
	}
	return total, hits, rows.Err()
}

// headlines builds the snippets of one page in one query. Hits that matched only
// by title get the start of the opening post.
func headlines(ctx context.Context, tx *sql.Tx, query string, hits []rankedHit) ([][]models.SnippetSegment, error) {
	snippets := make([][]models.SnippetSegment, len(hits))
	if len(hits) == 0 {
		return snippets, nil
	}
	texts := make([]string, len(hits))
	for i, h := range hits {
		if h.inBody {
			texts[i] = h.text
		} else {
			snippets[i] = segments(shorten(h.text))
		}
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT i, ts_headline('english', body, websearch_to_tsquery('english', $1), $2)
		FROM unnest($3::text[]) WITH ORDINALITY AS t (body, i)
		WHERE body <> ''`, query, headlineOptions, texts)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var i int
		var headline string
		if err := rows.Scan(&i, &headline); err != nil {
			return nil, err
		}
		snippets[i-1] = segments(headline)
	}
	return snippets, rows.Err()
}

// segments splits marked text into alternating plain and matching parts.
func segments(marked string) []models.SnippetSegment {
	out := []models.SnippetSegment{}
	add := func(text string, match bool) {
		if text != "" {
			out = append(out, models.SnippetSegment{Text: text, Match: match})
		}
	}
	for i, part := range strings.Split(marked, matchStart) {
		if i == 0 {
			add(part, false)
			continue
		}
		match, rest, _ := strings.Cut(part, matchStop)
		add(match, true)
		add(rest, false)
	}
	return out
}
