// Command cairn is the cairn server entrypoint.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"path/filepath"

	"github.com/satishbabariya/cairn/internal/codeintel"
	"github.com/satishbabariya/cairn/internal/config"
	"github.com/satishbabariya/cairn/internal/index"
	"github.com/satishbabariya/cairn/internal/logging"
	"github.com/satishbabariya/cairn/internal/render/markdown"
	"github.com/satishbabariya/cairn/internal/search"
	"github.com/satishbabariya/cairn/internal/server"
	"github.com/satishbabariya/cairn/internal/storage"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "cairn: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("cairn", flag.ContinueOnError)
	configPath := fs.String("config", "/etc/cairn/cairn.toml", "path to cairn.toml")
	mode := fs.String("mode", "", "override mode: personal|gateway|repo")
	listen := fs.String("listen", "", "override listen address (e.g. :8080)")
	dataDir := fs.String("data-dir", "", "override data directory")
	debug := fs.Bool("debug", false, "force log level to debug")
	if err := fs.Parse(args); err != nil {
		return err
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	flags := config.Flags{Debug: debug}
	if *mode != "" {
		flags.Mode = mode
	}
	if *listen != "" {
		flags.Listen = listen
	}
	if *dataDir != "" {
		flags.DataDir = dataDir
	}
	cfg = config.ApplyFlags(cfg, flags)

	log := logging.New(os.Stdout, cfg.Telemetry)
	log.Info("starting cairn", "mode", cfg.Mode, "listen", cfg.Listen, "data_dir", cfg.DataDir)

	if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
		return fmt.Errorf("create data dir: %w", err)
	}

	db, err := index.OpenDB(fmt.Sprintf("%s/cache.db", cfg.DataDir))
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	defer db.Close()

	migrationCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := index.Migrate(migrationCtx, db); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	mgr, err := storage.NewManager(cfg)
	if err != nil {
		return fmt.Errorf("storage manager: %w", err)
	}
	defer mgr.Close()

	ci := codeintel.NewService(codeintel.NewCache(db))
	mdr := markdown.NewRenderer()

	wm, err := search.NewManager(filepath.Join(cfg.DataDir, "worktrees"), 32)
	if err != nil {
		return fmt.Errorf("search worktree manager: %w", err)
	}
	defer wm.Close()
	ssvc := search.NewService(wm, search.NewRunner())

	handler, err := server.New(cfg, db, mgr, ci, mdr, ssvc, log)
	if err != nil {
		return fmt.Errorf("server.New: %w", err)
	}

	srv := &http.Server{
		Addr:              cfg.Listen,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errs := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", cfg.Listen)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errs <- err
		}
	}()

	select {
	case <-ctx.Done():
		log.Info("shutdown signal received")
	case err := <-errs:
		return fmt.Errorf("listen: %w", err)
	}

	shutdownCtx, cancel2 := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel2()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	log.Info("shutdown complete")
	return nil
}
