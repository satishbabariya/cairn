package server_test

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/satishbabariya/cairn/internal/server"
)

func newTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestError_MapsKnownTypesToCodes(t *testing.T) {
	cases := []struct {
		err  error
		code int
	}{
		{server.ErrNotFound, http.StatusNotFound},
		{server.ErrPending, http.StatusAccepted},
		{server.ErrTooLarge, http.StatusRequestEntityTooLarge},
		{server.ErrRefUnknown, http.StatusNotFound},
		{server.ErrEvicted, http.StatusGone},
		{errors.New("anything else"), http.StatusInternalServerError},
	}
	for _, tc := range cases {
		t.Run(tc.err.Error(), func(t *testing.T) {
			rr := httptest.NewRecorder()
			req := httptest.NewRequest("GET", "/x", nil)
			server.Error(rr, req, newTestLogger(), tc.err)
			if rr.Code != tc.code {
				t.Fatalf("status: want %d, got %d", tc.code, rr.Code)
			}
		})
	}
}

func TestError_RespectsAcceptJSON(t *testing.T) {
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/x", nil)
	req.Header.Set("Accept", "application/json")
	server.Error(rr, req, newTestLogger(), server.ErrNotFound)
	if got := rr.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
		t.Fatalf("content-type: want application/json, got %q", got)
	}
	if !strings.Contains(rr.Body.String(), `"code"`) {
		t.Fatalf("body lacks code field: %s", rr.Body.String())
	}
}

func TestError_HTMLDefault(t *testing.T) {
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/x", nil)
	server.Error(rr, req, newTestLogger(), server.ErrNotFound)
	if got := rr.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Fatalf("content-type: want text/html, got %q", got)
	}
}
