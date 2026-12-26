package database

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"gorm.io/gorm"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
)

type threadRow struct {
	ID             int64
	Title          string
	Excerpt        string
	CategorySlug   string
	CategoryName   string
	AuthorID       int64
	AuthorUsername string
	AuthorRole     models.Role
	ViewCount      int
	ReplyCount     int
	PostCount      int
	ReactionCount  int
	Locked         bool
	Pinned         bool
	CreatedAt      time.Time
	LastActivityAt time.Time
	LastPoster     string
}

func (r threadRow) model() models.Thread {
	return models.Thread{
		ID: r.ID, Title: r.Title, Excerpt: r.Excerpt,
		Category:  models.CategoryRef{Slug: r.CategorySlug, Name: r.CategoryName},
		Author:    models.Author{ID: r.AuthorID, Username: r.AuthorUsername, Role: r.AuthorRole},
		ViewCount: r.ViewCount, ReplyCount: r.ReplyCount, PostCount: r.PostCount, ReactionCount: r.ReactionCount,
		Locked: r.Locked, Pinned: r.Pinned,
		CreatedAt: r.CreatedAt, LastActivityAt: r.LastActivityAt, LastPoster: r.LastPoster,
	}
}

const (
	threadColumns = `
		t.id, t.title, t.excerpt, c.slug AS category_slug, c.name AS category_name,
		t.author_id, author.username AS author_username, author.role AS author_role,
		t.view_count, t.reply_count, t.last_post_number AS post_count, t.reaction_count,
		t.locked, t.pinned, t.created_at, t.last_activity_at, poster.username AS last_poster`
	threadJoins = `
		JOIN categories c ON c.id = t.category_id
		JOIN users author ON author.id = t.author_id
		JOIN users poster ON poster.id = t.last_poster_id`
)

// threadOrders are the only sort expressions that reach SQL. Each has a matching index.
var threadOrders = map[ThreadSort]string{
	SortActive: "t.last_activity_at DESC, t.id DESC",
	SortNew:    "t.created_at DESC, t.id DESC",
	SortTop:    "t.reaction_count DESC, t.id DESC",
}

func (db *DB) Threads(ctx context.Context, f ThreadFilter, p models.PageRequest) (models.Page[models.Thread], error) {
	var none models.Page[models.Thread]
	g := db.gorm.WithContext(ctx)

	order, ok := threadOrders[cmp.Or(f.Sort, SortActive)]
	if !ok {
		return none, fmt.Errorf("unknown thread sort %q", f.Sort)
	}
	where, args := "t.deleted_at IS NULL", []any{}

	var total int
	var totalQuery *gorm.DB
	var category struct {
		ID          int64
		ThreadCount int
	}
	if f.CategorySlug != "" {
		if err := g.Raw(`SELECT id, thread_count FROM categories WHERE slug = ?`, f.CategorySlug).Take(&category).Error; err != nil {
			return none, mapError(err)
		}
		where += " AND t.category_id = ?"
		args = append(args, category.ID)
		order = "t.pinned DESC, " + order
		total = category.ThreadCount
	}
	if f.AuthorID != 0 {
		where += " AND t.author_id = ?"
		args = append(args, f.AuthorID)
	}
	switch {
	case f.CategorySlug != "" && f.AuthorID != 0: // no counter for this pair; bounded by one author's threads
		totalQuery = g.Raw(`SELECT count(*) FROM threads t WHERE `+where, args...)
	case f.AuthorID != 0:
		totalQuery = g.Raw(`SELECT thread_count FROM users WHERE id = ?`, f.AuthorID)
	case f.CategorySlug == "":
		totalQuery = g.Raw(`SELECT coalesce(sum(thread_count), 0) FROM categories`)
	}
	if totalQuery != nil {
		if err := totalQuery.Take(&total).Error; err != nil {
			return none, mapError(err)
		}
	}
	if !inRange(p, total) {
		return models.NewPage[models.Thread](nil, p, total), nil
	}

	// Page over the ids first, so that a deep OFFSET skips index entries and not joined rows.
	var rows []threadRow
	err := g.Raw(`
		SELECT `+threadColumns+`
		FROM (SELECT t.id FROM threads t WHERE `+where+` ORDER BY `+order+` LIMIT ? OFFSET ?) page
		JOIN threads t ON t.id = page.id `+threadJoins+`
		ORDER BY `+order, append(args, p.PerPage, p.Offset())...).Scan(&rows).Error
	if err != nil {
		return none, err
	}
	threads := make([]models.Thread, len(rows))
	for i, r := range rows {
		threads[i] = r.model()
	}
	return models.NewPage(threads, p, total), nil
}

func (db *DB) Thread(ctx context.Context, id int64) (models.Thread, error) {
	return selectThread(db.gorm.WithContext(ctx), id)
}

func selectThread(g *gorm.DB, id int64) (models.Thread, error) {
	var row threadRow
	res := g.Raw(`SELECT `+threadColumns+` FROM threads t `+threadJoins+` WHERE t.id = ? AND t.deleted_at IS NULL`, id).Scan(&row)
	if res.Error != nil {
		return models.Thread{}, res.Error
	}
	if res.RowsAffected == 0 {
		return models.Thread{}, ErrNotFound
	}
	return row.model(), nil
}

func (db *DB) threadsByID(ctx context.Context, ids []int64) (map[int64]models.Thread, error) {
	threads := make(map[int64]models.Thread, len(ids))
	if len(ids) == 0 {
		return threads, nil
	}
	var rows []threadRow
	err := db.gorm.WithContext(ctx).
		Raw(`SELECT `+threadColumns+` FROM threads t `+threadJoins+` WHERE t.id IN ? AND t.deleted_at IS NULL`, ids).
		Scan(&rows).Error
	for _, r := range rows {
		threads[r.ID] = r.model()
	}
	return threads, err
}

// Lock order, for every write in this package: thread, post, user (ascending
// id), category. The category row is the most contended, so it comes last and
// is held only until the commit that follows. Foreign key checks take KEY SHARE,
// which does not conflict with the NO KEY UPDATE locks used here.

type lockedThread struct {
	ID             int64
	CategoryID     int64
	AuthorID       int64
	Title          string
	Locked         bool
	Pinned         bool
	LastPostNumber int
	ReplyCount     int
}

func lockThread(tx *gorm.DB, id int64) (lockedThread, error) {
	var t lockedThread
	err := tx.Raw(`
		SELECT id, category_id, author_id, title, locked, pinned, last_post_number, reply_count
		FROM threads WHERE id = ? AND deleted_at IS NULL
		FOR NO KEY UPDATE`, id).Take(&t).Error
	return t, err
}

func addToCategory(tx *gorm.DB, id int64, threads, posts int) error {
	return tx.Exec(`UPDATE categories SET thread_count = thread_count + ?, post_count = post_count + ? WHERE id = ?`, threads, posts, id).Error
}

func (db *DB) CreateThread(ctx context.Context, authorID int64, categorySlug, title, content string) (models.Thread, error) {
	var thread models.Thread
	err := db.tx(ctx, func(tx *gorm.DB) error {
		var categoryID int64
		if err := tx.Raw(`SELECT id FROM categories WHERE slug = ?`, categorySlug).Take(&categoryID).Error; err != nil {
			return err
		}
		var id int64
		err := tx.Raw(`
			INSERT INTO threads (category_id, author_id, title, excerpt, created_at, last_activity_at, last_poster_id)
			VALUES (?, ?, ?, ?, now(), now(), ?) RETURNING id`,
			categoryID, authorID, title, Excerpt(content), authorID).Take(&id).Error
		if err != nil {
			return err
		}
		if err := tx.Exec(`INSERT INTO posts (thread_id, author_id, post_number, content, created_at) VALUES (?, ?, 1, ?, now())`, id, authorID, content).Error; err != nil {
			return err
		}
		if err := tx.Exec(`UPDATE users SET thread_count = thread_count + 1, post_count = post_count + 1 WHERE id = ?`, authorID).Error; err != nil {
			return err
		}
		if thread, err = selectThread(tx, id); err != nil {
			return err
		}
		return addToCategory(tx, categoryID, 1, 1)
	})
	return thread, err
}

// UpdateThread writes one log entry per field that actually changes.
func (db *DB) UpdateThread(ctx context.Context, id int64, patch ThreadPatch, audit *Audit) (models.Thread, error) {
	var thread models.Thread
	err := db.tx(ctx, func(tx *gorm.DB) error {
		t, err := lockThread(tx, id)
		if err != nil {
			return err
		}
		changes := map[string]any{}
		var actions []models.ModerationAction
		if patch.Title != nil && *patch.Title != t.Title {
			changes["title"] = *patch.Title
			actions = append(actions, models.ActionEditThread)
		}
		if patch.Locked != nil && *patch.Locked != t.Locked {
			changes["locked"] = *patch.Locked
			actions = append(actions, pick(*patch.Locked, models.ActionLock, models.ActionUnlock))
		}
		if patch.Pinned != nil && *patch.Pinned != t.Pinned {
			changes["pinned"] = *patch.Pinned
			actions = append(actions, pick(*patch.Pinned, models.ActionPin, models.ActionUnpin))
		}
		if len(changes) > 0 {
			if err := tx.Table("threads").Where("id = ?", id).Updates(changes).Error; err != nil {
				return err
			}
		}
		if audit != nil {
			for _, action := range actions {
				if err := logAction(tx, *audit, action, threadLabel(t.Title)); err != nil {
					return err
				}
			}
		}
		thread, err = selectThread(tx, id)
		return err
	})
	return thread, err
}

// DeleteThread hides the thread and takes its posts and reactions out of every
// counter. The rows stay, so deleting a 100k-post thread rewrites one thread
// row plus one row per distinct author.
func (db *DB) DeleteThread(ctx context.Context, id int64, audit *Audit) error {
	return db.tx(ctx, func(tx *gorm.DB) error {
		t, err := lockThread(tx, id)
		if err != nil {
			return err
		}
		if audit == nil && t.ReplyCount > 0 {
			return ErrHasReplies
		}
		if err := tx.Exec(`UPDATE threads SET deleted_at = now() WHERE id = ?`, id).Error; err != nil {
			return err
		}
		// The thread lock keeps this set of authors fixed until commit.
		err = tx.Exec(`
			SELECT 1 FROM users
			WHERE id IN (SELECT author_id FROM posts WHERE thread_id = ? AND deleted_at IS NULL)
			ORDER BY id FOR NO KEY UPDATE`, id).Error
		if err != nil {
			return err
		}
		err = tx.Exec(`
			UPDATE users u
			SET post_count = u.post_count - lost.posts,
			    reputation = u.reputation - lost.reactions,
			    thread_count = u.thread_count - (u.id = ?)::integer
			FROM (
				SELECT author_id, count(*) AS posts,
				       sum(like_count + love_count + laugh_count + thock_count) AS reactions
				FROM posts WHERE thread_id = ? AND deleted_at IS NULL
				GROUP BY author_id
			) lost
			WHERE u.id = lost.author_id`, t.AuthorID, id).Error
		if err != nil {
			return err
		}
		if audit != nil {
			if err := logAction(tx, *audit, models.ActionDeleteThread, threadLabel(t.Title)); err != nil {
				return err
			}
		}
		return addToCategory(tx, t.CategoryID, -1, -(t.ReplyCount + 1))
	})
}

// AddViews applies a batch of buffered views. Unknown and deleted threads are ignored.
func (db *DB) AddViews(ctx context.Context, views map[int64]int) error {
	ids := make([]int64, 0, len(views))
	for id, n := range views {
		if n > 0 {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	slices.Sort(ids)
	counts := make([]int64, len(ids))
	for i, id := range ids {
		counts[i] = int64(views[id])
	}

	// database/sql and not gorm, which would expand the slices into placeholder lists.
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	// An UPDATE locks rows in plan order, so two batches could deadlock. Lock by id first.
	if _, err := tx.ExecContext(ctx, `SELECT 1 FROM threads WHERE id = ANY($1::bigint[]) ORDER BY id FOR NO KEY UPDATE`, ids); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
		UPDATE threads t SET view_count = t.view_count + v.n
		FROM unnest($1::bigint[], $2::bigint[]) AS v (id, n)
		WHERE t.id = v.id AND t.deleted_at IS NULL`, ids, counts)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func threadLabel(title string) string { return fmt.Sprintf("Thread “%s”", title) }

func pick[T any](cond bool, yes, no T) T {
	if cond {
		return yes
	}
	return no
}
