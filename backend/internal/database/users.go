package database

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
)

type userRow struct {
	ID           int64 `gorm:"primaryKey"`
	Username     string
	Email        string
	PasswordHash string
	Signature    string
	Role         models.Role
	BannedAt     *time.Time
	CreatedAt    time.Time
	PostCount    int
	ThreadCount  int
	Reputation   int
}

func (userRow) TableName() string { return "users" }

func (r userRow) me() models.Me {
	return models.Me{
		Email: r.Email,
		User: models.User{
			ID: r.ID, Username: r.Username, Signature: r.Signature, Role: r.Role, JoinedAt: r.CreatedAt.UTC(),
			PostCount: r.PostCount, ThreadCount: r.ThreadCount, Reputation: r.Reputation, Banned: r.BannedAt != nil,
		},
	}
}

func (db *DB) CreateUser(ctx context.Context, username, email, passwordHash string) (models.Me, error) {
	row := userRow{Username: username, Email: email, PasswordHash: passwordHash, Role: models.RoleUser}
	// RETURNING * so that created_at has the precision Postgres stored.
	if err := db.gorm.WithContext(ctx).Clauses(clause.Returning{}).Create(&row).Error; err != nil {
		return models.Me{}, mapError(err)
	}
	return row.me(), nil
}

func (db *DB) CredentialsByEmail(ctx context.Context, email string) (models.Credentials, error) {
	var row userRow
	if err := db.gorm.WithContext(ctx).Where("lower(email) = lower(?)", email).Take(&row).Error; err != nil {
		return models.Credentials{}, mapError(err)
	}
	return models.Credentials{Me: row.me(), PasswordHash: row.PasswordHash}, nil
}

func (db *DB) UserByUsername(ctx context.Context, username string) (models.User, error) {
	var row userRow
	if err := db.gorm.WithContext(ctx).Where("lower(username) = lower(?)", username).Take(&row).Error; err != nil {
		return models.User{}, mapError(err)
	}
	return row.me().User, nil
}

func (db *DB) UpdateSignature(ctx context.Context, userID int64, signature string) (models.Me, error) {
	var row userRow
	res := db.gorm.WithContext(ctx).Model(&row).Clauses(clause.Returning{}).
		Where("id = ?", userID).Update("signature", signature)
	if res.Error != nil {
		return models.Me{}, mapError(res.Error)
	}
	if res.RowsAffected == 0 {
		return models.Me{}, ErrNotFound
	}
	return row.me(), nil
}

// SetBanned does nothing, and logs nothing, when the user is already in the
// requested state.
func (db *DB) SetBanned(ctx context.Context, userID int64, banned bool, audit Audit) error {
	return db.tx(ctx, func(tx *gorm.DB) error {
		var row userRow
		if err := tx.Clauses(clause.Locking{Strength: "NO KEY UPDATE"}).Take(&row, userID).Error; err != nil {
			return err
		}
		if (row.BannedAt != nil) == banned {
			return nil
		}
		action, bannedAt := models.ActionUnban, gorm.Expr("NULL")
		if banned {
			action, bannedAt = models.ActionBan, gorm.Expr("now()")
			if err := tx.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID).Error; err != nil {
				return err
			}
		}
		if err := tx.Model(&row).Update("banned_at", bannedAt).Error; err != nil {
			return err
		}
		return logAction(tx, audit, action, "@"+row.Username)
	})
}

// CreateSession returns ErrNotFound for banned users. FOR SHARE waits for a ban
// in progress; without it a login racing the ban could leave a session behind
// that starts working again after an unban.
func (db *DB) CreateSession(ctx context.Context, userID int64, tokenHash []byte, expiresAt time.Time) error {
	res := db.gorm.WithContext(ctx).Exec(`
		INSERT INTO sessions (token_hash, user_id, expires_at)
		SELECT ?, id, ? FROM users WHERE id = ? AND banned_at IS NULL FOR SHARE`,
		tokenHash, expiresAt, userID)
	if res.Error != nil {
		return mapError(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (db *DB) SessionUser(ctx context.Context, tokenHash []byte) (models.Me, error) {
	var row userRow
	err := db.gorm.WithContext(ctx).
		Joins("JOIN sessions s ON s.user_id = users.id").
		Where("s.token_hash = ? AND s.expires_at > now() AND users.banned_at IS NULL", tokenHash).
		Take(&row).Error
	if err != nil {
		return models.Me{}, mapError(err)
	}
	return row.me(), nil
}

// DeleteSession succeeds when the session is already gone, so logout is idempotent.
func (db *DB) DeleteSession(ctx context.Context, tokenHash []byte) error {
	return db.gorm.WithContext(ctx).Exec(`DELETE FROM sessions WHERE token_hash = ?`, tokenHash).Error
}

func (db *DB) DeleteExpiredSessions(ctx context.Context) (int64, error) {
	res := db.gorm.WithContext(ctx).Exec(`DELETE FROM sessions WHERE expires_at <= now()`)
	return res.RowsAffected, res.Error
}
