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

	Telemetry Telemetry `toml:"telemetry"`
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
// are returned. An unreadable or invalid file is an error.
func Load(path string) (Config, error) {
	cfg := defaults()
	body, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return cfg, validate(cfg)
		}
		return cfg, fmt.Errorf("read config %q: %w", path, err)
	}
	if _, err := toml.Decode(string(body), &cfg); err != nil {
		return cfg, fmt.Errorf("parse config %q: %w", path, err)
	}
	return cfg, validate(cfg)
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
	return nil
}
