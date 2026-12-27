package config

import (
	"log/slog"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Setenv("POSTIER_DATABASE_URL", "")
	if _, err := Load(); err == nil {
		t.Fatal("an empty database URL is accepted")
	}

	t.Setenv("POSTIER_DATABASE_URL", "postgres://localhost/postier")
	t.Setenv("POSTIER_LOG_LEVEL", "debug")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LogLevel != slog.LevelDebug || cfg.ListenAddress != ":8080" || !cfg.AutoMigrate {
		t.Fatalf("unexpected configuration: %+v", cfg)
	}
}
