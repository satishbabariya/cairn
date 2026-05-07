package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/satishbabariya/cairn/internal/server/render"
)

// RepoPlaceholder serves the Plan-01 stub for /{npub}/{repo}. Real repo
// browsing arrives in Plan 02.
func RepoPlaceholder(mode string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		npub := chi.URLParam(r, "npub")
		repo := chi.URLParam(r, "repo")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = render.RepoPlaceholder(npub, repo, mode).Render(r.Context(), w)
	})
}
