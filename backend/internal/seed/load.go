// Package seed fills an empty database with either a hand-written demo forum or
// a large synthetic one for benchmarks. Both are deterministic apart from
// timestamps, which are relative to now.
package seed

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
)

// ErrNotEmpty means the database already holds users. Seeding never mixes with
// existing data; call Reset first to discard it.
var ErrNotEmpty = errors.New("database is not empty")

// dataset is a whole forum in memory. Rows refer to each other by slice index;
// database ids are index + 1. Posts are in chronological order.
type dataset struct {
	users      []user
	categories []category
	threads    []thread
	posts      []post
	// text returns the content of posts[i]. It is a function so that a million
	// posts can be generated while streaming.
	text func(i int) string
}

type user struct {
	username, email, signature string
	role                       models.Role
	joined                     time.Time
}

type category struct{ slug, name, description string }

type thread struct {
	category, author int
	title            string
	locked, pinned   bool
	views            int
}

type post struct {
	thread, author int
	created        time.Time
	edited         *time.Time
	deleted        bool
	reactions      []reaction
}

type reaction struct {
	user int
	kind models.ReactionType
}

// Password is shared by every seeded account. The demo accounts are public.
const Password = "keyboard-demo"

// passwordHash is bcrypt(Password), precomputed because bcrypt salts are random.
const passwordHash = "$2a$12$GKV5hqpF.XBxqoEZiHfqDOszffr6pkxIM2GWGINNRLsVbh09iRCEa"

// Reset deletes every row and restarts the ids.
func Reset(ctx context.Context, db *database.DB) error {
	_, err := db.SQL().ExecContext(ctx, `
		TRUNCATE users, sessions, categories, threads, posts, reactions, moderation_log RESTART IDENTITY`)
	return err
}

// load writes the dataset with COPY in one transaction and then refreshes the
// planner statistics.
func load(ctx context.Context, db *database.DB, d *dataset) error {
	conn, err := db.SQL().Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	return conn.Raw(func(driverConn any) error {
		c := driverConn.(*stdlib.Conn).Conn()
		// The pool's limits are meant for requests, not for loading a million rows.
		if _, err := c.Exec(ctx, `SET statement_timeout = 0; SET idle_in_transaction_session_timeout = 0`); err != nil {
			return err
		}
		defer func() {
			_, _ = c.Exec(context.WithoutCancel(ctx), `RESET statement_timeout; RESET idle_in_transaction_session_timeout`)
		}()
		if err := pgx.BeginFunc(ctx, c, func(tx pgx.Tx) error { return copyAll(ctx, tx, d) }); err != nil {
			return err
		}
		_, err := c.Exec(ctx, `VACUUM (ANALYZE) users, categories, threads, posts, reactions`)
		return err
	})
}

func copyAll(ctx context.Context, tx pgx.Tx, d *dataset) error {
	// Two seeds started together must not both see an empty table.
	if _, err := tx.Exec(ctx, `LOCK TABLE users IN SHARE ROW EXCLUSIVE MODE`); err != nil {
		return err
	}
	var used bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users)`).Scan(&used); err != nil {
		return err
	}
	if used {
		return ErrNotEmpty
	}

	t := tally(d)

	err := copyRows(ctx, tx, "users",
		[]string{"id", "username", "email", "password_hash", "signature", "role", "created_at", "post_count", "thread_count", "reputation"},
		len(d.users), func(i int) []any {
			u, n := d.users[i], t.users[i]
			return []any{i + 1, u.username, u.email, passwordHash, u.signature, string(u.role), u.joined, n.posts, n.threads, n.reputation}
		})
	if err != nil {
		return err
	}
	err = copyRows(ctx, tx, "categories",
		[]string{"id", "slug", "name", "description", "position", "thread_count", "post_count"},
		len(d.categories), func(i int) []any {
			c, n := d.categories[i], t.categories[i]
			return []any{i + 1, c.slug, c.name, c.description, i + 1, n.threads, n.posts}
		})
	if err != nil {
		return err
	}
	err = copyRows(ctx, tx, "threads",
		[]string{"id", "category_id", "author_id", "title", "excerpt", "locked", "pinned", "created_at",
			"last_post_number", "reply_count", "reaction_count", "view_count", "last_activity_at", "last_poster_id"},
		len(d.threads), func(i int) []any {
			th, n := d.threads[i], t.threads[i]
			first, last := d.posts[n.firstPost], d.posts[n.lastVisible]
			return []any{i + 1, th.category + 1, th.author + 1, th.title, database.Excerpt(d.text(n.firstPost)), th.locked, th.pinned, first.created,
				n.lastNumber, n.replies, n.reactions, th.views, last.created, last.author + 1}
		})
	if err != nil {
		return err
	}

	// Building the GIN index afterwards is several times faster than growing it row by row.
	const searchIndex = "posts_content_tsv_idx"
	var definition string
	if err := tx.QueryRow(ctx, `SELECT indexdef FROM pg_indexes WHERE schemaname = current_schema AND indexname = $1`, searchIndex).Scan(&definition); err != nil {
		return fmt.Errorf("find %s: %w", searchIndex, err)
	}
	if _, err := tx.Exec(ctx, `DROP INDEX `+searchIndex); err != nil {
		return err
	}
	err = copyRows(ctx, tx, "posts",
		[]string{"id", "thread_id", "author_id", "post_number", "content", "created_at", "edited_at", "deleted_at",
			"like_count", "love_count", "laugh_count", "thock_count"},
		len(d.posts), func(i int) []any {
			p := d.posts[i]
			var deleted *time.Time
			if p.deleted {
				at := p.created.Add(time.Hour)
				deleted = &at
			}
			kinds := map[models.ReactionType]int{}
			for _, r := range p.reactions {
				kinds[r.kind]++
			}
			return []any{i + 1, p.thread + 1, p.author + 1, t.numbers[i], d.text(i), p.created, p.edited, deleted,
				kinds[models.ReactionLike], kinds[models.ReactionLove], kinds[models.ReactionLaugh], kinds[models.ReactionThock]}
		})
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, definition); err != nil {
		return err
	}

	type flat struct {
		post int
		reaction
	}
	var reactions []flat
	for i, p := range d.posts {
		for _, r := range p.reactions {
			reactions = append(reactions, flat{i, r})
		}
	}
	err = copyRows(ctx, tx, "reactions", []string{"post_id", "user_id", "thread_id", "type", "created_at"},
		len(reactions), func(i int) []any {
			r := reactions[i]
			p := d.posts[r.post]
			return []any{r.post + 1, r.user + 1, p.thread + 1, string(r.kind), p.created}
		})
	if err != nil {
		return err
	}

	// COPY wrote explicit ids, so move the sequences past them.
	for _, table := range []string{"users", "categories", "threads", "posts"} {
		if _, err := tx.Exec(ctx, fmt.Sprintf(`SELECT setval(pg_get_serial_sequence('%[1]s', 'id'), (SELECT max(id) FROM %[1]s))`, table)); err != nil {
			return err
		}
	}
	return nil
}

func copyRows(ctx context.Context, tx pgx.Tx, table string, columns []string, n int, row func(i int) []any) error {
	_, err := tx.CopyFrom(ctx, pgx.Identifier{table}, columns,
		pgx.CopyFromSlice(n, func(i int) ([]any, error) { return row(i), nil }))
	if err != nil {
		return fmt.Errorf("copy %s: %w", table, err)
	}
	return nil
}

type totals struct {
	users      []struct{ posts, threads, reputation int }
	categories []struct{ threads, posts int }
	threads    []struct{ firstPost, lastVisible, lastNumber, replies, reactions int }
	numbers    []int // post_number of each post
}

// tally computes every denormalized counter, so rows are written once.
func tally(d *dataset) totals {
	t := totals{
		users:      make([]struct{ posts, threads, reputation int }, len(d.users)),
		categories: make([]struct{ threads, posts int }, len(d.categories)),
		threads:    make([]struct{ firstPost, lastVisible, lastNumber, replies, reactions int }, len(d.threads)),
		numbers:    make([]int, len(d.posts)),
	}
	for _, th := range d.threads {
		t.users[th.author].threads++
		t.categories[th.category].threads++
	}
	for i, p := range d.posts {
		n := &t.threads[p.thread]
		n.lastNumber++
		t.numbers[i] = n.lastNumber
		if n.lastNumber == 1 {
			n.firstPost = i
		}
		if p.deleted {
			continue
		}
		n.lastVisible = i
		n.reactions += len(p.reactions)
		if n.lastNumber > 1 {
			n.replies++
		}
		t.users[p.author].posts++
		t.users[p.author].reputation += len(p.reactions)
		t.categories[d.threads[p.thread].category].posts++
	}
	return t
}
