package tenant

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/masion/textai/internal/captcha"
	"github.com/masion/textai/internal/id"
	"github.com/masion/textai/internal/ratelimit"
)

// Platform console API. It lives on the bare root domain and is guarded by the
// TEXTAI_PLATFORM_USER / TEXTAI_PLATFORM_PASSWORD credentials, which are
// deliberately different from any company administrator.

// platformRole is the JWT role issued to the platform operator.
const platformRole = "platform"

// companyView is the JSON shape returned to the platform console.
type companyView struct {
	Label string `json:"label"`
	Name  string `json:"name"`
	URL   string `json:"url"`
	// AdminUser is the company administrator's login, shown so the operator
	// knows whose password the console can reveal. The password itself is not
	// part of the list payload; it is fetched per company on demand.
	AdminUser string `json:"adminUser"`
	CreatedAt string `json:"createdAt"`
	ExpiresAt string `json:"expiresAt"`
	// DaysLeft is how many whole days remain before the subscription lapses,
	// clamped at zero. It is only meaningful when ExpiresAt is set.
	DaysLeft  int  `json:"daysLeft"`
	Expired   bool `json:"expired"`
	Agents    int  `json:"agents"`
	Seats     int  `json:"seats"`
	SeatLimit int  `json:"seatLimit"`

	// DBDriver is empty for the built-in SQLite file, otherwise "postgres" or
	// "mysql". DBStatus is the reachability snapshot (sqlite / online /
	// degraded / down) and DBMessage its sanitised explanation. They are read
	// only and never expose the connection string.
	DBDriver  string `json:"dbDriver"`
	DBStatus  string `json:"dbStatus"`
	DBMessage string `json:"dbMessage,omitempty"`
	// DBConfigEnabled is the per-company switch that gates the company's own
	// database self-service. The platform console renders it as a toggle.
	DBConfigEnabled bool `json:"dbConfigEnabled"`
}

func (m *Manager) platformHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/platform/mode", m.handleMode)
	mux.HandleFunc("GET /api/v1/platform/captcha", m.handlePlatformCaptcha)
	mux.HandleFunc("POST /api/v1/platform/login", m.handlePlatformLogin)
	mux.HandleFunc("GET /api/v1/platform/tenants", m.requirePlatform(m.handleListCompanies))
	mux.HandleFunc("POST /api/v1/platform/tenants", m.requirePlatform(m.handleCreateCompany))
	mux.HandleFunc("POST /api/v1/platform/tenants/{label}/renew", m.requirePlatform(m.handleRenewCompany))
	mux.HandleFunc("POST /api/v1/platform/tenants/{label}/name", m.requirePlatform(m.handleRenameCompany))
	mux.HandleFunc("POST /api/v1/platform/tenants/{label}/seat-limit", m.requirePlatform(m.handleSetSeatLimit))
	mux.HandleFunc("POST /api/v1/platform/tenants/{label}/password", m.requirePlatform(m.handleResetAdminPassword))
	mux.HandleFunc("GET /api/v1/platform/tenants/{label}/credential", m.requirePlatform(m.handleShowCredential))
	mux.HandleFunc("POST /api/v1/platform/tenants/{label}/db-clear", m.requirePlatform(m.handleClearCompanyDB))
	mux.HandleFunc("POST /api/v1/platform/tenants/{label}/db-config", m.requirePlatform(m.handleSetDBConfig))
	mux.HandleFunc("DELETE /api/v1/platform/tenants/{label}", m.requirePlatform(m.handleDeleteCompany))
	mux.HandleFunc("GET /api/v1/health", m.handleMode)
	return m.cors(mux)
}

// cors answers cross-origin requests for the platform console. Unlike the
// company API the console is always served from the root domain itself, so it
// needs no cross-origin access: an Origin is only echoed back when it is
// explicitly listed in TEXTAI_ALLOWED_ORIGINS. A bare "*" is intentionally not
// honoured here, so a default deployment never reflects arbitrary sites.
func (m *Manager) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); origin != "" && m.originAllowed(origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Add("Vary", "Origin")
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.Header().Set("Access-Control-Max-Age", "600")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// originAllowed reports whether the platform console may answer a cross-origin
// request from origin, matching only the explicitly configured origins.
func (m *Manager) originAllowed(origin string) bool {
	for _, allowed := range m.cfg.AllowedOrigins {
		if allowed == "*" {
			continue
		}
		if strings.EqualFold(allowed, origin) {
			return true
		}
	}
	return false
}

func (m *Manager) requirePlatform(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, err := m.tokens.Parse(bearerToken(r))
		if err != nil || claims.Role != platformRole {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"code": "invalid_token", "message": "platform authentication required"})
			return
		}
		// Single sign-on: only the operator's newest token is honoured, so a
		// console that signed in elsewhere is refused here and returns to login.
		if !m.sessionValid(claims.ID) {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"code": "session_superseded", "message": "this account signed in somewhere else"})
			return
		}
		next(w, r)
	}
}

// sessionValid reports whether a platform token carrying sessionID is still the
// operator's active login. A token without a session id, or a manager with no
// recorded session (for instance right after a restart), is accepted, so the
// rule can never lock the operator out.
func (m *Manager) sessionValid(sessionID string) bool {
	m.sessionMu.Lock()
	current := m.session
	m.sessionMu.Unlock()
	if current == "" {
		return true
	}
	return current == sessionID
}

// handleMode lets the console detect it is talking to the platform host.
func (m *Manager) handleMode(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"platform":   true,
		"rootDomain": m.cfg.RootDomain,
	})
}

// handlePlatformCaptcha hands out a fresh arithmetic challenge rendered as an
// SVG for the platform login form. When the deployment disables captchas the
// console is told to hide the field entirely.
func (m *Manager) handlePlatformCaptcha(w http.ResponseWriter, _ *http.Request) {
	if !m.cfg.CaptchaEnabled {
		writeJSON(w, http.StatusOK, map[string]any{"enabled": false})
		return
	}
	id, svg := m.captchas.Issue()
	writeJSON(w, http.StatusOK, map[string]any{
		"enabled":   true,
		"id":        id,
		"image":     svg,
		"expiresIn": int(captcha.TTL.Seconds()),
	})
}

func (m *Manager) handlePlatformLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username      string `json:"username"`
		Password      string `json:"password"`
		CaptchaID     string `json:"captchaId"`
		CaptchaAnswer string `json:"captchaAnswer"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": "bad_request", "message": "invalid JSON body"})
		return
	}
	ip := ratelimit.ClientIP(r)
	if !m.loginLimiter.Allow(ip) {
		writeJSON(w, http.StatusTooManyRequests, map[string]any{"code": "rate_limited", "message": "too many login attempts, please try again later"})
		return
	}
	if m.cfg.CaptchaEnabled && !m.captchas.Verify(req.CaptchaID, req.CaptchaAnswer) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": "invalid_captcha", "message": "verification code is invalid or expired"})
		return
	}
	userOK := subtle.ConstantTimeCompare([]byte(strings.TrimSpace(req.Username)), []byte(m.cfg.PlatformUser)) == 1
	passOK := subtle.ConstantTimeCompare([]byte(req.Password), []byte(m.cfg.PlatformPassword)) == 1
	if !userOK || !passOK {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"code": "invalid_credentials", "message": "invalid username or password"})
		return
	}
	m.loginLimiter.Reset(ip)
	// Single sign-on: every sign-in gets a fresh session id and becomes the
	// operator's only active login, superseding any console still holding the
	// previous token.
	sessionID := id.New("sess")
	token, expires, err := m.tokens.IssueSession(platformRole, platformRole, sessionID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"code": "login_failed", "message": "could not issue token"})
		return
	}
	m.sessionMu.Lock()
	m.session = sessionID
	m.sessionMu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"token":      token,
		"expiresAt":  expires,
		"user":       m.cfg.PlatformUser,
		"rootDomain": m.cfg.RootDomain,
	})
}

func (m *Manager) handleListCompanies(w http.ResponseWriter, r *http.Request) {
	instances := m.List()
	out := make([]companyView, 0, len(instances))
	for i := range instances {
		out = append(out, m.viewOf(r, &instances[i]))
	}
	writeJSON(w, http.StatusOK, map[string]any{"companies": out, "rootDomain": m.cfg.RootDomain})
}

// viewOf renders one company for the platform console, including its
// subscription state and how many seats it currently consumes.
func (m *Manager) viewOf(r *http.Request, inst *Instance) companyView {
	agents, err := inst.Store.AgentCount(r.Context())
	if err != nil {
		slog.Warn("count agents failed", "company", inst.Label, "error", err)
	}
	seats, err := inst.Store.CountSeats(r.Context())
	if err != nil {
		slog.Warn("count seats failed", "company", inst.Label, "error", err)
	}
	expires, seatLimit := inst.state()
	view := companyView{
		Label:     inst.Label,
		Name:      inst.CompanyName(),
		URL:       m.companyURL(inst.Label),
		AdminUser: inst.AdminUser,
		CreatedAt: inst.CreatedAt.UTC().Format("2006-01-02"),
		Agents:    agents,
		Seats:     seats,
		SeatLimit: seatLimit,
	}
	if inst.health != nil {
		status := inst.health.status()
		view.DBDriver = status.Driver
		view.DBStatus = status.State
		view.DBMessage = status.Message
	}
	view.DBConfigEnabled = inst.dbConfigOn()
	if !expires.IsZero() {
		view.ExpiresAt = expires.UTC().Format("2006-01-02")
		view.Expired = time.Now().UTC().After(expires)
		if days := int(expires.Sub(time.Now().UTC()).Hours() / 24); days > 0 {
			view.DaysLeft = days
		}
	}
	return view
}

func (m *Manager) handleCreateCompany(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Label     string `json:"label"`
		Name      string `json:"name"`
		Username  string `json:"username"`
		Password  string `json:"password"`
		Months    int    `json:"months"`
		SeatLimit int    `json:"seatLimit"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": "bad_request", "message": "invalid JSON body"})
		return
	}
	inst, err := m.Create(r.Context(), req.Label, req.Name, req.Username, req.Password, req.Months, req.SeatLimit)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"code": "create_failed", "message": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, m.viewOf(r, inst))
}

func (m *Manager) handleRenewCompany(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Months int `json:"months"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": "bad_request", "message": "invalid JSON body"})
		return
	}
	inst, err := m.Renew(r.PathValue("label"), req.Months)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": "renew_failed", "message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, m.viewOf(r, inst))
}

// handleRenameCompany changes a company's display name. The sub-domain label is
// immutable, so the console URL never moves; only the name shown on the console
// and required at the company login changes.
func (m *Manager) handleRenameCompany(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": "bad_request", "message": "invalid JSON body"})
		return
	}
	inst, err := m.Rename(r.PathValue("label"), req.Name)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": "rename_failed", "message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, m.viewOf(r, inst))
}

func (m *Manager) handleSetSeatLimit(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SeatLimit int `json:"seatLimit"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": "bad_request", "message": "invalid JSON body"})
		return
	}
	inst, err := m.SetSeatLimit(r.PathValue("label"), req.SeatLimit)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": "seat_limit_failed", "message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, m.viewOf(r, inst))
}

func (m *Manager) handleResetAdminPassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": "bad_request", "message": "invalid JSON body"})
		return
	}
	if err := m.ResetAdminPassword(r.Context(), r.PathValue("label"), req.Username, req.Password); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": "reset_password_failed", "message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

// handleShowCredential reveals one company's administrator login and the
// decrypted password behind the platform key. It is a separate call so the
// bulk company list never carries plaintext passwords.
func (m *Manager) handleShowCredential(w http.ResponseWriter, r *http.Request) {
	user, password, err := m.AdminCredential(r.PathValue("label"))
	if errors.Is(err, ErrNoCredential) {
		writeJSON(w, http.StatusNotFound, map[string]any{"code": "no_credential", "message": "该公司未留存管理员密码，请先重置一次"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"code": "credential_failed", "message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"username": user, "password": password})
}

func (m *Manager) handleDeleteCompany(w http.ResponseWriter, r *http.Request) {
	if err := m.Delete(r.PathValue("label")); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"code": "delete_failed", "message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "deleted"})
}

// handleClearCompanyDB is the platform-side emergency escape hatch (§8.5). It
// reverts one company to its built-in SQLite file so an operator can unlock a
// company that misconfigured its dedicated database and can no longer sign in
// to fix it itself. It writes only the registry, never touches the remote
// database.
func (m *Manager) handleClearCompanyDB(w http.ResponseWriter, r *http.Request) {
	if err := m.dbClear(r.Context(), r.PathValue("label"), platformRole); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, ErrNotFound) {
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]any{"code": "db_clear_failed", "message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "cleared"})
}

// handleSetDBConfig turns one company's own database self-service on or off.
// It only flips the switch in the registry: a dedicated database already in
// use keeps running, so the operator can close the door without an outage.
func (m *Manager) handleSetDBConfig(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"code": "bad_request", "message": "invalid JSON body"})
		return
	}
	inst, err := m.SetDBConfigEnabled(r.PathValue("label"), req.Enabled)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, ErrNotFound) {
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]any{"code": "db_config_failed", "message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, m.viewOf(r, inst))
}

// bearerToken reads the platform token from the Authorization header. Query
// parameters are deliberately ignored so a token can never leak through a URL
// (logs, referrers or browser history).
func bearerToken(r *http.Request) string {
	header := r.Header.Get("Authorization")
	if len(header) > 7 && strings.EqualFold(header[:7], "Bearer ") {
		return strings.TrimSpace(header[7:])
	}
	return ""
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		slog.Debug("write response failed", "error", err)
	}
}
