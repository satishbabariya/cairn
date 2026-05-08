package handlers

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/satishbabariya/cairn/internal/codeintel"
	cairngit "github.com/satishbabariya/cairn/internal/git"
	"github.com/satishbabariya/cairn/internal/render/markdown"
	"github.com/satishbabariya/cairn/internal/server/middleware"
	"github.com/satishbabariya/cairn/internal/server/render"
)

// Path handles /{npub}/{repo}/+/{ref}/*. Tree paths render the directory; blob
// paths run through codeintel and render the highlighted view; .md blobs run
// through the markdown renderer.
func Path(mode string, ci *codeintel.Service, mdr *markdown.Renderer) http.HandlerFunc {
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

			// Markdown blobs go through the markdown renderer with full
			// extension stack; everything else goes through codeintel.
			if strings.HasSuffix(strings.ToLower(entry.Name), ".md") {
				out, err := mdr.Render(body, markdown.RepoContext{
					Npub: npub, Repo: repo, Ref: ref, Path: path,
				})
				if err != nil {
					http.Error(w, "markdown: "+err.Error(), http.StatusInternalServerError)
					return
				}
				data := render.DocData{
					Npub: npub, Repo: repo, Mode: mode,
					Ref: ref, Path: path,
					HTML:       out.HTML,
					HasMath:    out.HasMath,
					HasMermaid: out.HasMermaid,
				}
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				_ = render.Doc(data).Render(r.Context(), w)
				return
			}

			repoKey := fmt.Sprintf("%s/%s", npub, repo)
			rendered, err := ci.RenderBlob(r.Context(), repoKey, entry.Hash.String(), path, body)
			if err != nil {
				http.Error(w, "codeintel: "+err.Error(), http.StatusInternalServerError)
				return
			}

			data := render.BlobData{
				Npub: npub, Repo: repo, Mode: mode,
				Ref: ref, Path: path,
				Size:            entry.Size,
				OID:             entry.Hash.String(),
				Language:        rendered.Language,
				HighlightedHTML: rendered.HighlightsHTML,
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_ = render.Blob(data).Render(r.Context(), w)
		}
	}
}
