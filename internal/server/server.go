// Package server assembles the final HTTP handler: the REST/websocket API and
// the embedded front-end assets served from a single process.
package server

import (
	"io/fs"
	"net/http"
	"strings"

	"github.com/masion/textai/internal/config"
)

// Server exposes the composed handler.
type Server struct {
	cfg    *config.Config
	api    http.Handler
	assets fs.FS // rooted at the `web` directory
	files  http.Handler
}

// New builds the server. `api` serves every `/api/` call and the websocket
// endpoint; `assets` holds the embedded front-end.
func New(cfg *config.Config, api http.Handler, assets fs.FS) *Server {
	return &Server{
		cfg:    cfg,
		api:    api,
		assets: assets,
		files:  http.FileServerFS(assets),
	}
}

// Handler returns the root handler.
func (s *Server) Handler() http.Handler {
	return s.withSecurityHeaders(http.HandlerFunc(s.route))
}

// route dispatches API calls to the backend and everything else to the asset
// bundle.
func (s *Server) route(w http.ResponseWriter, r *http.Request) {
	if s.isAPI(r) {
		s.api.ServeHTTP(w, r)
		return
	}
	s.serveAsset(w, r)
}

func (s *Server) isAPI(r *http.Request) bool {
	return strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/ws"
}

func (s *Server) serveAsset(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/widget.js" {
		s.serveWidget(w, r)
		return
	}
	s.files.ServeHTTP(w, r)
}

// serveWidget returns the visitor SDK. It is served with permissive CORS and is
// never cached so third-party sites pick up fixes immediately, even when a CDN
// sits in front of the service.
func (s *Server) serveWidget(w http.ResponseWriter, r *http.Request) {
	data, err := fs.ReadFile(s.assets, "widget.js")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(data)
}

func (s *Server) withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")

		// HTML entry points are never cached so deployments roll out instantly.
		if r.Method == http.MethodGet && (r.URL.Path == "/" || strings.HasSuffix(r.URL.Path, ".html") ||
			r.URL.Path == "/admin" || r.URL.Path == "/admin/") {
			w.Header().Set("Cache-Control", "no-store")
		}

		// Embedded css/js assets must not be cached either. `no-cache` is not
		// enough here: a CDN in front of the service is free to substitute its
		// own browser TTL for cacheable extensions and keep serving a stale
		// console for hours after a deploy. `no-store` makes it bypass them.
		if r.Method == http.MethodGet && (strings.HasSuffix(r.URL.Path, ".css") || strings.HasSuffix(r.URL.Path, ".js")) {
			w.Header().Set("Cache-Control", "no-store")
		}
		if s.cfg.IsProduction() {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}
