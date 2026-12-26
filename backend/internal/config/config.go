// Package config reads and validates the process environment.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/url"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port         int
	DatabaseURL  string
	RedisURL     string // optional: empty means in-memory cache and rate limits
	ProxySecret  string // optional: empty means X-Client-IP is never trusted
	MetricsToken string // optional: empty means /metrics is open
	LogLevel     slog.Level
}

// Load reads the environment, filling gaps from an optional .env file, and
// reports every problem at once.
func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("read .env: %w", err)
	}

	cfg := Config{
		Port:         8080,
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		RedisURL:     os.Getenv("REDIS_URL"),
		ProxySecret:  os.Getenv("PROXY_SECRET"),
		MetricsToken: os.Getenv("METRICS_TOKEN"),
	}
	var errs []error

	if v := os.Getenv("PORT"); v != "" {
		port, err := strconv.Atoi(v)
		if err != nil || port < 1 || port > 65535 {
			errs = append(errs, fmt.Errorf("PORT must be a number from 1 to 65535, got %q", v))
		}
		cfg.Port = port
	}
	if v := os.Getenv("LOG_LEVEL"); v != "" {
		if err := cfg.LogLevel.UnmarshalText([]byte(v)); err != nil {
			errs = append(errs, fmt.Errorf("LOG_LEVEL must be debug, info, warn or error, got %q", v))
		}
	}
	if cfg.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required, for example postgres://user:pass@localhost:5432/geekhack"))
	} else {
		errs = append(errs, checkURL("DATABASE_URL", cfg.DatabaseURL, "postgres", "postgresql"))
	}
	if cfg.RedisURL != "" {
		errs = append(errs, checkURL("REDIS_URL", cfg.RedisURL, "redis", "rediss"))
	}
	return cfg, errors.Join(errs...)
}

// checkURL never echoes the value, which usually contains a password.
func checkURL(name, value string, schemes ...string) error {
	if u, err := url.Parse(value); err == nil && u.Host != "" {
		for _, s := range schemes {
			if u.Scheme == s {
				return nil
			}
		}
	}
	return fmt.Errorf("%s must be a valid %s:// URL", name, schemes[0])
}
