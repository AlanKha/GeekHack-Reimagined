package policy

import (
	"fmt"
	"testing"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
	"github.com/stretchr/testify/assert"
)

const (
	user  = models.RoleUser
	mod   = models.RoleModerator
	admin = models.RoleAdmin
)

func TestOn(t *testing.T) {
	var (
		own           = Content{Owned: true}
		ownLocked     = Content{Owned: true, Locked: true}
		ownReplied    = Content{Owned: true, Replied: true}
		others        = Content{}
		othersLocked  = Content{Locked: true}
		othersReplied = Content{Replied: true}
	)
	tests := []struct {
		name             string
		action           Action
		content          Content
		user, mod, admin Decision
	}{
		{"edit own thread", EditThread, own, Allow, Allow, Allow},
		{"edit own locked thread", EditThread, ownLocked, DenyLocked, Allow, Allow},
		{"edit other's thread", EditThread, others, Deny, AllowAudited, AllowAudited},
		{"edit other's locked thread", EditThread, othersLocked, Deny, AllowAudited, AllowAudited},

		{"delete own thread", DeleteThread, own, Allow, Allow, Allow},
		{"delete own locked thread", DeleteThread, ownLocked, Allow, Allow, Allow},
		{"delete own thread with replies", DeleteThread, ownReplied, DenyReplied, AllowAudited, AllowAudited},
		{"delete other's thread", DeleteThread, others, Deny, AllowAudited, AllowAudited},
		{"delete other's thread with replies", DeleteThread, othersReplied, Deny, AllowAudited, AllowAudited},

		{"lock own thread", LockThread, own, Deny, Allow, Allow},
		{"unlock own thread", LockThread, ownLocked, Deny, Allow, Allow},
		{"lock other's thread", LockThread, others, Deny, AllowAudited, AllowAudited},
		{"pin own thread", PinThread, own, Deny, Allow, Allow},
		{"pin other's thread", PinThread, others, Deny, AllowAudited, AllowAudited},

		{"edit own post", EditPost, own, Allow, Allow, Allow},
		{"edit own post in locked thread", EditPost, ownLocked, DenyLocked, Allow, Allow},
		{"edit other's post", EditPost, others, Deny, AllowAudited, AllowAudited},
		{"edit other's post in locked thread", EditPost, othersLocked, Deny, AllowAudited, AllowAudited},
		{"delete own post", DeletePost, own, Allow, Allow, Allow},
		{"delete other's post", DeletePost, others, Deny, AllowAudited, AllowAudited},
	}
	for _, tt := range tests {
		for role, want := range map[models.Role]Decision{user: tt.user, mod: tt.mod, admin: tt.admin, "": tt.user} {
			t.Run(fmt.Sprintf("%s/%s", tt.name, role), func(t *testing.T) {
				assert.Equal(t, want, On(role, tt.action, tt.content))
			})
		}
	}
}

func TestCanBan(t *testing.T) {
	allowed := map[[2]models.Role]bool{
		{mod, user}: true, {admin, user}: true, {admin, mod}: true,
	}
	for _, actor := range []models.Role{user, mod, admin, "unknown"} {
		for _, target := range []models.Role{user, mod, admin, "unknown"} {
			assert.Equal(t, allowed[[2]models.Role{actor, target}], CanBan(actor, target, false), "%s bans %s", actor, target)
			assert.False(t, CanBan(actor, target, true), "%s bans themselves", actor)
		}
	}
}
