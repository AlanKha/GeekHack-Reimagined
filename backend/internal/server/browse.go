package server

import (
	"net/http"
	"time"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/cache"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/gin-gonic/gin"
)

// Only these two are cached: every visit to the front page needs them, and their
// cost grows with the number of categories and users. The other reads are index
// lookups that a cache would not make noticeably faster.
const (
	keyCategories = "categories"
	keyStats      = "stats"
	cacheTTL      = 30 * time.Second
)

// contentChanged drops the cached reads that any thread or post write affects.
func (s *Server) contentChanged(c *gin.Context) {
	s.cache.Delete(c.Request.Context(), keyCategories, keyStats)
}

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
	category, err := s.store.Category(c.Request.Context(), slug)
	return reply(c, http.StatusOK, category, err)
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
	ctx := c.Request.Context()
	if err := s.searches.Enter(ctx); err != nil {
		return err
	}
	defer s.searches.Leave()
	hits, err := s.store.Search(ctx, q, category, page)
	return reply(c, http.StatusOK, hits, err)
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
