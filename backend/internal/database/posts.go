package database

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
)

type postRow struct {
	ID              int64
	ThreadID        int64
	PostNumber      int
	Content         string
	AuthorID        int64
	AuthorUsername  string
	AuthorRole      models.Role
	AuthorSignature string
	AuthorPostCount int
	LikeCount       int
	LoveCount       int
	LaughCount      int
	ThockCount      int
	CreatedAt       time.Time
	EditedAt        *time.Time
	Deleted         bool
}

func (r postRow) model() models.Post {
	return models.Post{
		ID: r.ID, ThreadID: r.ThreadID, PostNumber: r.PostNumber, Content: r.Content,
		Author:          models.Author{ID: r.AuthorID, Username: r.AuthorUsername, Role: r.AuthorRole},
		AuthorSignature: r.AuthorSignature, AuthorPostCount: r.AuthorPostCount,
		Reactions: models.ReactionCounts{Like: r.LikeCount, Love: r.LoveCount, Laugh: r.LaughCount, Thock: r.ThockCount},
		CreatedAt: r.CreatedAt, EditedAt: r.EditedAt, Deleted: r.Deleted,
	}
}

// Deleted text is blanked in SQL, so it never leaves the database.
const postSelect = `
	SELECT p.id, p.thread_id, p.post_number,
	       CASE WHEN p.deleted_at IS NULL THEN p.content ELSE '' END AS content,
	       p.author_id, u.username AS author_username, u.role AS author_role,
	       CASE WHEN p.deleted_at IS NULL THEN u.signature ELSE '' END AS author_signature,
	       u.post_count AS author_post_count,
	       p.like_count, p.love_count, p.laugh_count, p.thock_count,
	       p.created_at, p.edited_at, p.deleted_at IS NOT NULL AS deleted
	FROM posts p JOIN users u ON u.id = p.author_id`

// Posts selects a range of post numbers instead of using OFFSET. Numbers have no
// gaps, so page N is known in advance and costs the same at any depth.
func (db *DB) Posts(ctx context.Context, threadID int64, p models.PageRequest) (models.Page[models.Post], error) {
	var none models.Page[models.Post]
	g := db.gorm.WithContext(ctx)

	var total int
	if err := g.Raw(`SELECT last_post_number FROM threads WHERE id = ? AND deleted_at IS NULL`, threadID).Take(&total).Error; err != nil {
		return none, mapError(err)
	}
	if !inRange(p, total) {
		return models.NewPage[models.Post](nil, p, total), nil
	}
	// Capped at total so that a reply landing between the two queries cannot
	// show up in a page whose totals do not include it.
	first, last := p.Offset(), min(p.Offset()+p.PerPage, total)
	// LIMIT adds nothing logically, but tells the planner how few rows there are.
	// It assumes post_number is independent of thread_id, so for page 1 of a huge
	// thread it would otherwise expect tens of thousands and hash all users.
	var rows []postRow
	err := g.Raw(postSelect+` WHERE p.thread_id = ? AND p.post_number > ? AND p.post_number <= ? ORDER BY p.post_number LIMIT ?`,
		threadID, first, last, last-first).Scan(&rows).Error
	if err != nil {
		return none, err
	}
	posts := make([]models.Post, len(rows))
	for i, r := range rows {
		posts[i] = r.model()
	}
	return models.NewPage(posts, p, total), nil
}

func (db *DB) Post(ctx context.Context, id int64) (models.Post, error) {
	return selectPost(db.gorm.WithContext(ctx), id)
}

func selectPost(g *gorm.DB, id int64) (models.Post, error) {
	var row postRow
	res := g.Raw(postSelect+` JOIN threads t ON t.id = p.thread_id
		WHERE p.id = ? AND p.deleted_at IS NULL AND t.deleted_at IS NULL`, id).Scan(&row)
	if res.Error != nil {
		return models.Post{}, res.Error
	}
	if res.RowsAffected == 0 {
		return models.Post{}, ErrNotFound
	}
	return row.model(), nil
}

func (db *DB) CreatePost(ctx context.Context, authorID, threadID int64, content string) (models.Post, error) {
	var post models.Post
	err := db.tx(ctx, func(tx *gorm.DB) error {
		// The row lock serializes writers of this thread, which makes the next
		// number safe to take and the locked flag safe to trust.
		t, err := lockThread(tx, threadID)
		if err != nil {
			return err
		}
		if t.Locked {
			return ErrThreadLocked
		}
		// clock_timestamp and not now: now is when the transaction began, before it
		// waited for the lock, so post 8 could appear older than post 7.
		var created struct {
			ID        int64
			CreatedAt time.Time
		}
		number := t.LastPostNumber + 1
		err = tx.Raw(`
			INSERT INTO posts (thread_id, author_id, post_number, content, created_at)
			VALUES (?, ?, ?, ?, clock_timestamp()) RETURNING id, created_at`,
			threadID, authorID, number, content).Take(&created).Error
		if err != nil {
			return err
		}
		// greatest: the server clock may step backwards.
		err = tx.Exec(`
			UPDATE threads
			SET last_post_number = ?, reply_count = reply_count + 1,
			    last_activity_at = greatest(created_at, ?::timestamptz), last_poster_id = ?
			WHERE id = ?`, number, created.CreatedAt, authorID, threadID).Error
		if err != nil {
			return err
		}
		if err := tx.Exec(`UPDATE users SET post_count = post_count + 1 WHERE id = ?`, authorID).Error; err != nil {
			return err
		}
		if post, err = selectPost(tx, created.ID); err != nil {
			return err
		}
		return addToCategory(tx, t.CategoryID, 0, 1)
	})
	return post, err
}

type lockedPost struct {
	ID         int64
	AuthorID   int64
	PostNumber int
	Content    string
	LikeCount  int
	LoveCount  int
	LaughCount int
	ThockCount int
}

func (p lockedPost) counts() models.ReactionCounts {
	return models.ReactionCounts{Like: p.LikeCount, Love: p.LoveCount, Laugh: p.LaughCount, Thock: p.ThockCount}
}

// lockPost locks the post's thread and then the visible post itself.
func lockPost(tx *gorm.DB, id int64) (lockedThread, lockedPost, error) {
	var threadID int64
	var p lockedPost
	if err := tx.Raw(`SELECT thread_id FROM posts WHERE id = ?`, id).Take(&threadID).Error; err != nil {
		return lockedThread{}, p, err
	}
	t, err := lockThread(tx, threadID)
	if err != nil {
		return t, p, err
	}
	err = tx.Raw(`
		SELECT id, author_id, post_number, content, like_count, love_count, laugh_count, thock_count
		FROM posts WHERE id = ? AND deleted_at IS NULL
		FOR NO KEY UPDATE`, id).Take(&p).Error
	return t, p, err
}

// UpdatePost leaves edited_at alone when the content is unchanged.
func (db *DB) UpdatePost(ctx context.Context, id int64, content string, audit *Audit) (models.Post, error) {
	var post models.Post
	err := db.tx(ctx, func(tx *gorm.DB) error {
		t, p, err := lockPost(tx, id)
		if err != nil {
			return err
		}
		if content != p.Content {
			if err := tx.Exec(`UPDATE posts SET content = ?, edited_at = now() WHERE id = ?`, content, id).Error; err != nil {
				return err
			}
			if p.PostNumber == 1 {
				if err := tx.Exec(`UPDATE threads SET excerpt = ? WHERE id = ?`, Excerpt(content), t.ID).Error; err != nil {
					return err
				}
			}
			if audit != nil {
				if err := logAction(tx, *audit, models.ActionEditPost, postLabel(p.PostNumber, t.Title)); err != nil {
					return err
				}
			}
		}
		post, err = selectPost(tx, id)
		return err
	})
	return post, err
}

// DeletePost leaves a tombstone that keeps its number. Its reactions are
// removed, and the thread's last activity falls back to the last visible post.
func (db *DB) DeletePost(ctx context.Context, id int64, audit *Audit) error {
	return db.tx(ctx, func(tx *gorm.DB) error {
		t, p, err := lockPost(tx, id)
		if err != nil {
			return err
		}
		if p.PostNumber == 1 {
			return ErrOpeningPost
		}
		lost := p.LikeCount + p.LoveCount + p.LaughCount + p.ThockCount
		if err := tx.Exec(`DELETE FROM reactions WHERE post_id = ?`, id).Error; err != nil {
			return err
		}
		err = tx.Exec(`
			UPDATE posts
			SET deleted_at = now(), like_count = 0, love_count = 0, laugh_count = 0, thock_count = 0
			WHERE id = ?`, id).Error
		if err != nil {
			return err
		}
		err = tx.Exec(`
			UPDATE threads t
			SET reply_count = t.reply_count - 1, reaction_count = t.reaction_count - ?,
			    last_activity_at = greatest(t.created_at, last.created_at), last_poster_id = last.author_id
			FROM (
				SELECT created_at, author_id FROM posts
				WHERE thread_id = ? AND deleted_at IS NULL
				ORDER BY post_number DESC LIMIT 1
			) last
			WHERE t.id = ?`, lost, t.ID, t.ID).Error
		if err != nil {
			return err
		}
		err = tx.Exec(`UPDATE users SET post_count = post_count - 1, reputation = reputation - ? WHERE id = ?`, lost, p.AuthorID).Error
		if err != nil {
			return err
		}
		if audit != nil {
			if err := logAction(tx, *audit, models.ActionDeletePost, postLabel(p.PostNumber, t.Title)); err != nil {
				return err
			}
		}
		return addToCategory(tx, t.CategoryID, 0, -1)
	})
}

func postLabel(number int, title string) string {
	return fmt.Sprintf("Post #%d in “%s”", number, title)
}
