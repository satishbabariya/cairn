package handlers_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/satishbabariya/cairn/internal/codeintel"
	"github.com/satishbabariya/cairn/internal/config"
	"github.com/satishbabariya/cairn/internal/git/fixture"
	"github.com/satishbabariya/cairn/internal/index"
	"github.com/satishbabariya/cairn/internal/render/markdown"
	"github.com/satishbabariya/cairn/internal/server/handlers"
	"github.com/satishbabariya/cairn/internal/server/middleware"
	"github.com/satishbabariya/cairn/internal/storage"
)

func newPathRouter(t *testing.T) http.Handler {
	t.Helper()
	bare := fixture.BareRepo(t, []fixture.Commit{
		{Message: "init", Files: []fixture.File{
			{Path: "README.md", Content: "hello"},
			{Path: "src/main.go", Content: "package main\nfunc main(){}\n"},
		}},
	})
	mgr, _ := storage.NewManager(config.Config{
		ManualRepos: []config.ManualRepo{{Npub: "n", Name: "alpha", Path: bare}},
	})
	t.Cleanup(func() { _ = mgr.Close() })

	db, err := index.OpenDB(filepath.Join(t.TempDir(), "cairn.db"))
	if err != nil {
		t.Fatalf("OpenDB: %v", err)
	}
	if err := index.Migrate(context.Background(), db); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ci := codeintel.NewService(codeintel.NewCache(db))

	r := chi.NewRouter()
	r.Route("/{npub}/{repo}", func(sub chi.Router) {
		sub.Use(middleware.RepoLookup(mgr))
		sub.Get("/+/{ref}/*", handlers.Path("personal", ci, markdown.NewRenderer()))
	})
	return r
}

func TestPath_RendersTree(t *testing.T) {
	rr := httptest.NewRecorder()
	newPathRouter(t).ServeHTTP(rr, httptest.NewRequest("GET", "/n/alpha/+/HEAD/src/", nil))
	if rr.Code != 200 {
		t.Fatalf("status: %d (body=%s)", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "main.go") {
		t.Fatalf("tree missing main.go: %s", rr.Body.String())
	}
}

func TestPath_RendersBlob(t *testing.T) {
	rr := httptest.NewRecorder()
	newPathRouter(t).ServeHTTP(rr, httptest.NewRequest("GET", "/n/alpha/+/HEAD/src/main.go", nil))
	if rr.Code != 200 {
		t.Fatalf("status: %d", rr.Code)
	}
	body := rr.Body.String()
	// Highlights wrap "package" in a span; the source identifier "main" is
	// rendered as plain text after the keyword span.
	if !strings.Contains(body, `>package</span>`) || !strings.Contains(body, "main") {
		t.Fatalf("blob content missing: %s", body)
	}
}

func TestPath_BlobHasHighlightSpans(t *testing.T) {
	rr := httptest.NewRecorder()
	newPathRouter(t).ServeHTTP(rr, httptest.NewRequest("GET", "/n/alpha/+/HEAD/src/main.go", nil))
	if rr.Code != 200 {
		t.Fatalf("status: %d", rr.Code)
	}
	body := rr.Body.String()
	if !strings.Contains(body, `class="hl-keyword"`) {
		t.Fatalf("blob lacks highlight spans:\n%s", body)
	}
}

func TestPath_404OnUnknownRef(t *testing.T) {
	rr := httptest.NewRecorder()
	newPathRouter(t).ServeHTTP(rr, httptest.NewRequest("GET", "/n/alpha/+/bogus/", nil))
	if rr.Code != 404 {
		t.Fatalf("status: want 404, got %d", rr.Code)
	}
}

func TestPath_404OnUnknownPath(t *testing.T) {
	rr := httptest.NewRecorder()
	newPathRouter(t).ServeHTTP(rr, httptest.NewRequest("GET", "/n/alpha/+/HEAD/no/such/file", nil))
	if rr.Code != 404 {
		t.Fatalf("status: want 404, got %d", rr.Code)
	}
}
