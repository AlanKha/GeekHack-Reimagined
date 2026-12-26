package database_test

import (
	"context"
	"io/fs"
	"os"
	"sync"
	"testing"

	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/tests"
)

// Every migration can be rolled back and applied again.
func TestMigrationsAreReversible(t *testing.T) {
	ctx := context.Background()
	db := tests.NewStore(t)
	files, err := fs.Sub(os.DirFS("."), "migrations")
	require.NoError(t, err)
	p, err := goose.NewProvider(goose.DialectPostgres, db.SQL(), files)
	require.NoError(t, err)
	_, err = p.DownTo(ctx, 0)
	require.NoError(t, err)
	var tables int
	require.NoError(t, db.SQL().QueryRow(`SELECT count(*) FROM pg_tables WHERE schemaname = 'public' AND tablename <> 'goose_db_version'`).Scan(&tables))
	assert.Zero(t, tables)

	// Replicas that start together may all try to migrate.
	url := tests.URL(t, db)
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() { assert.NoError(t, database.Migrate(ctx, url)) })
	}
	wg.Wait()
	require.NoError(t, db.CheckInvariants(ctx))
}
