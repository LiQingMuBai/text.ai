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

// DefaultJWTSecret and DefaultAdminPassword are the placeholders shipped in
// .env.example. Production refuses to boot while either is still in place, so
// a forgotten `.env` can never run with a publicly known secret.
const (
	DefaultJWTSecret     = "change-me-in-production-please-use-32-bytes"
	DefaultAdminPassword = "admin123"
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
	QueueTimeout time.Duration
	// OpenTimeout auto-closes an in-progress conversation whose visitor has
	// gone away and stayed idle for that long, freeing the agent's slot even
	// when the operator forgot to end the thread. Zero disables the sweep.
	OpenTimeout    time.Duration
	CaptchaEnabled bool
	// UploadDir is the writable directory holding attachments sent in chat.
	// It must live outside the embedded front-end (which is read-only).
	UploadDir string
	// MaxUploadBytes caps a single uploaded attachment.
	MaxUploadBytes int64
	// ChannelSecret authenticates inbound webhooks arriving from the external
	// bridges (email / WhatsApp / WeChat / app push). An empty value disables
	// the channel inbound endpoint entirely.
	ChannelSecret string
	// ChannelWebhookURL receives agent replies written to a non-web channel so
	// an external bridge can deliver them. Empty disables outbound delivery.
	ChannelWebhookURL string

	// RootDomain turns the process into a multi-tenant platform. When set
	// (e.g. "masion.work") each company gets its own sub-domain
	// (`<company>.<RootDomain>`) backed by an isolated database, while the bare
	// domain serves the platform console that provisions those companies. An
	// empty value keeps the classic single-tenant behaviour.
	RootDomain string
	// TenantsFile is the JSON registry listing the provisioned companies.
	TenantsFile string
	// TenantsDir holds one SQLite database per company.
	TenantsDir string
	// PlatformUser / PlatformPassword guard the platform console. The password
	// is mandatory once RootDomain is set.
	PlatformUser     string
	PlatformPassword string
	// PlatformSecret keys the reversible encryption of the company
	// administrator passwords shown on the platform console. When empty the
	// JWT secret is used instead, so changing it later makes every password
	// stored beforehand undecryptable.
	PlatformSecret string
	// CompanyName / CompanyLabel describe the company this process serves when
	// running in multi-tenant mode. They are filled in by the tenant manager,
	// not from the environment. When CompanyName is set, the console login
	// additionally requires the operator to type the company name.
	CompanyName  string
	CompanyLabel string

	// DBHostAllowlist optionally restricts the database hosts a company may
	// point its own dedicated database at, as host names or CIDR blocks. It is
	// empty by default: in that case the per-company switch the platform
	// operator flips is the only gate, and a company may dial any public host.
	// Private, loopback and metadata addresses are refused regardless of this
	// list unless a matching entry explicitly permits them (see the BYODB
	// security constraints).
	DBHostAllowlist []string
	// DBRequireTLS refuses a self-service database whose connection does not
	// negotiate TLS.
	DBRequireTLS bool
	// DBMaxOpenConns / DBMaxIdleConns cap each tenant's dedicated-database
	// connection pool. A platform hosting many companies holds one pool per
	// company, so these stay small.
	DBMaxOpenConns int
	DBMaxIdleConns int
	// DBConnectTimeout bounds a self-service connection test and the startup
	// probe of a dedicated database.
	DBConnectTimeout time.Duration
}

// IsProduction reports whether the service runs in production mode.
func (c *Config) IsProduction() bool { return c.Env == "production" }

// IsPlatform reports whether the process serves several companies, one per
// sub-domain, from a shared root domain.
func (c *Config) IsPlatform() bool { return c.RootDomain != "" }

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
	openTimeout, err := time.ParseDuration(env("TEXTAI_OPEN_TIMEOUT", "30m"))
	if err != nil {
		return nil, fmt.Errorf("parse TEXTAI_OPEN_TIMEOUT: %w", err)
	}
	maxConcurrent, err := strconv.Atoi(env("TEXTAI_MAX_CONCURRENT", "100"))
	if err != nil {
		return nil, fmt.Errorf("parse TEXTAI_MAX_CONCURRENT: %w", err)
	}
	maxUploadMB, err := strconv.Atoi(env("TEXTAI_MAX_UPLOAD_MB", "10"))
	if err != nil {
		return nil, fmt.Errorf("parse TEXTAI_MAX_UPLOAD_MB: %w", err)
	}
	if maxUploadMB < 1 {
		maxUploadMB = 1
	}
	dbConnectTimeout, err := time.ParseDuration(env("TEXTAI_DB_CONNECT_TIMEOUT", "10s"))
	if err != nil {
		return nil, fmt.Errorf("parse TEXTAI_DB_CONNECT_TIMEOUT: %w", err)
	}
	dbMaxOpen, err := strconv.Atoi(env("TEXTAI_DB_MAX_OPEN_CONNS", "10"))
	if err != nil {
		return nil, fmt.Errorf("parse TEXTAI_DB_MAX_OPEN_CONNS: %w", err)
	}
	dbMaxIdle, err := strconv.Atoi(env("TEXTAI_DB_MAX_IDLE_CONNS", "2"))
	if err != nil {
		return nil, fmt.Errorf("parse TEXTAI_DB_MAX_IDLE_CONNS: %w", err)
	}
	if dbMaxOpen < 1 {
		dbMaxOpen = 1
	}
	if dbMaxIdle < 0 || dbMaxIdle > dbMaxOpen {
		dbMaxIdle = dbMaxOpen
	}

	cfg := &Config{
		Addr:           env("TEXTAI_ADDR", ":8080"),
		PublicURL:      strings.TrimRight(env("TEXTAI_PUBLIC_URL", "http://localhost:8080"), "/"),
		Env:            env("TEXTAI_ENV", "development"),
		JWTSecret:      []byte(env("TEXTAI_JWT_SECRET", DefaultJWTSecret)),
		JWTTTL:         ttl,
		DBPath:         env("TEXTAI_DB_PATH", "./data/textai.db"),
		AllowedOrigins: splitList(env("TEXTAI_ALLOWED_ORIGINS", "*")),
		AdminUser:      env("TEXTAI_ADMIN_USER", "admin"),
		AdminPassword:  env("TEXTAI_ADMIN_PASSWORD", DefaultAdminPassword),
		DefaultSiteKey: env("TEXTAI_DEFAULT_SITE_KEY", "demo-site"),
		DefaultSite:    env("TEXTAI_DEFAULT_SITE_NAME", "Demo Site"),
		MaxConcurrent:  maxConcurrent,
		WSIdleTimeout:  idle,
		QueueTimeout:   queueTimeout,
		OpenTimeout:    openTimeout,
		CaptchaEnabled: envBool("TEXTAI_CAPTCHA_ENABLED", true),
		UploadDir:      env("TEXTAI_UPLOAD_DIR", "./data/uploads"),
		MaxUploadBytes: int64(maxUploadMB) << 20,

		ChannelSecret:     env("TEXTAI_CHANNEL_SECRET", ""),
		ChannelWebhookURL: strings.TrimRight(env("TEXTAI_CHANNEL_WEBHOOK_URL", ""), "/"),

		RootDomain:       strings.Trim(strings.ToLower(env("TEXTAI_ROOT_DOMAIN", "")), ". "),
		TenantsFile:      env("TEXTAI_TENANTS_FILE", "./data/tenants.json"),
		TenantsDir:       env("TEXTAI_TENANTS_DIR", "./data/tenants"),
		PlatformUser:     env("TEXTAI_PLATFORM_USER", "platform"),
		PlatformPassword: env("TEXTAI_PLATFORM_PASSWORD", ""),
		PlatformSecret:   env("TEXTAI_PLATFORM_SECRET", ""),

		DBHostAllowlist:  splitRawList(env("TEXTAI_DB_HOST_ALLOWLIST", "")),
		DBRequireTLS:     envBool("TEXTAI_DB_REQUIRE_TLS", false),
		DBMaxOpenConns:   dbMaxOpen,
		DBMaxIdleConns:   dbMaxIdle,
		DBConnectTimeout: dbConnectTimeout,
	}

	if cfg.IsProduction() {
		if len(cfg.JWTSecret) < 32 {
			return nil, fmt.Errorf("TEXTAI_JWT_SECRET must be at least 32 bytes in production")
		}
		if string(cfg.JWTSecret) == DefaultJWTSecret {
			return nil, fmt.Errorf("TEXTAI_JWT_SECRET is still the built-in default; set a unique secret before running in production")
		}
	}
	if cfg.IsPlatform() && cfg.PlatformPassword == "" {
		return nil, fmt.Errorf("TEXTAI_PLATFORM_PASSWORD must be set when TEXTAI_ROOT_DOMAIN is configured")
	}
	// A wildcard origin is convenient in development but in production it lets
	// any website call the API on a visitor's behalf. Require an explicit list
	// there, matching the guidance shipped with the deployment package.
	if cfg.IsProduction() && containsWildcard(cfg.AllowedOrigins) {
		return nil, fmt.Errorf("TEXTAI_ALLOWED_ORIGINS must list explicit origins in production; \"*\" is not allowed")
	}
	if cfg.MaxConcurrent < 1 {
		cfg.MaxConcurrent = 1
	}
	return cfg, nil
}

func containsWildcard(origins []string) bool {
	for _, o := range origins {
		if o == "*" {
			return true
		}
	}
	return false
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
		{"open timeout", c.OpenTimeout.String()},
		{"captcha", strconv.FormatBool(c.CaptchaEnabled)},
		{"origins", strings.Join(c.AllowedOrigins, ", ")},
	}
	if c.IsPlatform() {
		rows = append(rows, [2]string{"root domain", c.RootDomain},
			[2]string{"platform", c.PlatformUser + " / " + mask(c.PlatformPassword)})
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

// splitRawList splits a comma separated list and keeps it empty when there is
// nothing to split. Unlike splitList it never invents a wildcard, so an unset
// allowlist stays empty — which is what makes the self-service database feature
// fail closed.
func splitRawList(v string) []string {
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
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
