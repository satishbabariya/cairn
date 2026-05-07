package handlers

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/go-chi/chi/v5"

	cairngit "github.com/satishbabariya/cairn/internal/git"
	"github.com/satishbabariya/cairn/internal/server/middleware"
)

// Raw serves blob bytes at /+raw/<ref>/<path>. Trees return 404.
func Raw() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fac := middleware.FacadeFrom(r.Context())
		ref := chi.URLParam(r, "ref")
		path := strings.TrimSuffix(chi.URLParam(r, "*"), "/")

		hash, err := fac.ResolveRef(ref)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		entry, err := fac.WalkPath(hash, path)
		if err != nil {
			if errors.Is(err, cairngit.ErrPathNotFound) {
				http.NotFound(w, r)
				return
			}
			http.Error(w, "walk: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if entry.Kind != cairngit.EntryBlob {
			http.NotFound(w, r)
			return
		}

		ctype := mime.TypeByExtension(filepath.Ext(entry.Name))
		if ctype == "" {
			ctype = "application/octet-stream"
		}
		w.Header().Set("Content-Type", ctype)
		w.Header().Set("X-Content-Type-Options", "nosniff")

		rc, err := entry.Open()
		if err != nil {
			http.Error(w, "open: "+err.Error(), http.StatusInternalServerError)
			return
		}
		defer rc.Close()
		_, _ = io.Copy(w, rc)
	}
}
