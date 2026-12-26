package server

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/ratelimit"
	"github.com/stretchr/testify/assert"
)

func TestClient(t *testing.T) {
	s := &Server{cfg: Config{ProxySecret: "s3cret"}}
	open := &Server{}
	tests := []struct {
		name                      string
		srv                       *Server
		remote, secret, forwarded string
		want                      client
	}{
		{"direct", s, "192.0.2.1:5000", "", "", client{key: "192.0.2.1"}},
		{"trusted proxy", s, "10.0.0.1:5000", "s3cret", "192.0.2.9", client{key: "192.0.2.9"}},
		{"trusted proxy rendering", s, "10.0.0.1:5000", "s3cret", "", client{key: "proxy", rendering: true}},
		{"trusted proxy, malformed address", s, "10.0.0.1:5000", "s3cret", "nonsense", client{key: "10.0.0.1"}},
		{"wrong secret", s, "192.0.2.1:5000", "guess", "192.0.2.9", client{key: "192.0.2.1"}},
		{"no secret sent", s, "192.0.2.1:5000", "", "192.0.2.9", client{key: "192.0.2.1"}},
		{"no secret configured", open, "192.0.2.1:5000", "", "192.0.2.9", client{key: "192.0.2.1"}},
		{"IPv6 is grouped by /64", s, "[2001:db8:1:2:3:4:5:6]:5000", "", "", client{key: "2001:db8:1:2::/64"}},
		{"IPv4 in IPv6", s, "[::ffff:192.0.2.1]:5000", "", "", client{key: "192.0.2.1"}},
		{"not an address", s, "pipe", "", "", client{key: "pipe"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/", nil)
			r.RemoteAddr = tt.remote
			r.Header.Set("X-Proxy-Secret", tt.secret)
			r.Header.Set("X-Client-IP", tt.forwarded)
			assert.Equal(t, tt.want, tt.srv.client(r))
		})
	}
}

func TestRateLimits(t *testing.T) {
	two := ratelimit.Limit{Burst: 2, Every: 90 * time.Second}
	from := func(ip string) []option {
		return []option{header("X-Proxy-Secret", "s3cret"), header("X-Client-IP", ip)}
	}

	t.Run("auth is per client", func(t *testing.T) {
		e := newEnv(t, func(c *Config) { c.Limits.Auth, c.ProxySecret = two, "s3cret" })
		login := func(ip string) response {
			return e.do("POST", "/api/auth/login", "", obj{"email": "x@test.example", "password": "x"}, from(ip)...)
		}
		login("192.0.2.1").want(401)
		login("192.0.2.1").want(401)
		res := login("192.0.2.1")
		res.wantError(429, "rate_limited")
		assert.Equal(t, "90", res.header.Get("Retry-After"))
		login("192.0.2.2").want(401)
	})

	t.Run("writes are per user", func(t *testing.T) {
		e := newEnv(t, func(c *Config) { c.Limits.Write = two })
		ann, bob := e.signUp("ann"), e.signUp("bob")
		e.thread(ann, "One")
		e.thread(ann, "Two")
		e.do("PATCH", "/api/me", ann, obj{"signature": "x"}).wantError(429, "rate_limited")
		e.do("GET", "/api/me", ann, nil).want(200)
		e.thread(bob, "Three")
	})

	t.Run("reads are per client, except page rendering", func(t *testing.T) {
		e := newEnv(t, func(c *Config) { c.Limits.Read, c.ProxySecret = two, "s3cret" })
		for range 2 {
			e.do("GET", "/api/stats", "", nil).want(200)
		}
		e.do("GET", "/api/stats", "", nil).wantError(429, "rate_limited")
		for range 5 {
			e.do("GET", "/api/stats", "", nil, header("X-Proxy-Secret", "s3cret")).want(200)
		}
	})
}
