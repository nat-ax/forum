package database

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"strconv"
	"strings"
)

//go:embed migrations
var migrationsFS embed.FS

// Migrate runs all pending database migrations.
// Run the migrations in order and use transactions
// when running the migrations. 
func Migrate(db *sql.DB) error {

	tx, err := db.BeginTx(context.Background(), nil)
	if err != nil {
		return err
	}

	defer tx.Rollback()

	var currentVersion int

	if err := tx.QueryRow("PRAGMA user_version;").Scan(&currentVersion); err != nil {
		return fmt.Errorf("failed to read user_version: %w", err)
	}

	entries, err := fs.ReadDir(migrationsFS, "migrations")
	if err != nil {
		return fmt.Errorf("failed to read migrations: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()

		if !strings.HasSuffix(name, ".sql") {
			continue
		}

		id := strings.SplitN(name, "_", 2)[0]

		version, err := strconv.Atoi(id)
		if err != nil {
			return fmt.Errorf("invalid migration name %q, %w", name, err)
		}

		if version <= currentVersion {
			continue
		}

		if version != currentVersion+1 {
			return fmt.Errorf(
				"migration %d is out of order, expexted migration %d",
				version,
				currentVersion+1,
			)
		}

		query, err := migrationsFS.ReadFile("migrations/" + name)
		if err != nil {
			return fmt.Errorf("error reading migration file %q, %w", name, err)
		}

		if _, err := tx.Exec(string(query)); err != nil {
			return fmt.Errorf("error executing migration file %q, %w", name, err)
		}

		if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", version)); err != nil {
			return fmt.Errorf("error updating user_version to %d: %w", version, err)
		}
		currentVersion = version
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit migrations: %w", err)
	}

	return nil
}
