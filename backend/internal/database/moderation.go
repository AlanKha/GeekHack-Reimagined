package database

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
)

type moderationRow struct {
	ID          int64 `gorm:"primaryKey"`
	ModeratorID int64
	Action      models.ModerationAction
	Target      string
	Reason      string
	CreatedAt   time.Time
}

func (moderationRow) TableName() string { return "moderation_log" }

func logAction(tx *gorm.DB, audit Audit, action models.ModerationAction, target string) error {
	return tx.Create(&moderationRow{ModeratorID: audit.ModeratorID, Action: action, Target: target, Reason: audit.Reason}).Error
}

// ModerationLog counts rows for its total: the log is written by hand and read
// only by moderators, so it does not justify a counter.
func (db *DB) ModerationLog(ctx context.Context, p models.PageRequest) (models.Page[models.ModerationEntry], error) {
	var total int64
	g := db.gorm.WithContext(ctx)
	if err := g.Model(&moderationRow{}).Count(&total).Error; err != nil {
		return models.Page[models.ModerationEntry]{}, err
	}
	var entries []models.ModerationEntry
	if inRange(p, int(total)) {
		err := g.Raw(`
			SELECT l.id, u.username AS moderator, l.action, l.target, l.reason, l.created_at
			FROM moderation_log l JOIN users u ON u.id = l.moderator_id
			ORDER BY l.id DESC LIMIT ? OFFSET ?`, p.PerPage, p.Offset()).Scan(&entries).Error
		if err != nil {
			return models.Page[models.ModerationEntry]{}, err
		}
	}
	return models.NewPage(entries, p, int(total)), nil
}

// inRange reports whether the page holds any rows. Skipping the query for pages
// past the end also keeps absurd page numbers from overflowing the offset.
func inRange(p models.PageRequest, total int) bool {
	return p.Page >= 1 && p.Page-1 < (total+p.PerPage-1)/p.PerPage
}
