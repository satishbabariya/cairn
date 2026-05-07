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

func TestRefs_RendersBranchesAndTags(t *testing.T) {
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "init", Files: []fixture.File{{Path: "a", Content: "1"}}, Tag: "v1.0"},
	})
	mgr, _ := storage.NewManager(config.Config{
		ManualRepos: []config.ManualRepo{{Npub: "n", Name: "r", Path: bare}},
	})
	t.Cleanup(func() { _ = mgr.Close() })
	r := chi.NewRouter()
	r.Route("/{npub}/{repo}", func(sub chi.Router) {
		sub.Use(middleware.RepoLookup(mgr))
		sub.Get("/+refs", handlers.Refs("personal"))
	})

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, httptest.NewRequest("GET", "/n/r/+refs", nil))
	if rr.Code != 200 {
		t.Fatalf("status: %d", rr.Code)
	}
	body := rr.Body.String()
	if !strings.Contains(body, "v1.0") {
		t.Errorf("missing tag")
	}
	if !strings.Contains(body, "Branches") || !strings.Contains(body, "Tags") {
		t.Errorf("missing headings")
	}
}
