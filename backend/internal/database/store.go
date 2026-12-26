package database

import (
	"context"
	"errors"
	"time"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrUsernameTaken = errors.New("username taken")
	ErrEmailTaken    = errors.New("email taken")
	ErrThreadLocked  = errors.New("thread is locked")
	ErrOpeningPost   = errors.New("the opening post cannot be deleted")
	ErrHasReplies    = errors.New("thread has replies")
)

type ThreadSort string

const (
	SortActive ThreadSort = "active"
	SortNew    ThreadSort = "new"
	SortTop    ThreadSort = "top"
)

type ThreadFilter struct {
	CategorySlug string // empty means all categories
	AuthorID     int64  // zero means any author
	Sort         ThreadSort
}

// ThreadPatch leaves nil fields unchanged.
type ThreadPatch struct {
	Title  *string
	Locked *bool
	Pinned *bool
}

// Audit is set when a moderator acts on someone else's content. The store
// writes the log rows in the same transaction as the change itself.
type Audit struct {
	ModeratorID int64
	Reason      string
}

// Store is the persistence boundary. Every method is atomic, and lookups of
// missing or deleted rows return ErrNotFound. Authorization is the caller's job.
type Store interface {
	Ping(ctx context.Context) error
	Close() error

	CreateUser(ctx context.Context, username, email, passwordHash string) (models.Me, error)
	CredentialsByEmail(ctx context.Context, email string) (models.Credentials, error)
	UserByUsername(ctx context.Context, username string) (models.User, error)
	UpdateSignature(ctx context.Context, userID int64, signature string) (models.Me, error)
	// SetBanned revokes the user's sessions in the same transaction when banning.
	SetBanned(ctx context.Context, userID int64, banned bool, audit Audit) error

	// Sessions are keyed by the SHA-256 of the token; the raw token is never stored.
	CreateSession(ctx context.Context, userID int64, tokenHash []byte, expiresAt time.Time) error
	// SessionUser returns ErrNotFound for unknown, expired or banned sessions.
	SessionUser(ctx context.Context, tokenHash []byte) (models.Me, error)
	DeleteSession(ctx context.Context, tokenHash []byte) error
	DeleteExpiredSessions(ctx context.Context) (int64, error)

	Categories(ctx context.Context) ([]models.Category, error)
	Category(ctx context.Context, slug string) (models.Category, error)

	Threads(ctx context.Context, f ThreadFilter, p models.PageRequest) (models.Page[models.Thread], error)
	Thread(ctx context.Context, id int64) (models.Thread, error)
	// CreateThread also creates post number 1 from content.
	CreateThread(ctx context.Context, authorID int64, categorySlug, title, content string) (models.Thread, error)
	UpdateThread(ctx context.Context, id int64, patch ThreadPatch, audit *Audit) (models.Thread, error)
	// DeleteThread with a nil audit is an author delete and returns ErrHasReplies if anyone replied.
	DeleteThread(ctx context.Context, id int64, audit *Audit) error
	AddViews(ctx context.Context, views map[int64]int) error

	Posts(ctx context.Context, threadID int64, p models.PageRequest) (models.Page[models.Post], error)
	Post(ctx context.Context, id int64) (models.Post, error)
	// CreatePost assigns post_number without gaps or duplicates under concurrency.
	CreatePost(ctx context.Context, authorID, threadID int64, content string) (models.Post, error)
	UpdatePost(ctx context.Context, id int64, content string, audit *Audit) (models.Post, error)
	DeletePost(ctx context.Context, id int64, audit *Audit) error

	SetReaction(ctx context.Context, userID, postID int64, t models.ReactionType) (models.ReactionCounts, error)
	ClearReaction(ctx context.Context, userID, postID int64) (models.ReactionCounts, error)
	MyReactions(ctx context.Context, userID, threadID int64) ([]models.MyReaction, error)

	Search(ctx context.Context, query, categorySlug string, p models.PageRequest) (models.Page[models.SearchHit], error)
	Stats(ctx context.Context) (models.Stats, error)
	ModerationLog(ctx context.Context, p models.PageRequest) (models.Page[models.ModerationEntry], error)
}
