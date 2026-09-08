package config

import (
	"os"
	"testing"
	"time"
)

func TestLoad_Defaults(t *testing.T) {
	os.Unsetenv("PORT")
	os.Unsetenv("DB_PATH")
	os.Unsetenv("SESSION_DURATION")

	cfg := Load()

	if cfg.Port != "8080" {
		t.Errorf("expected default Port '8080', got %q", cfg.Port)
	}
	if cfg.DBPath != "db/forum.db" {
		t.Errorf("expected default DBPath 'db/forum.db', got %q", cfg.DBPath)
	}
	if cfg.SessionDuration != 24*time.Hour {
		t.Errorf("expected default SessionDuration 24h, got %v", cfg.SessionDuration)
	}
}

func TestLoad_CustomEnv(t *testing.T) {
	os.Setenv("PORT", "9090")
	os.Setenv("DB_PATH", "custom/path.db")
	os.Setenv("SESSION_DURATION", "48h")
	defer func() {
		os.Unsetenv("PORT")
		os.Unsetenv("DB_PATH")
		os.Unsetenv("SESSION_DURATION")
	}()

	cfg := Load()

	if cfg.Port != "9090" {
		t.Errorf("expected Port '9090', got %q", cfg.Port)
	}
	if cfg.DBPath != "custom/path.db" {
		t.Errorf("expected DBPath 'custom/path.db', got %q", cfg.DBPath)
	}
	if cfg.SessionDuration != 48*time.Hour {
		t.Errorf("expected SessionDuration 48h, got %v", cfg.SessionDuration)
	}
}
