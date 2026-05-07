package middleware

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	cairngit "github.com/satishbabariya/cairn/internal/git"
	"github.com/satishbabariya/cairn/internal/storage"
)

type repoCtxKey struct{}

// RepoLookup returns a middleware that resolves /{npub}/{repo} via mgr and
// attaches the open Facade to the request context. On miss, responds 404.
func RepoLookup(mgr *storage.Manager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			npub := chi.URLParam(r, "npub")
			repo := chi.URLParam(r, "repo")
			fac, err := mgr.Lookup(npub, repo)
			if err != nil {
				if errors.Is(err, storage.ErrRepoNotFound) {
					http.NotFound(w, r)
					return
				}
				http.Error(w, "repo lookup error: "+err.Error(), http.StatusInternalServerError)
				return
			}
			ctx := context.WithValue(r.Context(), repoCtxKey{}, fac)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// FacadeFrom returns the *cairngit.Facade attached by RepoLookup, or nil.
func FacadeFrom(ctx context.Context) *cairngit.Facade {
	v, _ := ctx.Value(repoCtxKey{}).(*cairngit.Facade)
	return v
}
