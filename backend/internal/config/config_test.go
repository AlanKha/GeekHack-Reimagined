package config

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const dbURL = "postgres://u:hunter2@localhost:5432/geekhack"

// setEnv isolates a test from the real environment and any real .env file.
func setEnv(t *testing.T, env map[string]string) {
	t.Helper()
	t.Chdir(t.TempDir())
	for _, k := range []string{"PORT", "DATABASE_URL", "REDIS_URL", "PROXY_SECRET", "METRICS_TOKEN", "LOG_LEVEL"} {
		t.Setenv(k, "") // registers the restore
		require.NoError(t, os.Unsetenv(k))
	}
	for k, v := range env {
		t.Setenv(k, v)
	}
}

func TestLoadDefaults(t *testing.T) {
	setEnv(t, map[string]string{"DATABASE_URL": dbURL})
	cfg, err := Load()
	require.NoError(t, err, "a missing .env file must not be an error")
	assert.Equal(t, Config{Port: 8080, DatabaseURL: dbURL, LogLevel: slog.LevelInfo}, cfg)
}

func TestLoadReadsDotEnvWithoutOverridingEnvironment(t *testing.T) {
	setEnv(t, map[string]string{"PORT": "9001"})
	require.NoError(t, os.WriteFile(filepath.Join(".", ".env"), []byte("PORT=9002\nLOG_LEVEL=debug\nDATABASE_URL="+dbURL), 0o600))
	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, 9001, cfg.Port)
	assert.Equal(t, slog.LevelDebug, cfg.LogLevel)
}

func TestLoadReportsEveryProblem(t *testing.T) {
	setEnv(t, map[string]string{"PORT": "http", "LOG_LEVEL": "loud", "REDIS_URL": "localhost:6379"})
	_, err := Load()
	for _, name := range []string{"PORT", "LOG_LEVEL", "DATABASE_URL is required", "REDIS_URL"} {
		assert.ErrorContains(t, err, name)
	}
}

func TestLoadDoesNotLeakPasswords(t *testing.T) {
	setEnv(t, map[string]string{"DATABASE_URL": "mysql://u:hunter2@localhost/x"})
	_, err := Load()
	require.ErrorContains(t, err, "DATABASE_URL")
	assert.NotContains(t, err.Error(), "hunter2")
}
