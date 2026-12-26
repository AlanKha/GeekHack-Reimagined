// Command seed fills DATABASE_URL with demo or benchmark data.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/config"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/seed"
)

func main() {
	reset := flag.Bool("reset", false, "DELETE all existing data first")
	scale := flag.String("scale", "demo", "demo (a few hundred hand-written posts) or bench (1,000,000 posts)")
	flag.Parse()

	if err := run(*reset, *scale); err != nil {
		fmt.Fprintln(os.Stderr, "seed:", err)
		os.Exit(1)
	}
}

func run(reset bool, scale string) error {
	fill, ok := map[string]func(context.Context, *database.DB) error{"demo": seed.Demo, "bench": seed.Bench}[scale]
	if !ok {
		return fmt.Errorf("unknown -scale %q, want demo or bench", scale)
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := database.Migrate(ctx, cfg.DatabaseURL); err != nil {
		return err
	}
	db, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	if reset {
		if err := seed.Reset(ctx, db); err != nil {
			return fmt.Errorf("reset: %w", err)
		}
	}
	start := time.Now()
	if err := fill(ctx, db); errors.Is(err, seed.ErrNotEmpty) {
		return errors.New("the database already has users; pass -reset to DELETE everything in it and seed again")
	} else if err != nil {
		return err
	}
	stats, err := db.Stats(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("seeded %d users, %d threads and %d visible posts in %s\n", stats.Users, stats.Threads, stats.Posts, time.Since(start).Round(time.Millisecond))
	return nil
}
