package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/satishbabariya/cairn/internal/config"
	"github.com/satishbabariya/cairn/internal/git/fixture"
	"github.com/satishbabariya/cairn/internal/server/handlers"
	"github.com/satishbabariya/cairn/internal/server/middleware"
	"github.com/satishbabariya/cairn/internal/storage"
)

func newLogRouter(t *testing.T) http.Handler {
	t.Helper()
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "one", Files: []fixture.File{{Path: "a", Content: "1"}}},
		{Message: "two", Files: []fixture.File{{Path: "a", Content: "2"}}},
		{Message: "three", Files: []fixture.File{{Path: "a", Content: "3"}}},
	})
	mgr, _ := storage.NewManager(config.Config{
		ManualRepos: []config.ManualRepo{{Npub: "n", Name: "r", Path: bare}},
	})
	t.Cleanup(func() { _ = mgr.Close() })
	r := chi.NewRouter()
	r.Route("/{npub}/{repo}", func(sub chi.Router) {
		sub.Use(middleware.RepoLookup(mgr))
		sub.Get("/+log/{ref}", handlers.Log("personal"))
	})
	return r
}

func TestLog_RendersAllCommits(t *testing.T) {
	rr := httptest.NewRecorder()
	newLogRouter(t).ServeHTTP(rr, httptest.NewRequest("GET", "/n/r/+log/HEAD", nil))
	if rr.Code != 200 {
		t.Fatalf("status: %d", rr.Code)
	}
	body := rr.Body.String()
	for _, want := range []string{"one", "two", "three"} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q", want)
		}
	}
}

func TestLog_PaginatesWithCursor(t *testing.T) {
	rr := httptest.NewRecorder()
	newLogRouter(t).ServeHTTP(rr, httptest.NewRequest("GET", "/n/r/+log/HEAD?n=2", nil))
	if rr.Code != 200 {
		t.Fatalf("status: %d", rr.Code)
	}
	body := rr.Body.String()
	if !strings.Contains(body, "older →") {
		t.Fatalf("expected paginator on first page: %s", body)
	}
}
