package server

import (
	"database/sql"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/satishbabariya/cairn/build"
	"github.com/satishbabariya/cairn/internal/config"
	"github.com/satishbabariya/cairn/internal/server/handlers"
	"github.com/satishbabariya/cairn/internal/server/middleware"
)

// New assembles the cairn HTTP handler from its dependencies.
//
// All Plan-01 routes live here. Later plans extend this without changing the
// signature: they add fields to dependencies (db, queues, etc.) and additional
// handler registrations.
func New(cfg config.Config, db *sql.DB, log *slog.Logger) (http.Handler, error) {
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
	r.Method("GET", "/{npub}/{repo}", handlers.RepoPlaceholder(cfg.Mode))

	return r, nil
}
