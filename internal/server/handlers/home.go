package handlers

import (
	"net/http"

	"github.com/satishbabariya/cairn/internal/server/render"
)

// Home returns the placeholder root page handler.
func Home(mode string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = render.Home(mode).Render(r.Context(), w)
	})
}
