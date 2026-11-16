package api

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
	// captchaTTL is how long a challenge stays valid after being issued.
	captchaTTL = 3 * time.Minute
	// captchaGCInterval throttles the cleanup of expired challenges.
	captchaGCInterval = time.Minute
)

// captchaEntry holds a pending challenge and its expected answer.
type captchaEntry struct {
	answer    string
	expiresAt time.Time
}

// captchaStore keeps the challenges issued to clients. It is intentionally
// in-memory: a challenge only needs to live for a couple of minutes and a
// process restart simply forces clients to request a new one.
type captchaStore struct {
	mu      sync.Mutex
	entries map[string]captchaEntry
	lastGC  time.Time
}

func newCaptchaStore() *captchaStore {
	return &captchaStore{entries: make(map[string]captchaEntry), lastGC: time.Now()}
}

// issue creates a new arithmetic challenge and renders it as an SVG image. The
// answer is never sent to the client.
func (c *captchaStore) issue() (id, svg string) {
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

	c.mu.Lock()
	defer c.mu.Unlock()
	c.gcLocked()
	id = randomID()
	c.entries[id] = captchaEntry{answer: fmt.Sprintf("%d", answer), expiresAt: time.Now().Add(captchaTTL)}
	return id, renderCaptchaSVG(question)
}

// verify consumes the challenge and reports whether the answer matches. The
// entry is always removed so a single challenge cannot be replayed or brute
// forced.
func (c *captchaStore) verify(id, answer string) bool {
	if id == "" {
		return false
	}
	c.mu.Lock()
	entry, ok := c.entries[id]
	delete(c.entries, id)
	c.mu.Unlock()
	if !ok || time.Now().After(entry.expiresAt) {
		return false
	}
	return strings.TrimSpace(answer) == entry.answer
}

// gcLocked drops expired challenges. Callers must hold c.mu.
func (c *captchaStore) gcLocked() {
	now := time.Now()
	if now.Sub(c.lastGC) < captchaGCInterval {
		return
	}
	c.lastGC = now
	for key, entry := range c.entries {
		if now.After(entry.expiresAt) {
			delete(c.entries, key)
		}
	}
}

// renderCaptchaSVG draws the question over a dark card with light noise so the
// image stays readable while resisting naive OCR.
func renderCaptchaSVG(question string) string {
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

var captchaNoise = []string{"#3f3f46", "#a1a1aa", "#22d3ee", "#d4af37"}

func noiseColor() string { return captchaNoise[randInt(len(captchaNoise))] }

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
