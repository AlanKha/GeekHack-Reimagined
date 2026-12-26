package server

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"log/slog"
	"net/http"
	"net/netip"
	"regexp"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/ratelimit"
	"github.com/gin-gonic/gin"
)

const requestTimeout = 10 * time.Second

const (
	keyRequestID = "request_id"
	keyUserID    = "user_id"
)

var requestIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{8,64}$`)

func requestID(c *gin.Context) string { return c.GetString(keyRequestID) }

// observe assigns the request ID and, once the request is done, records the
// metrics and the access log line. It logs the path without its query, and no
// headers or bodies, so tokens and emails cannot end up in the log.
func (s *Server) observe(c *gin.Context) {
	start := time.Now()
	id := c.GetHeader("X-Request-ID")
	if !requestIDPattern.MatchString(id) {
		id = rand.Text()
	}
	c.Set(keyRequestID, id)
	c.Header("X-Request-ID", id)

	c.Next()

	elapsed := time.Since(start)
	s.metrics.observe(c.Request.Method, c.FullPath(), c.Writer.Status(), elapsed)
	level := slog.LevelInfo
	if !strings.HasPrefix(c.Request.URL.Path, "/api/") {
		level = slog.LevelDebug // health checks and scrapes
	}
	slog.Log(c, level, "request",
		"request_id", id,
		"method", c.Request.Method,
		"path", c.Request.URL.Path,
		"status", c.Writer.Status(),
		"bytes", max(0, c.Writer.Size()),
		"duration_ms", float64(elapsed.Microseconds())/1000,
		"client", s.client(c.Request).key,
		"user_id", c.GetInt64(keyUserID),
	)
}

func (s *Server) recoverPanics(c *gin.Context) {
	defer func() {
		v := recover()
		if v == nil {
			return
		}
		if v == http.ErrAbortHandler {
			panic(v)
		}
		slog.Error("panic", "request_id", requestID(c), "route", c.FullPath(), "panic", v, "stack", string(debug.Stack()))
		if c.Writer.Written() {
			c.Abort()
			return
		}
		c.AbortWithStatusJSON(errInternal.status, gin.H{"error": errInternal})
	}()
	c.Next()
}

func secure(c *gin.Context) {
	h := c.Writer.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	if c.Request.Method != http.MethodGet || c.GetHeader("Authorization") != "" {
		h.Set("Cache-Control", "no-store")
	}
}

// withTimeout bounds the database work a request can cause.
func withTimeout(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout)
	defer cancel()
	c.Request = c.Request.WithContext(ctx)
	c.Next()
}

type client struct {
	key string // the IP address, or the /64 network for IPv6
	// rendering is set when the web server calls on its own behalf, to render a
	// page it will cache for everyone. No single visitor is responsible for it.
	rendering bool
}

// client identifies who is calling. X-Client-IP counts only alongside the
// proxy secret; anyone else could use it to dodge the limits.
func (s *Server) client(r *http.Request) client {
	if s.cfg.ProxySecret != "" && secretsEqual(r.Header.Get("X-Proxy-Secret"), s.cfg.ProxySecret) {
		forwarded := r.Header.Get("X-Client-IP")
		if forwarded == "" {
			return client{key: "proxy", rendering: true}
		}
		if ip, err := netip.ParseAddr(forwarded); err == nil {
			return client{key: network(ip)}
		}
	}
	if addr, err := netip.ParseAddrPort(r.RemoteAddr); err == nil {
		return client{key: network(addr.Addr())}
	}
	return client{key: r.RemoteAddr}
}

// network groups IPv6 by /64 because that is what one customer is assigned.
func network(ip netip.Addr) string {
	ip = ip.Unmap().WithZone("")
	if ip.Is4() {
		return ip.String()
	}
	return netip.PrefixFrom(ip, 64).Masked().String()
}

func secretsEqual(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }

func (s *Server) limitClient(c *gin.Context) {
	who := s.client(c.Request)
	if who.rendering {
		return
	}
	if err := s.take(c, "ip:"+who.key, s.cfg.Limits.Read); err != nil {
		fail(c, err)
	}
}

func (s *Server) limitAuth(c *gin.Context) {
	if err := s.take(c, "auth:"+s.client(c.Request).key, s.cfg.Limits.Auth); err != nil {
		fail(c, err)
	}
}

func (s *Server) limitWrites(c *gin.Context, userID int64) error {
	return s.take(c, "user:"+strconv.FormatInt(userID, 10), s.cfg.Limits.Write)
}

func (s *Server) take(c *gin.Context, key string, l ratelimit.Limit) error {
	if wait := s.limiter.Take(c.Request.Context(), key, l); wait > 0 {
		return rateLimited("Too many requests. Please slow down.", wait)
	}
	return nil
}
