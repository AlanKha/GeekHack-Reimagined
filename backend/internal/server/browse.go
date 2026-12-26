package server

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/cache"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
	"github.com/gin-gonic/gin"
)

// These two are shared through Redis when there is one: every visit to the front
// page needs them, and their cost grows with the number of categories and users.
const (
	keyCategories = "categories"
	keyStats      = "stats"
	cacheTTL      = 30 * time.Second
)

// contentChanged drops the cached reads that a new thread or post affects.
func (s *Server) contentChanged(c *gin.Context) {
	s.cache.Delete(c.Request.Context(), keyCategories, keyStats)
	s.listsChanged()
}

// contentRemoved is contentChanged for edits and deletions, after which old text
// must not turn up in a search either.
func (s *Server) contentRemoved(c *gin.Context) {
	s.found.Clear()
	s.contentChanged(c)
}

// listsChanged drops the lists, which show excerpts and reaction counts.
func (s *Server) listsChanged() {
	if s.lists != nil {
		s.lists.Clear()
	}
}

// replyFrom answers from responses, which may be nil, and calls load on a miss.
func replyFrom(c *gin.Context, responses *cache.Responses, key string, load func(context.Context) (any, error)) error {
	ctx := c.Request.Context()
	if responses == nil {
		v, err := load(ctx)
		return reply(c, http.StatusOK, v, err)
	}
	data, err := responses.Get(ctx, key, load)
	if err != nil {
		return err
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", data)
	return nil
}

func pageKey(p models.PageRequest) string { return fmt.Sprintf("%d %d ", p.Page, p.PerPage) }

// reply writes v, unless the call that produced it failed.
func reply(c *gin.Context, status int, v any, err error) error {
	if err != nil {
		return err
	}
	c.JSON(status, v)
	return nil
}

// list is the envelope of the collections that are not paged.
type list[T any] struct {
	Data []T `json:"data"`
}

func newList[T any](data []T) list[T] {
	if data == nil {
		data = []T{}
	}
	return list[T]{data}
}

func (s *Server) listCategories(c *gin.Context) error {
	categories, err := cache.Get(c.Request.Context(), s.cache, keyCategories, cacheTTL, s.store.Categories)
	return reply(c, http.StatusOK, newList(categories), err)
}

func (s *Server) getCategory(c *gin.Context) error {
	slug := c.Param("slug")
	if !slugPattern.MatchString(slug) {
		return errNotFound
	}
	return replyFrom(c, s.lists, "category "+slug, func(ctx context.Context) (any, error) {
		return s.store.Category(ctx, slug)
	})
}

func (s *Server) getStats(c *gin.Context) error {
	stats, err := cache.Get(c.Request.Context(), s.cache, keyStats, cacheTTL, s.store.Stats)
	return reply(c, http.StatusOK, stats, err)
}

func (s *Server) search(c *gin.Context) error {
	page, err := queryPage(c)
	if err != nil {
		return err
	}
	category, err := queryCategory(c)
	if err != nil {
		return err
	}
	q, bad := cleanLine(c.Query("q")), fieldErrors{}
	bad.text("q", q, 2, 100)
	if err := bad.err(); err != nil {
		return err
	}
	return replyFrom(c, s.found, pageKey(page)+category+" "+strings.ToLower(q), func(ctx context.Context) (any, error) {
		if err := s.searches.Enter(ctx); err != nil {
			return nil, err
		}
		defer s.searches.Leave()
		return s.store.Search(ctx, q, category, page)
	})
}

func (s *Server) getUser(c *gin.Context) error {
	username, err := pathUsername(c)
	if err != nil {
		return err
	}
	user, err := s.store.UserByUsername(c.Request.Context(), username)
	return reply(c, http.StatusOK, user, err)
}

func (s *Server) listUserThreads(c *gin.Context) error {
	username, err := pathUsername(c)
	if err != nil {
		return err
	}
	page, err := queryPage(c)
	if err != nil {
		return err
	}
	ctx := c.Request.Context()
	user, err := s.store.UserByUsername(ctx, username)
	if err != nil {
		return err
	}
	threads, err := s.store.Threads(ctx, database.ThreadFilter{AuthorID: user.ID, Sort: database.SortNew}, page)
	return reply(c, http.StatusOK, threads, err)
}
