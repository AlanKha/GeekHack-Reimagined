package server

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/gate"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/redisx"
	"github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// idleStore has just enough behaviour for the server to start without a
// database. Any other call panics on the nil Store.
type idleStore struct{ database.Store }

func (idleStore) DeleteExpiredSessions(context.Context) (int64, error) { return 0, nil }
func (idleStore) AddViews(context.Context, map[int64]int) error        { return nil }
func (idleStore) Ping(context.Context) error                           { return errors.New("dial tcp 10.0.0.7: refused") }

type blockingStore struct {
	idleStore
	entered, release chan struct{}
}

func (s blockingStore) Thread(context.Context, int64) (models.Thread, error) {
	s.entered <- struct{}{}
	<-s.release
	return models.Thread{Author: models.Author{Role: models.RoleUser}}, nil
}

func (blockingStore) Stats(context.Context) (models.Stats, error) { return models.Stats{}, nil }

// The previous rate limiter held a global lock while handlers ran, so one slow
// request stalled every other client.
func TestSlowHandlerDoesNotBlockOthers(t *testing.T) {
	store := blockingStore{entered: make(chan struct{}), release: make(chan struct{})}
	e := newEnvOn(t, nil, store)

	slow := make(chan int, 1)
	go func() {
		rec := httptest.NewRecorder()
		e.srv.ServeHTTP(rec, httptest.NewRequest("GET", "/api/threads/1", nil))
		slow <- rec.Code
	}()
	<-store.entered

	done := make(chan struct{})
	go func() {
		defer close(done)
		rec := httptest.NewRecorder()
		e.srv.ServeHTTP(rec, httptest.NewRequest("GET", "/api/stats", nil)) // same client IP
		assert.Equal(t, 200, rec.Code)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Error("a request waited for an unrelated slow one")
	}
	close(store.release)
	assert.Equal(t, 200, <-slow)
}

func TestExcessSearchesAreRefused(t *testing.T) {
	e := newEnvOn(t, nil, blockingStore{})
	e.srv.searches = gate.New(1, time.Millisecond)
	require.NoError(t, e.srv.searches.Enter(t.Context()))
	res := e.do("GET", "/api/search?q=switch", "", nil)
	res.wantError(429, "rate_limited")
	assert.NotEmpty(t, res.header.Get("Retry-After"))
	e.do("GET", "/api/stats", "", nil).want(200)
}

func TestHealthAndReadiness(t *testing.T) {
	e := newEnv(t)
	e.do("GET", "/healthz", "", nil).want(200)
	e.do("GET", "/readyz", "", nil).want(200)

	broken := newEnvOn(t, nil, idleStore{})
	broken.do("GET", "/healthz", "", nil).want(200)
	res := broken.do("GET", "/readyz", "", nil)
	res.wantError(503, "internal")
	assert.NotContains(t, string(res.body), "10.0.0.7")
}

func TestPanicsAndInternalErrorsAreHidden(t *testing.T) {
	logs := captureLogs(t)
	e := newEnvOn(t, nil, idleStore{})
	id := header("X-Request-ID", "trace-me-1234")
	res := e.do("GET", "/api/threads/1", "", nil, id) // nil Store: panics
	res.wantError(500, "internal")
	assert.Equal(t, "trace-me-1234", res.header.Get("X-Request-ID"))
	assert.Contains(t, logs.String(), `"msg":"panic"`)
	assert.Contains(t, logs.String(), "trace-me-1234")

	db := newEnv(t)
	require.NoError(t, db.db.Close())
	res = db.do("GET", "/api/threads", "", nil, id)
	res.wantError(500, "internal")
	assert.NotContains(t, string(res.body), "sql")
	assert.Contains(t, logs.String(), "sql: database is closed")
}

func TestUnmatchedPathsAreJSON(t *testing.T) {
	e := newEnvOn(t, nil, idleStore{})
	for _, r := range [][2]string{{"GET", "/api/nope"}, {"GET", "/api/threads/"}, {"PUT", "/api/threads"}, {"BREW", "/api/stats"}, {"GET", "/"}} {
		e.do(r[0], r[1], "", nil).wantError(404, "not_found")
	}
}

func TestResponseHeaders(t *testing.T) {
	e := newEnv(t)
	res := e.do("GET", "/api/stats", "", nil, header("X-Request-ID", "bad id\"")).want(200)
	assert.Equal(t, "nosniff", res.header.Get("X-Content-Type-Options"))
	assert.Contains(t, res.header.Get("Content-Security-Policy"), "default-src 'none'")
	assert.Regexp(t, requestIDPattern, res.header.Get("X-Request-ID"))
	assert.Empty(t, res.header.Get("Cache-Control"))
	assert.Equal(t, "no-store", e.do("GET", "/api/me", e.signUp("ann"), nil).want(200).header.Get("Cache-Control"))
}

func TestMetrics(t *testing.T) {
	e := newEnv(t, func(c *Config) { c.MetricsToken = "scrape-me" })
	e.do("GET", "/api/users/nobody", "", nil).want(404)
	e.do("BREW", "/api/invented/path", "", nil).want(404)
	e.do("GET", "/metrics", "", nil).want(401)
	e.do("GET", "/metrics", "wrong", nil).want(401)

	body := string(e.do("GET", "/metrics", "scrape-me", nil).want(200).body)
	assert.Contains(t, body, `http_requests_total{method="GET",route="/api/users/:username",status="404"} 1`)
	assert.Contains(t, body, `http_requests_total{method="any",route="unmatched",status="404"} 1`)
	assert.NotContains(t, body, "invented")

	newEnvOn(t, nil, idleStore{}).do("GET", "/metrics", "", nil).want(200)
}

// logBuffer can be read while background work is still logging to it.
type logBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *logBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *logBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func captureLogs(t *testing.T) *logBuffer {
	t.Helper()
	buf, previous := &logBuffer{}, slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return buf
}

func TestLogsHaveNoSecrets(t *testing.T) {
	logs := captureLogs(t)
	e := newEnv(t)
	token := e.signUp("ann")
	e.do("POST", "/api/auth/login", "", obj{"email": "ann@test.example", "password": "wrong password"}).want(401)
	e.do("GET", "/api/me", token, nil).want(200)
	e.do("GET", "/api/search?q=ann@test.example", token, nil).want(200)

	assert.Contains(t, logs.String(), `"path":"/api/me"`)
	assert.NotContains(t, logs.String(), token)
	assert.NotContains(t, logs.String(), "@test.example")
	assert.NotContains(t, logs.String(), "wrong password")
}

func TestSurvivesRedisDyingMidRun(t *testing.T) {
	m := miniredis.RunT(t)
	client, err := redisx.Open("redis://" + m.Addr())
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.Close() })
	e := newEnv(t, func(c *Config) { c.Redis = client })
	ann := e.signUp("ann")

	threads := func() int { return as[models.Stats](e.do("GET", "/api/stats", "", nil)).Threads }
	e.thread(ann, "Before the outage")
	assert.Equal(t, 1, threads())
	assert.True(t, m.Exists("cache:stats"))

	m.Close()
	assert.Equal(t, 1, threads())
	e.thread(ann, "During the outage")
	assert.Equal(t, 2, threads(), "writes must still invalidate")
}

type countingStore struct {
	idleStore
	views atomic.Int64
}

func (s *countingStore) AddViews(_ context.Context, views map[int64]int) error {
	for _, n := range views {
		s.views.Add(int64(n))
	}
	return nil
}

func TestRunShutsDownCleanly(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := l.Addr().String()
	require.NoError(t, l.Close())

	store := &countingStore{}
	ctx, cancel := context.WithCancel(t.Context())
	result := make(chan error, 1)
	go func() { result <- New(store, Config{BcryptCost: 4}).Run(ctx, addr) }()

	require.Eventually(t, func() bool {
		res, err := http.Post("http://"+addr+"/api/threads/1/view", "", nil)
		if err != nil {
			return false
		}
		return res.Body.Close() == nil && res.StatusCode == 204
	}, 5*time.Second, 10*time.Millisecond)
	cancel()
	require.NoError(t, <-result)
	assert.EqualValues(t, 1, store.views.Load(), "buffered views are written on shutdown")
}

func TestRunReportsListenFailure(t *testing.T) {
	assert.Error(t, New(idleStore{}, Config{BcryptCost: 4}).Run(t.Context(), "not-an-address"))
}
