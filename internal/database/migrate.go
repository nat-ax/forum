package database

import (
	"database/sql"
	_ "embed"
	"fmt"
)

//go:embed migrations/001_create_categories.sql
var migration1 string

// Migrate runs all pending database migrations.
func Migrate(db *sql.DB) error {
	migrations := []string{
		migration1, // Version 1: Create Categories
	}

	var currentVersion int
	if err := db.QueryRow("PRAGMA user_version;").Scan(&currentVersion); err != nil {
		return fmt.Errorf("failed to read user_version: %w", err)
	}

	for i, query := range migrations {
		version := i + 1
		if version > currentVersion {
			if _, err := db.Exec(query); err != nil {
				return fmt.Errorf("migration %d failed: %w", version, err)
			}
			if _, err := db.Exec(fmt.Sprintf("PRAGMA user_version = %d;", version)); err != nil {
				return fmt.Errorf("failed to update user_version to %d: %w", version, err)
			}
		}
	}

	return nil
}
