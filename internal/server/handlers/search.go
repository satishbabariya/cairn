package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/satishbabariya/cairn/internal/search"
	"github.com/satishbabariya/cairn/internal/server/middleware"
	"github.com/satishbabariya/cairn/internal/server/render"
)

// Search handles GET /{npub}/{repo}/+search.
func Search(mode string, svc *search.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fac := middleware.FacadeFrom(r.Context())
		if fac == nil {
			http.Error(w, "missing repo facade", http.StatusInternalServerError)
			return
		}
		npub := chi.URLParam(r, "npub")
		repo := chi.URLParam(r, "repo")
		ref := r.URL.Query().Get("ref")
		if ref == "" {
			ref = "HEAD"
		}
		query := r.URL.Query().Get("q")

		data := render.SearchData{
			Npub: npub, Repo: repo, Mode: mode, Ref: ref, Query: query,
		}
		if query != "" {
			parsed := search.ParseQuery(query)
			results, err := svc.Search(r.Context(), npub+"/"+repo, fac.Path, ref, parsed, 200)
			if err != nil {
				data.Error = "search: " + err.Error()
			} else {
				data.Results = results
			}
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = render.Search(data).Render(r.Context(), w)
	}
}
