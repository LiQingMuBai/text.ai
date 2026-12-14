// Package captcha issues and verifies the short-lived arithmetic challenges
// shown on login forms. Both the company console and the platform console use
// the same implementation so a single dependency covers every login surface.
package captcha

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"time"
)

const (
	// TTL is how long a challenge stays valid after being issued.
	TTL = 3 * time.Minute
	// gcInterval throttles the cleanup of expired challenges.
	gcInterval = time.Minute
)

// entry holds a pending challenge and its expected answer.
type entry struct {
	answer    string
	expiresAt time.Time
}

// Store keeps the challenges issued to clients. It is intentionally in-memory:
// a challenge only needs to live for a couple of minutes and a process restart
// simply forces clients to request a new one.
type Store struct {
	mu      sync.Mutex
	entries map[string]entry
	lastGC  time.Time
}

// NewStore returns an empty challenge store.
func NewStore() *Store {
	return &Store{entries: make(map[string]entry), lastGC: time.Now()}
}

// Issue creates a new arithmetic challenge and renders it as an SVG image. The
// answer is never sent to the client.
func (s *Store) Issue() (id, svg string) {
	a := randInt(9) + 1
	b := randInt(9) + 1
	op := randInt(3)

	var question string
	var answer int
	switch op {
	case 0:
		question, answer = fmt.Sprintf("%d + %d = ?", a, b), a+b
	case 1:
		if b > a {
			a, b = b, a
		}
		question, answer = fmt.Sprintf("%d − %d = ?", a, b), a-b
	default:
		question, answer = fmt.Sprintf("%d × %d = ?", a, b), a*b
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.gcLocked()
	id = randomID()
	s.entries[id] = entry{answer: fmt.Sprintf("%d", answer), expiresAt: time.Now().Add(TTL)}
	return id, renderSVG(question)
}

// Verify consumes the challenge and reports whether the answer matches. The
// entry is always removed so a single challenge cannot be replayed or brute
// forced.
func (s *Store) Verify(id, answer string) bool {
	if id == "" {
		return false
	}
	s.mu.Lock()
	pending, ok := s.entries[id]
	delete(s.entries, id)
	s.mu.Unlock()
	if !ok || time.Now().After(pending.expiresAt) {
		return false
	}
	return strings.TrimSpace(answer) == pending.answer
}

// gcLocked drops expired challenges. Callers must hold s.mu.
func (s *Store) gcLocked() {
	now := time.Now()
	if now.Sub(s.lastGC) < gcInterval {
		return
	}
	s.lastGC = now
	for key, pending := range s.entries {
		if now.After(pending.expiresAt) {
			delete(s.entries, key)
		}
	}
}

// renderSVG draws the question over a dark card with light noise so the image
// stays readable while resisting naive OCR.
func renderSVG(question string) string {
	const width, height = 150, 48

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img">`,
		width, height, width, height)
	b.WriteString(`<rect width="100%" height="100%" rx="10" fill="#111114"/>`)

	for i := 0; i < 6; i++ {
		fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="%s" stroke-width="1" opacity="0.4"/>`,
			randInt(width), randInt(height), randInt(width), randInt(height), noiseColor())
	}
	for i := 0; i < 16; i++ {
		fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="1" fill="%s" opacity="0.5"/>`,
			randInt(width), randInt(height), noiseColor())
	}

	fmt.Fprintf(&b, `<text x="50%%" y="50%%" dominant-baseline="middle" text-anchor="middle" `+
		`font-family="ui-monospace, SFMono-Regular, Menlo, monospace" font-size="22" font-weight="700" `+
		`fill="#d4af37" transform="rotate(%d %d %d)">%s</text>`,
		randInt(7)-3, width/2, height/2, question)

	b.WriteString(`</svg>`)
	return b.String()
}

var noiseColors = []string{"#3f3f46", "#a1a1aa", "#22d3ee", "#d4af37"}

func noiseColor() string { return noiseColors[randInt(len(noiseColors))] }

// randInt returns a non-negative random int below n, or 0 when the crypto
// source fails (practically impossible).
func randInt(n int) int {
	if n <= 0 {
		return 0
	}
	value, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		return 0
	}
	return int(value.Int64())
}

func randomID() string {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf[:])
}
