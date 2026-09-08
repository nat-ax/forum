package config

import (
	"os"
	"time"
)

type Config struct {
	Port            string
	DBPath          string
	SessionDuration time.Duration
}

// Load loads configuration from environment variables.
//
// Default values:
// - PORT: 8080
// - DB_PATH: db/forum.db
// - SESSION_DURATION: 24h
func Load() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "db/forum.db"
	}

	sessionDuration := 24 * time.Hour
	if d := os.Getenv("SESSION_DURATION"); d != "" {
		if parsed, err := time.ParseDuration(d); err == nil {
			sessionDuration = parsed
		}
	}

	return &Config{
		Port:            port,
		DBPath:          dbPath,
		SessionDuration: sessionDuration,
	}
}
