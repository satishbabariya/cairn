package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/go-git/go-git/v5"

	"github.com/satishbabariya/cairn/internal/config"
	"github.com/satishbabariya/cairn/internal/git/fixture"
	"github.com/satishbabariya/cairn/internal/server/handlers"
	"github.com/satishbabariya/cairn/internal/server/middleware"
	"github.com/satishbabariya/cairn/internal/storage"
)

func newShowRouter(t *testing.T) (http.Handler, string) {
	t.Helper()
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "subj\n\nbody text", Files: []fixture.File{{Path: "f", Content: "x\n"}}},
	})
	r, _ := git.PlainOpen(bare)
	head, _ := r.Head()
	mgr, _ := storage.NewManager(config.Config{
		ManualRepos: []config.ManualRepo{{Npub: "n", Name: "r", Path: bare}},
	})
	t.Cleanup(func() { _ = mgr.Close() })
	rt := chi.NewRouter()
	rt.Route("/{npub}/{repo}", func(sub chi.Router) {
		sub.Use(middleware.RepoLookup(mgr))
		sub.Get("/+show/{oid}", handlers.Show("personal"))
	})
	return rt, head.Hash().String()
}

func TestShow_RendersCommit(t *testing.T) {
	h, oid := newShowRouter(t)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest("GET", "/n/r/+show/"+oid, nil))
	if rr.Code != 200 {
		t.Fatalf("status: %d", rr.Code)
	}
	body := rr.Body.String()
	for _, want := range []string{"subj", "body text", "f"} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q", want)
		}
	}
}

func TestShow_404OnUnknownOID(t *testing.T) {
	h, _ := newShowRouter(t)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest("GET", "/n/r/+show/0000000000000000000000000000000000000000", nil))
	if rr.Code != 404 {
		t.Fatalf("status: want 404, got %d", rr.Code)
	}
}
