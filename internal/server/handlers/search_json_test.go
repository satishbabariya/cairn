package handlers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/satishbabariya/cairn/internal/config"
	"github.com/satishbabariya/cairn/internal/git/fixture"
	"github.com/satishbabariya/cairn/internal/search"
	"github.com/satishbabariya/cairn/internal/server/handlers"
	"github.com/satishbabariya/cairn/internal/server/middleware"
	"github.com/satishbabariya/cairn/internal/storage"
)

func newSearchJSONRouter(t *testing.T) http.Handler {
	t.Helper()
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "init", Files: []fixture.File{
			{Path: "main.go", Content: "func Greet() string { return \"hello\" }\n"},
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
		sub.Get("/+search.json", handlers.SearchJSON(svc))
	})
	return r
}

func TestSearchJSON_ReturnsResults(t *testing.T) {
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/n/alpha/+search.json?q=hello&ref=HEAD", nil)
	req = req.WithContext(context.Background())
	newSearchJSONRouter(t).ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("status: %d (body=%s)", rr.Code, rr.Body.String())
	}
	if got := rr.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("content-type: %s", got)
	}
	var resp struct {
		Results []struct {
			Path string `json:"path"`
			Line int    `json:"line"`
		} `json:"results"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Results) == 0 {
		t.Fatalf("no results in JSON: %s", rr.Body.String())
	}
}

func TestSearchJSON_EmptyQuery_ReturnsEmptyArray(t *testing.T) {
	rr := httptest.NewRecorder()
	newSearchJSONRouter(t).ServeHTTP(rr, httptest.NewRequest("GET", "/n/alpha/+search.json", nil))
	if rr.Code != 200 {
		t.Fatalf("status: %d", rr.Code)
	}
	if !json.Valid(rr.Body.Bytes()) {
		t.Fatalf("invalid JSON: %s", rr.Body.String())
	}
}
