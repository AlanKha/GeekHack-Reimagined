// Command dev runs the API with its own Postgres: no Docker and no setup. Data
// lives in .devdb and survives restarts; delete that directory to start over.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/config"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database/pgembed"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/redisx"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/seed"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/server"
)

const root = ".devdb"

func main() {
	bench := flag.Bool("bench", false, "use a separate database with 1,000,000 posts")
	flag.Parse()

	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))
	if err := run(*bench); err != nil {
		slog.Error("exiting", "error", err)
		os.Exit(1)
	}
}

func run(bench bool) (err error) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	name, fill := "demo", seed.Demo
	params := map[string]string{}
	if bench {
		name, fill = "bench", seed.Bench
		params = map[string]string{"shared_buffers": "512MB", "maintenance_work_mem": "512MB", "max_wal_size": "4GB"}
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte("*\n"), 0o644); err != nil {
		return err
	}
	slog.Info("starting Postgres (the first run downloads it)", "dir", filepath.Join(root, name))
	pg, err := pgembed.Start(pgembed.Options{Dir: filepath.Join(root, name), Params: params})
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, pg.Stop()) }()

	url := pg.URL("postgres")
	if err := os.Setenv("DATABASE_URL", url); err != nil {
		return err
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: cfg.LogLevel})))

	if err := database.Migrate(ctx, url); err != nil {
		return err
	}
	db, err := database.Open(ctx, url)
	if err != nil {
		return err
	}
	defer db.Close()

	switch err := fill(ctx, db); {
	case err == nil:
		slog.Info("seeded", "data", name)
	case !errors.Is(err, seed.ErrNotEmpty):
		return fmt.Errorf("seed: %w", err)
	}

	serverConfig := server.Config{ProxySecret: cfg.ProxySecret, MetricsToken: cfg.MetricsToken}
	if cfg.RedisURL != "" {
		client, err := redisx.Open(cfg.RedisURL)
		if err != nil {
			return fmt.Errorf("REDIS_URL: %w", err)
		}
		defer client.Close()
		serverConfig.Redis = client
	}
	slog.Info("API ready", "url", fmt.Sprintf("http://localhost:%d", cfg.Port), "database", url,
		"login", "demo@example.com or mod@example.com", "password", seed.Password)
	return server.New(db, serverConfig).Run(ctx, fmt.Sprintf(":%d", cfg.Port))
}
