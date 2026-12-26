package server

import (
	"context"
	"net/http"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/policy"
	"github.com/gin-gonic/gin"
)

const (
	minTitle, maxTitle = 3, 140
	maxContent         = 20_000
	maxReason          = 500
)

func (s *Server) listThreads(c *gin.Context) error {
	page, err := queryPage(c)
	if err != nil {
		return err
	}
	category, err := queryCategory(c)
	if err != nil {
		return err
	}
	sort := database.ThreadSort(c.DefaultQuery("sort", string(database.SortActive)))
	switch sort {
	case database.SortActive, database.SortNew, database.SortTop:
	default:
		return fieldErrors{"sort": "Must be active, new or top."}.err()
	}
	return replyFrom(c, s.lists, "threads "+pageKey(page)+string(sort)+" "+category, func(ctx context.Context) (any, error) {
		return s.store.Threads(ctx, database.ThreadFilter{CategorySlug: category, Sort: sort}, page)
	})
}

func (s *Server) getThread(c *gin.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	thread, err := s.store.Thread(c.Request.Context(), id)
	return reply(c, http.StatusOK, thread, err)
}

func (s *Server) createThread(c *gin.Context, me models.Me) error {
	var body struct {
		CategorySlug string `json:"category_slug"`
		Title        string `json:"title"`
		Content      string `json:"content"`
	}
	if err := decode(c, &body); err != nil {
		return err
	}
	title, content, bad := cleanLine(body.Title), cleanText(body.Content), fieldErrors{}
	bad.check(slugPattern.MatchString(body.CategorySlug), "category_slug", "Choose a category.")
	bad.text("title", title, minTitle, maxTitle)
	bad.text("content", content, 1, maxContent)
	if err := bad.err(); err != nil {
		return err
	}
	thread, err := s.store.CreateThread(c.Request.Context(), me.ID, body.CategorySlug, title, content)
	if err != nil {
		return err
	}
	s.contentChanged(c)
	c.JSON(http.StatusCreated, thread)
	return nil
}

func (s *Server) updateThread(c *gin.Context, me models.Me) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	var body struct {
		Title  *string `json:"title"`
		Locked *bool   `json:"locked"`
		Pinned *bool   `json:"pinned"`
		Reason string  `json:"reason"`
	}
	if err := decode(c, &body); err != nil {
		return err
	}
	reason, bad := cleanLine(body.Reason), fieldErrors{}
	bad.text("reason", reason, 0, maxReason)
	var actions []policy.Action
	if body.Title != nil {
		*body.Title = cleanLine(*body.Title)
		bad.text("title", *body.Title, minTitle, maxTitle)
		actions = append(actions, policy.EditThread)
	}
	if body.Locked != nil {
		actions = append(actions, policy.LockThread)
	}
	if body.Pinned != nil {
		actions = append(actions, policy.PinThread)
	}
	if err := bad.err(); err != nil {
		return err
	}
	if len(actions) == 0 {
		return invalid("Nothing to change: send title, locked or pinned.")
	}

	ctx := c.Request.Context()
	thread, err := s.store.Thread(ctx, id)
	if err != nil {
		return err
	}
	audit, err := authorize(me, threadContent(thread, me), reason, actions...)
	if err != nil {
		return err
	}
	patch := database.ThreadPatch{Title: body.Title, Locked: body.Locked, Pinned: body.Pinned}
	thread, err = s.store.UpdateThread(ctx, id, patch, audit)
	if err != nil {
		return err
	}
	s.contentRemoved(c)
	c.JSON(http.StatusOK, thread)
	return nil
}

func (s *Server) deleteThread(c *gin.Context, me models.Me) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	ctx := c.Request.Context()
	thread, err := s.store.Thread(ctx, id)
	if err != nil {
		return err
	}
	audit, err := authorize(me, threadContent(thread, me), "", policy.DeleteThread)
	if err != nil {
		return err
	}
	if err := s.store.DeleteThread(ctx, id, audit); err != nil {
		return err
	}
	s.contentRemoved(c)
	c.Status(http.StatusNoContent)
	return nil
}

func threadContent(t models.Thread, me models.Me) policy.Content {
	return policy.Content{Owned: t.Author.ID == me.ID, Locked: t.Locked, Replied: t.ReplyCount > 0}
}

// recordView does not check that the thread exists: that would cost the query
// the buffer is there to avoid, and the store ignores unknown threads.
func (s *Server) recordView(c *gin.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	if who := s.client(c.Request); !who.rendering {
		s.views.Record(who.key, id)
	}
	c.Status(http.StatusNoContent)
	return nil
}
