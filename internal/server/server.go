// Package server assembles the final HTTP handler: the REST/websocket API and
// the embedded front-end assets served from a single process.
package server

import (
	"io/fs"
	"net/http"
	"strings"

	"github.com/masion/textai/internal/config"
)

// HostRoute is what an incoming host resolves to: the API handler to serve,
// plus whether this host is the platform console (which owns the front page).
type HostRoute struct {
	API      http.Handler
	Platform bool
	// ConsoleGate, when set, decides whether a caller may reach a company
	// console's own page and assets. A nil gate — the platform host and any
	// install without an allowlist — leaves the console open.
	ConsoleGate func(*http.Request) bool
}

// HostResolver matches a request host to a route. Returning false yields a 404.
type HostResolver func(host string) (HostRoute, bool)

// Server exposes the composed handler.
type Server struct {
	cfg     *config.Config
	api     http.Handler
	assets  fs.FS // rooted at the `web` directory
	files   http.Handler
	resolve HostResolver // non-nil enables host-based multi-tenancy
	// consoleGate guards the console page in a single-tenant install, where
	// there is no per-host route to carry one. It is nil until set.
	consoleGate func(*http.Request) bool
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

// NewHost builds a multi-tenant server. Every request is first resolved by
// host: the root domain becomes the platform console, a company sub-domain
// becomes that company's console, and anything else is a 404.
func NewHost(cfg *config.Config, resolve HostResolver, assets fs.FS) *Server {
	return &Server{
		cfg:     cfg,
		assets:  assets,
		files:   http.FileServerFS(assets),
		resolve: resolve,
	}
}

// Handler returns the root handler.
func (s *Server) Handler() http.Handler {
	return s.withSecurityHeaders(http.HandlerFunc(s.route))
}

// SetConsoleGate installs the console address gate for a single-tenant
// install, where no per-host route exists to carry one. A nil gate leaves the
// console open, which is the default.
func (s *Server) SetConsoleGate(gate func(*http.Request) bool) { s.consoleGate = gate }

// route dispatches API calls to the backend and everything else to the asset
// bundle.
func (s *Server) route(w http.ResponseWriter, r *http.Request) {
	if s.resolve != nil {
		s.routeHost(w, r)
		return
	}
	if s.isAPI(r) {
		s.api.ServeHTTP(w, r)
		return
	}
	if isConsolePagePath(r.URL.Path) && !consoleAllows(s.consoleGate, r) {
		s.serveConsoleBlocked(w, r)
		return
	}
	s.serveAsset(w, r)
}

// routeHost resolves the request host to the platform or a company instance.
func (s *Server) routeHost(w http.ResponseWriter, r *http.Request) {
	route, ok := s.resolve(r.Host)
	if !ok {
		s.serveUnknownHost(w, r)
		return
	}
	// A company's console page is subject to that company's address allowlist;
	// the platform console and the public site are not.
	if !route.Platform && isConsolePagePath(r.URL.Path) && !consoleAllows(route.ConsoleGate, r) {
		s.serveConsoleBlocked(w, r)
		return
	}
	if s.isAPI(r) {
		route.API.ServeHTTP(w, r)
		return
	}
	if route.Platform {
		s.servePlatform(w, r)
		return
	}
	s.serveAsset(w, r)
}

// isConsolePagePath reports whether p names a company console's own page or
// assets. Only these answer to the console address gate; the visitor SDK and
// the shared bundle stay reachable from anywhere.
func isConsolePagePath(p string) bool {
	return p == "/admin" || strings.HasPrefix(p, "/admin/")
}

// consoleAllows consults a console gate, treating a missing one as open, which
// is how an install without an allowlist behaves.
func consoleAllows(gate func(*http.Request) bool, r *http.Request) bool {
	return gate == nil || gate(r)
}

// serveConsoleBlocked answers a console request from an address the site's
// allowlist does not cover, so a blocked operator gets an explanation instead
// of a console that silently fails to load.
func (s *Server) serveConsoleBlocked(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusForbidden)
	_, _ = w.Write([]byte("<!doctype html><meta charset=\"utf-8\"><title>Access denied</title>" +
		"<body style=\"font-family:system-ui;padding:6vh 8vw;color:#0d0d0e\">" +
		"<h1 style=\"font-size:20px\">你的网络地址不在访问白名单内</h1>" +
		"<p style=\"color:#666\">This network address is not allowed to reach the console. " +
		"Ask an administrator to add it to the allowlist.</p></body>"))
}

// servePlatform serves the root domain: the marketing site owns "/" and the
// platform console owns "/admin". The shared static bundle (styles, scripts,
// the visitor SDK and the demo page) is reachable from the same host so the
// site can reference it on the bare domain.
func (s *Server) servePlatform(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/", "/index.html":
		s.servePage(w, r, "index.html")
	case "/admin", "/admin/":
		s.servePage(w, r, "platform.html")
	default:
		if isStaticAsset(r.URL.Path) {
			s.serveAsset(w, r)
			return
		}
		http.NotFound(w, r)
	}
}

// isStaticAsset reports whether a root-domain path belongs to the shared
// front-end bundle rather than a page or the API.
func isStaticAsset(p string) bool {
	if strings.HasPrefix(p, "/assets/") {
		return true
	}
	// The installable-app resources live under /admin on every host, so the
	// platform console can be installed from the bare domain too.
	if strings.HasPrefix(p, "/admin/icons/") {
		return true
	}
	switch p {
	case "/demo.html", "/widget.js", "/admin/manifest.webmanifest", "/admin/sw.js":
		return true
	}
	return false
}

// servePage writes an embedded HTML entry point, never cached so a deploy
// rolls out instantly.
func (s *Server) servePage(w http.ResponseWriter, r *http.Request, name string) {
	data, err := fs.ReadFile(s.assets, name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

// serveUnknownHost answers hosts that are neither the platform nor a known
// company, so the operator sees a clear message instead of a blank page.
func (s *Server) serveUnknownHost(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write([]byte("<!doctype html><meta charset=\"utf-8\"><title>Unknown site</title>" +
		"<body style=\"font-family:system-ui;padding:6vh 8vw;color:#0d0d0e\">" +
		"<h1 style=\"font-size:20px\">该域名未绑定任何站点</h1>" +
		"<p style=\"color:#666\">This host is not assigned to a workspace.</p></body>"))
}

func (s *Server) isAPI(r *http.Request) bool {
	return strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/ws"
}

func (s *Server) serveAsset(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/widget.js":
		s.serveWidget(w, r)
		return
	case "/admin/manifest.webmanifest":
		// The web-app manifest drives "install to home screen". It is served
		// with the JSON MIME type browsers require and is never cached so a
		// deploy updates the installed app on the next load.
		s.serveEmbedded(w, r, "admin/manifest.webmanifest", "application/manifest+json; charset=utf-8")
		return
	case "/admin/sw.js":
		// The service worker makes the console installable. It must come from
		// the console's own path (scope) and never be cached, otherwise a stale
		// worker would outlive a deploy.
		s.serveEmbedded(w, r, "admin/sw.js", "application/javascript; charset=utf-8")
		return
	}
	s.files.ServeHTTP(w, r)
}

// serveEmbedded writes an embedded asset with an explicit content type and
// cache-control, for files the generic file server would otherwise mislabel or
// allow a CDN to cache.
func (s *Server) serveEmbedded(w http.ResponseWriter, r *http.Request, name, contentType string) {
	data, err := fs.ReadFile(s.assets, name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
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

// contentSecurityPolicy locks the served pages down to their own origin. Inline
// script/style stay permitted because the marketing and console pages ship
// small inline snippets, but external script origins, plugins and framing are
// all blocked, which is the main defence-in-depth layer against injected code.
const contentSecurityPolicy = "default-src 'self'; " +
	"script-src 'self' 'unsafe-inline'; " +
	"style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data: blob: https:; " +
	"font-src 'self' data:; " +
	"connect-src 'self' https: wss: ws:; " +
	"object-src 'none'; base-uri 'self'; frame-ancestors 'self'; form-action 'self'"

func (s *Server) withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("Content-Security-Policy", contentSecurityPolicy)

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
