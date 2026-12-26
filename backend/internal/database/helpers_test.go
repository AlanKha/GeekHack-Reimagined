package database_test

import (
	"context"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/tests"
)

// forum is a store with some users and two categories. Every test that uses it
// also verifies the counters at the end.
type forum struct {
	*database.DB
	t     testing.TB
	ctx   context.Context
	users []models.Me
}

func newForum(t testing.TB, users int) *forum {
	t.Helper()
	f := &forum{DB: tests.NewStore(t), t: t, ctx: context.Background()}
	_, err := f.SQL().Exec(`INSERT INTO categories (slug, name, position) VALUES ('switches', 'Switches', 1), ('keycaps', 'Keycaps', 2)`)
	require.NoError(t, err)
	for i := range users {
		u, err := f.CreateUser(f.ctx, fmt.Sprintf("user%d", i), fmt.Sprintf("user%d@example.com", i), "hash")
		require.NoError(t, err)
		f.users = append(f.users, u)
	}
	t.Cleanup(func() { require.NoError(t, f.CheckInvariants(f.ctx)) })
	return f
}

func (f *forum) thread(author int, title string) models.Thread {
	f.t.Helper()
	th, err := f.CreateThread(f.ctx, f.users[author].ID, "switches", title, "Opening post of "+title)
	require.NoError(f.t, err)
	return th
}

func (f *forum) reply(author int, threadID int64, content string) models.Post {
	f.t.Helper()
	p, err := f.CreatePost(f.ctx, f.users[author].ID, threadID, content)
	require.NoError(f.t, err)
	return p
}

func (f *forum) opening(threadID int64) models.Post {
	f.t.Helper()
	page, err := f.Posts(f.ctx, threadID, models.PageRequest{Page: 1, PerPage: 1})
	require.NoError(f.t, err)
	require.Len(f.t, page.Data, 1)
	return page.Data[0]
}

func (f *forum) user(i int) models.User {
	f.t.Helper()
	u, err := f.UserByUsername(f.ctx, f.users[i].Username)
	require.NoError(f.t, err)
	return u
}

func (f *forum) log() []models.ModerationEntry {
	f.t.Helper()
	page, err := f.ModerationLog(f.ctx, all)
	require.NoError(f.t, err)
	return page.Data
}

var all = models.PageRequest{Page: 1, PerPage: 100}

func ptr[T any](v T) *T { return &v }

func anyOf[T any](rng *rand.Rand, s []T) T { return s[rng.IntN(len(s))] }
