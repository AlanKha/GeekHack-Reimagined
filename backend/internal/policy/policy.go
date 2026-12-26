// Package policy decides who may do what. It is pure: no I/O, no HTTP.
package policy

import "github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"

type Action int

const (
	EditThread Action = iota
	DeleteThread
	LockThread // and unlock
	PinThread  // and unpin
	EditPost
	DeletePost
)

// Content is what the rules need to know about the thread or post acted on.
type Content struct {
	Owned   bool // the actor wrote it
	Locked  bool // its thread is locked
	Replied bool // it is a thread that others have replied to
}

type Decision int

const (
	Deny        Decision = iota
	DenyLocked           // an author could, were the thread not locked
	DenyReplied          // an author could, had nobody replied
	Allow
	// AllowAudited means the actor is using moderator powers on content that
	// is not theirs, so the change must be written to the moderation log.
	AllowAudited
)

// On decides whether role may perform a on c.
func On(role models.Role, a Action, c Content) Decision {
	asAuthor := Deny
	if c.Owned {
		asAuthor = authorMay(a, c)
	}
	switch {
	case asAuthor == Allow || !IsModerator(role):
		return asAuthor
	case c.Owned && a != DeleteThread:
		return Allow
	default:
		// Includes a moderator deleting their own thread with replies: that
		// removes other people's posts, which authors cannot do.
		return AllowAudited
	}
}

func authorMay(a Action, c Content) Decision {
	switch {
	case a == LockThread || a == PinThread:
		return Deny
	case c.Locked && (a == EditThread || a == EditPost):
		return DenyLocked
	case c.Replied && a == DeleteThread:
		return DenyReplied
	default:
		return Allow
	}
}

// CanBan covers unbanning too. Nobody bans admins or themselves.
func CanBan(actor, target models.Role, self bool) bool {
	if self {
		return false
	}
	switch target {
	case models.RoleUser:
		return IsModerator(actor)
	case models.RoleModerator:
		return actor == models.RoleAdmin
	default:
		return false
	}
}

// IsModerator reports whether role has moderator powers.
func IsModerator(role models.Role) bool {
	return role == models.RoleModerator || role == models.RoleAdmin
}
