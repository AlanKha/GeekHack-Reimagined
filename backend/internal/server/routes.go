package server

import (
	"net/http"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
	"github.com/gin-gonic/gin"
)

func (s *Server) routes() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.RedirectTrailingSlash = false // redirects would not be JSON
	r.Use(s.observe, s.recoverPanics, secure, withTimeout)
	r.NoRoute(handle(func(*gin.Context) error { return errNoRoute }))

	r.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/readyz", handle(s.ready))
	r.GET("/metrics", s.requireMetricsToken, gin.WrapH(s.metrics.handler()))

	api := r.Group("/api", s.limitClient)

	api.POST("/auth/register", s.limitAuth, handle(s.register))
	api.POST("/auth/login", s.limitAuth, handle(s.login))
	api.POST("/auth/logout", s.authed(s.logout))
	api.GET("/me", s.authed(s.getMe))
	api.PATCH("/me", s.write(s.updateMe))

	api.GET("/categories", handle(s.listCategories))
	api.GET("/categories/:slug", handle(s.getCategory))
	api.GET("/stats", handle(s.getStats))
	api.GET("/search", handle(s.search))

	api.GET("/threads", handle(s.listThreads))
	api.POST("/threads", s.write(s.createThread))
	api.GET("/threads/:id", handle(s.getThread))
	api.PATCH("/threads/:id", s.write(s.updateThread))
	api.DELETE("/threads/:id", s.write(s.deleteThread))
	api.POST("/threads/:id/view", handle(s.recordView))
	api.GET("/threads/:id/posts", handle(s.listPosts))
	api.POST("/threads/:id/posts", s.write(s.createPost))
	api.GET("/threads/:id/my-reactions", s.authed(s.listMyReactions))

	api.GET("/posts/:id", handle(s.getPost))
	api.PATCH("/posts/:id", s.write(s.updatePost))
	api.DELETE("/posts/:id", s.write(s.deletePost))
	api.PUT("/posts/:id/reaction", s.write(s.setReaction))
	api.DELETE("/posts/:id/reaction", s.write(s.clearReaction))

	api.GET("/users/:username", handle(s.getUser))
	api.GET("/users/:username/threads", handle(s.listUserThreads))
	api.PUT("/users/:username/ban", s.write(s.setBan))
	api.GET("/moderation/log", s.authed(s.listModerationLog))
	return r
}

type userHandler func(c *gin.Context, me models.Me) error

// handle adapts a handler that returns its error to gin.
func handle(h func(*gin.Context) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := h(c); err != nil {
			fail(c, err)
		}
	}
}

// authed runs h only for a valid session.
func (s *Server) authed(h userHandler) gin.HandlerFunc {
	return handle(func(c *gin.Context) error {
		me, err := s.authenticate(c)
		if err != nil {
			return err
		}
		return h(c, me)
	})
}

// write is authed plus the per-user write limit.
func (s *Server) write(h userHandler) gin.HandlerFunc {
	return s.authed(func(c *gin.Context, me models.Me) error {
		if err := s.limitWrites(c, me.ID); err != nil {
			return err
		}
		return h(c, me)
	})
}
