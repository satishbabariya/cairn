package handlers

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	cairngit "github.com/satishbabariya/cairn/internal/git"
	"github.com/satishbabariya/cairn/internal/server/middleware"
	"github.com/satishbabariya/cairn/internal/server/render"
)

// Show handles /{npub}/{repo}/+show/{oid}.
func Show(mode string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fac := middleware.FacadeFrom(r.Context())
		oid := chi.URLParam(r, "oid")
		hash, err := fac.ResolveRef(oid)
		if err != nil {
			if errors.Is(err, cairngit.ErrRefUnknown) {
				http.NotFound(w, r)
				return
			}
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		detail, err := fac.CommitDetail(hash)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		data := render.ShowData{
			Npub:   chi.URLParam(r, "npub"),
			Repo:   chi.URLParam(r, "repo"),
			Mode:   mode,
			Detail: detail,
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = render.Show(data).Render(r.Context(), w)
	}
}
