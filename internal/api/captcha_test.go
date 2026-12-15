package api_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/masion/textai/internal/api"
	"github.com/masion/textai/internal/auth"
	"github.com/masion/textai/internal/config"
	"github.com/masion/textai/internal/hub"
	"github.com/masion/textai/internal/routing"
	"github.com/masion/textai/internal/service"
	"github.com/masion/textai/internal/store"
)

// newCaptchaStack builds a server with the login captcha enforced.
func newCaptchaStack(t *testing.T) (*httptest.Server, *store.Store) {
	t.Helper()

	cfg := &config.Config{
		Addr:           "127.0.0.1:0",
		PublicURL:      "http://localhost",
		Env:            "test",
		JWTSecret:      []byte("test-secret-test-secret-test-secret"),
		JWTTTL:         time.Hour,
		DBPath:         ":memory:",
		AllowedOrigins: []string{"*"},
		MaxConcurrent:  5,
		WSIdleTimeout:  30 * time.Second,
		CaptchaEnabled: true,
	}

	st, err := store.Open(context.Background(), store.Options{DSN: cfg.DBPath})
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	connections := hub.New(nil, nil)
	router := routing.New(st, connections)
	tokens := auth.New(cfg.JWTSecret, cfg.JWTTTL)
	core := service.New(cfg, st, connections, router, tokens)

	srv := httptest.NewServer(api.New(cfg, core, tokens, nil, nil).Handler())
	t.Cleanup(srv.Close)
	return srv, st
}

var captchaQuestion = regexp.MustCompile(`>([^<>]*)</text>`)

// solveCaptcha reads the question out of the SVG and evaluates it, mimicking
// what a human would type into the login form.
func solveCaptcha(t *testing.T, svg string) string {
	t.Helper()
	match := captchaQuestion.FindStringSubmatch(svg)
	if match == nil {
		t.Fatalf("captcha image carries no question")
	}
	parts := strings.Fields(strings.TrimSuffix(match[1], " = ?"))
	if len(parts) != 3 {
		t.Fatalf("unexpected captcha question %q", match[1])
	}
	left, err := strconv.Atoi(parts[0])
	if err != nil {
		t.Fatalf("parse left operand: %v", err)
	}
	right, err := strconv.Atoi(parts[2])
	if err != nil {
		t.Fatalf("parse right operand: %v", err)
	}
	switch parts[1] {
	case "+":
		return strconv.Itoa(left + right)
	case "−":
		return strconv.Itoa(left - right)
	case "×":
		return strconv.Itoa(left * right)
	}
	t.Fatalf("unknown captcha operator %q", parts[1])
	return ""
}

// TestLoginRequiresCaptcha checks that a login is rejected without a valid
// challenge, accepted with the right answer, and that challenges are one-shot.
func TestLoginRequiresCaptcha(t *testing.T) {
	srv, st := newCaptchaStack(t)
	seedAgent(t, st, "carol", "secret123", "Carol")

	if code := postJSON(t, srv.URL+"/api/v1/auth/login", map[string]string{
		"username": "carol", "password": "secret123",
	}, nil, nil); code != http.StatusBadRequest {
		t.Fatalf("login without captcha status = %d, want %d", code, http.StatusBadRequest)
	}

	var challenge struct {
		Enabled   bool   `json:"enabled"`
		ID        string `json:"id"`
		Image     string `json:"image"`
		ExpiresIn int    `json:"expiresIn"`
	}
	getJSON(t, srv.URL+"/api/v1/auth/captcha", &challenge, nil)
	if !challenge.Enabled || challenge.ID == "" || !strings.Contains(challenge.Image, "<svg") {
		t.Fatalf("unexpected captcha payload %+v", challenge)
	}

	answer := solveCaptcha(t, challenge.Image)
	body := map[string]string{
		"username":      "carol",
		"password":      "secret123",
		"captchaId":     challenge.ID,
		"captchaAnswer": answer,
	}
	var login struct {
		Token string `json:"token"`
	}
	if code := postJSON(t, srv.URL+"/api/v1/auth/login", body, &login, nil); code != http.StatusOK {
		t.Fatalf("login with solved captcha status = %d", code)
	}
	if login.Token == "" {
		t.Fatal("login returned an empty token")
	}

	if code := postJSON(t, srv.URL+"/api/v1/auth/login", body, nil, nil); code != http.StatusBadRequest {
		t.Fatalf("replayed captcha status = %d, want %d", code, http.StatusBadRequest)
	}
}
