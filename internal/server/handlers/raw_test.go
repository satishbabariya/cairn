package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/satishbabariya/cairn/internal/config"
	"github.com/satishbabariya/cairn/internal/git/fixture"
	"github.com/satishbabariya/cairn/internal/server/handlers"
	"github.com/satishbabariya/cairn/internal/server/middleware"
	"github.com/satishbabariya/cairn/internal/storage"
)

func newRawRouter(t *testing.T) http.Handler {
	t.Helper()
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "init", Files: []fixture.File{{Path: "README.md", Content: "raw bytes"}}},
	})
	mgr, _ := storage.NewManager(config.Config{
		ManualRepos: []config.ManualRepo{{Npub: "n", Name: "r", Path: bare}},
	})
	t.Cleanup(func() { _ = mgr.Close() })

	r := chi.NewRouter()
	r.Route("/{npub}/{repo}", func(sub chi.Router) {
		sub.Use(middleware.RepoLookup(mgr))
		sub.Get("/+raw/{ref}/*", handlers.Raw())
	})
	return r
}

func TestRaw_ServesBlobBytes(t *testing.T) {
	rr := httptest.NewRecorder()
	newRawRouter(t).ServeHTTP(rr, httptest.NewRequest("GET", "/n/r/+raw/HEAD/README.md", nil))
	if rr.Code != 200 {
		t.Fatalf("status: %d", rr.Code)
	}
	if rr.Body.String() != "raw bytes" {
		t.Fatalf("body: %q", rr.Body.String())
	}
	if got := rr.Header().Get("Content-Type"); got == "" {
		t.Fatal("missing content-type")
	}
}

func TestRaw_404OnTree(t *testing.T) {
	rr := httptest.NewRecorder()
	newRawRouter(t).ServeHTTP(rr, httptest.NewRequest("GET", "/n/r/+raw/HEAD/", nil))
	if rr.Code != 404 {
		t.Fatalf("status: want 404, got %d", rr.Code)
	}
}
