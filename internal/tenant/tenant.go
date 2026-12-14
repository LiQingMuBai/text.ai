// Package tenant turns the single-tenant server into a per-company platform:
// every company lives on its own sub-domain (`<company>.<root-domain>`) and
// gets an isolated SQLite database, hub, router and JWT signer, while the bare
// root domain serves the platform console that provisions those companies.
//
// Isolation is achieved by "siloing" rather than by adding a tenant column to
// every query: a company simply is a separate Service instance, so no business
// code has to learn about tenants at all.
package tenant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/masion/textai/internal/api"
	"github.com/masion/textai/internal/auth"
	"github.com/masion/textai/internal/captcha"
	"github.com/masion/textai/internal/config"
	"github.com/masion/textai/internal/hub"
	"github.com/masion/textai/internal/id"
	"github.com/masion/textai/internal/model"
	"github.com/masion/textai/internal/ratelimit"
	"github.com/masion/textai/internal/routing"
	"github.com/masion/textai/internal/service"
	"github.com/masion/textai/internal/store"
)

// Kind tells the HTTP router what a matched host is.
type Kind int

const (
	// KindPlatform is the bare root domain, hosting the platform console.
	KindPlatform Kind = iota
	// KindCompany is a company sub-domain, hosting its own console.
	KindCompany
)

// ErrExists is returned when a company label is already registered.
var ErrExists = errors.New("tenant: company already exists")

// ErrNotFound is returned when a company label is unknown.
var ErrNotFound = errors.New("tenant: company not found")

// ErrNoCredential is returned when a company has no administrator password on
// file, which is the case for companies provisioned before the console started
// keeping credentials.
var ErrNoCredential = errors.New("tenant: no administrator credential on file")

// labelPattern accepts the labels we are willing to turn into a DNS name.
var labelPattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,28}[a-z0-9])?$`)

// maxCompanyName caps a company display name, counted in characters. It matches
// the maxlength enforced by the console form.
const maxCompanyName = 60

// reservedLabels cannot be handed to a company because they are either used by
// the platform itself or would shadow common infrastructure host names.
var reservedLabels = map[string]bool{
	"www": true, "admin": true, "api": true, "app": true, "platform": true,
	"mail": true, "smtp": true, "imap": true, "pop": true, "ftp": true,
	"static": true, "assets": true, "cdn": true, "ws": true, "dev": true,
	"test": true, "staging": true, "ns": true, "ns1": true, "ns2": true,
}

// Target is the outcome of a host lookup.
type Target struct {
	Kind  Kind
	API   http.Handler
	Label string
}

// Instance is everything one company owns. Nothing is shared with a sibling
// company, which is what makes the isolation complete.
type Instance struct {
	Label     string
	CreatedAt time.Time

	// AdminUser is the login of the company's first administrator and
	// adminPass is that account's password sealed with the platform key. Both
	// are surfaced on the platform console; adminPass stays encrypted at rest.
	AdminUser string
	adminPass string

	// policy carries the company's mutable state (display name, subscription
	// expiry and seat limit). It is embedded through a pointer so copying an
	// Instance never copies a lock; the promoted CompanyName method therefore
	// always reports the live name.
	*policy

	cfg     *config.Config
	Store   *store.Store
	Service *service.Service
	API     http.Handler
}

// policy is the mutable subscription state of one company. A single value is
// shared by the company's Service (which enforces it) and the platform console
// (which renews it), so both sides always agree.
type policy struct {
	mu        sync.RWMutex
	name      string
	expiresAt time.Time
	seatLimit int
}

func newPolicy(name string, expiresAt time.Time, seatLimit int) *policy {
	return &policy{name: name, expiresAt: expiresAt, seatLimit: seatLimit}
}

// CompanyName reports the display name of the company. It lives here, rather
// than in the immutable configuration, so the platform console can rename a
// company without a restart and the console login gate sees the new name.
func (p *policy) CompanyName() string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.name
}

// setName replaces the display name.
func (p *policy) setName(name string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.name = name
}

// SeatLimit reports how many operator accounts the company may hold. A value
// <= 0 means unlimited.
func (p *policy) SeatLimit() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.seatLimit
}

// Expired reports whether a dated subscription has lapsed. A zero expiry means
// the company never expires.
func (p *policy) Expired() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return !p.expiresAt.IsZero() && time.Now().UTC().After(p.expiresAt)
}

// state returns a consistent snapshot of the expiry and seat limit.
func (p *policy) state() (time.Time, int) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.expiresAt, p.seatLimit
}

// renew extends the subscription by the given number of months, counting from
// the current expiry when it is still in the future, otherwise from now.
func (p *policy) renew(months int) time.Time {
	p.mu.Lock()
	defer p.mu.Unlock()
	base := p.expiresAt
	now := time.Now().UTC()
	if base.IsZero() || base.Before(now) {
		base = now
	}
	p.expiresAt = base.AddDate(0, months, 0)
	return p.expiresAt
}

// setSeatLimit replaces the seat cap.
func (p *policy) setSeatLimit(limit int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.seatLimit = limit
}

// Manager owns the registry of companies and resolves an incoming host to
// either the platform console or a company instance.
type Manager struct {
	cfg     *config.Config
	tokens  *auth.Manager
	dir     string
	file    string
	plat    http.Handler
	credKey []byte
	// loginLimiter throttles credential guessing on the platform login.
	loginLimiter *ratelimit.Limiter
	// captchas issues the arithmetic challenges shown on the platform login.
	captchas *captcha.Store

	mu      sync.RWMutex
	tenants map[string]*Instance
	order   []string
}

// registryRecord is the on-disk shape of one company.
type registryRecord struct {
	Label     string    `json:"label"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
	// ExpiresAt is when the subscription lapses. The zero value means the
	// company never expires (legacy records created before expiry existed).
	ExpiresAt time.Time `json:"expiresAt"`
	// SeatLimit caps the number of operator accounts; 0 means unlimited.
	SeatLimit int `json:"seatLimit"`
	// AdminUser is the company administrator's login and AdminPass the same
	// account's password sealed with the platform key (base64 AES-GCM). They
	// are absent on records written before credentials were kept.
	AdminUser string `json:"adminUser,omitempty"`
	AdminPass string `json:"adminPass,omitempty"`
}

// New loads the registry and builds one instance per provisioned company.
func New(ctx context.Context, cfg *config.Config) (*Manager, error) {
	m := &Manager{
		cfg:          cfg,
		tokens:       auth.New(cfg.JWTSecret, cfg.JWTTTL),
		dir:          cfg.TenantsDir,
		file:         cfg.TenantsFile,
		credKey:      deriveCredentialKey(credentialSecret(cfg)),
		loginLimiter: ratelimit.New(10, time.Minute),
		captchas:     captcha.NewStore(),
		tenants:      make(map[string]*Instance),
	}
	if err := os.MkdirAll(m.dir, 0o755); err != nil {
		return nil, fmt.Errorf("create tenants directory: %w", err)
	}

	records, err := m.loadRegistry()
	if err != nil {
		return nil, err
	}
	for _, rec := range records {
		inst, err := m.build(ctx, rec)
		if err != nil {
			return nil, fmt.Errorf("open company %q: %w", rec.Label, err)
		}
		m.tenants[rec.Label] = inst
		m.order = append(m.order, rec.Label)
	}

	m.plat = m.platformHandler()
	return m, nil
}

// PlatformHandler serves the platform console API on the root domain.
func (m *Manager) PlatformHandler() http.Handler { return m.plat }

// Resolve maps a request host to the platform or a company instance.
func (m *Manager) Resolve(host string) (Target, bool) {
	host = strings.ToLower(stripPort(host))
	root := strings.ToLower(m.cfg.RootDomain)
	if host == root || host == "www."+root {
		return Target{Kind: KindPlatform, API: m.plat}, true
	}
	suffix := "." + root
	if !strings.HasSuffix(host, suffix) {
		return Target{}, false
	}
	label := strings.TrimSuffix(host, suffix)
	if label == "" || strings.Contains(label, ".") {
		return Target{}, false
	}
	m.mu.RLock()
	inst := m.tenants[label]
	m.mu.RUnlock()
	if inst == nil {
		return Target{}, false
	}
	return Target{Kind: KindCompany, API: inst.API, Label: label}, true
}

// List returns the provisioned companies in creation order.
func (m *Manager) List() []Instance {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Instance, 0, len(m.order))
	for _, label := range m.order {
		if inst := m.tenants[label]; inst != nil {
			out = append(out, *inst)
		}
	}
	return out
}

// Get returns one company by label.
func (m *Manager) Get(label string) (*Instance, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	inst, ok := m.tenants[strings.ToLower(strings.TrimSpace(label))]
	return inst, ok
}

// Create provisions a new company: a fresh database, an administrator account
// and a sub-domain entry in the registry. months sets the subscription length
// and seatLimit caps the operator accounts the company may create.
func (m *Manager) Create(ctx context.Context, label, name, adminUser, adminPassword string, months, seatLimit int) (*Instance, error) {
	label = strings.ToLower(strings.TrimSpace(label))
	name = strings.TrimSpace(name)
	if err := ValidateLabel(label); err != nil {
		return nil, err
	}
	if name == "" {
		name = label
	}
	if months <= 0 {
		return nil, errors.New("请选择公司号有效期（3、6 或 12 个月）")
	}
	if seatLimit < 0 {
		seatLimit = 0
	}
	adminUser = strings.TrimSpace(adminUser)
	if adminUser == "" {
		adminUser = "admin"
	}
	if len(adminPassword) < 6 {
		return nil, errors.New("管理员密码至少 6 位")
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.tenants[label]; ok {
		return nil, ErrExists
	}

	now := time.Now().UTC()
	sealed, err := encryptSecret(m.credKey, adminPassword)
	if err != nil {
		return nil, err
	}
	rec := registryRecord{
		Label:     label,
		Name:      name,
		CreatedAt: now,
		ExpiresAt: now.AddDate(0, months, 0),
		SeatLimit: seatLimit,
		AdminUser: adminUser,
		AdminPass: sealed,
	}
	inst, err := m.build(ctx, rec)
	if err != nil {
		return nil, err
	}
	if err := seedCompany(ctx, inst, adminUser, adminPassword); err != nil {
		_ = inst.Store.Close()
		return nil, err
	}

	m.tenants[label] = inst
	m.order = append(m.order, label)
	if err := m.saveRegistry(); err != nil {
		delete(m.tenants, label)
		m.order = m.order[:len(m.order)-1]
		return nil, err
	}
	return inst, nil
}

// Renew extends a company subscription by the given number of months and
// persists the new expiry.
func (m *Manager) Renew(label string, months int) (*Instance, error) {
	if months <= 0 {
		return nil, errors.New("续期月数必须大于 0")
	}
	label = strings.ToLower(strings.TrimSpace(label))
	m.mu.Lock()
	defer m.mu.Unlock()
	inst, ok := m.tenants[label]
	if !ok {
		return nil, ErrNotFound
	}
	inst.renew(months)
	if err := m.saveRegistry(); err != nil {
		return nil, err
	}
	return inst, nil
}

// SetSeatLimit changes how many operator accounts a company may create. A
// limit of 0 means unlimited.
func (m *Manager) SetSeatLimit(label string, limit int) (*Instance, error) {
	if limit < 0 {
		return nil, errors.New("子账号上限不能为负数")
	}
	label = strings.ToLower(strings.TrimSpace(label))
	m.mu.Lock()
	defer m.mu.Unlock()
	inst, ok := m.tenants[label]
	if !ok {
		return nil, ErrNotFound
	}
	inst.setSeatLimit(limit)
	if err := m.saveRegistry(); err != nil {
		return nil, err
	}
	return inst, nil
}

// Rename replaces a company's display name. The label is immutable, so the
// sub-domain, the console URL and the company database never move: only the
// name shown on the platform console and accepted at the company login changes.
func (m *Manager) Rename(label, name string) (*Instance, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("公司名称不能为空")
	}
	if utf8.RuneCountInString(name) > maxCompanyName {
		return nil, fmt.Errorf("公司名称最多 %d 个字符", maxCompanyName)
	}
	label = strings.ToLower(strings.TrimSpace(label))
	m.mu.Lock()
	defer m.mu.Unlock()
	inst, ok := m.tenants[label]
	if !ok {
		return nil, ErrNotFound
	}
	inst.setName(name)
	if err := m.saveRegistry(); err != nil {
		inst.setName(inst.cfg.CompanyName)
		return nil, err
	}
	return inst, nil
}

// ResetAdminPassword replaces the password of one of a company's administrator
// accounts. The platform operator uses it when a company loses access to its
// own console.
func (m *Manager) ResetAdminPassword(ctx context.Context, label, username, password string) error {
	label = strings.ToLower(strings.TrimSpace(label))
	username = strings.TrimSpace(username)
	if username == "" {
		username = "admin"
	}
	if len(password) < 6 {
		return errors.New("管理员密码至少 6 位")
	}
	m.mu.RLock()
	inst := m.tenants[label]
	m.mu.RUnlock()
	if inst == nil {
		return ErrNotFound
	}
	agent, _, err := inst.Store.AgentByUsername(ctx, username)
	if err != nil {
		return errors.New("未找到该管理员账号")
	}
	if agent.Role != "admin" {
		return errors.New("该账号不是管理员")
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	if err := inst.Store.SetAgentPassword(ctx, agent.ID, hash); err != nil {
		return err
	}
	// Keep the console's copy in step with the new password so the operator
	// can read it back instead of re-issuing yet another reset.
	sealed, err := encryptSecret(m.credKey, password)
	if err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	inst.AdminUser = username
	inst.adminPass = sealed
	return m.saveRegistry()
}

// AdminCredential returns the administrator login kept for a company and the
// decrypted password. It reports ErrNoCredential for companies provisioned
// before credentials were kept.
func (m *Manager) AdminCredential(label string) (string, string, error) {
	inst, ok := m.Get(label)
	if !ok {
		return "", "", ErrNotFound
	}
	password, err := decryptSecret(m.credKey, inst.adminPass)
	if err != nil {
		return "", "", err
	}
	user := inst.AdminUser
	if user == "" {
		user = "admin"
	}
	return user, password, nil
}

// Delete unregisters a company and closes its database. The database file is
// left on disk so an accidental removal can be recovered by hand.
func (m *Manager) Delete(label string) error {
	label = strings.ToLower(strings.TrimSpace(label))
	m.mu.Lock()
	defer m.mu.Unlock()

	inst, ok := m.tenants[label]
	if !ok {
		return ErrNotFound
	}
	if err := inst.Store.Close(); err != nil {
		return err
	}
	delete(m.tenants, label)
	for i, l := range m.order {
		if l == label {
			m.order = append(m.order[:i], m.order[i+1:]...)
			break
		}
	}
	return m.saveRegistry()
}

// SweepQueued runs the queue timeout sweep on every company.
func (m *Manager) SweepQueued(ctx context.Context) {
	for _, inst := range m.List() {
		inst.Service.SweepQueued(ctx)
	}
}

// Close releases every company database.
func (m *Manager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	var firstErr error
	for _, inst := range m.tenants {
		if err := inst.Store.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// ValidateLabel rejects labels that cannot become a safe sub-domain.
func ValidateLabel(label string) error {
	if !labelPattern.MatchString(label) {
		return errors.New("公司标识只能包含小写字母、数字和连字符，长度 1-30")
	}
	if reservedLabels[label] {
		return fmt.Errorf("标识 %q 是保留字，请换一个", label)
	}
	return nil
}

// build assembles the isolated stack backing one company.
func (m *Manager) build(ctx context.Context, rec registryRecord) (*Instance, error) {
	tcfg := *m.cfg
	tcfg.DBPath = filepath.Join(m.dir, rec.Label+".db")
	tcfg.PublicURL = m.companyURL(rec.Label)
	tcfg.CompanyName = rec.Name
	tcfg.CompanyLabel = rec.Label

	st, err := store.Open(ctx, store.Options{Driver: store.DriverSQLite, DSN: tcfg.DBPath})
	if err != nil {
		return nil, err
	}
	if err := st.ResetAgentStatuses(ctx); err != nil {
		_ = st.Close()
		return nil, err
	}
	if err := st.EnsureSite(ctx, tcfg.DefaultSiteKey, rec.Name); err != nil {
		_ = st.Close()
		return nil, err
	}

	connections := hub.New(nil, nil)
	router := routing.New(st, connections)
	tokens := auth.New(deriveSecret(m.cfg.JWTSecret, rec.Label), tcfg.JWTTTL)
	core := service.New(&tcfg, st, connections, router, tokens)
	pol := newPolicy(rec.Name, rec.ExpiresAt, rec.SeatLimit)
	core.SetPolicy(pol)
	handler := api.New(&tcfg, core, tokens)

	return &Instance{
		Label:     rec.Label,
		CreatedAt: rec.CreatedAt,
		AdminUser: rec.AdminUser,
		adminPass: rec.AdminPass,
		policy:    pol,
		cfg:       &tcfg,
		Store:     st,
		Service:   core,
		API:       handler.Handler(),
	}, nil
}

// seedCompany writes the first administrator account of a freshly created
// company. It is a no-op when the company already has an account.
func seedCompany(ctx context.Context, inst *Instance, adminUser, adminPassword string) error {
	count, err := inst.Store.AgentCount(ctx)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	hash, err := auth.HashPassword(adminPassword)
	if err != nil {
		return err
	}
	return inst.Store.CreateAgent(ctx, model.Agent{
		ID:            id.New("agt"),
		Username:      adminUser,
		DisplayName:   "管理员",
		Role:          "admin",
		Status:        model.StatusOffline,
		MaxConcurrent: inst.cfg.MaxConcurrent,
		CreatedAt:     time.Now().UTC(),
	}, hash)
}

// companyURL renders the public base URL of a company console.
func (m *Manager) companyURL(label string) string {
	scheme := "https"
	if u, err := url.Parse(m.cfg.PublicURL); err == nil && u.Scheme != "" {
		scheme = u.Scheme
	}
	return scheme + "://" + label + "." + m.cfg.RootDomain
}

// deriveSecret gives every company its own signing key so a token minted for
// one console cannot even be parsed by another.
func deriveSecret(base []byte, label string) []byte {
	out := make([]byte, 0, len(base)+1+len(label))
	out = append(out, base...)
	out = append(out, ':')
	out = append(out, label...)
	return out
}

// loadRegistry reads the JSON registry, treating a missing file as empty.
func (m *Manager) loadRegistry() ([]registryRecord, error) {
	raw, err := os.ReadFile(filepath.Clean(m.file))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read tenants registry: %w", err)
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		return nil, nil
	}
	var records []registryRecord
	if err := json.Unmarshal(raw, &records); err != nil {
		return nil, fmt.Errorf("parse tenants registry: %w", err)
	}
	sort.SliceStable(records, func(i, j int) bool {
		return records[i].CreatedAt.Before(records[j].CreatedAt)
	})
	return records, nil
}

// saveRegistry persists the registry atomically (write + rename).
func (m *Manager) saveRegistry() error {
	records := make([]registryRecord, 0, len(m.order))
	for _, label := range m.order {
		if inst := m.tenants[label]; inst != nil {
			expires, seats := inst.state()
			records = append(records, registryRecord{
				Label:     inst.Label,
				Name:      inst.CompanyName(),
				CreatedAt: inst.CreatedAt,
				ExpiresAt: expires,
				SeatLimit: seats,
				AdminUser: inst.AdminUser,
				AdminPass: inst.adminPass,
			})
		}
	}
	raw, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return err
	}
	if dir := filepath.Dir(m.file); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	tmp := m.file + ".tmp"
	// 0600: the registry carries the sealed administrator passwords.
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, m.file)
}

// stripPort removes the `:port` suffix from a Host header.
func stripPort(host string) string {
	if h, _, err := net.SplitHostPort(host); err == nil {
		return h
	}
	return host
}
