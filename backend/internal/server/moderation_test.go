package server

import (
	"testing"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (e *env) log(token string) []models.ModerationEntry {
	e.t.Helper()
	return as[models.Page[models.ModerationEntry]](e.do("GET", "/api/moderation/log", token, nil).want(200)).Data
}

func (e *env) loggedActions(token string) []models.ModerationAction {
	e.t.Helper()
	var actions []models.ModerationAction
	for _, entry := range e.log(token) {
		actions = append(actions, entry.Action)
	}
	return actions
}

func TestThreadPermissions(t *testing.T) {
	e := newEnv(t)
	ann, bob, mod := e.signUp("ann"), e.signUp("bob"), e.signUpAs("mod", models.RoleModerator)
	thread := e.thread(ann, "Original")
	path := threadPath(thread.ID, "")

	e.do("PATCH", path, ann, obj{"title": "Renamed"}).want(200)
	e.do("PATCH", path, bob, obj{"title": "Hijacked"}).wantError(403, "forbidden")
	e.do("PATCH", path, ann, obj{"locked": true}).wantError(403, "forbidden")
	e.do("PATCH", path, ann, obj{"title": "Sneaky", "pinned": true}).wantError(403, "forbidden")
	e.do("DELETE", path, bob, nil).wantError(403, "forbidden")
	assert.Equal(t, "Renamed", as[models.Thread](e.do("GET", path, "", nil)).Title)
	assert.Empty(t, e.log(mod))

	for _, body := range []any{"{}", obj{"reason": "only a reason"}, `{"title": null}`} {
		e.do("PATCH", path, mod, body).wantError(400, "invalid_input")
	}
	got := as[models.Thread](e.do("PATCH", path, mod, obj{"locked": true, "pinned": true, "reason": " Off   topic "}).want(200))
	assert.True(t, got.Locked && got.Pinned)
	entries := e.log(mod)
	require.Len(t, entries, 2)
	assert.Equal(t, "Off topic", entries[0].Reason)
	assert.Equal(t, "mod", entries[0].Moderator)

	// Locked: nobody replies, and only moderators edit.
	e.do("POST", threadPath(thread.ID, "/posts"), bob, obj{"content": "Hi"}).wantError(409, "conflict")
	e.do("PATCH", path, ann, obj{"title": "Too late"}).wantError(409, "conflict")
	e.do("PATCH", path, mod, obj{"title": "Tidied"}).want(200)

	e.do("PATCH", path, mod, obj{"locked": false, "pinned": false}).want(200)
	e.reply(bob, thread.ID, "Now I can reply")
	e.do("DELETE", path, ann, nil).wantError(409, "conflict")
	e.do("DELETE", path, mod, nil).want(204)
	e.do("GET", path, "", nil).wantError(404, "not_found")
	assert.ElementsMatch(t, []models.ModerationAction{
		models.ActionLock, models.ActionPin, models.ActionEditThread, models.ActionUnlock, models.ActionUnpin, models.ActionDeleteThread,
	}, e.loggedActions(mod))
}

func TestPostPermissions(t *testing.T) {
	e := newEnv(t)
	ann, bob, mod := e.signUp("ann"), e.signUp("bob"), e.signUpAs("mod", models.RoleModerator)
	thread := e.thread(ann, "Discussion")
	post := e.reply(bob, thread.ID, "Bob's words")
	path, edit := postPath(post.ID, ""), obj{"content": "Changed"}

	e.do("PATCH", path, ann, edit).wantError(403, "forbidden")
	e.do("DELETE", path, ann, nil).wantError(403, "forbidden")
	e.do("PATCH", path, bob, edit).want(200)

	e.do("PATCH", threadPath(thread.ID, ""), mod, obj{"locked": true}).want(200)
	e.do("PATCH", path, bob, edit).wantError(409, "conflict")
	e.do("PATCH", path, mod, obj{"content": "Moderated"}).want(200)
	e.do("DELETE", path, mod, nil).want(204)

	opening := e.posts(thread.ID)[0]
	e.do("DELETE", postPath(opening.ID, ""), ann, nil).wantError(409, "conflict")
	assert.Equal(t, []models.ModerationAction{models.ActionDeletePost, models.ActionEditPost, models.ActionLock}, e.loggedActions(mod))
}

func TestModeratorsOwnContentIsNotAudited(t *testing.T) {
	e := newEnv(t)
	bob, mod := e.signUp("bob"), e.signUpAs("mod", models.RoleModerator)
	quiet, busy := e.thread(mod, "Mine"), e.thread(mod, "Mine, with replies")
	e.do("PATCH", threadPath(quiet.ID, ""), mod, obj{"title": "Still mine", "pinned": true}).want(200)
	e.do("DELETE", threadPath(quiet.ID, ""), mod, nil).want(204)
	assert.Empty(t, e.log(mod))

	// Deleting this one also removes bob's reply, which is moderation.
	e.reply(bob, busy.ID, "Hi")
	e.do("DELETE", threadPath(busy.ID, ""), mod, nil).want(204)
	assert.Equal(t, []models.ModerationAction{models.ActionDeleteThread}, e.loggedActions(mod))
}

func TestBans(t *testing.T) {
	e := newEnv(t)
	bob := e.signUp("bob")
	mod, admin := e.signUpAs("mod", models.RoleModerator), e.signUpAs("boss", models.RoleAdmin)
	e.signUpAs("mod2", models.RoleModerator)
	ban := func(token, username string, banned bool) response {
		return e.do("PUT", "/api/users/"+username+"/ban", token, obj{"banned": banned, "reason": "Spam"})
	}
	login := func() response {
		return e.do("POST", "/api/auth/login", "", obj{"email": "bob@test.example", "password": password})
	}

	ban(bob, "mod", true).wantError(403, "forbidden")
	ban(mod, "mod", true).wantError(403, "forbidden")
	ban(mod, "mod2", true).wantError(403, "forbidden")
	ban(mod, "boss", true).wantError(403, "forbidden")
	ban(admin, "boss", true).wantError(403, "forbidden")
	ban(mod, "nobody", true).wantError(404, "not_found")
	ban(mod, "x", true).wantError(404, "not_found")

	ban(mod, "bob", true).want(204)
	e.do("GET", "/api/me", bob, nil).wantError(401, "unauthenticated")
	login().wantError(403, "forbidden")
	e.do("POST", "/api/auth/login", "", obj{"email": "bob@test.example", "password": "wrong"}).wantError(401, "unauthenticated")
	assert.True(t, as[models.User](e.do("GET", "/api/users/bob", "", nil)).Banned)

	ban(mod, "bob", false).want(204)
	e.do("GET", "/api/me", bob, nil).wantError(401, "unauthenticated")
	login().want(200)
	ban(admin, "mod2", true).want(204)

	fields := e.do("PUT", "/api/users/bob/ban", mod, obj{"reason": "  "}).wantError(400, "invalid_input")
	assert.Contains(t, fields, "banned")
	assert.Contains(t, fields, "reason")

	e.do("GET", "/api/moderation/log", bob, nil).want(401)
	e.do("GET", "/api/moderation/log", e.signUp("eve"), nil).wantError(403, "forbidden")
	assert.Equal(t, []models.ModerationAction{models.ActionBan, models.ActionUnban, models.ActionBan}, e.loggedActions(admin))
}
