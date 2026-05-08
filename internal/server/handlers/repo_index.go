package handlers

import (
	"io"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-git/go-git/v5/plumbing"

	cairngit "github.com/satishbabariya/cairn/internal/git"
	"github.com/satishbabariya/cairn/internal/render/markdown"
	"github.com/satishbabariya/cairn/internal/server/middleware"
	"github.com/satishbabariya/cairn/internal/server/render"
)

// RepoIndex serves the landing page at /{npub}/{repo}.
func RepoIndex(mode string, mdr *markdown.Renderer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fac := middleware.FacadeFrom(r.Context())
		if fac == nil {
			http.Error(w, "missing repo facade", http.StatusInternalServerError)
			return
		}
		head, err := fac.Head()
		if err != nil {
			http.Error(w, "head: "+err.Error(), http.StatusInternalServerError)
			return
		}
		detail, err := fac.CommitDetail(head)
		if err != nil {
			http.Error(w, "commit: "+err.Error(), http.StatusInternalServerError)
			return
		}
		root, err := fac.WalkPath(head, "")
		if err != nil {
			http.Error(w, "walk: "+err.Error(), http.StatusInternalServerError)
			return
		}

		npub := chi.URLParam(r, "npub")
		repo := chi.URLParam(r, "repo")
		readme := readReadme(fac, head, root.Children)
		var readmeHTML string
		if readme != "" {
			out, err := mdr.Render([]byte(readme), markdown.RepoContext{
				Npub: npub, Repo: repo, Ref: "HEAD", Path: "README.md",
			})
			if err == nil {
				readmeHTML = out.HTML
			}
		}

		data := render.RepoIndexData{
			Npub:       npub,
			Repo:       repo,
			Mode:       mode,
			HeadShort:  head.String()[:8],
			HeadFull:   head.String(),
			Subject:    detail.Subject,
			Author:     detail.Author,
			When:       detail.When.UTC().Format(time.RFC3339),
			Children:   root.Children,
			ReadmeHTML: readmeHTML,
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = render.RepoIndex(data).Render(r.Context(), w)
	}
}

// readReadme returns the raw bytes of a top-level README, or "" if none.
func readReadme(fac *cairngit.Facade, head plumbing.Hash, children []cairngit.PathEntry) string {
	candidates := []string{"README.md", "README", "readme.md", "Readme.md"}
	want := map[string]bool{}
	for _, c := range candidates {
		want[c] = true
	}
	for _, c := range children {
		if c.Kind != cairngit.EntryBlob || !want[c.Name] {
			continue
		}
		entry, err := fac.WalkPath(head, c.Path)
		if err != nil {
			return ""
		}
		rc, err := entry.Open()
		if err != nil {
			return ""
		}
		defer rc.Close()
		const max = 1 << 17 // 128 KB cap on the homepage
		body, err := io.ReadAll(io.LimitReader(rc, max))
		if err != nil {
			return ""
		}
		return string(body)
	}
	return ""
}
