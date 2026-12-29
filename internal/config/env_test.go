package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("ENV", "")
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("LOG_FORMAT", "")

	got := Load()
	if got.Env != "dev" {
		t.Fatalf("Env = %q, want dev", got.Env)
	}
	if got.LogLevel != "info" {
		t.Fatalf("LogLevel = %q, want info", got.LogLevel)
	}
	if got.LogFormat != "text" {
		t.Fatalf("LogFormat = %q, want text", got.LogFormat)
	}
}

func TestLoadProductionJSONLogs(t *testing.T) {
	t.Setenv("ENV", "production")
	t.Setenv("LOG_FORMAT", "")

	got := Load()
	if got.LogFormat != "json" {
		t.Fatalf("LogFormat = %q, want json", got.LogFormat)
	}
}
