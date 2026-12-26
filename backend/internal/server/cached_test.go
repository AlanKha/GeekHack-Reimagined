package server

import (
	"testing"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The site fetches a list again right after a write and then keeps it, so a
// list must never be older than the last write that was answered.
func TestCachedListsFollowWrites(t *testing.T) {
	e := newEnv(t)
	alice := e.signUp("alice")
	th := e.thread(alice, "Lubing day")
	const list = "/api/threads?category=switches"
	first := func() models.Thread {
		t.Helper()
		page := as[models.Page[models.Thread]](e.do("GET", list, "", nil).want(200))
		require.Len(t, page.Data, 1)
		return page.Data[0]
	}
	category := func() models.Category {
		return as[models.Category](e.do("GET", "/api/categories/switches", "", nil).want(200))
	}
	assert.Zero(t, first().ReplyCount)
	assert.Equal(t, 1, category().PostCount)

	post := e.reply(alice, th.ID, "krytox everywhere")
	assert.Equal(t, 1, first().ReplyCount)
	assert.Equal(t, 2, category().PostCount)

	e.do("PUT", postPath(post.ID, "/reaction"), alice, obj{"type": "thock"}).want(200)
	assert.Equal(t, 1, first().ReactionCount)
	e.do("DELETE", postPath(post.ID, "/reaction"), alice, nil).want(200)
	assert.Zero(t, first().ReactionCount)

	e.do("PATCH", threadPath(th.ID, ""), alice, obj{"title": "Lubing week"}).want(200)
	assert.Equal(t, "Lubing week", first().Title)

	opening := e.posts(th.ID)[0]
	e.do("PATCH", postPath(opening.ID, ""), alice, obj{"content": "Rewritten opening"}).want(200)
	assert.Equal(t, "Rewritten opening", first().Excerpt)

	e.do("DELETE", postPath(post.ID, ""), alice, nil).want(204)
	assert.Zero(t, first().ReplyCount)
}

func TestCachedSearchForgetsRemovedText(t *testing.T) {
	e := newEnv(t)
	alice := e.signUp("alice")
	th := e.thread(alice, "Stabilizers")
	post := e.reply(alice, th.ID, "my address is capstan street")
	search := func(q string) int {
		t.Helper()
		return as[models.Page[models.SearchHit]](e.do("GET", "/api/search?q="+q, "", nil).want(200)).Total
	}
	require.Equal(t, 1, search("capstan"))
	e.do("PATCH", postPath(post.ID, ""), alice, obj{"content": "never mind, gasket"}).want(200)
	assert.Zero(t, search("capstan"), "edited")

	require.Equal(t, 1, search("gasket"))
	require.Equal(t, 1, search("GASKET"))
	e.do("DELETE", postPath(post.ID, ""), alice, nil).want(204)
	assert.Zero(t, search("gasket"), "deleted")
}
