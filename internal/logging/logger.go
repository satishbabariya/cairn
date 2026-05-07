// Package logging constructs the application's slog.Logger from config.
package logging

import (
	"io"
	"log/slog"

	"github.com/satishbabariya/cairn/internal/config"
)

// New returns a slog.Logger writing to w, formatted and leveled per t.
func New(w io.Writer, t config.Telemetry) *slog.Logger {
	level := parseLevel(t.LogLevel)
	opts := &slog.HandlerOptions{Level: level}

	var h slog.Handler
	switch t.LogFormat {
	case "text":
		h = slog.NewTextHandler(w, opts)
	default:
		h = slog.NewJSONHandler(w, opts)
	}
	return slog.New(h)
}

func parseLevel(s string) slog.Level {
	switch s {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
