// TextAI is a lightweight, high-availability web live-chat service. It ships
// the Go backend, the visitor widget and the agent console in a single binary.
package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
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
	"github.com/masion/textai/internal/tenant"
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

	assets, err := fs.Sub(embeddedWeb, "web")
	if err != nil {
		return err
	}

	rootHandler, err := buildHandler(ctx, cfg, assets)
	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           rootHandler,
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

// buildHandler assembles the top-level HTTP handler. When a root domain is
// configured the process runs as a multi-tenant platform (one isolated company
// per sub-domain, plus the platform console on the bare domain); otherwise it
// keeps the classic single-tenant behaviour.
func buildHandler(ctx context.Context, cfg *config.Config, assets fs.FS) (http.Handler, error) {
	if cfg.IsPlatform() {
		mgr, err := tenant.New(ctx, cfg)
		if err != nil {
			return nil, err
		}
		// Ownership of the databases lives with the manager; the process exit
		// closes them via the OS, so no explicit defer is required here.
		if cfg.QueueTimeout > 0 {
			go sweepLoop(ctx, mgr.SweepQueued)
		}
		if cfg.OpenTimeout > 0 {
			go sweepLoop(ctx, mgr.SweepOpen)
		}
		resolve := func(host string) (server.HostRoute, bool) {
			target, ok := mgr.Resolve(host)
			if !ok {
				return server.HostRoute{}, false
			}
			return server.HostRoute{API: target.API, Platform: target.Kind == tenant.KindPlatform, ConsoleGate: target.Gate}, true
		}
		return server.NewHost(cfg, resolve, assets).Handler(), nil
	}

	st, err := store.Open(ctx, store.Options{Driver: store.DriverSQLite, DSN: cfg.DBPath})
	if err != nil {
		return nil, err
	}
	if err := bootstrap(ctx, cfg, st); err != nil {
		return nil, err
	}

	connections := hub.New(nil, nil)
	router := routing.New(st, connections)
	tokens := auth.New(cfg.JWTSecret, cfg.JWTTTL)
	core := service.New(cfg, st, connections, router, tokens)
	if cfg.QueueTimeout > 0 {
		go sweepLoop(ctx, core.SweepQueued)
	}
	if cfg.OpenTimeout > 0 {
		go sweepLoop(ctx, core.SweepOpen)
	}
	// The native email channel polls the mailbox for new messages until the
	// process context is cancelled.
	go core.RunEmailPoller(ctx)
	handler := api.New(cfg, core, tokens, nil, nil)
	srv := server.New(cfg, handler.Handler(), assets)
	// A single-tenant install carries its console allowlist gate here, since
	// there is no per-host route to hold one.
	srv.SetConsoleGate(handler.ConsoleAllowed)
	return srv.Handler(), nil
}

// sweepLoop runs the queued-conversation timeout sweep once a minute until the
// context is cancelled.
func sweepLoop(ctx context.Context, sweep func(context.Context)) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			sweep(ctx)
		}
	}
}

// bootstrap seeds the administrator account and the default site, and clears
// any presence flag left over by a previous run.
func bootstrap(ctx context.Context, cfg *config.Config, st *store.Store) error {
	if cfg.IsProduction() && cfg.AdminPassword == config.DefaultAdminPassword {
		slog.Warn("TEXTAI_ADMIN_PASSWORD is still the built-in default; set a strong password to protect the administrator account")
	}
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

	// Refuse to seed a brand-new administrator with the shipped placeholder:
	// doing so would publish a known password for the highest-privilege
	// account. Existing installs are unaffected because this runs only when no
	// agent exists yet.
	if cfg.IsProduction() && cfg.AdminPassword == config.DefaultAdminPassword {
		return fmt.Errorf("TEXTAI_ADMIN_PASSWORD must be changed from the default before the first administrator is created in production")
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
