// Package config loads and validates cairn's TOML configuration file.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/BurntSushi/toml"
)

// Config is the cairn runtime configuration.
//
// Fields are kept additive across plans. Plan 01 only populates the scalars
// and Telemetry; later plans add Git, Nostr, Gateway, Personal, Repo, Auth,
// Render, Overrides sub-blocks.
type Config struct {
	Mode        string `toml:"mode"`
	Listen      string `toml:"listen"`
	DataDir     string `toml:"data_dir"`
	ExternalURL string `toml:"external_url"`

	Telemetry   Telemetry    `toml:"telemetry"`
	ManualRepos []ManualRepo `toml:"manual_repos"`
}

// ManualRepo points cairn at a bare git clone on local disk, addressed by
// the (npub, name) pair used in URLs. Plan 02 reads only manual_repos; later
// plans add repos discovered via Nostr.
type ManualRepo struct {
	Npub string `toml:"npub"`
	Name string `toml:"name"`
	Path string `toml:"path"`
}

type Telemetry struct {
	LogLevel  string `toml:"log_level"`
	LogFormat string `toml:"log_format"`
}

func defaults() Config {
	return Config{
		Mode:    "personal",
		Listen:  ":8080",
		DataDir: "./data",
		Telemetry: Telemetry{
			LogLevel:  "info",
			LogFormat: "json",
		},
	}
}

// Load reads the TOML config at path. A missing file is not an error; defaults
// are returned. CAIRN_* environment variables overlay the file. An unreadable
// or invalid file is an error.
func Load(path string) (Config, error) {
	cfg := defaults()
	body, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			return cfg, fmt.Errorf("read config %q: %w", path, err)
		}
	} else {
		if _, err := toml.Decode(string(body), &cfg); err != nil {
			return cfg, fmt.Errorf("parse config %q: %w", path, err)
		}
	}
	cfg = envOverlay(cfg)
	return cfg, validate(cfg)
}

// envOverlay overlays CAIRN_* environment variables on top of cfg, returning
// the merged config. Only a small allowlist is exposed.
func envOverlay(cfg Config) Config {
	get := func(key string, dst *string) {
		if v, ok := os.LookupEnv(key); ok && v != "" {
			*dst = v
		}
	}
	get("CAIRN_MODE", &cfg.Mode)
	get("CAIRN_LISTEN", &cfg.Listen)
	get("CAIRN_DATA_DIR", &cfg.DataDir)
	get("CAIRN_EXTERNAL_URL", &cfg.ExternalURL)
	get("CAIRN_LOG_LEVEL", &cfg.Telemetry.LogLevel)
	get("CAIRN_LOG_FORMAT", &cfg.Telemetry.LogFormat)
	return cfg
}

// Flags is the set of CLI overrides accepted by cmd/cairn.
type Flags struct {
	Mode    *string
	Listen  *string
	DataDir *string
	Debug   *bool
}

// ApplyFlags layers CLI flags on top of cfg. Nil pointers are no-ops.
func ApplyFlags(cfg Config, f Flags) Config {
	if f.Mode != nil {
		cfg.Mode = *f.Mode
	}
	if f.Listen != nil {
		cfg.Listen = *f.Listen
	}
	if f.DataDir != nil {
		cfg.DataDir = *f.DataDir
	}
	if f.Debug != nil && *f.Debug {
		cfg.Telemetry.LogLevel = "debug"
	}
	return cfg
}

func validate(c Config) error {
	switch c.Mode {
	case "personal", "gateway", "repo":
	default:
		return fmt.Errorf("config: mode %q must be one of personal|gateway|repo", c.Mode)
	}
	switch c.Telemetry.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("config: telemetry.log_level %q must be debug|info|warn|error", c.Telemetry.LogLevel)
	}
	switch c.Telemetry.LogFormat {
	case "text", "json":
	default:
		return fmt.Errorf("config: telemetry.log_format %q must be text|json", c.Telemetry.LogFormat)
	}
	for i, r := range c.ManualRepos {
		if r.Npub == "" || r.Name == "" || r.Path == "" {
			return fmt.Errorf("config: manual_repos[%d] requires npub, name, and path (got %+v)", i, r)
		}
	}
	return nil
}
