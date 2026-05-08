package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/satishbabariya/cairn/internal/config"
	"github.com/satishbabariya/cairn/internal/git/fixture"
	"github.com/satishbabariya/cairn/internal/render/markdown"
	"github.com/satishbabariya/cairn/internal/server/handlers"
	"github.com/satishbabariya/cairn/internal/server/middleware"
	"github.com/satishbabariya/cairn/internal/storage"
)

func newRepoRouter(t *testing.T, mode string) (http.Handler, *storage.Manager) {
	t.Helper()
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "first", Files: []fixture.File{
			{Path: "README.md", Content: "# alpha\n\nThe alpha project."},
			{Path: "src/main.go", Content: "package main"},
		}},
		{Message: "second", Files: []fixture.File{
			{Path: "src/main.go", Content: "package main // updated"},
		}},
	})
	mgr, _ := storage.NewManager(config.Config{
		ManualRepos: []config.ManualRepo{{Npub: "n", Name: "alpha", Path: bare}},
	})
	t.Cleanup(func() { _ = mgr.Close() })

	r := chi.NewRouter()
	r.Route("/{npub}/{repo}", func(sub chi.Router) {
		sub.Use(middleware.RepoLookup(mgr))
		sub.Get("/", handlers.RepoIndex(mode, markdown.NewRenderer()))
	})
	return r, mgr
}

func TestRepoIndex_RendersHeadCommitAndTree(t *testing.T) {
	h, _ := newRepoRouter(t, "personal")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest("GET", "/n/alpha", nil))
	if rr.Code != 200 {
		t.Fatalf("status: %d", rr.Code)
	}
	body := rr.Body.String()
	for _, want := range []string{"alpha", "second", "README.md", "src"} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q: %s", want, body)
		}
	}
}
