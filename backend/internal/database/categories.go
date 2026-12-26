package database

import (
	"context"
	"time"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
)

type categoryRow struct {
	ID             int64
	Slug           string
	Name           string
	Description    string
	ThreadCount    int
	PostCount      int
	LatestID       *int64
	LatestTitle    string
	LatestActivity time.Time
	LatestPoster   string
}

func (r categoryRow) model() models.Category {
	c := models.Category{ID: r.ID, Slug: r.Slug, Name: r.Name, Description: r.Description, ThreadCount: r.ThreadCount, PostCount: r.PostCount}
	if r.LatestID != nil {
		c.LatestThread = &models.LatestThread{ID: *r.LatestID, Title: r.LatestTitle, LastActivityAt: r.LatestActivity, LastPoster: r.LatestPoster}
	}
	return c
}

// The latest thread is found with two index probes per category, one for pinned
// and one for unpinned threads. That reuses threads_category_active_idx, which
// has pinned ahead of last_activity_at, instead of needing another index.
const categorySelect = `
	SELECT c.id, c.slug, c.name, c.description, c.thread_count, c.post_count,
	       latest.id AS latest_id, latest.title AS latest_title,
	       latest.last_activity_at AS latest_activity, u.username AS latest_poster
	FROM categories c
	LEFT JOIN LATERAL (
		SELECT newest.*
		FROM (VALUES (true), (false)) AS side (pinned)
		CROSS JOIN LATERAL (
			SELECT t.id, t.title, t.last_activity_at, t.last_poster_id
			FROM threads t
			WHERE t.category_id = c.id AND t.pinned = side.pinned AND t.deleted_at IS NULL
			ORDER BY t.last_activity_at DESC, t.id DESC
			LIMIT 1
		) newest
		ORDER BY newest.last_activity_at DESC, newest.id DESC
		LIMIT 1
	) latest ON true
	LEFT JOIN users u ON u.id = latest.last_poster_id`

func (db *DB) Categories(ctx context.Context) ([]models.Category, error) {
	var rows []categoryRow
	if err := db.gorm.WithContext(ctx).Raw(categorySelect + ` ORDER BY c.position`).Scan(&rows).Error; err != nil {
		return nil, err
	}
	categories := make([]models.Category, len(rows))
	for i, r := range rows {
		categories[i] = r.model()
	}
	return categories, nil
}

func (db *DB) Category(ctx context.Context, slug string) (models.Category, error) {
	var row categoryRow
	res := db.gorm.WithContext(ctx).Raw(categorySelect+` WHERE c.slug = ?`, slug).Scan(&row)
	if res.Error != nil {
		return models.Category{}, res.Error
	}
	if res.RowsAffected == 0 {
		return models.Category{}, ErrNotFound
	}
	return row.model(), nil
}

// Stats sums the category counters. Only users are counted, which is an
// index-only scan over a table that is small next to posts.
func (db *DB) Stats(ctx context.Context) (models.Stats, error) {
	var stats models.Stats
	err := db.gorm.WithContext(ctx).Raw(`
		SELECT (SELECT count(*) FROM users) AS users,
		       coalesce(sum(thread_count), 0) AS threads,
		       coalesce(sum(post_count), 0) AS posts,
		       (SELECT username FROM users WHERE banned_at IS NULL ORDER BY id DESC LIMIT 1) AS newest_user
		FROM categories`).Scan(&stats).Error
	return stats, err
}
