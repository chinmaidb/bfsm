package config

import "testing"

func TestLogSQLitePathDefaultsByEnvironment(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("SUPER_ADMIN_USERNAME", "admin")
	t.Setenv("SUPER_ADMIN_PASSWORD", "a-production-password")
	t.Setenv("LOG_SQLITE_PATH", "")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LogSQLitePath != "./data/logs.sqlite" {
		t.Fatalf("expected production SQLite log path default, got %q", cfg.LogSQLitePath)
	}

	t.Setenv("LOG_SQLITE_PATH", "./var/app-logs.sqlite")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LogSQLitePath != "./var/app-logs.sqlite" {
		t.Fatalf("expected configured production SQLite path, got %q", cfg.LogSQLitePath)
	}

	t.Setenv("APP_ENV", "development")
	t.Setenv("LOG_SQLITE_PATH", "")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LogSQLitePath != "" {
		t.Fatalf("expected SQLite logging to be disabled by default in development, got %q", cfg.LogSQLitePath)
	}

	t.Setenv("LOG_SQLITE_PATH", "./tmp/dev-logs.sqlite")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LogSQLitePath != "" {
		t.Fatalf("expected custom SQLite path to be ignored outside production, got %q", cfg.LogSQLitePath)
	}
}
