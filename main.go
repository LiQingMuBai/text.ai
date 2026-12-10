// TextAI is a lightweight, high-availability web live-chat service. It ships
// the Go backend, the visitor widget and the agent console in a single binary.
package main

import (
	"context"
	"embed"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/masion/textai/internal/api"
	"github.com/masion/textai/internal/auth"
	"github.com/masion/textai/internal/config"
	"github.com/masion/textai/internal/hub"
	"github.com/masion/textai/internal/id"
	"github.com/masion/textai/internal/model"
	"github.com/masion/textai/internal/routing"
	"github.com/masion/textai/internal/server"
	"github.com/masion/textai/internal/service"
	"github.com/masion/textai/internal/store"
)

//go:embed all:web
var embeddedWeb embed.FS

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	setupLogger(cfg)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	st, err := store.Open(ctx, cfg.DBPath)
	if err != nil {
		return err
	}
	defer func() { _ = st.Close() }()

	if err := bootstrap(ctx, cfg, st); err != nil {
		return err
	}

	connections := hub.New(nil, nil)
	router := routing.New(st, connections)
	tokens := auth.New(cfg.JWTSecret, cfg.JWTTTL)
	core := service.New(cfg, st, connections, router, tokens)

	// Reap queued conversations whose visitor stopped replying, so an idle
	// visitor never occupies the queue forever.
	if cfg.QueueTimeout > 0 {
		go func() {
			ticker := time.NewTicker(time.Minute)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					core.SweepQueued(ctx)
				}
			}
		}()
	}

	handler := api.New(cfg, core, tokens)

	assets, err := fs.Sub(embeddedWeb, "web")
	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           server.New(cfg, handler.Handler(), assets).Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
		// WriteTimeout stays unset: websocket connections are long lived.
	}

	slog.Info(cfg.Banner())

	errCh := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		slog.Info("shutdown requested")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

// bootstrap seeds the administrator account and the default site, and clears
// any presence flag left over by a previous run.
func bootstrap(ctx context.Context, cfg *config.Config, st *store.Store) error {
	if err := st.ResetAgentStatuses(ctx); err != nil {
		return err
	}
	if err := st.EnsureSite(ctx, cfg.DefaultSiteKey, cfg.DefaultSite); err != nil {
		return err
	}

	count, err := st.AgentCount(ctx)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	hash, err := auth.HashPassword(cfg.AdminPassword)
	if err != nil {
		return err
	}
	admin := model.Agent{
		ID:            id.New("agt"),
		Username:      cfg.AdminUser,
		DisplayName:   "管理员",
		Role:          "admin",
		Status:        model.StatusOffline,
		MaxConcurrent: cfg.MaxConcurrent,
		CreatedAt:     time.Now().UTC(),
	}
	if err := st.CreateAgent(ctx, admin, hash); err != nil {
		return err
	}
	slog.Info("bootstrap administrator created", "username", cfg.AdminUser)
	return nil
}

func setupLogger(cfg *config.Config) {
	level := slog.LevelInfo
	if cfg.Env == "development" {
		level = slog.LevelDebug
	}
	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: level})
	slog.SetDefault(slog.New(handler))
}
