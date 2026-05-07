package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/satishbabariya/cairn/internal/server/handlers"
)

func TestRepoPlaceholder_Renders(t *testing.T) {
	r := chi.NewRouter()
	r.Get("/{npub}/{repo}", handlers.RepoPlaceholder("personal").ServeHTTP)

	req := httptest.NewRequest("GET", "/npub1abc/cairn", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status: want 200, got %d", rr.Code)
	}
	body := rr.Body.String()
	if !strings.Contains(body, "npub1abc") || !strings.Contains(body, "cairn") {
		t.Fatalf("body missing path parts: %s", body)
	}
	if !strings.Contains(body, `data-mode="personal"`) {
		t.Fatalf("body missing mode attr: %s", body)
	}
}

func TestHome_Renders(t *testing.T) {
	rr := httptest.NewRecorder()
	handlers.Home("gateway").ServeHTTP(rr, httptest.NewRequest("GET", "/", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("status: want 200, got %d", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), `data-mode="gateway"`) {
		t.Fatalf("home page missing mode attr")
	}
}
