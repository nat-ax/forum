package config

import (
	"os"
)

type Config struct {
	Port   string
	DBPath string
}

// Load loads configuration from environment variables.
//
// Default values:
// - PORT: 8080
// - DB_PATH: db/forum.db
func Load() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "db/forum.db"
	}

	return &Config{
		Port:   port,
		DBPath: dbPath,
	}
}
