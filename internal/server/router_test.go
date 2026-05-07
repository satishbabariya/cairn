package server_test

import (
	"context"
	"database/sql"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/satishbabariya/cairn/internal/config"
	"github.com/satishbabariya/cairn/internal/index"
	"github.com/satishbabariya/cairn/internal/server"
)

func newDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := index.OpenDB(filepath.Join(t.TempDir(), "cairn.db"))
	if err != nil {
		t.Fatalf("OpenDB: %v", err)
	}
	if err := index.Migrate(context.Background(), db); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func newServer(t *testing.T) http.Handler {
	t.Helper()
	cfg := config.Config{Mode: "personal"}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	h, err := server.New(cfg, newDB(t), log)
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	return h
}

func TestRouter_Routes(t *testing.T) {
	cases := []struct {
		path       string
		wantCode   int
		wantInBody string
	}{
		{"/+health/live", 200, "ok"},
		{"/+health/ready", 200, "ready"},
		{"/+metrics", 200, "cairn_requests_total"},
		{"/", 200, "cairn"},
		{"/npub1abc/myrepo", 200, "npub1abc"},
		{"/+/no/such/path", 404, ""},
	}
	h := newServer(t)
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			rr := httptest.NewRecorder()
			h.ServeHTTP(rr, httptest.NewRequest("GET", tc.path, nil))
			if rr.Code != tc.wantCode {
				t.Fatalf("status: want %d, got %d", tc.wantCode, rr.Code)
			}
			if tc.wantInBody != "" && !strings.Contains(rr.Body.String(), tc.wantInBody) {
				t.Fatalf("body missing %q: %s", tc.wantInBody, rr.Body.String())
			}
		})
	}
}
