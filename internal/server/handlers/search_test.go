package handlers_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/satishbabariya/cairn/internal/config"
	"github.com/satishbabariya/cairn/internal/git/fixture"
	"github.com/satishbabariya/cairn/internal/search"
	"github.com/satishbabariya/cairn/internal/server/handlers"
	"github.com/satishbabariya/cairn/internal/server/middleware"
	"github.com/satishbabariya/cairn/internal/storage"
)

func newSearchRouter(t *testing.T) http.Handler {
	t.Helper()
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "init", Files: []fixture.File{
			{Path: "main.go", Content: "package main\nfunc Greet() string { return \"hello\" }\n"},
		}},
	})
	mgr, _ := storage.NewManager(config.Config{
		ManualRepos: []config.ManualRepo{{Npub: "n", Name: "alpha", Path: bare}},
	})
	t.Cleanup(func() { _ = mgr.Close() })

	wm, _ := search.NewManager(filepath.Join(t.TempDir(), "wt"), 4)
	t.Cleanup(func() { _ = wm.Close() })
	svc := search.NewService(wm, search.NewRunner())

	r := chi.NewRouter()
	r.Route("/{npub}/{repo}", func(sub chi.Router) {
		sub.Use(middleware.RepoLookup(mgr))
		sub.Get("/+search", handlers.Search("personal", svc))
	})
	return r
}

func TestSearch_RendersResults(t *testing.T) {
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/n/alpha/+search?q=hello&ref=HEAD", nil)
	req = req.WithContext(context.Background())
	newSearchRouter(t).ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("status: %d (body=%s)", rr.Code, rr.Body.String())
	}
	body := rr.Body.String()
	if !strings.Contains(body, "main.go") {
		t.Errorf("results missing main.go: %s", body)
	}
	if !strings.Contains(body, "matches.") {
		t.Errorf("count summary missing: %s", body)
	}
}

func TestSearch_EmptyQuery_ShowsForm(t *testing.T) {
	rr := httptest.NewRecorder()
	newSearchRouter(t).ServeHTTP(rr, httptest.NewRequest("GET", "/n/alpha/+search", nil))
	if rr.Code != 200 {
		t.Fatalf("status: %d", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), `class="search-form"`) {
		t.Fatalf("form missing: %s", rr.Body.String())
	}
}
