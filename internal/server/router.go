package server

import (
	"database/sql"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/satishbabariya/cairn/build"
	"github.com/satishbabariya/cairn/internal/codeintel"
	"github.com/satishbabariya/cairn/internal/config"
	"github.com/satishbabariya/cairn/internal/render/markdown"
	"github.com/satishbabariya/cairn/internal/search"
	"github.com/satishbabariya/cairn/internal/server/handlers"
	"github.com/satishbabariya/cairn/internal/server/middleware"
	"github.com/satishbabariya/cairn/internal/storage"
)

// New assembles the cairn HTTP handler from its dependencies.
func New(cfg config.Config, db *sql.DB, mgr *storage.Manager, ci *codeintel.Service, mdr *markdown.Renderer, ssvc *search.Service, log *slog.Logger) (http.Handler, error) {
	reg := prometheus.NewRegistry()

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Metrics(reg))
	r.Use(middleware.Slog(log))

	r.Method("GET", "/+health/live", handlers.Live())
	r.Method("GET", "/+health/ready", handlers.Ready(func() error { return db.Ping() }))
	r.Method("GET", "/+metrics", handlers.Metrics(reg))
	r.Mount("/+static", handlers.Static(build.Assets()))

	r.Method("GET", "/", handlers.Home(cfg.Mode))

	r.Route("/{npub}/{repo}", func(sub chi.Router) {
		sub.Use(middleware.RepoLookup(mgr))
		sub.Get("/", handlers.RepoIndex(cfg.Mode, mdr))
		sub.Get("/+refs", handlers.Refs(cfg.Mode))
		sub.Get("/+log/{ref}", handlers.Log(cfg.Mode))
		sub.Get("/+show/{oid}", handlers.Show(cfg.Mode))
		sub.Get("/+raw/{ref}/*", handlers.Raw())
		sub.Get("/+archive/{filename}", handlers.Archive())
		sub.Get("/+/{ref}/*", handlers.Path(cfg.Mode, ci, mdr))
		sub.Get("/+search", handlers.Search(cfg.Mode, ssvc))
		sub.Get("/+search.json", handlers.SearchJSON(ssvc))
	})

	return r, nil
}
