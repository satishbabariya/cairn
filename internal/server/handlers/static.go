package handlers

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

// Static serves the embedded web build at /+static/. Files are served from
// the dist/ root of assets; the /+static/ prefix is stripped before lookup.
func Static(assets embed.FS) http.Handler {
	sub, err := fs.Sub(assets, "dist")
	if err != nil {
		// embed.FS misconfiguration is a programming error.
		panic(err)
	}
	fileServer := http.FileServer(http.FS(sub))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Strip the /+static prefix and let http.FileServer handle 404s.
		r2 := *r
		r2.URL.Path = strings.TrimPrefix(r.URL.Path, "/+static")
		// Prevent directory listing of dist/.
		if r2.URL.Path == "" || strings.HasSuffix(r2.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		fileServer.ServeHTTP(w, &r2)
	})
}
