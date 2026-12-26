package server

import (
	"net/http"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/policy"
	"github.com/gin-gonic/gin"
)

func (s *Server) listPosts(c *gin.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	page, err := queryPage(c)
	if err != nil {
		return err
	}
	posts, err := s.store.Posts(c.Request.Context(), id, page)
	return reply(c, http.StatusOK, posts, err)
}

func (s *Server) getPost(c *gin.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	post, err := s.store.Post(c.Request.Context(), id)
	return reply(c, http.StatusOK, post, err)
}

// decodeContent reads the PostContent schema.
func decodeContent(c *gin.Context) (string, error) {
	var body struct {
		Content string `json:"content"`
	}
	if err := decode(c, &body); err != nil {
		return "", err
	}
	content, bad := cleanText(body.Content), fieldErrors{}
	bad.text("content", content, 1, maxContent)
	return content, bad.err()
}

func (s *Server) createPost(c *gin.Context, me models.Me) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	content, err := decodeContent(c)
	if err != nil {
		return err
	}
	post, err := s.store.CreatePost(c.Request.Context(), me.ID, id, content)
	if err != nil {
		return err
	}
	s.contentChanged(c)
	c.JSON(http.StatusCreated, post)
	return nil
}

func (s *Server) updatePost(c *gin.Context, me models.Me) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	content, err := decodeContent(c)
	if err != nil {
		return err
	}
	audit, err := s.authorizePost(c, me, id, policy.EditPost)
	if err != nil {
		return err
	}
	post, err := s.store.UpdatePost(c.Request.Context(), id, content, audit)
	s.contentRemoved(c)
	return reply(c, http.StatusOK, post, err)
}

func (s *Server) deletePost(c *gin.Context, me models.Me) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	audit, err := s.authorizePost(c, me, id, policy.DeletePost)
	if err != nil {
		return err
	}
	if err := s.store.DeletePost(c.Request.Context(), id, audit); err != nil {
		return err
	}
	s.contentRemoved(c)
	c.Status(http.StatusNoContent)
	return nil
}

func (s *Server) authorizePost(c *gin.Context, me models.Me, id int64, a policy.Action) (*database.Audit, error) {
	ctx := c.Request.Context()
	post, err := s.store.Post(ctx, id)
	if err != nil {
		return nil, err
	}
	thread, err := s.store.Thread(ctx, post.ThreadID)
	if err != nil {
		return nil, err
	}
	return authorize(me, policy.Content{Owned: post.Author.ID == me.ID, Locked: thread.Locked}, "", a)
}

func (s *Server) listMyReactions(c *gin.Context, me models.Me) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	reactions, err := s.store.MyReactions(c.Request.Context(), me.ID, id)
	return reply(c, http.StatusOK, newList(reactions), err)
}

func (s *Server) setReaction(c *gin.Context, me models.Me) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	var body struct {
		Type models.ReactionType `json:"type"`
	}
	if err := decode(c, &body); err != nil {
		return err
	}
	if !body.Type.Valid() {
		return fieldErrors{"type": "Must be like, love, laugh or thock."}.err()
	}
	counts, err := s.store.SetReaction(c.Request.Context(), me.ID, id, body.Type)
	s.listsChanged()
	return reply(c, http.StatusOK, counts, err)
}

func (s *Server) clearReaction(c *gin.Context, me models.Me) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	counts, err := s.store.ClearReaction(c.Request.Context(), me.ID, id)
	s.listsChanged()
	return reply(c, http.StatusOK, counts, err)
}
