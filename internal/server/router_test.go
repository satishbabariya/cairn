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

	"github.com/satishbabariya/cairn/internal/codeintel"
	"github.com/satishbabariya/cairn/internal/config"
	"github.com/satishbabariya/cairn/internal/git/fixture"
	"github.com/satishbabariya/cairn/internal/index"
	"github.com/satishbabariya/cairn/internal/render/markdown"
	"github.com/satishbabariya/cairn/internal/search"
	"github.com/satishbabariya/cairn/internal/server"
	"github.com/satishbabariya/cairn/internal/storage"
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
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "init", Files: []fixture.File{{Path: "README.md", Content: "hello"}}},
	})
	cfg := config.Config{
		Mode: "personal",
		ManualRepos: []config.ManualRepo{
			{Npub: "n", Name: "r", Path: bare},
		},
	}
	mgr, err := storage.NewManager(cfg)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	t.Cleanup(func() { _ = mgr.Close() })

	db := newDB(t)
	ci := codeintel.NewService(codeintel.NewCache(db))
	mdr := markdown.NewRenderer()

	wm, err := search.NewManager(filepath.Join(t.TempDir(), "wt"), 4)
	if err != nil {
		t.Fatalf("search.NewManager: %v", err)
	}
	t.Cleanup(func() { _ = wm.Close() })
	ssvc := search.NewService(wm, search.NewRunner())

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	h, err := server.New(cfg, db, mgr, ci, mdr, ssvc, log)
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
		{"/n/r", 200, "README.md"},
		{"/n/r/+refs", 200, "Branches"},
		{"/n/r/+log/HEAD", 200, "init"},
		{"/n/r/+/HEAD/README.md", 200, "hello"},
		{"/n/r/+raw/HEAD/README.md", 200, "hello"},
		{"/no/such/repo", 404, ""},
		{"/n/r/+/bogus/", 404, ""},
		{"/n/r/+search", 200, "search-form"},
	}
	h := newServer(t)
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			rr := httptest.NewRecorder()
			h.ServeHTTP(rr, httptest.NewRequest("GET", tc.path, nil))
			if rr.Code != tc.wantCode {
				t.Fatalf("status: want %d, got %d (body=%s)", tc.wantCode, rr.Code, rr.Body.String())
			}
			if tc.wantInBody != "" && !strings.Contains(rr.Body.String(), tc.wantInBody) {
				t.Fatalf("body missing %q: %s", tc.wantInBody, rr.Body.String())
			}
		})
	}
}
