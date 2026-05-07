package handlers

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	cairngit "github.com/satishbabariya/cairn/internal/git"
	"github.com/satishbabariya/cairn/internal/server/middleware"
	"github.com/satishbabariya/cairn/internal/server/render"
)

// Path handles /{npub}/{repo}/+/{ref}/*. It dispatches to a tree view or
// blob view depending on what the path resolves to.
func Path(mode string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fac := middleware.FacadeFrom(r.Context())
		if fac == nil {
			http.Error(w, "missing repo facade", http.StatusInternalServerError)
			return
		}
		ref := chi.URLParam(r, "ref")
		path := strings.TrimSuffix(chi.URLParam(r, "*"), "/")

		hash, err := fac.ResolveRef(ref)
		if err != nil {
			if errors.Is(err, cairngit.ErrRefUnknown) {
				http.NotFound(w, r)
				return
			}
			http.Error(w, "ref: "+err.Error(), http.StatusInternalServerError)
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

		npub := chi.URLParam(r, "npub")
		repo := chi.URLParam(r, "repo")

		switch entry.Kind {
		case cairngit.EntryTree:
			data := render.TreeData{
				Npub: npub, Repo: repo, Mode: mode,
				Ref: ref, Path: path,
				Children: entry.Children,
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_ = render.Tree(data).Render(r.Context(), w)
		case cairngit.EntryBlob:
			rc, err := entry.Open()
			if err != nil {
				http.Error(w, "open blob: "+err.Error(), http.StatusInternalServerError)
				return
			}
			defer rc.Close()
			const maxBytes = 5 << 20 // 5 MB
			body, err := io.ReadAll(io.LimitReader(rc, maxBytes+1))
			if err != nil {
				http.Error(w, "read blob: "+err.Error(), http.StatusInternalServerError)
				return
			}
			if int64(len(body)) > maxBytes {
				http.Error(w, "blob too large; use raw link", http.StatusRequestEntityTooLarge)
				return
			}
			lines := strings.Split(strings.TrimRight(string(body), "\n"), "\n")
			data := render.BlobData{
				Npub: npub, Repo: repo, Mode: mode,
				Ref: ref, Path: path,
				Size: entry.Size, Lines: lines,
				OID: entry.Hash.String(),
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_ = render.Blob(data).Render(r.Context(), w)
		}
	}
}
