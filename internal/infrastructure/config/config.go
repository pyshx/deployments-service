// Package config loads runtime settings from the environment. A .env file is
// read first for local convenience, but real environment variables always win.
package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config is everything the service needs to start.
type Config struct {
	HTTPAddr  string // address the HTTP server binds to, e.g. ":8080"
	DBPath    string // path to the SQLite file
	JWTSecret string // HS256 signing secret for API tokens
	LogLevel  string // "debug", "info", "warn", or "error"
}

// Load builds a Config from the environment. It reads a .env file if present
// (ignored when absent, since production sets real env vars), and fails when the
// JWT secret is missing so we never start up silently unauthenticated.
func Load() (Config, error) {
	// Best-effort: a missing .env is normal, only a malformed one matters.
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		// godotenv returns a generic error for a missing file too, so we don't
		// treat load failure as fatal; real config still comes from the env.
		_ = err
	}

	cfg := Config{
		HTTPAddr:  getenv("HTTP_ADDR", ":8080"),
		DBPath:    getenv("DB_PATH", "data/deployments.db"),
		JWTSecret: os.Getenv("JWT_SECRET"),
		LogLevel:  getenv("LOG_LEVEL", "info"),
	}

	if cfg.JWTSecret == "" {
		return Config{}, fmt.Errorf("JWT_SECRET is required; set it in .env or the environment")
	}

	return cfg, nil
}

// getenv returns the value of key, or fallback when it's unset or empty.
func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
