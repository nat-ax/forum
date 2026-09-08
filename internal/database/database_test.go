package database

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConnect_AutoCreatesDirectory(t *testing.T) {
	tempDir := filepath.Join(os.TempDir(), "forum_test_db_dir")
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "subfolder", "test.db")

	db, err := Connect(dbPath)
	if err != nil {
		t.Fatalf("expected successful connection with directory creation, got: %v", err)
	}
	defer db.Close()

	if _, err := os.Stat(filepath.Dir(dbPath)); os.IsNotExist(err) {
		t.Errorf("expected directory '%s' to be created, but it does not exist", filepath.Dir(dbPath))
	}
}

func TestConnect_EmptyPath(t *testing.T) {
	_, err := Connect("")
	if err == nil {
		t.Error("expected error for empty database path, got nil")
	}
}
