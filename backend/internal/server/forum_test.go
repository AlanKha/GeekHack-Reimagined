package server

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEmptyForum(t *testing.T) {
	e := newEnv(t)
	for _, path := range []string{"/api/threads", "/api/threads?category=keycaps", "/api/search?q=nothing"} {
		res := e.do("GET", path, "", nil).want(200)
		assert.Contains(t, string(res.body), `"data":[]`, path)
	}
	stats := as[models.Stats](e.do("GET", "/api/stats", "", nil))
	assert.Equal(t, models.Stats{}, stats)
	assert.Len(t, as[list[models.Category]](e.do("GET", "/api/categories", "", nil)).Data, 2)
}

func TestThreadsAndPosts(t *testing.T) {
	e := newEnv(t)
	ann, bob := e.signUp("ann"), e.signUp("bob")

	created := as[models.Thread](e.do("POST", "/api/threads", ann, obj{
		"category_slug": "switches", "title": "  Which   switch? ", "content": "\r\n\r\nLinear\r\nor tactile?  \n",
	}).want(201))
	assert.Equal(t, "Which switch?", created.Title)
	assert.Equal(t, "ann", created.Author.Username)
	assert.Equal(t, created, as[models.Thread](e.do("GET", threadPath(created.ID, ""), "", nil)))

	post := e.reply(bob, created.ID, "Tactile, *always*.")
	assert.Equal(t, 2, post.PostNumber)
	assert.Equal(t, post, as[models.Post](e.do("GET", postPath(post.ID, ""), "", nil)))

	posts := e.posts(created.ID)
	require.Len(t, posts, 2)
	assert.Equal(t, "Linear\nor tactile?", posts[0].Content)
	last := as[models.Page[models.Post]](e.do("GET", threadPath(created.ID, "/posts?page=2&per_page=1"), "", nil))
	assert.Equal(t, 2, last.TotalPages)
	assert.Equal(t, post, last.Data[0])

	category := as[models.Category](e.do("GET", "/api/categories/switches", "", nil))
	assert.Equal(t, 1, category.ThreadCount)
	assert.Equal(t, "bob", category.LatestThread.LastPoster)

	other := e.thread(bob, "Newer thread")
	listed := as[models.Page[models.Thread]](e.do("GET", "/api/threads?category=switches&sort=new&per_page=1", "", nil))
	assert.Equal(t, 2, listed.Total)
	assert.Equal(t, other.ID, listed.Data[0].ID)
	byBob := as[models.Page[models.Thread]](e.do("GET", "/api/users/bob/threads", "", nil))
	require.Len(t, byBob.Data, 1)
	assert.Equal(t, other.ID, byBob.Data[0].ID)

	profile := as[models.User](e.do("GET", "/api/users/BOB", "", nil))
	assert.Equal(t, 2, profile.PostCount)

	edited := as[models.Post](e.do("PATCH", postPath(post.ID, ""), bob, obj{"content": "Clicky."}))
	assert.Equal(t, "Clicky.", edited.Content)
	assert.NotNil(t, edited.EditedAt)
	e.do("DELETE", postPath(post.ID, ""), bob, nil).want(204)
	assert.True(t, e.posts(created.ID)[1].Deleted)
	assert.Empty(t, e.posts(created.ID)[1].Content)
	e.do("GET", postPath(post.ID, ""), "", nil).wantError(404, "not_found")
}

func TestSearch(t *testing.T) {
	e := newEnv(t)
	ann := e.signUp("ann")
	thread := e.thread(ann, "Lubing guide")
	e.reply(ann, thread.ID, "Use krytox sparingly.")
	hits := as[models.Page[models.SearchHit]](e.do("GET", "/api/search?q=krytox", "", nil).want(200))
	require.Len(t, hits.Data, 1)
	assert.Equal(t, thread.ID, hits.Data[0].Thread.ID)
	assert.Equal(t, 2, hits.Data[0].PostNumber)
	assert.Empty(t, as[models.Page[models.SearchHit]](e.do("GET", "/api/search?q=krytox&category=keycaps", "", nil).want(200)).Data)

	for _, q := range []string{"", "x", "%20x%20", strings.Repeat("x", 101), "a%00b", "%ff%fe"} {
		assert.Contains(t, e.do("GET", "/api/search?q="+q, "", nil).wantError(400, "invalid_input"), "q")
	}
	for _, q := range []string{"''", `"unclosed`, "a & | !", "-- ;", "🎹🎹", "<b>x"} {
		e.do("GET", "/api/search?q="+url.QueryEscape(q), "", nil).want(200)
	}
}

func TestReactions(t *testing.T) {
	e := newEnv(t)
	ann, bob := e.signUp("ann"), e.signUp("bob")
	thread := e.thread(ann, "React to this")
	post := e.posts(thread.ID)[0]
	react := func(kind string) models.ReactionCounts {
		return as[models.ReactionCounts](e.do("PUT", postPath(post.ID, "/reaction"), bob, obj{"type": kind}).want(200))
	}
	assert.Equal(t, models.ReactionCounts{Thock: 1}, react("thock"))
	assert.Equal(t, models.ReactionCounts{Thock: 1}, react("thock"))
	assert.Equal(t, models.ReactionCounts{Love: 1}, react("love"))

	mine := as[list[models.MyReaction]](e.do("GET", threadPath(thread.ID, "/my-reactions"), bob, nil))
	assert.Equal(t, []models.MyReaction{{PostID: post.ID, Type: models.ReactionLove}}, mine.Data)
	none := e.do("GET", threadPath(thread.ID, "/my-reactions"), ann, nil).want(200)
	assert.JSONEq(t, `{"data": []}`, string(none.body))

	for range 2 {
		counts := as[models.ReactionCounts](e.do("DELETE", postPath(post.ID, "/reaction"), bob, nil).want(200))
		assert.Equal(t, models.ReactionCounts{}, counts)
	}
	fields := e.do("PUT", postPath(post.ID, "/reaction"), bob, obj{"type": "angry"}).wantError(400, "invalid_input")
	assert.Contains(t, fields, "type")
}

func TestViewsAreDeduplicatedAndFlushed(t *testing.T) {
	e := newEnv(t, func(c *Config) { c.ProxySecret = "s3cret" })
	thread := e.thread(e.signUp("ann"), "Popular")
	view := func(id int64, opts ...option) {
		e.do("POST", threadPath(id, "/view"), "", nil, opts...).want(204)
	}
	secret := header("X-Proxy-Secret", "s3cret")
	view(thread.ID)
	view(thread.ID)
	view(thread.ID, secret, header("X-Client-IP", "192.0.2.7"))
	view(thread.ID, secret) // rendering, not a person
	view(999_999)

	e.close()
	got := as[models.Thread](e.do("GET", threadPath(thread.ID, ""), "", nil))
	assert.Equal(t, 2, got.ViewCount)
}

func TestCachedReadsFollowWrites(t *testing.T) {
	e := newEnv(t)
	check := func(threads, posts int) {
		t.Helper()
		stats := as[models.Stats](e.do("GET", "/api/stats", "", nil))
		assert.Equal(t, []int{threads, posts}, []int{stats.Threads, stats.Posts})
		category := as[list[models.Category]](e.do("GET", "/api/categories", "", nil)).Data[0]
		assert.Equal(t, []int{threads, posts}, []int{category.ThreadCount, category.PostCount})
	}
	check(0, 0)
	ann := e.signUp("ann")
	assert.Equal(t, 1, as[models.Stats](e.do("GET", "/api/stats", "", nil)).Users)
	thread := e.thread(ann, "Hello")
	check(1, 1)
	post := e.reply(ann, thread.ID, "Hi")
	check(1, 2)
	e.do("DELETE", postPath(post.ID, ""), ann, nil).want(204)
	check(1, 1)
	e.do("PATCH", threadPath(thread.ID, ""), ann, obj{"title": "Goodbye"}).want(200)
	assert.Equal(t, "Goodbye", as[list[models.Category]](e.do("GET", "/api/categories", "", nil)).Data[0].LatestThread.Title)
	e.do("DELETE", threadPath(thread.ID, ""), ann, nil).want(204)
	check(0, 0)
}

func TestContentValidation(t *testing.T) {
	e := newEnv(t)
	ann := e.signUp("ann")
	thread := e.thread(ann, "Valid")
	tests := []struct {
		name  string
		body  obj
		field string
	}{
		{"short title", obj{"title": " ab  "}, "title"},
		{"long title", obj{"title": strings.Repeat("é", 141)}, "title"},
		{"control character", obj{"title": "abc\x07"}, "title"},
		{"blank content", obj{"content": " \n\t\r\n "}, "content"},
		{"long content", obj{"content": strings.Repeat("x", 20_001)}, "content"},
		{"NUL in content", obj{"content": "a\x00b"}, "content"},
		{"no category", obj{"category_slug": ""}, "category_slug"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := obj{"category_slug": "switches", "title": "Fine title", "content": "Fine"}
			for k, v := range tt.body {
				body[k] = v
			}
			fields := e.do("POST", "/api/threads", ann, body).wantError(400, "invalid_input")
			assert.Contains(t, fields, tt.field)
			if tt.field == "content" {
				fields = e.do("POST", threadPath(thread.ID, "/posts"), ann, tt.body).wantError(400, "invalid_input")
				assert.Contains(t, fields, "content")
			}
		})
	}
	// The longest post allowed, in the longest encoding JSON permits.
	escaped := `{"content": "` + strings.Repeat(`\ud83c\udfb9`, maxContent) + `"}`
	e.do("POST", threadPath(thread.ID, "/posts"), ann, escaped).want(201)
	e.do("POST", "/api/threads", ann, obj{"category_slug": "nope", "title": "Fine title", "content": "Fine"}).wantError(404, "not_found")
}

// Postgres rejects NUL in text, so it must never get that far.
func TestNULIsRejectedInEveryTextInput(t *testing.T) {
	e := newEnv(t)
	mod := e.signUpAs("mod", models.RoleModerator)
	thread := e.thread(mod, "Target")
	opening := postPath(e.posts(thread.ID)[0].ID, "")
	const nul = "valid\x00text"
	for _, tt := range []struct {
		method, path string
		body         obj
		field        string
	}{
		{"POST", "/api/auth/register", obj{"username": nul, "email": "a@test.example", "password": password}, "username"},
		{"POST", "/api/auth/register", obj{"username": "abc", "email": "a\x00@test.example", "password": password}, "email"},
		{"POST", "/api/auth/register", obj{"username": "abc", "email": "a@test.example", "password": nul}, "password"},
		{"POST", "/api/auth/login", obj{"email": "a\x00@test.example", "password": password}, "email"},
		{"POST", "/api/auth/login", obj{"email": "a@test.example", "password": nul}, "password"},
		{"PATCH", "/api/me", obj{"signature": nul}, "signature"},
		{"POST", "/api/threads", obj{"category_slug": nul, "title": "Title", "content": "Text"}, "category_slug"},
		{"POST", "/api/threads", obj{"category_slug": "switches", "title": nul, "content": "Text"}, "title"},
		{"POST", "/api/threads", obj{"category_slug": "switches", "title": "Title", "content": nul}, "content"},
		{"PATCH", threadPath(thread.ID, ""), obj{"title": nul}, "title"},
		{"PATCH", threadPath(thread.ID, ""), obj{"locked": true, "reason": nul}, "reason"},
		{"POST", threadPath(thread.ID, "/posts"), obj{"content": nul}, "content"},
		{"PATCH", opening, obj{"content": nul}, "content"},
		{"PUT", opening + "/reaction", obj{"type": nul}, "type"},
		{"PUT", "/api/users/mod/ban", obj{"banned": true, "reason": nul}, "reason"},
		{"GET", "/api/search?q=valid%00text", nil, "q"},
	} {
		fields := e.do(tt.method, tt.path, mod, tt.body).wantError(400, "invalid_input")
		assert.Contains(t, fields, tt.field, "%s %s", tt.method, tt.path)
	}
}

func TestQueryValidation(t *testing.T) {
	e := newEnv(t)
	for _, query := range []string{"page=0", "page=x", "page=", "page=99999999999999999999", "per_page=0", "per_page=101", "sort=best"} {
		fields := e.do("GET", "/api/threads?"+query, "", nil).wantError(400, "invalid_input")
		assert.Contains(t, fields, strings.SplitN(query, "=", 2)[0])
	}
	past := as[models.Page[models.Thread]](e.do("GET", "/api/threads?page=1000000&per_page=100", "", nil).want(200))
	assert.Empty(t, past.Data)
}

func TestMissingThings(t *testing.T) {
	e := newEnv(t)
	ann := e.signUpAs("ann", models.RoleModerator)
	for _, id := range []string{"999", "0", "-1", "abc", "99999999999999999999", "%00"} {
		for method, paths := range map[string][]string{
			"GET":    {"/api/threads/%s", "/api/threads/%s/posts", "/api/threads/%s/my-reactions", "/api/posts/%s"},
			"PATCH":  {"/api/threads/%s", "/api/posts/%s"},
			"DELETE": {"/api/threads/%s", "/api/posts/%s", "/api/posts/%s/reaction"},
			"POST":   {"/api/threads/%s/posts"},
			"PUT":    {"/api/posts/%s/reaction"},
		} {
			for _, path := range paths {
				body := obj{"content": "x"}
				switch {
				case strings.HasSuffix(path, "/reaction"):
					body = obj{"type": "like"}
				case method == "PATCH" && strings.HasPrefix(path, "/api/threads"):
					body = obj{"title": "Anything"}
				}
				e.do(method, fmt.Sprintf(path, id), ann, body).wantError(404, "not_found")
			}
		}
	}
	for _, path := range []string{
		"/api/categories/nope", "/api/categories/%00", "/api/categories/A", "/api/threads?category=nope", "/api/threads?category=%00",
		"/api/users/nobody", "/api/users/%00%00%00", "/api/users/nobody/threads", "/api/users/a/threads", "/api/search?q=ab&category=nope",
		"/api/search?q=ab&category=%00",
	} {
		e.do("GET", path, "", nil).wantError(404, "not_found")
	}
}

// Every read, as an anonymous visitor, a user and a moderator. The assertions
// are in env.do, which rejects password hashes and other people's emails.
func TestNoResponseLeaksHashesOrEmails(t *testing.T) {
	e := newEnv(t)
	ann, bob, mod := e.signUp("ann"), e.signUp("bob"), e.signUpAs("mod", models.RoleModerator)
	thread := e.thread(ann, "Leaky switch")
	post := e.reply(bob, thread.ID, "No leaks here")
	e.do("PUT", postPath(post.ID, "/reaction"), ann, obj{"type": "like"}).want(200)
	e.do("PATCH", postPath(post.ID, ""), mod, obj{"content": "Edited switch"}).want(200)
	e.do("PUT", "/api/users/bob/ban", mod, obj{"banned": true, "reason": "Test"}).want(204)

	replace := strings.NewReplacer("{slug}", "switches", "{username}", "bob",
		"/threads/{id}", fmt.Sprintf("/threads/%d", thread.ID), "/posts/{id}", fmt.Sprintf("/posts/%d", post.ID))
	for path, item := range spec.doc.Paths.Map() {
		if item.Get == nil {
			continue
		}
		target := replace.Replace(path)
		if path == "/api/search" {
			target += "?q=switch"
		}
		for _, token := range []string{"", ann, mod} {
			allowed := (item.Get.Security == nil || token != "") && (path != "/api/moderation/log" || token == mod)
			res := e.do("GET", target, token, nil)
			assert.Equal(t, allowed, res.status == 200, "%s: %d", target, res.status)
		}
	}
	// The check itself must be able to fail.
	assert.Regexp(t, testEmail, string(e.do("GET", "/api/me", ann, nil).body))
}
