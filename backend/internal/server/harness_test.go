package server

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/ratelimit"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/tests"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestMain(m *testing.M) {
	slog.SetDefault(slog.New(slog.DiscardHandler))
	flag.Parse()
	code := m.Run()
	// Only a full run can say which operations have no test.
	if code == 0 && flag.Lookup("test.run").Value.String() == "" && flag.Lookup("test.list").Value.String() == "" {
		if missing := spec.untested(); len(missing) > 0 {
			fmt.Println("FAIL: no test got a success response from:", strings.Join(missing, ", "))
			code = 1
		}
	}
	os.Exit(code)
}

const password = "correct horse battery"

// env is a server on its own empty database, with limits out of the way.
type env struct {
	t      *testing.T
	db     *database.DB
	srv    *Server
	close  func()            // flushes views; runs by itself at the end of the test
	emails map[string]string // by token
}

func newEnv(t *testing.T, configure ...func(*Config)) *env {
	t.Helper()
	db := tests.NewStore(t)
	_, err := db.SQL().Exec(`INSERT INTO categories (slug, name, position) VALUES ('switches', 'Switches', 1), ('keycaps', 'Keycaps', 2)`)
	require.NoError(t, err)
	return newEnvOn(t, db, db, configure...)
}

func newEnvOn(t *testing.T, db *database.DB, store database.Store, configure ...func(*Config)) *env {
	t.Helper()
	unlimited := ratelimit.Limit{Burst: 1 << 20, Every: time.Millisecond}
	cfg := Config{BcryptCost: bcrypt.MinCost, Limits: Limits{Auth: unlimited, Write: unlimited, Read: unlimited}}
	for _, f := range configure {
		f(&cfg)
	}
	srv := New(store, cfg)
	e := &env{t: t, db: db, srv: srv, emails: map[string]string{}}
	e.close = sync.OnceFunc(func() { assert.NoError(t, srv.Close(context.Background())) })
	t.Cleanup(e.close)
	return e
}

type response struct {
	t      *testing.T
	status int
	header http.Header
	body   []byte
}

type option func(*http.Request)

func header(name, value string) option { return func(r *http.Request) { r.Header.Set(name, value) } }

var testEmail = regexp.MustCompile(`[a-z0-9._-]+@test\.example`)

// do sends a request through the real router. Every response is checked against
// the spec and for leaked secrets, so no test can skip those checks. A string
// body is sent as is; anything else is encoded as JSON.
func (e *env) do(method, path, token string, body any, opts ...option) response {
	e.t.Helper()
	var payload []byte
	switch b := body.(type) {
	case nil:
	case string:
		payload = []byte(b)
	default:
		var err error
		payload, err = json.Marshal(b)
		require.NoError(e.t, err)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(payload))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for _, o := range opts {
		o(req)
	}
	rec := httptest.NewRecorder()
	e.srv.ServeHTTP(rec, req)
	res := response{e.t, rec.Code, rec.Header(), rec.Body.Bytes()}

	if strings.HasPrefix(req.URL.Path, "/api/") {
		spec.validate(e.t, req, res)
	}
	assert.NotRegexp(e.t, `\$2[aby]\$|password_hash`, string(res.body), "password hash in %s %s", method, path)
	for _, found := range testEmail.FindAllString(string(res.body), -1) {
		own := e.emails[token]
		if strings.HasPrefix(path, "/api/auth/") {
			own = testEmail.FindString(strings.ToLower(string(payload)))
		}
		assert.Equal(e.t, own, found, "another user's email in %s %s", method, path)
	}
	return res
}

func (r response) want(status int) response {
	r.t.Helper()
	require.Equal(r.t, status, r.status, "body: %s", r.body)
	return r
}

// wantError checks the status and the code, and returns the per-field messages.
func (r response) wantError(status int, code string) map[string]string {
	r.t.Helper()
	r.want(status)
	var body struct{ Error apiError }
	require.NoError(r.t, json.Unmarshal(r.body, &body))
	require.Equal(r.t, code, body.Error.Code)
	return body.Error.Fields
}

func as[T any](r response) T {
	r.t.Helper()
	var v T
	require.Less(r.t, r.status, 300, "body: %s", r.body)
	dec := json.NewDecoder(bytes.NewReader(r.body))
	require.NoError(r.t, dec.Decode(&v))
	_, err := dec.Token()
	require.ErrorIs(r.t, err, io.EOF)
	return v
}

type obj = map[string]any

// signUp registers name and returns a session token.
func (e *env) signUp(name string) string {
	e.t.Helper()
	email := strings.ToLower(name) + "@test.example"
	s := as[models.Session](e.do("POST", "/api/auth/register", "", obj{"username": name, "email": email, "password": password}).want(201))
	e.emails[s.Token] = email
	return s.Token
}

func (e *env) signUpAs(name string, role models.Role) string {
	e.t.Helper()
	token := e.signUp(name)
	_, err := e.db.SQL().Exec(`UPDATE users SET role = $1 WHERE username = $2`, role, name)
	require.NoError(e.t, err)
	return token
}

func (e *env) thread(token, title string) models.Thread {
	e.t.Helper()
	return as[models.Thread](e.do("POST", "/api/threads", token,
		obj{"category_slug": "switches", "title": title, "content": "Opening post of " + title}).want(201))
}

func (e *env) reply(token string, threadID int64, content string) models.Post {
	e.t.Helper()
	return as[models.Post](e.do("POST", threadPath(threadID, "/posts"), token, obj{"content": content}).want(201))
}

func (e *env) posts(threadID int64) []models.Post {
	e.t.Helper()
	return as[models.Page[models.Post]](e.do("GET", threadPath(threadID, "/posts"), "", nil).want(200)).Data
}

func threadPath(id int64, suffix string) string { return fmt.Sprintf("/api/threads/%d%s", id, suffix) }
func postPath(id int64, suffix string) string   { return fmt.Sprintf("/api/posts/%d%s", id, suffix) }
