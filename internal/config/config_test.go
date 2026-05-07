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

func TestLoad_EnvOverlay(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cairn.toml")
	if err := os.WriteFile(path, []byte(`mode = "personal"`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CAIRN_MODE", "gateway")
	t.Setenv("CAIRN_LISTEN", ":7000")
	t.Setenv("CAIRN_DATA_DIR", "/srv/cairn")
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Mode != "gateway" {
		t.Errorf("env CAIRN_MODE not applied: got %q", cfg.Mode)
	}
	if cfg.Listen != ":7000" {
		t.Errorf("env CAIRN_LISTEN not applied: got %q", cfg.Listen)
	}
	if cfg.DataDir != "/srv/cairn" {
		t.Errorf("env CAIRN_DATA_DIR not applied: got %q", cfg.DataDir)
	}
}

func TestApplyFlags_OverridesEnvAndFile(t *testing.T) {
	cfg := config.Config{Mode: "personal", Listen: ":8080", DataDir: "./data",
		Telemetry: config.Telemetry{LogLevel: "info", LogFormat: "json"}}
	flags := config.Flags{
		Mode:    strPtr("repo"),
		Listen:  strPtr(":9001"),
		DataDir: strPtr("/tmp/cairn-test"),
	}
	got := config.ApplyFlags(cfg, flags)
	if got.Mode != "repo" || got.Listen != ":9001" || got.DataDir != "/tmp/cairn-test" {
		t.Fatalf("flags not applied: %+v", got)
	}
}

func strPtr(s string) *string { return &s }

func TestLoad_ManualRepos(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cairn.toml")
	body := `
mode = "personal"

[[manual_repos]]
npub = "npub1abc"
name = "alpha"
path = "/srv/cairn/alpha.git"

[[manual_repos]]
npub = "npub1abc"
name = "beta"
path = "/srv/cairn/beta.git"
`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := len(cfg.ManualRepos); got != 2 {
		t.Fatalf("manual_repos len: want 2, got %d", got)
	}
	if cfg.ManualRepos[0].Name != "alpha" || cfg.ManualRepos[0].Path != "/srv/cairn/alpha.git" {
		t.Fatalf("manual_repos[0] mismatch: %+v", cfg.ManualRepos[0])
	}
	if cfg.ManualRepos[1].Npub != "npub1abc" || cfg.ManualRepos[1].Name != "beta" {
		t.Fatalf("manual_repos[1] mismatch: %+v", cfg.ManualRepos[1])
	}
}

func TestLoad_RejectsManualRepo_MissingFields(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cairn.toml")
	body := `
mode = "personal"

[[manual_repos]]
npub = "npub1abc"
name = "alpha"
# path missing
`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := config.Load(path); err == nil {
		t.Fatal("Load: want error for missing path, got nil")
	}
}
