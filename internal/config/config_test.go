package config

import (
	"os"
	"testing"
)

func TestLoad_Defaults(t *testing.T) {
	os.Unsetenv("PORT")
	os.Unsetenv("DB_PATH")

	cfg := Load()

	if cfg.Port != "8080" {
		t.Errorf("expected default Port '8080', got %q", cfg.Port)
	}
	if cfg.DBPath != "db/forum.db" {
		t.Errorf("expected default DBPath 'db/forum.db', got %q", cfg.DBPath)
	}
}

func TestLoad_CustomEnv(t *testing.T) {
	os.Setenv("PORT", "9090")
	os.Setenv("DB_PATH", "custom/path.db")
	defer func() {
		os.Unsetenv("PORT")
		os.Unsetenv("DB_PATH")
	}()

	cfg := Load()

	if cfg.Port != "9090" {
		t.Errorf("expected Port '9090', got %q", cfg.Port)
	}
	if cfg.DBPath != "custom/path.db" {
		t.Errorf("expected DBPath 'custom/path.db', got %q", cfg.DBPath)
	}
}
