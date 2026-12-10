// Package config loads runtime configuration from the process environment and,
// when present, from a `.env` file located next to the binary.
package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Config holds every tunable value of the service.
type Config struct {
	Addr           string
	PublicURL      string
	Env            string
	JWTSecret      []byte
	JWTTTL         time.Duration
	DBPath         string
	AllowedOrigins []string
	AdminUser      string
	AdminPassword  string
	DefaultSiteKey string
	DefaultSite    string
	MaxConcurrent  int
	WSIdleTimeout  time.Duration
	// QueueTimeout closes a conversation that is still queued after the visitor
	// has been idle for that long. Zero disables the sweep.
	QueueTimeout   time.Duration
	CaptchaEnabled bool
}

// IsProduction reports whether the service runs in production mode.
func (c *Config) IsProduction() bool { return c.Env == "production" }

// Load reads the `.env` file (best effort) and materialises a Config.
func Load() (*Config, error) {
	loadDotEnv(".env")

	ttl, err := time.ParseDuration(env("TEXTAI_JWT_TTL", "12h"))
	if err != nil {
		return nil, fmt.Errorf("parse TEXTAI_JWT_TTL: %w", err)
	}
	idle, err := time.ParseDuration(env("TEXTAI_WS_IDLE_TIMEOUT", "60s"))
	if err != nil {
		return nil, fmt.Errorf("parse TEXTAI_WS_IDLE_TIMEOUT: %w", err)
	}
	queueTimeout, err := time.ParseDuration(env("TEXTAI_QUEUE_TIMEOUT", "10m"))
	if err != nil {
		return nil, fmt.Errorf("parse TEXTAI_QUEUE_TIMEOUT: %w", err)
	}
	maxConcurrent, err := strconv.Atoi(env("TEXTAI_MAX_CONCURRENT", "100"))
	if err != nil {
		return nil, fmt.Errorf("parse TEXTAI_MAX_CONCURRENT: %w", err)
	}

	cfg := &Config{
		Addr:           env("TEXTAI_ADDR", ":8080"),
		PublicURL:      strings.TrimRight(env("TEXTAI_PUBLIC_URL", "http://localhost:8080"), "/"),
		Env:            env("TEXTAI_ENV", "development"),
		JWTSecret:      []byte(env("TEXTAI_JWT_SECRET", "change-me-in-production-please-use-32-bytes")),
		JWTTTL:         ttl,
		DBPath:         env("TEXTAI_DB_PATH", "./data/textai.db"),
		AllowedOrigins: splitList(env("TEXTAI_ALLOWED_ORIGINS", "*")),
		AdminUser:      env("TEXTAI_ADMIN_USER", "admin"),
		AdminPassword:  env("TEXTAI_ADMIN_PASSWORD", "admin123"),
		DefaultSiteKey: env("TEXTAI_DEFAULT_SITE_KEY", "demo-site"),
		DefaultSite:    env("TEXTAI_DEFAULT_SITE_NAME", "Demo Site"),
		MaxConcurrent:  maxConcurrent,
		WSIdleTimeout:  idle,
		QueueTimeout:   queueTimeout,
		CaptchaEnabled: envBool("TEXTAI_CAPTCHA_ENABLED", true),
	}

	if cfg.IsProduction() && len(cfg.JWTSecret) < 32 {
		return nil, fmt.Errorf("TEXTAI_JWT_SECRET must be at least 32 bytes in production")
	}
	if cfg.MaxConcurrent < 1 {
		cfg.MaxConcurrent = 1
	}
	return cfg, nil
}

// Banner renders an aligned unicode banner with the core startup parameters.
// Sensitive values are masked before printing.
func (c *Config) Banner() string {
	rows := [][2]string{
		{"address", c.Addr},
		{"public url", c.PublicURL},
		{"environment", c.Env},
		{"database", c.DBPath},
		{"admin", c.AdminUser + " / " + mask(c.AdminPassword)},
		{"jwt secret", mask(string(c.JWTSecret))},
		{"max concurrent", strconv.Itoa(c.MaxConcurrent)},
		{"queue timeout", c.QueueTimeout.String()},
		{"captcha", strconv.FormatBool(c.CaptchaEnabled)},
		{"origins", strings.Join(c.AllowedOrigins, ", ")},
	}

	width := len("  TextAI realtime live chat  ")
	for _, row := range rows {
		if n := len(row[0]) + len(row[1]) + 4; n > width {
			width = n
		}
	}

	var b strings.Builder
	b.WriteString("\n┌" + strings.Repeat("─", width+2) + "┐\n")
	b.WriteString(fmt.Sprintf("│ %-*s │\n", width, "  TextAI realtime live chat"))
	b.WriteString("├" + strings.Repeat("─", width+2) + "┤\n")
	for _, row := range rows {
		line := fmt.Sprintf("%-14s : %s", row[0], row[1])
		b.WriteString(fmt.Sprintf("│ %-*s │\n", width, line))
	}
	b.WriteString("└" + strings.Repeat("─", width+2) + "┘\n")
	return b.String()
}

// mask keeps the first and last character of a secret and hides the rest.
func mask(s string) string {
	if s == "" {
		return "(empty)"
	}
	if len(s) <= 4 {
		return strings.Repeat("*", len(s))
	}
	return s[:2] + strings.Repeat("*", len(s)-4) + s[len(s)-2:]
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

// envBool parses a boolean environment variable, falling back when unset or
// unparseable.
func envBool(key string, fallback bool) bool {
	raw, ok := os.LookupEnv(key)
	if !ok || raw == "" {
		return fallback
	}
	value, err := strconv.ParseBool(strings.TrimSpace(raw))
	if err != nil {
		return fallback
	}
	return value
}

func splitList(v string) []string {
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		out = append(out, "*")
	}
	return out
}

// loadDotEnv is a deliberately tiny `.env` parser: it understands `KEY=value`,
// `export KEY=value`, quoted values and `#` comments. It never overrides
// variables that are already present in the process environment.
func loadDotEnv(path string) {
	f, err := os.Open(filepath.Clean(path))
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if len(value) >= 2 {
			if (value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'') {
				value = value[1 : len(value)-1]
			}
		}
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, value)
		}
	}
}
