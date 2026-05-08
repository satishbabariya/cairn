package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/satishbabariya/cairn/internal/search"
	"github.com/satishbabariya/cairn/internal/server/middleware"
)

// SearchJSON handles GET /{npub}/{repo}/+search.json. Same input as Search,
// returns one JSON object with the results array. Used by the search-box
// island for live, abort-on-keystroke updates.
func SearchJSON(svc *search.Service) http.HandlerFunc {
	type out struct {
		Results []search.Result `json:"results"`
		Error   string          `json:"error,omitempty"`
	}

	return func(w http.ResponseWriter, r *http.Request) {
		fac := middleware.FacadeFrom(r.Context())
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")

		ref := r.URL.Query().Get("ref")
		if ref == "" {
			ref = "HEAD"
		}
		query := r.URL.Query().Get("q")
		if query == "" || fac == nil {
			_ = json.NewEncoder(w).Encode(out{Results: []search.Result{}})
			return
		}

		npub := chi.URLParam(r, "npub")
		repo := chi.URLParam(r, "repo")

		parsed := search.ParseQuery(query)
		results, err := svc.Search(r.Context(), npub+"/"+repo, fac.Path, ref, parsed, 200)
		if err != nil {
			_ = json.NewEncoder(w).Encode(out{Results: []search.Result{}, Error: err.Error()})
			return
		}
		_ = json.NewEncoder(w).Encode(out{Results: results})
	}
}
