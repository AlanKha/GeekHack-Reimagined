package seed_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/seed"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/tests"
)

func TestDemo(t *testing.T) {
	ctx := context.Background()
	db := tests.NewStore(t)
	require.NoError(t, seed.Demo(ctx, db))
	require.NoError(t, db.CheckInvariants(ctx))

	stats, err := db.Stats(ctx)
	require.NoError(t, err)
	assert.Equal(t, 27, stats.Users)
	assert.InDelta(t, 40, stats.Threads, 5)
	assert.InDelta(t, 350, stats.Posts, 50)

	for email, role := range map[string]models.Role{"demo@example.com": models.RoleUser, "mod@example.com": models.RoleModerator} {
		c, err := db.CredentialsByEmail(ctx, email)
		require.NoError(t, err)
		assert.Equal(t, role, c.Me.Role)
		assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(c.PasswordHash), []byte(seed.Password)))
	}

	t.Run("new rows continue after the seeded ids", func(t *testing.T) {
		me, err := db.CreateUser(ctx, "newcomer", "newcomer@example.com", "hash")
		require.NoError(t, err)
		_, err = db.CreateThread(ctx, me.ID, "switches", "Hello from a new account", "First post.")
		require.NoError(t, err)
		require.NoError(t, db.CheckInvariants(ctx))
	})
	t.Run("refuses to mix with existing data", func(t *testing.T) {
		assert.ErrorIs(t, seed.Demo(ctx, db), seed.ErrNotEmpty)
	})
	t.Run("reset starts over", func(t *testing.T) {
		require.NoError(t, seed.Reset(ctx, db))
		require.NoError(t, seed.Demo(ctx, db))
		again, err := db.Stats(ctx)
		require.NoError(t, err)
		assert.Equal(t, stats, again)
	})
}

func TestDemoPostsAreUnique(t *testing.T) {
	ctx := context.Background()
	db := tests.NewStore(t)
	require.NoError(t, seed.Demo(ctx, db))
	var repeated int
	require.NoError(t, db.SQL().QueryRowContext(ctx,
		`SELECT count(*) FROM (SELECT 1 FROM posts GROUP BY content HAVING count(*) > 1) d`).Scan(&repeated))
	assert.Zero(t, repeated)
}

func TestBenchCounters(t *testing.T) {
	ctx := context.Background()
	db := tests.NewStore(t)
	require.NoError(t, seed.SmallBench(ctx, db))
	require.NoError(t, db.CheckInvariants(ctx))

	var posts, largest int
	require.NoError(t, db.SQL().QueryRowContext(ctx, `SELECT count(*) FROM posts`).Scan(&posts))
	require.NoError(t, db.SQL().QueryRowContext(ctx, `SELECT max(last_post_number) FROM threads`).Scan(&largest))
	assert.Equal(t, 5000, posts)
	assert.Equal(t, 1000, largest)

	page, err := db.Search(ctx, "switch", "", models.PageRequest{Page: 1, PerPage: 20})
	require.NoError(t, err, "the search index must be back after loading")
	assert.NotEmpty(t, page.Data)
	var definition string
	require.NoError(t, db.SQL().QueryRowContext(ctx, `SELECT indexdef FROM pg_indexes WHERE indexname = 'posts_content_tsv_idx'`).Scan(&definition))
	assert.Contains(t, definition, "gin")
}
