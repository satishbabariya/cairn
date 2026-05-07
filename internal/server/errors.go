// Package server holds cairn's HTTP layer: router, middleware, handlers,
// and shared helpers like the Error response writer.
package server

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/satishbabariya/cairn/internal/server/render"
)

// Sentinel errors mapped to HTTP status codes by Error.
var (
	ErrNotFound   = errors.New("not found")
	ErrPending    = errors.New("pending")
	ErrTooLarge   = errors.New("too large")
	ErrRefUnknown = errors.New("ref unknown")
	ErrEvicted    = errors.New("evicted")
)

type errorMap struct {
	Code   int
	String string
	Status int
}

func mapErr(err error) errorMap {
	switch {
	case errors.Is(err, ErrNotFound):
		return errorMap{http.StatusNotFound, "E_NOT_FOUND", http.StatusNotFound}
	case errors.Is(err, ErrPending):
		return errorMap{http.StatusAccepted, "E_PENDING", http.StatusAccepted}
	case errors.Is(err, ErrTooLarge):
		return errorMap{http.StatusRequestEntityTooLarge, "E_BLOB_TOO_LARGE", http.StatusRequestEntityTooLarge}
	case errors.Is(err, ErrRefUnknown):
		return errorMap{http.StatusNotFound, "E_REF_UNKNOWN", http.StatusNotFound}
	case errors.Is(err, ErrEvicted):
		return errorMap{http.StatusGone, "E_REPO_EVICTED", http.StatusGone}
	default:
		return errorMap{http.StatusInternalServerError, "E_INTERNAL", http.StatusInternalServerError}
	}
}

// Error writes a friendly error response, choosing JSON or HTML based on the
// request's Accept header. The underlying error is logged with full detail;
// only the stable code and a generic message reach the client.
func Error(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	em := mapErr(err)
	log.LogAttrs(r.Context(), slog.LevelError, "request_error",
		slog.String("code", em.String),
		slog.Int("status", em.Status),
		slog.String("path", r.URL.Path),
		slog.String("error", err.Error()),
	)

	if wantsJSON(r) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(em.Status)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"code":   em.String,
			"status": em.Status,
		})
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(em.Status)
	_ = render.Error(em.Status, em.String, friendlyMessage(em.String)).Render(r.Context(), w)
}

func wantsJSON(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept"), "application/json")
}

func friendlyMessage(code string) string {
	switch code {
	case "E_NOT_FOUND":
		return "We couldn't find what you were looking for."
	case "E_PENDING":
		return "Your repository is being prepared. Refresh in a moment."
	case "E_BLOB_TOO_LARGE":
		return "This file is too large to render. Use the raw link instead."
	case "E_REF_UNKNOWN":
		return "That branch, tag, or commit isn't recognized."
	case "E_REPO_EVICTED":
		return "This repository has been evicted from the cache."
	default:
		return "Something went wrong on our end."
	}
}
