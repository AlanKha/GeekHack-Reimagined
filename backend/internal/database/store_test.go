package database_test

import (
	"context"
	"crypto/sha256"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
)

func TestUsers(t *testing.T) {
	f := newForum(t, 0)
	me, err := f.CreateUser(f.ctx, "BrassWort", "Brass@Example.com", "hash")
	require.NoError(t, err)
	assert.Equal(t, models.RoleUser, me.Role)
	assert.Equal(t, "Brass@Example.com", me.Email)
	assert.WithinDuration(t, time.Now(), me.JoinedAt, time.Minute)

	_, err = f.CreateUser(f.ctx, "brasswort", "other@example.com", "hash")
	assert.ErrorIs(t, err, database.ErrUsernameTaken)
	_, err = f.CreateUser(f.ctx, "someone", "brass@example.COM", "hash")
	assert.ErrorIs(t, err, database.ErrEmailTaken)

	creds, err := f.CredentialsByEmail(f.ctx, "BRASS@example.com")
	require.NoError(t, err)
	assert.Equal(t, "hash", creds.PasswordHash)
	assert.Equal(t, me, creds.Me)
	_, err = f.CredentialsByEmail(f.ctx, "nobody@example.com")
	assert.ErrorIs(t, err, database.ErrNotFound)

	found, err := f.UserByUsername(f.ctx, "BRASSWORT")
	require.NoError(t, err)
	assert.Equal(t, me.User, found)

	updated, err := f.UpdateSignature(f.ctx, me.ID, "60% brass by weight")
	require.NoError(t, err)
	assert.Equal(t, "60% brass by weight", updated.Signature)
	assert.Equal(t, me.Username, updated.Username)
	_, err = f.UpdateSignature(f.ctx, 999, "x")
	assert.ErrorIs(t, err, database.ErrNotFound)
}

func TestSessionsAndBans(t *testing.T) {
	f := newForum(t, 2)
	user, mod := f.users[0].ID, database.Audit{ModeratorID: f.users[1].ID, Reason: "spam"}
	token := func(s string) []byte { h := sha256.Sum256([]byte(s)); return h[:] }
	later := time.Now().Add(time.Hour)

	require.NoError(t, f.CreateSession(f.ctx, user, token("a"), later))
	require.NoError(t, f.CreateSession(f.ctx, user, token("expired"), time.Now().Add(-time.Second)))
	assert.Error(t, f.CreateSession(f.ctx, user, []byte("raw token"), later), "only SHA-256 digests are accepted")

	me, err := f.SessionUser(f.ctx, token("a"))
	require.NoError(t, err)
	assert.Equal(t, user, me.ID)
	for _, bad := range []string{"expired", "unknown"} {
		_, err = f.SessionUser(f.ctx, token(bad))
		assert.ErrorIs(t, err, database.ErrNotFound, bad)
	}
	n, err := f.DeleteExpiredSessions(f.ctx)
	require.NoError(t, err)
	assert.EqualValues(t, 1, n)

	require.NoError(t, f.SetBanned(f.ctx, user, true, mod))
	require.NoError(t, f.SetBanned(f.ctx, user, true, mod), "banning twice is fine")
	_, err = f.SessionUser(f.ctx, token("a"))
	assert.ErrorIs(t, err, database.ErrNotFound)
	assert.ErrorIs(t, f.CreateSession(f.ctx, user, token("b"), later), database.ErrNotFound)
	assert.True(t, f.user(0).Banned)

	require.NoError(t, f.SetBanned(f.ctx, user, false, mod))
	_, err = f.SessionUser(f.ctx, token("a"))
	assert.ErrorIs(t, err, database.ErrNotFound, "an unban must not revive old sessions")
	require.NoError(t, f.CreateSession(f.ctx, user, token("b"), later))
	require.NoError(t, f.DeleteSession(f.ctx, token("b")))
	require.NoError(t, f.DeleteSession(f.ctx, token("b")))

	entries := f.log()
	require.Len(t, entries, 2, "the repeated ban is not logged")
	assert.Equal(t, models.ActionUnban, entries[0].Action)
	assert.Equal(t, models.ActionBan, entries[1].Action)
	assert.Equal(t, "@user0", entries[1].Target)
	assert.Equal(t, "user1", entries[1].Moderator)
	assert.ErrorIs(t, f.SetBanned(f.ctx, 999, true, mod), database.ErrNotFound)
}

func TestThreadLifecycle(t *testing.T) {
	f := newForum(t, 3)
	th, err := f.CreateThread(f.ctx, f.users[0].ID, "keycaps", "Shine is *patina*", "# Hello\n\nSome **bold** [text](https://example.com)")
	require.NoError(t, err)
	assert.Equal(t, "Hello Some bold text", th.Excerpt)
	assert.Equal(t, models.CategoryRef{Slug: "keycaps", Name: "Keycaps"}, th.Category)
	assert.Equal(t, 1, th.PostCount)
	assert.Zero(t, th.ReplyCount)
	assert.Equal(t, "user0", th.LastPoster)
	assert.Equal(t, time.UTC, th.CreatedAt.Location())

	_, err = f.CreateThread(f.ctx, f.users[0].ID, "nope", "Title", "x")
	assert.ErrorIs(t, err, database.ErrNotFound)

	reply := f.reply(1, th.ID, "A reply")
	assert.Equal(t, 2, reply.PostNumber)
	assert.Equal(t, 1, reply.AuthorPostCount)
	assert.ErrorIs(t, f.DeleteThread(f.ctx, th.ID, nil), database.ErrHasReplies)

	audit := &database.Audit{ModeratorID: f.users[2].ID, Reason: "tidy"}
	th, err = f.UpdateThread(f.ctx, th.ID, database.ThreadPatch{Title: ptr("Shine"), Locked: ptr(true), Pinned: ptr(false)}, audit)
	require.NoError(t, err)
	assert.Equal(t, "Shine", th.Title)
	assert.True(t, th.Locked)
	_, err = f.CreatePost(f.ctx, f.users[1].ID, th.ID, "too late")
	assert.ErrorIs(t, err, database.ErrThreadLocked)

	_, err = f.SetReaction(f.ctx, f.users[2].ID, reply.ID, models.ReactionLike)
	require.NoError(t, err)
	assert.Equal(t, 1, f.user(1).Reputation)

	require.NoError(t, f.DeleteThread(f.ctx, th.ID, audit))
	actions := []models.ModerationAction{}
	for _, e := range f.log() {
		actions = append(actions, e.Action)
	}
	assert.Equal(t, []models.ModerationAction{models.ActionDeleteThread, models.ActionLock, models.ActionEditThread}, actions, "pinned did not change")

	for i := range 2 {
		u := f.user(i)
		assert.Zero(t, u.PostCount+u.ThreadCount+u.Reputation, u.Username)
	}
	// Nothing about a deleted thread is reachable.
	_, err = f.Thread(f.ctx, th.ID)
	assert.ErrorIs(t, err, database.ErrNotFound)
	_, err = f.Posts(f.ctx, th.ID, all)
	assert.ErrorIs(t, err, database.ErrNotFound)
	_, err = f.Post(f.ctx, reply.ID)
	assert.ErrorIs(t, err, database.ErrNotFound)
	_, err = f.UpdatePost(f.ctx, reply.ID, "x", nil)
	assert.ErrorIs(t, err, database.ErrNotFound)
	_, err = f.SetReaction(f.ctx, f.users[2].ID, reply.ID, models.ReactionLike)
	assert.ErrorIs(t, err, database.ErrNotFound)
	_, err = f.MyReactions(f.ctx, f.users[2].ID, th.ID)
	assert.ErrorIs(t, err, database.ErrNotFound)
	assert.ErrorIs(t, f.DeleteThread(f.ctx, th.ID, audit), database.ErrNotFound)
	hits, err := f.Search(f.ctx, "shine", "", all)
	require.NoError(t, err)
	assert.Empty(t, hits.Data)
}

func TestThreadLists(t *testing.T) {
	f := newForum(t, 2)
	a, b, c := f.thread(0, "First thread"), f.thread(1, "Second thread"), f.thread(0, "Third thread")
	other, err := f.CreateThread(f.ctx, f.users[0].ID, "keycaps", "Elsewhere", "x")
	require.NoError(t, err)
	f.reply(1, a.ID, "bump")
	_, err = f.SetReaction(f.ctx, f.users[0].ID, f.opening(b.ID).ID, models.ReactionThock)
	require.NoError(t, err)
	_, err = f.UpdateThread(f.ctx, c.ID, database.ThreadPatch{Pinned: ptr(true)}, nil)
	require.NoError(t, err)

	list := func(filter database.ThreadFilter) []int64 {
		t.Helper()
		page, err := f.Threads(f.ctx, filter, all)
		require.NoError(t, err)
		assert.Equal(t, len(page.Data), page.Total)
		ids := []int64{}
		for _, th := range page.Data {
			ids = append(ids, th.ID)
		}
		return ids
	}
	assert.Equal(t, []int64{a.ID, other.ID, c.ID, b.ID}, list(database.ThreadFilter{}), "pins do not matter without a category")
	assert.Equal(t, []int64{other.ID, c.ID, b.ID, a.ID}, list(database.ThreadFilter{Sort: database.SortNew}))
	assert.Equal(t, []int64{b.ID, other.ID, c.ID, a.ID}, list(database.ThreadFilter{Sort: database.SortTop}), "ties go to the newest id")
	assert.Equal(t, []int64{c.ID, a.ID, b.ID}, list(database.ThreadFilter{CategorySlug: "switches"}))
	assert.Equal(t, []int64{c.ID, b.ID, a.ID}, list(database.ThreadFilter{CategorySlug: "switches", Sort: database.SortNew}))
	assert.Equal(t, []int64{other.ID, c.ID, a.ID}, list(database.ThreadFilter{AuthorID: f.users[0].ID, Sort: database.SortNew}))
	assert.Equal(t, []int64{c.ID, a.ID}, list(database.ThreadFilter{AuthorID: f.users[0].ID, CategorySlug: "switches"}))

	_, err = f.Threads(f.ctx, database.ThreadFilter{CategorySlug: "nope"}, all)
	assert.ErrorIs(t, err, database.ErrNotFound)
	_, err = f.Threads(f.ctx, database.ThreadFilter{Sort: "1; DROP TABLE users"}, all)
	assert.Error(t, err)

	page, err := f.Threads(f.ctx, database.ThreadFilter{}, models.PageRequest{Page: 2, PerPage: 3})
	require.NoError(t, err)
	assert.Equal(t, 2, page.TotalPages)
	require.Len(t, page.Data, 1)
	assert.Equal(t, b.ID, page.Data[0].ID)
	page, err = f.Threads(f.ctx, database.ThreadFilter{}, models.PageRequest{Page: math.MaxInt, PerPage: 100})
	require.NoError(t, err)
	assert.Empty(t, page.Data)
	assert.NotNil(t, page.Data)

	cats, err := f.Categories(f.ctx)
	require.NoError(t, err)
	require.Len(t, cats, 2)
	assert.Equal(t, 3, cats[0].ThreadCount)
	assert.Equal(t, 4, cats[0].PostCount)
	require.NotNil(t, cats[0].LatestThread)
	assert.Equal(t, a.ID, cats[0].LatestThread.ID, "latest by activity, not the pinned one")
	assert.Equal(t, "user1", cats[0].LatestThread.LastPoster)
	require.NoError(t, f.DeleteThread(f.ctx, other.ID, nil))
	keycaps, err := f.Category(f.ctx, "keycaps")
	require.NoError(t, err)
	assert.Nil(t, keycaps.LatestThread)
	_, err = f.Category(f.ctx, "nope")
	assert.ErrorIs(t, err, database.ErrNotFound)

	stats, err := f.Stats(f.ctx)
	require.NoError(t, err)
	assert.Equal(t, models.Stats{Users: 2, Threads: 3, Posts: 4, NewestUser: ptr("user1")}, stats)
}

func TestAddViews(t *testing.T) {
	f := newForum(t, 1)
	a, b := f.thread(0, "First"), f.thread(0, "Second")
	require.NoError(t, f.AddViews(f.ctx, nil))
	require.NoError(t, f.AddViews(f.ctx, map[int64]int{a.ID: 3, b.ID: 1, 999: 5}))
	require.NoError(t, f.AddViews(f.ctx, map[int64]int{a.ID: 2}))
	a, err := f.Thread(f.ctx, a.ID)
	require.NoError(t, err)
	assert.Equal(t, 5, a.ViewCount)
}

func TestPostsAndTombstones(t *testing.T) {
	f := newForum(t, 3)
	th := f.thread(0, "Numbers")
	_, err := f.UpdateSignature(f.ctx, f.users[1].ID, "sig")
	require.NoError(t, err)
	var replies []models.Post
	for i := range 6 {
		replies = append(replies, f.reply(1+i%2, th.ID, fmt.Sprintf("reply %d", i+2)))
	}
	victim, last := replies[2], replies[5] // numbers 4 and 7
	assert.Equal(t, "sig", victim.AuthorSignature)
	_, err = f.SetReaction(f.ctx, f.users[0].ID, victim.ID, models.ReactionLove)
	require.NoError(t, err)

	audit := &database.Audit{ModeratorID: f.users[0].ID, Reason: "off topic"}
	require.NoError(t, f.DeletePost(f.ctx, victim.ID, audit))
	require.NoError(t, f.DeletePost(f.ctx, last.ID, nil))
	assert.ErrorIs(t, f.DeletePost(f.ctx, last.ID, nil), database.ErrNotFound)
	assert.ErrorIs(t, f.DeletePost(f.ctx, f.opening(th.ID).ID, nil), database.ErrOpeningPost)
	assert.Equal(t, "Post #4 in “Numbers”", f.log()[0].Target)

	page, err := f.Posts(f.ctx, th.ID, models.PageRequest{Page: 2, PerPage: 3})
	require.NoError(t, err)
	assert.Equal(t, 7, page.Total, "tombstones keep their number")
	assert.Equal(t, 3, page.TotalPages)
	require.Len(t, page.Data, 3)
	dead := page.Data[0]
	assert.Equal(t, 4, dead.PostNumber)
	assert.True(t, dead.Deleted)
	assert.Empty(t, dead.Content)
	assert.Empty(t, dead.AuthorSignature)
	assert.Zero(t, dead.Reactions)

	after, err := f.Thread(f.ctx, th.ID)
	require.NoError(t, err)
	assert.Equal(t, 4, after.ReplyCount)
	assert.Equal(t, 7, after.PostCount)
	assert.Zero(t, after.ReactionCount)
	assert.Equal(t, replies[4].CreatedAt, after.LastActivityAt, "activity falls back to the last visible post")
	assert.Equal(t, replies[4].Author.Username, after.LastPoster)
	assert.Equal(t, 8, f.reply(0, th.ID, "next").PostNumber, "a deleted number is not reused")

	for _, call := range []func() error{
		func() error { _, err := f.Post(f.ctx, victim.ID); return err },
		func() error { _, err := f.UpdatePost(f.ctx, victim.ID, "x", nil); return err },
		func() error {
			_, err := f.SetReaction(f.ctx, f.users[0].ID, victim.ID, models.ReactionLike)
			return err
		},
		func() error { _, err := f.ClearReaction(f.ctx, f.users[0].ID, victim.ID); return err },
		func() error { _, err := f.CreatePost(f.ctx, f.users[0].ID, 999, "x"); return err },
	} {
		assert.ErrorIs(t, call(), database.ErrNotFound)
	}
	page, err = f.Posts(f.ctx, th.ID, models.PageRequest{Page: math.MaxInt, PerPage: 100})
	require.NoError(t, err)
	assert.Empty(t, page.Data)
}

func TestUpdatePost(t *testing.T) {
	f := newForum(t, 2)
	th := f.thread(0, "Editable")
	op := f.opening(th.ID)

	same, err := f.UpdatePost(f.ctx, op.ID, op.Content, nil)
	require.NoError(t, err)
	assert.Nil(t, same.EditedAt)

	edited, err := f.UpdatePost(f.ctx, op.ID, "Now with > *more* words", &database.Audit{ModeratorID: f.users[1].ID, Reason: "typo"})
	require.NoError(t, err)
	assert.Equal(t, "Now with > *more* words", edited.Content)
	assert.NotNil(t, edited.EditedAt)
	th, err = f.Thread(f.ctx, th.ID)
	require.NoError(t, err)
	assert.Equal(t, "Now with > more words", th.Excerpt)
	require.Len(t, f.log(), 1)
	assert.Equal(t, models.ActionEditPost, f.log()[0].Action)
}

func TestReactions(t *testing.T) {
	f := newForum(t, 3)
	th := f.thread(0, "React")
	op := f.opening(th.ID)
	set := func(user int, kind models.ReactionType) models.ReactionCounts {
		t.Helper()
		c, err := f.SetReaction(f.ctx, f.users[user].ID, op.ID, kind)
		require.NoError(t, err)
		return c
	}
	assert.Equal(t, models.ReactionCounts{Like: 1}, set(1, models.ReactionLike))
	assert.Equal(t, models.ReactionCounts{Like: 1}, set(1, models.ReactionLike))
	assert.Equal(t, models.ReactionCounts{Like: 1, Thock: 1}, set(2, models.ReactionThock))
	assert.Equal(t, models.ReactionCounts{Love: 1, Thock: 1}, set(1, models.ReactionLove))
	assert.Equal(t, 2, f.user(0).Reputation)

	mine, err := f.MyReactions(f.ctx, f.users[1].ID, th.ID)
	require.NoError(t, err)
	assert.Equal(t, []models.MyReaction{{PostID: op.ID, Type: models.ReactionLove}}, mine)

	for range 2 {
		c, err := f.ClearReaction(f.ctx, f.users[1].ID, op.ID)
		require.NoError(t, err)
		assert.Equal(t, models.ReactionCounts{Thock: 1}, c)
	}
	mine, err = f.MyReactions(f.ctx, f.users[1].ID, th.ID)
	require.NoError(t, err)
	assert.NotNil(t, mine)
	assert.Empty(t, mine)
	_, err = f.SetReaction(f.ctx, f.users[1].ID, op.ID, "angry")
	assert.Error(t, err)
}

func TestSearch(t *testing.T) {
	f := newForum(t, 2)
	inTitle := f.thread(0, "Lubing guide")
	inBody, err := f.CreateThread(f.ctx, f.users[0].ID, "keycaps", "Unrelated title", "Nothing here")
	require.NoError(t, err)
	f.reply(1, inBody.ID, "I was lubing springs yesterday")
	best := f.reply(1, inBody.ID, "Lubing, lubing and **more lubing**")
	hidden := f.reply(1, inBody.ID, "lubing lubing lubing lubing lubing")
	require.NoError(t, f.DeletePost(f.ctx, hidden.ID, nil))

	page, err := f.Search(f.ctx, "lube", "", all)
	require.NoError(t, err)
	assert.Equal(t, 2, page.Total)
	require.Len(t, page.Data, 2, "one hit per thread")
	assert.Equal(t, inTitle.ID, page.Data[0].Thread.ID, "titles outrank bodies")
	assert.Equal(t, 1, page.Data[0].PostNumber)
	assert.NotEmpty(t, page.Data[0].Snippet)
	assert.Equal(t, inBody.ID, page.Data[1].Thread.ID)
	assert.Equal(t, best.PostNumber, page.Data[1].PostNumber)
	assert.Equal(t, []models.SnippetSegment{
		{Text: "Lubing", Match: true}, {Text: ", "}, {Text: "lubing", Match: true}, {Text: " and more "}, {Text: "lubing", Match: true},
	}, page.Data[1].Snippet)

	page, err = f.Search(f.ctx, `"lubing springs"`, "", all)
	require.NoError(t, err)
	require.Len(t, page.Data, 1, "a phrase needs adjacent words")
	assert.Equal(t, 2, page.Data[0].PostNumber)
	page, err = f.Search(f.ctx, `"springs lubing"`, "", all)
	require.NoError(t, err)
	assert.Empty(t, page.Data)

	page, err = f.Search(f.ctx, "lube", "keycaps", all)
	require.NoError(t, err)
	require.Len(t, page.Data, 1)
	assert.Equal(t, inBody.ID, page.Data[0].Thread.ID)

	page, err = f.Search(f.ctx, "lube", "", models.PageRequest{Page: 2, PerPage: 1})
	require.NoError(t, err)
	assert.Equal(t, 2, page.TotalPages)
	require.Len(t, page.Data, 1)
	assert.Equal(t, inBody.ID, page.Data[0].Thread.ID)

	page, err = f.Search(f.ctx, "lube", "", models.PageRequest{Page: math.MaxInt, PerPage: 100})
	require.NoError(t, err)
	assert.Equal(t, 2, page.Total, "the total survives a page past the end")
	assert.Empty(t, page.Data)

	_, err = f.Search(f.ctx, "lube", "nope", all)
	assert.ErrorIs(t, err, database.ErrNotFound)
	for _, q := range []string{"the", "...", `"`, `" OR -`, "'; DROP TABLE posts; --", "a & | ! ( b:*", "\x00", "nothingmatchesthis", "ключ"} {
		page, err := f.Search(f.ctx, q, "", all)
		require.NoError(t, err, "%q", q)
		assert.Empty(t, page.Data, "%q", q)
	}
}

func TestSearchSnippetsCannotBeForged(t *testing.T) {
	f := newForum(t, 1)
	th := f.thread(0, "Forgery")
	f.reply(0, th.ID, "\uE000fake\uE001 capstan \uE001 <b>tag</b> \uE000 StartSel=x")
	page, err := f.Search(f.ctx, "capstan", "", all)
	require.NoError(t, err)
	require.Len(t, page.Data, 1)
	var text strings.Builder
	for _, s := range page.Data[0].Snippet {
		assert.Equal(t, s.Text == "capstan", s.Match, "%q", s.Text)
		assert.NotContains(t, s.Text, "\uE000")
		assert.NotContains(t, s.Text, "\uE001")
		text.WriteString(s.Text)
	}
	assert.Contains(t, text.String(), "fake capstan")
}

// A term that matches more posts than the candidate cap must still return
// quickly, prefer recent posts, and page without repeating threads.
func TestSearchForVeryCommonTerm(t *testing.T) {
	f := newForum(t, 1)
	for range 3 {
		f.thread(0, "Quiet thread")
	}
	_, err := f.SQL().Exec(`
		INSERT INTO threads (category_id, author_id, title, created_at, last_activity_at, last_poster_id)
		SELECT 1, 1, 'Bulk thread ' || n, now(), now(), 1 FROM generate_series(1, 1500) n`)
	require.NoError(t, err)
	_, err = f.SQL().Exec(`
		INSERT INTO posts (thread_id, author_id, post_number, content, created_at)
		SELECT id, 1, 1, 'every post says switch', created_at FROM threads WHERE title LIKE 'Bulk%' ORDER BY id;
		`)
	require.NoError(t, err)
	_, err = f.SQL().Exec(`UPDATE users SET post_count = post_count + 1500, thread_count = thread_count + 1500 WHERE id = 1`)
	require.NoError(t, err)
	_, err = f.SQL().Exec(`UPDATE categories SET post_count = post_count + 1500, thread_count = thread_count + 1500 WHERE id = 1`)
	require.NoError(t, err)

	seen := map[int64]bool{}
	for n := 1; n <= 10; n++ {
		page, err := f.Search(f.ctx, "switch", "", models.PageRequest{Page: n, PerPage: 100})
		require.NoError(t, err)
		assert.Equal(t, 1000, page.Total, "capped")
		for _, h := range page.Data {
			assert.False(t, seen[h.Thread.ID])
			assert.Greater(t, h.Thread.ID, int64(500), "only the newest thousand are ranked")
			seen[h.Thread.ID] = true
		}
	}
	assert.Len(t, seen, 1000)
}

func TestContextIsRespected(t *testing.T) {
	f := newForum(t, 1)
	th := f.thread(0, "Cancelled")
	ctx, cancel := context.WithCancel(f.ctx)
	cancel()
	_, err := f.CreatePost(ctx, f.users[0].ID, th.ID, "never")
	assert.ErrorIs(t, err, context.Canceled)
	_, err = f.Search(ctx, "never", "", all)
	assert.ErrorIs(t, err, context.Canceled)

	// A writer blocked on another transaction's lock gives up when its context does.
	tx, err := f.SQL().Begin()
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	_, err = tx.Exec(`SELECT 1 FROM threads WHERE id = $1 FOR UPDATE`, th.ID)
	require.NoError(t, err)
	ctx, cancel = context.WithTimeout(f.ctx, 100*time.Millisecond)
	defer cancel()
	_, err = f.CreatePost(ctx, f.users[0].ID, th.ID, "never")
	assert.Error(t, err)
	require.NoError(t, tx.Rollback())
	assert.Equal(t, 2, f.reply(0, th.ID, "works again").PostNumber)
}

func TestInvariantCheckFindsDamage(t *testing.T) {
	f := newForum(t, 1)
	th := f.thread(0, "Damaged")
	_, err := f.SQL().Exec(`UPDATE threads SET last_post_number = 5, reply_count = 3 WHERE id = $1`, th.ID)
	require.NoError(t, err)
	assert.ErrorContains(t, f.CheckInvariants(f.ctx), "replies 3, want 0")
	_, err = f.SQL().Exec(`UPDATE threads SET last_post_number = 1, reply_count = 0 WHERE id = $1`, th.ID)
	require.NoError(t, err)
}
