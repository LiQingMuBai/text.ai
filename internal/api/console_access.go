package api

import (
	"net"
	"net/http"
	"strings"

	"github.com/masion/textai/internal/ratelimit"
)

// maxConsoleIPEntries caps how many addresses one site may list. An allowlist
// is a short set of office or VPN addresses; the bound keeps a stray paste
// from turning the gate into a large blob parsed on every console request.
const maxConsoleIPEntries = 64

// consoleRoutePrefixes are the URL spaces that belong to the agent console.
// Everything else the API serves (the visitor widget, its uploads, the channel
// webhooks and the websocket) stays reachable from any address, so restricting
// the console never breaks a customer's chat.
var consoleRoutePrefixes = []string{
	"/api/v1/auth/",
	"/api/v1/agent/",
	"/api/v1/admin/",
}

// isConsoleRoute reports whether path belongs to the agent console.
func isConsoleRoute(path string) bool {
	for _, prefix := range consoleRoutePrefixes {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}

// normalizeConsoleIPs keeps the entries that name a real address or network
// block, trims and de-duplicates them, and preserves the operator's order.
func normalizeConsoleIPs(items []string) []string {
	cleaned := make([]string, 0, len(items))
	seen := make(map[string]bool, len(items))
	for _, item := range items {
		canonical, ok := canonicalConsoleIP(item)
		if !ok {
			continue
		}
		if seen[canonical] {
			continue
		}
		seen[canonical] = true
		cleaned = append(cleaned, canonical)
		if len(cleaned) >= maxConsoleIPEntries {
			break
		}
	}
	return cleaned
}

// canonicalConsoleIP validates one allowlist entry and returns the form that
// gets stored. A bare address is kept as an address; a CIDR block is
// normalised by net.ParseCIDR so 10.0.0.1/24 is stored as the network it
// really covers.
func canonicalConsoleIP(entry string) (string, bool) {
	entry = strings.TrimSpace(entry)
	if entry == "" {
		return "", false
	}
	if ip := net.ParseIP(entry); ip != nil {
		return ip.String(), true
	}
	if _, network, err := net.ParseCIDR(entry); err == nil {
		return network.String(), true
	}
	return "", false
}

// consoleIPAllowed reports whether ip may reach the console while the
// allowlist is switched on. Loopback is always permitted so an operator who
// has locked out their own network can still sign in from the server itself.
func consoleIPAllowed(entries []string, ip string) bool {
	parsed := net.ParseIP(strings.TrimSpace(ip))
	if parsed == nil {
		return false
	}
	if parsed.IsLoopback() {
		return true
	}
	for _, entry := range entries {
		if allowed := net.ParseIP(entry); allowed != nil {
			if allowed.Equal(parsed) {
				return true
			}
			continue
		}
		if _, network, err := net.ParseCIDR(entry); err == nil && network.Contains(parsed) {
			return true
		}
	}
	return false
}

// consoleAllowed reports whether the caller may reach the console. It reads
// the same per-site config the console writes, so the switch the operator
// flips and the gate that enforces it can never disagree.
func (a *API) consoleAllowed(r *http.Request, ip string) bool {
	cfg := a.widgetConfigForSite(r, "")
	if !cfg.ConsoleIPRestricted {
		return true
	}
	return consoleIPAllowed(cfg.ConsoleIPAllowlist, ip)
}

// ConsoleAllowed reports whether the request may reach the company console.
// The server layer uses it to gate the console page itself, so a blocked
// address is refused the HTML shell as well as the API.
func (a *API) ConsoleAllowed(r *http.Request) bool {
	return a.consoleAllowed(r, ratelimit.ClientIP(r))
}

// consoleGuard refuses console traffic from an address outside the allowlist.
// Visitor-facing routes are never touched, so the gate cannot break a chat.
func (a *API) consoleGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isConsoleRoute(r.URL.Path) || a.consoleAllowed(r, ratelimit.ClientIP(r)) {
			next.ServeHTTP(w, r)
			return
		}
		writeError(w, http.StatusForbidden, "ip_not_allowed", "this network address is not allowed to reach the console")
	})
}
