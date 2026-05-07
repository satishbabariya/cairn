package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/satishbabariya/cairn/build"
	"github.com/satishbabariya/cairn/internal/server/handlers"
)

func TestStatic_ServesEmbeddedFile(t *testing.T) {
	h := handlers.Static(build.Assets())
	req := httptest.NewRequest("GET", "/+static/cairn.css", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status: want 200, got %d", rr.Code)
	}
	if got := rr.Header().Get("Content-Type"); got == "" {
		t.Fatalf("missing content-type")
	}
}

func TestStatic_404OnMissing(t *testing.T) {
	h := handlers.Static(build.Assets())
	req := httptest.NewRequest("GET", "/+static/no-such-file.js", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("status: want 404, got %d", rr.Code)
	}
}
