package tenant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/masion/textai/internal/api"
	"github.com/masion/textai/internal/store"
)

// dbPasswordMask is what every read of the configuration returns in place of
// the password: the real secret never leaves the registry.
const dbPasswordMask = "******"

// dbGenericError is the wording a company sees when its dedicated database
// cannot be dialled. It deliberately hides the driver, host and error text so
// the self-service surface cannot be turned into an internal-network scanner.
const dbGenericError = "无法连接到该数据库，请检查主机、端口、账号与白名单设置"

// dbConfigOffMessage is what a company sees when the platform operator has
// switched its database self-service off. It tells the company to ask the
// platform rather than implying the request was malformed.
const dbConfigOffMessage = "独立数据库自助配置已被平台关闭，请联系平台管理员"

// dbConfigurator is the company-scoped write channel into the platform
// registry. It is bound to one label, so a company can only ever read or
// rewrite its own record and can never reach a sibling's.
type dbConfigurator struct {
	mgr   *Manager
	label string
}

// Status returns the masked configuration plus the live reachability.
func (d *dbConfigurator) Status(_ context.Context) (api.DBConfigView, error) {
	return d.mgr.dbStatusView(d.label), nil
}

// Test validates the allowlist and dials the candidate without persisting
// anything or switching the running instance.
func (d *dbConfigurator) Test(ctx context.Context, cand api.DBConfig) error {
	if d.mgr.dbConfigDisabled(d.label) {
		return errors.New(dbConfigOffMessage)
	}
	return d.mgr.dbTest(ctx, d.label, cand)
}

// Apply validates, tests, persists and hot-swaps the company onto the
// candidate database. mode is the migrate choice.
func (d *dbConfigurator) Apply(ctx context.Context, cand api.DBConfig, mode, actor string) error {
	if d.mgr.dbConfigDisabled(d.label) {
		return errors.New(dbConfigOffMessage)
	}
	return d.mgr.dbApply(ctx, d.label, cand, mode, actor)
}

// Clear drops the dedicated configuration and returns the company to its
// built-in SQLite file.
func (d *dbConfigurator) Clear(ctx context.Context, actor string) error {
	if d.mgr.dbConfigDisabled(d.label) {
		return errors.New(dbConfigOffMessage)
	}
	return d.mgr.dbClear(ctx, d.label, actor)
}

// dbStatusView renders the masked configuration of one company and the live
// state of its database.
func (m *Manager) dbStatusView(label string) api.DBConfigView {
	view := api.DBConfigView{Password: dbPasswordMask}
	inst, ok := m.Get(label)
	if !ok {
		// An unknown company has no switch, so the feature stays off for it.
		view.Enabled = false
		return view
	}
	// Enabled is the per-company switch the platform operator flips from the
	// platform console; the platform no longer requires a global allowlist.
	view.Enabled = inst.dbConfigOn()
	view.Configured = inst.db.driver != ""
	view.Driver = inst.db.driver
	view.Host = inst.db.host
	view.Port = inst.db.port
	view.Database = inst.db.database
	view.User = inst.db.user
	view.SSLMode = inst.db.sslmode
	if inst.health != nil {
		st := inst.health.status()
		view.State = st.State
		view.Available = st.Available
		view.Message = st.Message
		if !st.UpdatedAt.IsZero() {
			view.UpdatedAt = st.UpdatedAt.Format(time.RFC3339)
		}
	}
	return view
}

// dbTest dials the candidate database once, after the allowlist and TLS checks,
// and reports whether it is reachable. It never persists or switches anything.
func (m *Manager) dbTest(ctx context.Context, label string, cand api.DBConfig) error {
	if err := m.validateCandidate(cand); err != nil {
		return err
	}
	if !m.dbTestLimiter.Allow(label) {
		return errors.New("测试过于频繁，请稍后再试")
	}
	dsn, err := buildDSN(cand)
	if err != nil {
		return err
	}
	tctx, cancel := context.WithTimeout(ctx, m.connectTimeout())
	defer cancel()
	if err := store.Ping(tctx, store.Options{
		Driver:       cand.Driver,
		DSN:          dsn,
		MaxOpenConns: m.cfg.DBMaxOpenConns,
		MaxIdleConns: m.cfg.DBMaxIdleConns,
	}); err != nil {
		slog.Warn("company database test failed", "company", label, "driver", cand.Driver, "error", err)
		return errors.New(dbGenericError)
	}
	return nil
}

// dbApply validates the candidate, persists it to the registry and hot-swaps
// the company onto it. Any failure before the registry write leaves the current
// instance untouched.
func (m *Manager) dbApply(ctx context.Context, label string, cand api.DBConfig, mode, actor string) error {
	if mode != "none" && mode != "schema" && mode != "copy" {
		return errors.New("migrate 只能是 none / schema / copy")
	}
	if err := m.dbTest(ctx, label, cand); err != nil {
		return err
	}
	dsn, err := buildDSN(cand)
	if err != nil {
		return err
	}
	sealed, err := encryptSecret(m.credKey, dsn)
	if err != nil {
		return err
	}
	old, ok := m.Get(label)
	if !ok {
		return ErrNotFound
	}

	rec := m.recordOf(old)
	rec.DBDriver = cand.Driver
	rec.DBDSN = sealed
	rec.DBHost = cand.Host
	rec.DBPort = cand.Port
	rec.DBName = cand.Database
	rec.DBUser = cand.User
	rec.DBSSLMode = cand.SSLMode

	// A "copy" migration must land on an empty target, so the boot statements
	// are skipped and the history is moved across first.
	inst, err := m.build(ctx, rec, mode != "copy")
	if err != nil {
		return err
	}
	pctx, cancel := context.WithTimeout(ctx, m.connectTimeout())
	perr := inst.Store.Ping(pctx)
	cancel()
	if perr != nil {
		inst.discard()
		return errors.New(dbGenericError)
	}
	if mode == "copy" {
		if cerr := old.Store.CopyInto(ctx, inst.Store); cerr != nil {
			inst.discard()
			slog.Error("dedicated database copy failed", "company", label, "error", cerr)
			return errors.New("历史数据迁移失败，已保留原数据库")
		}
	}
	if err := m.install(label, inst); err != nil {
		inst.discard()
		return err
	}
	m.auditDB(dbAuditEntry{Label: label, Actor: actor, Action: "apply", Driver: cand.Driver, Host: cand.Host, Database: cand.Database})
	return nil
}

// dbClear returns a company to its built-in SQLite file.
func (m *Manager) dbClear(ctx context.Context, label, actor string) error {
	old, ok := m.Get(label)
	if !ok {
		return ErrNotFound
	}
	if old.db.driver == "" {
		return errors.New("该公司当前已使用本机数据库")
	}
	rec := m.recordOf(old)
	rec.DBDriver = ""
	rec.DBDSN = ""
	rec.DBHost = ""
	rec.DBPort = 0
	rec.DBName = ""
	rec.DBUser = ""
	rec.DBSSLMode = ""

	inst, err := m.build(ctx, rec, true)
	if err != nil {
		return err
	}
	if err := m.install(label, inst); err != nil {
		inst.discard()
		return err
	}
	m.auditDB(dbAuditEntry{Label: label, Actor: actor, Action: "clear"})
	return nil
}

// install atomically replaces the live instance of a company with a freshly
// built one and persists the new registry. On a registry write failure the old
// instance is put back, so the process state and the file never disagree.
func (m *Manager) install(label string, inst *Instance) error {
	m.mu.Lock()
	old := m.tenants[label]
	if old == nil {
		m.mu.Unlock()
		return ErrNotFound
	}
	m.tenants[label] = inst
	if err := m.saveRegistry(); err != nil {
		m.tenants[label] = old
		m.mu.Unlock()
		return err
	}
	m.mu.Unlock()

	old.retire()
	return nil
}

// connectTimeout bounds a self-service connection test and the reachability
// check that follows an apply.
func (m *Manager) connectTimeout() time.Duration {
	if m.cfg.DBConnectTimeout > 0 {
		return m.cfg.DBConnectTimeout
	}
	return 10 * time.Second
}

// validateCandidate applies the BYODB security constraints to a candidate
// connection before anything is dialled or saved.
func (m *Manager) validateCandidate(cand api.DBConfig) error {
	if cand.Driver != store.DriverPostgres && cand.Driver != store.DriverMySQL {
		return errors.New("仅支持 postgres 或 mysql 引擎")
	}
	if cand.Host == "" || cand.Database == "" || cand.User == "" {
		return errors.New("主机、数据库名与账号不能为空")
	}
	if !validDatabaseName(cand.Database) {
		return errors.New("数据库名只能包含字母、数字与下划线")
	}
	if err := m.checkAllowedHost(cand.Host); err != nil {
		return err
	}
	if m.cfg.DBRequireTLS && tlsDisabled(cand) {
		return errors.New("平台要求使用 TLS 连接，请将 sslmode/tls 设为非 disable")
	}
	return nil
}

// checkAllowedHost refuses private, loopback and metadata addresses outright so
// a company cannot point the platform at an internal service or a cloud
// metadata endpoint. When the platform has configured an allowlist the host
// must additionally appear in it; the allowlist is optional, and a matching
// entry is the only way to permit a private address on purpose.
//
// The host is resolved to concrete addresses before the check: a name that
// looks public must not be able to hide a private or metadata address behind
// DNS (an attacker can point an A record at 127.0.0.1 or 169.254.169.254).
func (m *Manager) checkAllowedHost(host string) error {
	host = strings.TrimSpace(host)
	if host == "" {
		return errors.New("数据库主机不能为空")
	}
	// An allowlist entry naming the host outright is the operator's deliberate
	// exception, so honour it before any address checks.
	for _, entry := range m.cfg.DBHostAllowlist {
		if entry = strings.TrimSpace(entry); entry != "" && strings.EqualFold(entry, host) {
			return nil
		}
	}

	ips, err := m.resolveHost(host)
	if err != nil {
		return errors.New("无法解析数据库主机，请检查主机名")
	}
	for _, ip := range ips {
		if m.cidrAllows(ip) {
			continue
		}
		if isBlockedIP(ip) {
			return errors.New("该地址属于内网或保留网段，不在平台白名单内")
		}
		if len(m.cfg.DBHostAllowlist) > 0 {
			return errors.New("目标主机不在平台白名单内")
		}
	}
	return nil
}

// resolveHost turns a host into the concrete addresses it will dial. A literal
// IP resolves to itself; any other value is looked up so the address checks
// below never operate on an unresolved name.
func (m *Manager) resolveHost(host string) ([]net.IP, error) {
	if ip := net.ParseIP(strings.Trim(host, "[]")); ip != nil {
		return []net.IP{ip}, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	addrs, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	if len(addrs) == 0 {
		return nil, errors.New("no addresses for host")
	}
	ips := make([]net.IP, 0, len(addrs))
	for _, a := range addrs {
		ips = append(ips, a.IP)
	}
	return ips, nil
}

// cidrAllows reports whether an allowlist CIDR entry covers ip.
func (m *Manager) cidrAllows(ip net.IP) bool {
	for _, entry := range m.cfg.DBHostAllowlist {
		if _, cidr, err := net.ParseCIDR(strings.TrimSpace(entry)); err == nil && cidr.Contains(ip) {
			return true
		}
	}
	return false
}

// isBlockedIP reports whether ip is an address a self-service connection must
// never reach unless it is explicitly whitelisted: loopback, link-local,
// private, carrier-grade NAT, multicast, broadcast and unspecified ranges.
func isBlockedIP(ip net.IP) bool {
	if ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsPrivate() || ip.IsUnspecified() || ip.IsMulticast() {
		return true
	}
	// 100.64.0.0/10 (carrier-grade NAT) is not covered by IsPrivate but is just
	// as unreachable-and-sensitive as an RFC1918 range. 255.255.255.255 is the
	// limited broadcast address.
	if v4 := ip.To4(); v4 != nil {
		if v4[0] == 100 && v4[1] >= 64 && v4[1] <= 127 {
			return true
		}
		if v4[0] == 255 && v4[1] == 255 && v4[2] == 255 && v4[3] == 255 {
			return true
		}
	}
	return false
}

// validDatabaseName keeps the database name to a conservative character set so
// it can be embedded in a DSN safely (and matches the "textai_<label>" shape
// the platform expects for its own managed hosts).
func validDatabaseName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_':
		default:
			return false
		}
	}
	return true
}

// tlsDisabled reports whether the candidate connection is explicitly
// unencrypted.
func tlsDisabled(cand api.DBConfig) bool {
	mode := strings.ToLower(strings.TrimSpace(cand.SSLMode))
	return mode == "disable" || mode == "false" || mode == "off"
}

// buildDSN renders the structured connection fields into the connection string
// the chosen driver expects.
func buildDSN(cand api.DBConfig) (string, error) {
	switch cand.Driver {
	case store.DriverPostgres:
		port := cand.Port
		if port == 0 {
			port = 5432
		}
		u := url.URL{
			Scheme: "postgres",
			User:   url.UserPassword(cand.User, cand.Password),
			Host:   net.JoinHostPort(cand.Host, strconv.Itoa(port)),
			Path:   "/" + cand.Database,
		}
		q := url.Values{}
		ssl := strings.TrimSpace(cand.SSLMode)
		if ssl == "" {
			ssl = "prefer"
		}
		q.Set("sslmode", ssl)
		u.RawQuery = q.Encode()
		return u.String(), nil
	case store.DriverMySQL:
		port := cand.Port
		if port == 0 {
			port = 3306
		}
		dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=utf8mb4",
			cand.User, cand.Password, net.JoinHostPort(cand.Host, strconv.Itoa(port)), cand.Database)
		switch strings.ToLower(strings.TrimSpace(cand.SSLMode)) {
		case "", "disable", "false", "off":
			// no TLS parameter
		case "prefer":
			dsn += "&tls=preferred"
		default:
			dsn += "&tls=true"
		}
		return dsn, nil
	default:
		return "", errors.New("不支持的数据库引擎")
	}
}

// dbAuditEntry is one line of the platform-side audit log. It never carries the
// password or the sealed DSN.
type dbAuditEntry struct {
	At       time.Time `json:"at"`
	Label    string    `json:"label"`
	Actor    string    `json:"actor"`
	Action   string    `json:"action"`
	Driver   string    `json:"driver,omitempty"`
	Host     string    `json:"host,omitempty"`
	Database string    `json:"database,omitempty"`
}

// auditDB appends one entry to the JSONL audit log kept beside the registry, so
// the history of database changes survives a switch of the company's own
// database. A failure to write the log is reported but never fails the caller.
func (m *Manager) auditDB(entry dbAuditEntry) {
	entry.At = time.Now().UTC()
	raw, err := json.Marshal(entry)
	if err != nil {
		return
	}
	path := filepath.Join(filepath.Dir(m.file), "db-config-audit.jsonl")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		slog.Warn("write database audit log failed", "error", err)
		return
	}
	defer func() { _ = f.Close() }()
	if _, err := f.Write(append(raw, '\n')); err != nil {
		slog.Warn("write database audit log failed", "error", err)
	}
}
