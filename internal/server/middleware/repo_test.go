package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/satishbabariya/cairn/internal/config"
	"github.com/satishbabariya/cairn/internal/git/fixture"
	"github.com/satishbabariya/cairn/internal/server/middleware"
	"github.com/satishbabariya/cairn/internal/storage"
)

func newRouterWithRepoLookup(t *testing.T, m *storage.Manager) http.Handler {
	t.Helper()
	r := chi.NewRouter()
	r.Route("/{npub}/{repo}", func(sub chi.Router) {
		sub.Use(middleware.RepoLookup(m))
		sub.Get("/", func(w http.ResponseWriter, r *http.Request) {
			fac := middleware.FacadeFrom(r.Context())
			if fac == nil {
				http.Error(w, "no facade", 500)
				return
			}
			w.Write([]byte("ok"))
		})
	})
	return r
}

func TestRepoLookup_AttachesFacade(t *testing.T) {
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "init", Files: []fixture.File{{Path: "a", Content: "1"}}},
	})
	mgr, _ := storage.NewManager(config.Config{
		ManualRepos: []config.ManualRepo{{Npub: "n", Name: "r", Path: bare}},
	})
	defer mgr.Close()

	rr := httptest.NewRecorder()
	newRouterWithRepoLookup(t, mgr).ServeHTTP(rr, httptest.NewRequest("GET", "/n/r", nil))
	if rr.Code != 200 {
		t.Fatalf("status: want 200, got %d", rr.Code)
	}
	if rr.Body.String() != "ok" {
		t.Fatalf("body: want ok, got %q", rr.Body.String())
	}
}

func TestRepoLookup_404OnUnknownRepo(t *testing.T) {
	mgr, _ := storage.NewManager(config.Config{})
	defer mgr.Close()
	rr := httptest.NewRecorder()
	newRouterWithRepoLookup(t, mgr).ServeHTTP(rr, httptest.NewRequest("GET", "/x/y", nil))
	if rr.Code != 404 {
		t.Fatalf("status: want 404, got %d", rr.Code)
	}
}
