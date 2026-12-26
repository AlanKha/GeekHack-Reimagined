package database

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// Pool limits. Transactions here take a few milliseconds, so a small pool is
// faster than a large one: beyond a few connections per core Postgres only
// gains contention. Several API replicas still fit in max_connections = 100.
const (
	maxOpenConns    = 25
	connMaxIdleTime = 5 * time.Minute
	connMaxLifetime = 30 * time.Minute
)

// Server-side limits that apply when the caller's context has no deadline, or
// when the process dies while it holds locks.
var sessionParams = map[string]string{
	"application_name":                    "geekhack",
	"timezone":                            "UTC",
	"statement_timeout":                   "10s",
	"lock_timeout":                        "5s",
	"idle_in_transaction_session_timeout": "15s",
	"jit":                                 "off", // compiling costs more than these short queries
	"random_page_cost":                    "1.1", // the default of 4 describes spinning disks
}

// DB implements Store on Postgres.
type DB struct {
	gorm *gorm.DB
	sql  *sql.DB
}

var _ Store = (*DB)(nil)

// Open connects and verifies the connection. It does not migrate.
func Open(ctx context.Context, url string) (*DB, error) {
	cfg, err := pgx.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}
	for k, v := range sessionParams {
		if _, set := cfg.RuntimeParams[k]; !set {
			cfg.RuntimeParams[k] = v
		}
	}
	pool := stdlib.OpenDB(*cfg, stdlib.OptionAfterConnect(scanTimesAsUTC))
	pool.SetMaxOpenConns(maxOpenConns)
	pool.SetMaxIdleConns(maxOpenConns)
	pool.SetConnMaxIdleTime(connMaxIdleTime)
	pool.SetConnMaxLifetime(connMaxLifetime)

	if err := pool.PingContext(ctx); err != nil {
		_ = pool.Close()
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	g, err := gorm.Open(postgres.New(postgres.Config{Conn: pool}), &gorm.Config{
		Logger:                 logger.Discard, // errors are returned, and the API logs them with the request
		SkipDefaultTransaction: true,           // multi-statement writes open their own
	})
	if err != nil {
		_ = pool.Close()
		return nil, fmt.Errorf("open gorm: %w", err)
	}
	return &DB{gorm: g, sql: pool}, nil
}

func scanTimesAsUTC(_ context.Context, conn *pgx.Conn) error {
	conn.TypeMap().RegisterType(&pgtype.Type{
		Name: "timestamptz", OID: pgtype.TimestamptzOID,
		Codec: &pgtype.TimestamptzCodec{ScanLocation: time.UTC},
	})
	return nil
}

// Migrate applies pending migrations. A Postgres advisory lock makes it safe
// for several replicas to call it at the same time.
func Migrate(ctx context.Context, url string) (err error) {
	// A separate connection, because migrations may outlast statement_timeout.
	pool, err := sql.Open("pgx", url)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer func() { err = errors.Join(err, pool.Close()) }()

	files, err := fs.Sub(migrationFiles, "migrations")
	if err != nil {
		return err
	}
	locker, err := lock.NewPostgresSessionLocker(lock.WithLockTimeout(1, 300)) // retry every second for 5 minutes
	if err != nil {
		return err
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, pool, files, goose.WithSessionLocker(locker))
	if err != nil {
		return fmt.Errorf("load migrations: %w", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	return nil
}

// SQL exposes the pool for seeding and for checks that go beyond Store.
func (db *DB) SQL() *sql.DB { return db.sql }

func (db *DB) Ping(ctx context.Context) error { return db.sql.PingContext(ctx) }

func (db *DB) Close() error { return db.sql.Close() }

// tx runs fn in a READ COMMITTED transaction. Each statement therefore sees
// everything committed before it started, which is what the lock-then-read
// pattern in the write methods relies on.
func (db *DB) tx(ctx context.Context, fn func(tx *gorm.DB) error) error {
	return mapError(db.gorm.WithContext(ctx).Transaction(fn))
}

// mapError turns driver errors into the package's sentinel errors.
func mapError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch {
		case pg.ConstraintName == "users_username_lower_key":
			return ErrUsernameTaken
		case pg.ConstraintName == "users_email_lower_key":
			return ErrEmailTaken
		case pg.Code == "23503": // foreign_key_violation: a referenced row does not exist
			return ErrNotFound
		}
	}
	return err
}

// WriteMigrations writes every migration to w in order. Tests hash it to tell
// whether a cached template database is current.
func WriteMigrations(w io.Writer) error {
	return fs.WalkDir(migrationFiles, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := migrationFiles.ReadFile(path)
		if err != nil {
			return err
		}
		_, err = w.Write(b)
		return err
	})
}
