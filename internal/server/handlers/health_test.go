package handlers_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/satishbabariya/cairn/internal/server/handlers"
)

func TestLive_AlwaysOK(t *testing.T) {
	rr := httptest.NewRecorder()
	handlers.Live().ServeHTTP(rr, httptest.NewRequest("GET", "/+health/live", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("status: want 200, got %d", rr.Code)
	}
}

func TestReady_OKWhenAllChecksPass(t *testing.T) {
	rr := httptest.NewRecorder()
	handlers.Ready(func() error { return nil }).ServeHTTP(rr, httptest.NewRequest("GET", "/+health/ready", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("status: want 200, got %d (body=%s)", rr.Code, rr.Body.String())
	}
}

func TestReady_503WhenCheckFails(t *testing.T) {
	rr := httptest.NewRecorder()
	handlers.Ready(func() error { return errors.New("db down") }).ServeHTTP(rr, httptest.NewRequest("GET", "/+health/ready", nil))
	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("status: want 503, got %d", rr.Code)
	}
}
