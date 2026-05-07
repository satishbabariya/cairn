package handlers

import (
	"io"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-git/go-git/v5/plumbing"

	cairngit "github.com/satishbabariya/cairn/internal/git"
	"github.com/satishbabariya/cairn/internal/server/middleware"
	"github.com/satishbabariya/cairn/internal/server/render"
)

// RepoIndex serves the landing page at /{npub}/{repo}.
func RepoIndex(mode string) http.HandlerFunc {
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

		readme := readReadme(fac, head, root.Children)

		data := render.RepoIndexData{
			Npub:      chi.URLParam(r, "npub"),
			Repo:      chi.URLParam(r, "repo"),
			Mode:      mode,
			HeadShort: head.String()[:8],
			HeadFull:  head.String(),
			Subject:   detail.Subject,
			Author:    detail.Author,
			When:      detail.When.UTC().Format(time.RFC3339),
			Children:  root.Children,
			ReadmeRaw: readme,
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = render.RepoIndex(data).Render(r.Context(), w)
	}
}

// readReadme returns the raw bytes of a top-level README, or "" if none.
// Plan 04 swaps the raw output for a markdown-rendered version.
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
