// Package ratelimit provides a tiny in-memory attempt limiter used to slow down
// credential brute-forcing on the login endpoints. It is deliberately simple:
// a fixed window per key (usually a client IP), with no persistence, which is
// enough to stop online guessing without adding a dependency.
package ratelimit

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Limiter counts attempts per key inside a sliding fixed window. The zero value
// and a nil *Limiter both allow every attempt, so callers may leave one unset.
type Limiter struct {
	mu     sync.Mutex
	seen   map[string]*bucket
	max    int
	window time.Duration
}

type bucket struct {
	count int
	reset time.Time
}

// New returns a limiter that allows at most max attempts per key within window.
func New(max int, window time.Duration) *Limiter {
	return &Limiter{seen: make(map[string]*bucket), max: max, window: window}
}

// Allow records one attempt for key and reports whether it is still within the
// limit. Once a key exceeds max, further calls are rejected until the window
// elapses.
func (l *Limiter) Allow(key string) bool {
	if l == nil || l.max <= 0 {
		return true
	}
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()

	b := l.seen[key]
	if b == nil || now.After(b.reset) {
		b = &bucket{reset: now.Add(l.window)}
		l.seen[key] = b
	}
	b.count++
	if len(l.seen) > 10000 {
		l.prune(now)
	}
	return b.count <= l.max
}

// Reset forgets the attempts recorded for key, e.g. after a successful login.
func (l *Limiter) Reset(key string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	delete(l.seen, key)
	l.mu.Unlock()
}

func (l *Limiter) prune(now time.Time) {
	for k, b := range l.seen {
		if now.After(b.reset) {
			delete(l.seen, k)
		}
	}
}

// ClientIP extracts the caller's address. The X-Real-IP header is only trusted
// when the request arrives from a loopback or private address — i.e. the
// bundled nginx (or a container-local proxy) — because that header is
// client-supplied and would otherwise let a caller rotate it to defeat the
// per-IP limit. Otherwise the raw connection address is used.
func ClientIP(r *http.Request) string {
	remote := r.RemoteAddr
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		remote = host
	}
	if ip := net.ParseIP(remote); ip != nil && (ip.IsLoopback() || ip.IsPrivate()) {
		if real := strings.TrimSpace(r.Header.Get("X-Real-IP")); real != "" {
			if parsed := net.ParseIP(real); parsed != nil {
				return parsed.String()
			}
		}
	}
	return remote
}
