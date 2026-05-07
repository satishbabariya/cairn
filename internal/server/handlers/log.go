package handlers

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/satishbabariya/cairn/internal/server/middleware"
	"github.com/satishbabariya/cairn/internal/server/render"
)

// Log handles /{npub}/{repo}/+log/{ref}.
func Log(mode string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fac := middleware.FacadeFrom(r.Context())
		ref := chi.URLParam(r, "ref")
		hash, err := fac.ResolveRef(ref)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		cursor := r.URL.Query().Get("cursor")
		limit := 50
		if v := r.URL.Query().Get("n"); v != "" {
			if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 200 {
				limit = n
			}
		}

		page, err := fac.Log(hash, cursor, limit)
		if err != nil {
			http.Error(w, "log: "+err.Error(), http.StatusInternalServerError)
			return
		}
		data := render.LogData{
			Npub:       chi.URLParam(r, "npub"),
			Repo:       chi.URLParam(r, "repo"),
			Mode:       mode,
			Ref:        ref,
			Commits:    page.Commits,
			NextCursor: page.NextCursor,
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = render.Log(data).Render(r.Context(), w)
	}
}
