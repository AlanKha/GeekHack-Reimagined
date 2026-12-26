// Command api serves the forum API against DATABASE_URL.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/config"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/redisx"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/server"
)

func main() {
	if err := run(); err != nil {
		slog.Error("exiting", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel})))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Safe with several replicas: migrations run under an advisory lock.
	if err := database.Migrate(ctx, cfg.DatabaseURL); err != nil {
		return err
	}
	store, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer store.Close()

	serverConfig := server.Config{ProxySecret: cfg.ProxySecret, MetricsToken: cfg.MetricsToken}
	if cfg.RedisURL != "" {
		client, err := redisx.Open(cfg.RedisURL)
		if err != nil {
			return fmt.Errorf("REDIS_URL: %w", err)
		}
		defer client.Close()
		serverConfig.Redis = client
	}
	return server.New(store, serverConfig).Run(ctx, fmt.Sprintf(":%d", cfg.Port))
}
