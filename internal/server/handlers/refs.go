package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/satishbabariya/cairn/internal/server/middleware"
	"github.com/satishbabariya/cairn/internal/server/render"
)

// Refs handles /{npub}/{repo}/+refs.
func Refs(mode string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fac := middleware.FacadeFrom(r.Context())
		refs, err := fac.ListRefs()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		data := render.RefsData{
			Npub: chi.URLParam(r, "npub"),
			Repo: chi.URLParam(r, "repo"),
			Mode: mode,
			Refs: refs,
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = render.Refs(data).Render(r.Context(), w)
	}
}
