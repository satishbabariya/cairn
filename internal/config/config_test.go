package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/satishbabariya/cairn/internal/config"
)

func TestLoad_Defaults_WhenFileMissing(t *testing.T) {
	dir := t.TempDir()
	cfg, err := config.Load(filepath.Join(dir, "nope.toml"))
	if err != nil {
		t.Fatalf("Load on missing file: want nil err, got %v", err)
	}
	if cfg.Mode != "personal" {
		t.Fatalf("default mode: want personal, got %q", cfg.Mode)
	}
	if cfg.Listen != ":8080" {
		t.Fatalf("default listen: want :8080, got %q", cfg.Listen)
	}
	if cfg.Telemetry.LogLevel != "info" {
		t.Fatalf("default log level: want info, got %q", cfg.Telemetry.LogLevel)
	}
	if cfg.Telemetry.LogFormat != "json" {
		t.Fatalf("default log format: want json, got %q", cfg.Telemetry.LogFormat)
	}
}

func TestLoad_ParsesTOML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cairn.toml")
	body := `
mode = "gateway"
listen = ":9090"
data_dir = "/var/lib/cairn"
external_url = "https://cairn.example.org"

[telemetry]
log_level = "debug"
log_format = "text"
`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Mode != "gateway" {
		t.Fatalf("mode: want gateway, got %q", cfg.Mode)
	}
	if cfg.Listen != ":9090" {
		t.Fatalf("listen: want :9090, got %q", cfg.Listen)
	}
	if cfg.DataDir != "/var/lib/cairn" {
		t.Fatalf("data_dir: want /var/lib/cairn, got %q", cfg.DataDir)
	}
	if cfg.ExternalURL != "https://cairn.example.org" {
		t.Fatalf("external_url mismatch: %q", cfg.ExternalURL)
	}
	if cfg.Telemetry.LogLevel != "debug" {
		t.Fatalf("log_level: want debug, got %q", cfg.Telemetry.LogLevel)
	}
	if cfg.Telemetry.LogFormat != "text" {
		t.Fatalf("log_format: want text, got %q", cfg.Telemetry.LogFormat)
	}
}

func TestLoad_RejectsUnknownMode(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cairn.toml")
	if err := os.WriteFile(path, []byte(`mode = "bogus"`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := config.Load(path)
	if err == nil {
		t.Fatal("Load: want error for unknown mode, got nil")
	}
}
