package database

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
)

func (db *DB) SetReaction(ctx context.Context, userID, postID int64, t models.ReactionType) (models.ReactionCounts, error) {
	if !t.Valid() {
		return models.ReactionCounts{}, fmt.Errorf("unknown reaction type %q", t)
	}
	return db.changeReaction(ctx, userID, postID, t)
}

func (db *DB) ClearReaction(ctx context.Context, userID, postID int64) (models.ReactionCounts, error) {
	return db.changeReaction(ctx, userID, postID, "")
}

// changeReaction moves the user's reaction on a post to want, where "" is none.
// The thread and post locks serialize double clicks: the second one sees what
// the first one stored and finds nothing left to do.
func (db *DB) changeReaction(ctx context.Context, userID, postID int64, want models.ReactionType) (models.ReactionCounts, error) {
	var counts models.ReactionCounts
	err := db.tx(ctx, func(tx *gorm.DB) error {
		thread, post, err := lockPost(tx, postID)
		if err != nil {
			return err
		}
		counts = post.counts()

		var have models.ReactionType // stays "" when there is no row
		if err := tx.Raw(`SELECT type FROM reactions WHERE post_id = ? AND user_id = ?`, postID, userID).Scan(&have).Error; err != nil {
			return err
		}
		if have == want {
			return nil
		}
		delta := 0
		if have != "" {
			delta--
			*counter(&counts, have)--
		}
		if want != "" {
			delta++
			*counter(&counts, want)++
			err = tx.Exec(`
				INSERT INTO reactions (post_id, user_id, thread_id, type) VALUES (?, ?, ?, ?)
				ON CONFLICT (post_id, user_id) DO UPDATE SET type = excluded.type, created_at = now()`,
				postID, userID, thread.ID, want).Error
		} else {
			err = tx.Exec(`DELETE FROM reactions WHERE post_id = ? AND user_id = ?`, postID, userID).Error
		}
		if err != nil {
			return err
		}
		err = tx.Exec(`UPDATE posts SET like_count = ?, love_count = ?, laugh_count = ?, thock_count = ? WHERE id = ?`,
			counts.Like, counts.Love, counts.Laugh, counts.Thock, postID).Error
		if err != nil || delta == 0 {
			return err
		}
		if err := tx.Exec(`UPDATE threads SET reaction_count = reaction_count + ? WHERE id = ?`, delta, thread.ID).Error; err != nil {
			return err
		}
		return tx.Exec(`UPDATE users SET reputation = reputation + ? WHERE id = ?`, delta, post.AuthorID).Error
	})
	if err != nil {
		return models.ReactionCounts{}, err
	}
	return counts, nil
}

func counter(c *models.ReactionCounts, t models.ReactionType) *int {
	switch t {
	case models.ReactionLove:
		return &c.Love
	case models.ReactionLaugh:
		return &c.Laugh
	case models.ReactionThock:
		return &c.Thock
	default:
		return &c.Like
	}
}

func (db *DB) MyReactions(ctx context.Context, userID, threadID int64) ([]models.MyReaction, error) {
	g := db.gorm.WithContext(ctx)
	var exists int
	if err := g.Raw(`SELECT 1 FROM threads WHERE id = ? AND deleted_at IS NULL`, threadID).Take(&exists).Error; err != nil {
		return nil, mapError(err)
	}
	reactions := []models.MyReaction{}
	err := g.Raw(`SELECT post_id, type FROM reactions WHERE user_id = ? AND thread_id = ? ORDER BY post_id`, userID, threadID).Scan(&reactions).Error
	return reactions, err
}
