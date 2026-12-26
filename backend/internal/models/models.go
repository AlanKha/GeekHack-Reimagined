// Package models holds the API types described by docs/openapi.yaml.
// Types here are safe to serialize; the only one carrying a secret is
// Credentials, whose fields are excluded from JSON.
package models

import "time"

type Role string

const (
	RoleUser      Role = "user"
	RoleModerator Role = "moderator"
	RoleAdmin     Role = "admin"
)

type ReactionType string

const (
	ReactionLike  ReactionType = "like"
	ReactionLove  ReactionType = "love"
	ReactionLaugh ReactionType = "laugh"
	ReactionThock ReactionType = "thock"
)

func (r ReactionType) Valid() bool {
	switch r {
	case ReactionLike, ReactionLove, ReactionLaugh, ReactionThock:
		return true
	}
	return false
}

type User struct {
	ID          int64     `json:"id"`
	Username    string    `json:"username"`
	Signature   string    `json:"signature"`
	Role        Role      `json:"role"`
	JoinedAt    time.Time `json:"joined_at"`
	PostCount   int       `json:"post_count"`
	ThreadCount int       `json:"thread_count"`
	Reputation  int       `json:"reputation"`
	Banned      bool      `json:"banned"`
}

// Me is the authenticated user's own view of their account.
type Me struct {
	User
	Email string `json:"email"`
}

// Credentials is returned only by the login lookup.
type Credentials struct {
	Me           Me     `json:"-"`
	PasswordHash string `json:"-"`
}

type Session struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	User      Me        `json:"user"`
}

type Author struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Role     Role   `json:"role"`
}

type CategoryRef struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type LatestThread struct {
	ID             int64     `json:"id"`
	Title          string    `json:"title"`
	LastActivityAt time.Time `json:"last_activity_at"`
	LastPoster     string    `json:"last_poster"`
}

type Category struct {
	ID           int64         `json:"id"`
	Slug         string        `json:"slug"`
	Name         string        `json:"name"`
	Description  string        `json:"description"`
	ThreadCount  int           `json:"thread_count"`
	PostCount    int           `json:"post_count"`
	LatestThread *LatestThread `json:"latest_thread"`
}

type Thread struct {
	ID             int64       `json:"id"`
	Title          string      `json:"title"`
	Excerpt        string      `json:"excerpt"`
	Category       CategoryRef `json:"category"`
	Author         Author      `json:"author"`
	ViewCount      int         `json:"view_count"`
	ReplyCount     int         `json:"reply_count"`
	PostCount      int         `json:"post_count"`
	ReactionCount  int         `json:"reaction_count"`
	Locked         bool        `json:"locked"`
	Pinned         bool        `json:"pinned"`
	CreatedAt      time.Time   `json:"created_at"`
	LastActivityAt time.Time   `json:"last_activity_at"`
	LastPoster     string      `json:"last_poster"`
}

type ReactionCounts struct {
	Like  int `json:"like"`
	Love  int `json:"love"`
	Laugh int `json:"laugh"`
	Thock int `json:"thock"`
}

type Post struct {
	ID              int64          `json:"id"`
	ThreadID        int64          `json:"thread_id"`
	PostNumber      int            `json:"post_number"`
	Content         string         `json:"content"`
	Author          Author         `json:"author"`
	AuthorSignature string         `json:"author_signature"`
	AuthorPostCount int            `json:"author_post_count"`
	Reactions       ReactionCounts `json:"reactions"`
	CreatedAt       time.Time      `json:"created_at"`
	EditedAt        *time.Time     `json:"edited_at"`
	Deleted         bool           `json:"deleted"`
}

type MyReaction struct {
	PostID int64        `json:"post_id"`
	Type   ReactionType `json:"type"`
}

type SnippetSegment struct {
	Text  string `json:"text"`
	Match bool   `json:"match"`
}

type SearchHit struct {
	Thread     Thread           `json:"thread"`
	PostNumber int              `json:"post_number"`
	Snippet    []SnippetSegment `json:"snippet"`
}

type Stats struct {
	Users      int     `json:"users"`
	Threads    int     `json:"threads"`
	Posts      int     `json:"posts"`
	NewestUser *string `json:"newest_user"`
}

type ModerationAction string

const (
	ActionLock         ModerationAction = "lock"
	ActionUnlock       ModerationAction = "unlock"
	ActionPin          ModerationAction = "pin"
	ActionUnpin        ModerationAction = "unpin"
	ActionEditThread   ModerationAction = "edit_thread"
	ActionDeleteThread ModerationAction = "delete_thread"
	ActionEditPost     ModerationAction = "edit_post"
	ActionDeletePost   ModerationAction = "delete_post"
	ActionBan          ModerationAction = "ban"
	ActionUnban        ModerationAction = "unban"
)

type ModerationEntry struct {
	ID        int64            `json:"id"`
	Moderator string           `json:"moderator"`
	Action    ModerationAction `json:"action"`
	Target    string           `json:"target"`
	Reason    string           `json:"reason"`
	CreatedAt time.Time        `json:"created_at"`
}

// PageRequest is a validated page selection.
type PageRequest struct{ Page, PerPage int }

func (p PageRequest) Offset() int { return (p.Page - 1) * p.PerPage }

type Page[T any] struct {
	Data       []T `json:"data"`
	Page       int `json:"page"`
	PerPage    int `json:"per_page"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// NewPage never emits null for an empty list.
func NewPage[T any](data []T, req PageRequest, total int) Page[T] {
	if data == nil {
		data = []T{}
	}
	return Page[T]{Data: data, Page: req.Page, PerPage: req.PerPage, Total: total, TotalPages: (total + req.PerPage - 1) / req.PerPage}
}
