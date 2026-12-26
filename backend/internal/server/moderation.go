package server

import (
	"net/http"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/policy"
	"github.com/gin-gonic/gin"
)

// authorize checks every action against the policy. The audit it returns is
// nil unless me is using moderator powers on someone else's content.
func authorize(me models.Me, content policy.Content, reason string, actions ...policy.Action) (*database.Audit, error) {
	var audit *database.Audit
	for _, a := range actions {
		switch policy.On(me.Role, a, content) {
		case policy.Allow:
		case policy.AllowAudited:
			audit = &database.Audit{ModeratorID: me.ID, Reason: reason}
		case policy.DenyLocked:
			return nil, database.ErrThreadLocked
		case policy.DenyReplied:
			return nil, database.ErrHasReplies
		default:
			return nil, errForbidden
		}
	}
	return audit, nil
}

func (s *Server) setBan(c *gin.Context, me models.Me) error {
	if !policy.IsModerator(me.Role) {
		return errForbidden
	}
	username, err := pathUsername(c)
	if err != nil {
		return err
	}
	var body struct {
		Banned *bool  `json:"banned"`
		Reason string `json:"reason"`
	}
	if err := decode(c, &body); err != nil {
		return err
	}
	reason, bad := cleanLine(body.Reason), fieldErrors{}
	bad.check(body.Banned != nil, "banned", "Is required.")
	bad.text("reason", reason, 1, 500)
	if err := bad.err(); err != nil {
		return err
	}

	ctx := c.Request.Context()
	target, err := s.store.UserByUsername(ctx, username)
	if err != nil {
		return err
	}
	if !policy.CanBan(me.Role, target.Role, target.ID == me.ID) {
		return errForbidden
	}
	if err := s.store.SetBanned(ctx, target.ID, *body.Banned, database.Audit{ModeratorID: me.ID, Reason: reason}); err != nil {
		return err
	}
	s.cache.Delete(ctx, keyStats) // newest_user skips banned accounts
	c.Status(http.StatusNoContent)
	return nil
}

func (s *Server) listModerationLog(c *gin.Context, me models.Me) error {
	if !policy.IsModerator(me.Role) {
		return errForbidden
	}
	page, err := queryPage(c)
	if err != nil {
		return err
	}
	entries, err := s.store.ModerationLog(c.Request.Context(), page)
	return reply(c, http.StatusOK, entries, err)
}
