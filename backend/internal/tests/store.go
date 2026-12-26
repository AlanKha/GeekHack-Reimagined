// Package tests provides isolated Postgres databases to the other packages' tests.
package tests

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database/pgembed"
)

// NewStore returns an empty, migrated database that only this test uses. It is
// dropped when the test ends.
//
// Each test binary shares one server, either TEST_DATABASE_URL or an embedded
// Postgres started on first use. The migrations run once per server, into a
// template database that is then copied for every test.
func NewStore(t testing.TB) *database.DB {
	t.Helper()
	srv, err := sharedServer()
	if err != nil {
		t.Fatalf("test database: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	name := "geekhack_test_" + strings.ToLower(rand.Text())
	if _, err := srv.admin.ExecContext(ctx, fmt.Sprintf("CREATE DATABASE %s TEMPLATE %s", name, srv.template)); err != nil {
		t.Fatalf("create test database: %v", err)
	}
	t.Cleanup(func() {
		if _, err := srv.admin.Exec("DROP DATABASE " + name + " WITH (FORCE)"); err != nil {
			t.Errorf("drop test database: %v", err)
		}
	})
	db, err := database.Open(ctx, srv.url(name))
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// URL returns the connection string of a store made by NewStore.
func URL(t testing.TB, db *database.DB) string {
	t.Helper()
	srv, err := sharedServer()
	if err != nil {
		t.Fatalf("test database: %v", err)
	}
	var name string
	if err := db.SQL().QueryRow("SELECT current_database()").Scan(&name); err != nil {
		t.Fatalf("test database name: %v", err)
	}
	return srv.url(name)
}

type server struct {
	admin    *sql.DB
	url      func(database string) string
	template string
}

// sharedServer needs no matching stop: pgembed ends Postgres with the process.
var sharedServer = sync.OnceValues(func() (*server, error) {
	s := &server{}
	adminDatabase := "postgres"
	if raw := os.Getenv("TEST_DATABASE_URL"); raw != "" {
		base, err := url.Parse(raw)
		if err != nil {
			return nil, fmt.Errorf("parse TEST_DATABASE_URL: %w", err)
		}
		adminDatabase = strings.TrimPrefix(base.Path, "/")
		s.url = func(database string) string {
			u := *base
			u.Path = "/" + database
			return u.String()
		}
	} else {
		dir, err := os.MkdirTemp("", "geekhack-pg-")
		if err != nil {
			return nil, err
		}
		pg, err := pgembed.Start(pgembed.Options{Dir: dir, Ephemeral: true})
		if err != nil {
			return nil, err
		}
		s.url = pg.URL
	}
	admin, err := sql.Open("pgx", s.url(adminDatabase))
	if err != nil {
		return nil, err
	}
	s.admin = admin
	return s, s.prepareTemplate()
})

// prepareTemplate migrates the template once per server and schema version.
// Test binaries run in parallel, so an advisory lock picks the one that does it.
func (s *server) prepareTemplate() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	hash := sha256.New()
	if err := database.WriteMigrations(hash); err != nil {
		return err
	}
	s.template = "geekhack_template_" + hex.EncodeToString(hash.Sum(nil))[:12]

	conn, err := s.admin.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	const lockKey = 7061996
	if _, err := conn.ExecContext(ctx, "SELECT pg_advisory_lock($1)", lockKey); err != nil {
		return err
	}
	defer func() { _, _ = conn.ExecContext(context.Background(), "SELECT pg_advisory_unlock($1)", lockKey) }()

	// datistemplate is set last, so it also means "finished".
	var ready bool
	err = conn.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1 AND datistemplate)", s.template).Scan(&ready)
	if err != nil || ready {
		return err
	}
	for _, stmt := range []string{"DROP DATABASE IF EXISTS " + s.template, "CREATE DATABASE " + s.template} {
		if _, err := conn.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	if err := database.Migrate(ctx, s.url(s.template)); err != nil {
		return err
	}
	_, err = conn.ExecContext(ctx, "ALTER DATABASE "+s.template+" IS_TEMPLATE true")
	return err
}
