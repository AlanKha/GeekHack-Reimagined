// Package server is the HTTP boundary of the API described by docs/openapi.yaml.
package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/auth"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/cache"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/gate"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/ratelimit"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/views"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

const (
	defaultBcryptCost = 12
	cleanupEvery      = time.Hour
	shutdownTimeout   = 15 * time.Second

	// A search costs tens of milliseconds of database CPU and any other read well
	// under one. Without a cap, searches take the whole connection pool as soon as
	// they arrive faster than they finish, and every other page waits behind them.
	searchSlots = 4
	searchWait  = 2 * time.Second

	// Search results are reused for a short time. A new post may take that long to
	// be found, but an edit or a deletion clears them at once.
	searchTTL      = 30 * time.Second
	searchMaxBytes = 48 << 20
	// Lists are cleared by every write. The TTL is only for view counts.
	listTTL      = 5 * time.Second
	listMaxBytes = 32 << 20
)

// Config is everything the server needs besides the store. The zero value works.
type Config struct {
	Redis        *redis.Client // nil means in-memory cache and rate limits
	ProxySecret  string        // empty means X-Client-IP is never trusted
	MetricsToken string        // empty means /metrics is open
	Limits       Limits        // zero fields take the defaults
	BcryptCost   int           // zero means 12
}

// Limits are per client IP for Auth and Read, and per user for Write.
type Limits struct{ Auth, Write, Read ratelimit.Limit }

var defaultLimits = Limits{
	Auth:  ratelimit.PerMinute(10),
	Write: ratelimit.PerMinute(60),
	Read:  ratelimit.PerMinute(600),
}

type Server struct {
	store     database.Store
	cfg       Config
	router    *gin.Engine
	passwords *auth.Passwords
	limiter   ratelimit.Limiter
	cache     *cache.Cache
	views     *views.Recorder
	searches  *gate.Gate
	found     *cache.Responses // search results
	lists     *cache.Responses // thread lists and categories; nil with Redis
	metrics   *metrics

	stop       context.CancelFunc
	background sync.WaitGroup
}

// New starts the server's background work; call Close to stop it.
func New(store database.Store, cfg Config) *Server {
	if cfg.BcryptCost == 0 {
		cfg.BcryptCost = defaultBcryptCost
	}
	setDefault(&cfg.Limits.Auth, defaultLimits.Auth)
	setDefault(&cfg.Limits.Write, defaultLimits.Write)
	setDefault(&cfg.Limits.Read, defaultLimits.Read)

	ctx, stop := context.WithCancel(context.Background())
	s := &Server{
		store:     store,
		cfg:       cfg,
		passwords: auth.NewPasswords(cfg.BcryptCost),
		limiter:   ratelimit.NewMemory(),
		cache:     cache.New(cfg.Redis),
		views:     views.NewRecorder(store),
		searches:  gate.New(searchSlots, searchWait),
		found:     cache.NewResponses(searchTTL, searchMaxBytes),
		lists:     cache.NewResponses(listTTL, listMaxBytes),
		metrics:   newMetrics(),
		stop:      stop,
	}
	if cfg.Redis != nil {
		s.limiter = ratelimit.NewRedis(cfg.Redis)
		// Redis means there may be other instances, whose writes would not clear
		// ours. The site could then cache a list without the reply just posted.
		s.lists = nil
	}
	s.router = s.routes()
	s.background.Go(func() { s.cleanSessions(ctx) })
	return s
}

func setDefault(l *ratelimit.Limit, def ratelimit.Limit) {
	if *l == (ratelimit.Limit{}) {
		*l = def
	}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.router.ServeHTTP(w, r) }

// Close stops background work and writes buffered views. Call it once, after
// the last request has finished and before closing the store.
func (s *Server) Close(ctx context.Context) error {
	s.stop()
	s.background.Wait()
	return s.views.Close(ctx)
}

// Run serves on addr until ctx is cancelled, then lets requests in progress
// finish and closes the server.
func (s *Server) Run(ctx context.Context, addr string) error {
	srv := &http.Server{
		Addr:              addr,
		Handler:           s,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      requestTimeout + 5*time.Second,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    32 << 10,
	}
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	slog.Info("listening", "addr", addr)

	var err error
	select {
	case err = <-failed:
	case <-ctx.Done():
		slog.Info("shutting down")
	}
	shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	return errors.Join(err, srv.Shutdown(shutdown), s.Close(shutdown))
}

func (s *Server) cleanSessions(ctx context.Context) {
	ticker := time.NewTicker(cleanupEvery)
	defer ticker.Stop()
	for {
		n, err := s.store.DeleteExpiredSessions(ctx)
		switch {
		case ctx.Err() != nil:
			return
		case err != nil:
			slog.Error("session cleanup failed", "error", err)
		case n > 0:
			slog.Info("deleted expired sessions", "count", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
