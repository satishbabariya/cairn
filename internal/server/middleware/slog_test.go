package middleware_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/satishbabariya/cairn/internal/server/middleware"
)

func TestSlog_LogsOneLinePerRequest(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))

	handler := middleware.RequestID(middleware.Slog(log)(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) },
	)))

	req := httptest.NewRequest("GET", "/foo", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 1 {
		t.Fatalf("want 1 log line, got %d: %q", len(lines), buf.String())
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &got); err != nil {
		t.Fatalf("not JSON: %v", err)
	}
	if got["msg"] != "request" {
		t.Errorf("msg: want request, got %v", got["msg"])
	}
	if got["method"] != "GET" || got["path"] != "/foo" {
		t.Errorf("method/path missing: %+v", got)
	}
	if got["status"].(float64) != 204 {
		t.Errorf("status: want 204, got %v", got["status"])
	}
	if _, ok := got["request_id"].(string); !ok {
		t.Errorf("request_id absent: %+v", got)
	}
}
