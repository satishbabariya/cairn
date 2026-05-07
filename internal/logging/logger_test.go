package logging_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/satishbabariya/cairn/internal/config"
	"github.com/satishbabariya/cairn/internal/logging"
)

func TestNew_JSONFormat_EmitsValidJSON(t *testing.T) {
	var buf bytes.Buffer
	log := logging.New(&buf, config.Telemetry{LogLevel: "info", LogFormat: "json"})
	log.Info("hello", "key", "value")

	line := strings.TrimSpace(buf.String())
	var got map[string]any
	if err := json.Unmarshal([]byte(line), &got); err != nil {
		t.Fatalf("expected JSON, got %q (err %v)", line, err)
	}
	if got["msg"] != "hello" || got["key"] != "value" {
		t.Fatalf("unexpected log fields: %+v", got)
	}
}

func TestNew_TextFormat_HumanReadable(t *testing.T) {
	var buf bytes.Buffer
	log := logging.New(&buf, config.Telemetry{LogLevel: "info", LogFormat: "text"})
	log.Info("hello", "key", "value")
	if !strings.Contains(buf.String(), "hello") || !strings.Contains(buf.String(), "key=value") {
		t.Fatalf("text format missing fields: %q", buf.String())
	}
}

func TestNew_RespectsLevel(t *testing.T) {
	var buf bytes.Buffer
	log := logging.New(&buf, config.Telemetry{LogLevel: "warn", LogFormat: "json"})
	log.Info("ignored")
	log.Warn("kept")
	if strings.Contains(buf.String(), "ignored") {
		t.Fatal("info-level entry leaked at warn level")
	}
	if !strings.Contains(buf.String(), "kept") {
		t.Fatal("warn-level entry was suppressed")
	}
}
