package server

import (
	"strings"
	"testing"
	"time"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/auth"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSessionLifecycle(t *testing.T) {
	e := newEnv(t)
	first := as[models.Session](e.do("POST", "/api/auth/register", "",
		obj{"username": " Ann_1 ", "email": " Ann@Test.Example ", "password": password}).want(201))
	e.emails[first.Token] = "ann@test.example"
	assert.Equal(t, "Ann_1", first.User.Username)
	assert.Equal(t, "ann@test.example", first.User.Email)
	assert.Equal(t, models.RoleUser, first.User.Role)
	assert.WithinDuration(t, time.Now().Add(30*24*time.Hour), first.ExpiresAt, time.Minute)

	second := as[models.Session](e.do("POST", "/api/auth/login", "", obj{"email": "ANN@test.example", "password": password}).want(200))
	e.emails[second.Token] = "ann@test.example"
	require.NotEqual(t, first.Token, second.Token)

	var hash []byte
	require.NoError(t, e.db.SQL().QueryRow(`SELECT token_hash FROM sessions ORDER BY created_at LIMIT 1`).Scan(&hash))
	want, _ := auth.HashToken(first.Token)
	assert.Equal(t, want, hash, "only the hash is stored")

	assert.Equal(t, first.User, as[models.Me](e.do("GET", "/api/me", first.Token, nil)))
	e.do("POST", "/api/auth/logout", first.Token, nil).want(204)
	e.do("GET", "/api/me", first.Token, nil).wantError(401, "unauthenticated")
	e.do("POST", "/api/auth/logout", first.Token, nil).wantError(401, "unauthenticated")
	e.do("GET", "/api/me", second.Token, nil).want(200)

	_, err := e.db.SQL().Exec(`UPDATE sessions SET expires_at = now()`)
	require.NoError(t, err)
	e.do("GET", "/api/me", second.Token, nil).wantError(401, "unauthenticated")
}

func TestAuthenticationIsRequired(t *testing.T) {
	e := newEnv(t)
	real := e.signUp("ann")
	unknown, _ := auth.NewToken()
	for path, item := range spec.doc.Paths.Map() {
		for method, op := range item.Operations() {
			if op.Security == nil {
				continue
			}
			path := strings.NewReplacer("{id}", "1", "{username}", "ann").Replace(path)
			for _, token := range []string{"", unknown, "short", real + "x"} {
				res := e.do(method, path, token, "{}")
				res.wantError(401, "unauthenticated")
				assert.Equal(t, "Bearer", res.header.Get("WWW-Authenticate"))
			}
		}
	}
	e.do("GET", "/api/me", "", nil, header("Authorization", "Basic "+real)).want(401)
	e.do("GET", "/api/me", "", nil, header("Cookie", "gh_session="+real)).want(401)
	e.do("GET", "/api/stats", "short", nil).want(200) // public reads ignore the token
}

func TestRegisterValidation(t *testing.T) {
	e := newEnv(t)
	e.signUp("taken")
	valid := func(changes obj) obj {
		body := obj{"username": "newbie", "email": "newbie@test.example", "password": password}
		for k, v := range changes {
			body[k] = v
		}
		return body
	}
	tests := []struct {
		name   string
		change obj
		status int
		field  string
	}{
		{"short username", obj{"username": "ab"}, 400, "username"},
		{"username with spaces", obj{"username": "a b c"}, 400, "username"},
		{"username newline", obj{"username": "abc\ndef"}, 400, "username"},
		{"no at sign", obj{"email": "nobody"}, 400, "email"},
		{"display name", obj{"email": "Bob <bob@test.example>"}, 400, "email"},
		{"long email", obj{"email": strings.Repeat("a", 250) + "@b.example"}, 400, "email"},
		{"short password", obj{"password": "seven77"}, 400, "password"},
		{"long password", obj{"password": strings.Repeat("a", 73)}, 400, "password"},
		{"password too long in bytes", obj{"password": strings.Repeat("é", 40)}, 400, "password"},
		{"wrong type", obj{"password": 12345678}, 400, "password"},
		{"username taken", obj{"username": "TAKEN"}, 409, "username"},
		{"email taken", obj{"email": "Taken@test.example"}, 409, "email"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code := map[int]string{400: "invalid_input", 409: "conflict"}[tt.status]
			fields := e.do("POST", "/api/auth/register", "", valid(tt.change)).wantError(tt.status, code)
			assert.Contains(t, fields, tt.field)
			assert.Len(t, fields, 1)
		})
	}
	fields := e.do("POST", "/api/auth/register", "", "{}").wantError(400, "invalid_input")
	assert.Len(t, fields, 3, "every problem is reported at once")
	e.do("POST", "/api/auth/register", "", valid(nil)).want(201)
}

func TestMalformedBodies(t *testing.T) {
	e := newEnv(t)
	for name, body := range map[string]string{
		"empty":         "",
		"not JSON":      "email=x",
		"truncated":     `{"email": "x"`,
		"array":         `[]`,
		"unknown field": `{"email": "x", "password": "x", "admin": true}`,
		"trailing data": `{"email": "x", "password": "x"} {}`,
		"trailing junk": `{"email": "x", "password": "x"}]`,
	} {
		t.Run(name, func(t *testing.T) {
			e.do("POST", "/api/auth/login", "", body).wantError(400, "invalid_input")
		})
	}
	huge := `{"email": "` + strings.Repeat("x", maxBody) + `"}`
	e.do("POST", "/api/auth/login", "", huge).wantError(413, "invalid_input")
}

func TestLoginDoesNotRevealAccounts(t *testing.T) {
	e := newEnv(t)
	e.signUp("ann")
	login := func(email, password string) response {
		return e.do("POST", "/api/auth/login", "", obj{"email": email, "password": password})
	}
	wrong := login("ann@test.example", "wrong password").want(401)
	for _, email := range []string{"nobody@test.example", "not an email", ""} {
		assert.Equal(t, string(wrong.body), string(login(email, "wrong password").want(401).body))
	}
}

func TestSignature(t *testing.T) {
	e := newEnv(t)
	ann := e.signUp("ann")
	me := as[models.Me](e.do("PATCH", "/api/me", ann, obj{"signature": "\r\n  Alps\r\nforever \n"}))
	assert.Equal(t, "  Alps\nforever", me.Signature)
	assert.Empty(t, as[models.Me](e.do("PATCH", "/api/me", ann, obj{"signature": ""})).Signature)
	for _, body := range []any{"{}", `{"signature": null}`, obj{"signature": strings.Repeat("x", 201)}, obj{"signature": "\x00"}} {
		assert.Contains(t, e.do("PATCH", "/api/me", ann, body).wantError(400, "invalid_input"), "signature")
	}
	e.do("PATCH", "/api/me", ann, obj{"signature": strings.Repeat("é", 200)}).want(200)
}
