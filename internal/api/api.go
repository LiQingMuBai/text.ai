// Package api exposes the HTTP surface of TextAI: the REST endpoints used by
// the agent console, the public endpoints used by the visitor widget and the
// websocket endpoint carrying realtime traffic.
package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"github.com/masion/textai/internal/auth"
	"github.com/masion/textai/internal/captcha"
	"github.com/masion/textai/internal/config"
	"github.com/masion/textai/internal/model"
	"github.com/masion/textai/internal/ratelimit"
	"github.com/masion/textai/internal/service"
	"github.com/masion/textai/internal/store"
)

// widgetVersion is appended to the widget.js URL as a cache-busting query
// parameter. Bump it whenever the visitor SDK changes so third-party sites
// always fetch the latest build instead of a stale browser-cached copy.
const widgetVersion = "20261226e"

// API wires the HTTP layer to the service core.
type API struct {
	cfg      *config.Config
	svc      *service.Service
	tokens   *auth.Manager
	captchas *captcha.Store
	upgrader websocket.Upgrader
	// loginLimiter throttles credential guessing on /auth/login per client IP.
	loginLimiter *ratelimit.Limiter
	// leadLimiter throttles public lead submissions per client IP.
	leadLimiter *ratelimit.Limiter
	// visitorLimiter throttles new visitor sessions per client IP so a caller
	// cannot farm tokens (or flood the console with empty conversations).
	visitorLimiter *ratelimit.Limiter
	// uploadLimiter throttles image uploads per client IP so a public caller
	// cannot fill the attachment directory and exhaust disk.
	uploadLimiter *ratelimit.Limiter
	// db is the tenant-scoped write channel into the platform registry that
	// lets a company configure its own dedicated database. It is nil in a
	// single-tenant deployment, where the feature does not apply.
	db DBConfigurator
	// health reports whether the company's dedicated database is unreachable,
	// so every request can fail fast with a uniform error. It is nil when the
	// company uses its built-in SQLite file.
	health DBHealth
}

// New builds the API layer. db and health are nil in the classic single-tenant
// deployment, which disables the dedicated-database self-service surface.
func New(cfg *config.Config, svc *service.Service, tokens *auth.Manager, db DBConfigurator, health DBHealth) *API {
	a := &API{
		cfg:            cfg,
		svc:            svc,
		tokens:         tokens,
		captchas:       captcha.NewStore(),
		loginLimiter:   ratelimit.New(10, time.Minute),
		leadLimiter:    ratelimit.New(5, time.Minute),
		visitorLimiter: ratelimit.New(30, time.Minute),
		uploadLimiter:  ratelimit.New(20, time.Minute),
		db:             db,
		health:         health,
	}
	a.upgrader = a.newUpgrader()
	return a
}

type agentHandler func(w http.ResponseWriter, r *http.Request, agent model.Agent)

// Handler returns the fully decorated HTTP handler, including CORS.
func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/health", a.handleHealth)
	mux.HandleFunc("GET /api/v1/widget/config", a.handleWidgetConfig)
	mux.HandleFunc("POST /api/v1/visitor/session", a.handleVisitorSession)
	mux.HandleFunc("POST /api/v1/visitor/rating", a.handleVisitorRating)
	mux.HandleFunc("POST /api/v1/upload", a.handleUpload)
	mux.HandleFunc("GET /api/v1/uploads/{name}", a.handleServeUpload)
	mux.HandleFunc("POST /api/v1/auth/login", a.handleLogin)
	mux.HandleFunc("GET /api/v1/auth/captcha", a.handleCaptcha)
	mux.HandleFunc("GET /api/v1/auth/me", a.requireAgent(a.handleMe))

	mux.HandleFunc("GET /api/v1/agent/conversations", a.requireAgent(a.handleConversations))
	mux.HandleFunc("GET /api/v1/agent/conversations/{id}/messages", a.requireAgent(a.handleMessages))
	mux.HandleFunc("POST /api/v1/agent/conversations/{id}/claim", a.requireAgent(a.handleClaim))
	mux.HandleFunc("POST /api/v1/agent/conversations/{id}/transfer", a.requireAgent(a.handleTransfer))
	mux.HandleFunc("POST /api/v1/agent/conversations/{id}/assign", a.requireAdmin(a.handleAssign))
	mux.HandleFunc("POST /api/v1/agent/conversations/{id}/close", a.requireAgent(a.handleClose))
	mux.HandleFunc("POST /api/v1/agent/conversations/{id}/read", a.requireAgent(a.handleMarkRead))
	mux.HandleFunc("GET /api/v1/agent/agents", a.requireAgent(a.handleAgents))
	mux.HandleFunc("GET /api/v1/agent/stats", a.requireAgent(a.handleStats))
	mux.HandleFunc("GET /api/v1/agent/search", a.requireAgent(a.handleSearch))
	mux.HandleFunc("GET /api/v1/agent/visitors/{id}", a.requireAgent(a.handleVisitorProfile))
	mux.HandleFunc("POST /api/v1/agent/visitors/{id}/note", a.requireAgent(a.handleVisitorNote))
	mux.HandleFunc("GET /api/v1/agent/reports", a.requireAgent(a.handleReports))
	mux.HandleFunc("GET /api/v1/agent/reports.csv", a.requireAgent(a.handleReportsCSV))
	mux.HandleFunc("POST /api/v1/agent/status", a.requireAgent(a.handleSetStatus))

	// Authenticator (TOTP) enrolment: an operator binds a device from their own
	// account, and an administrator may clear it when a device is lost.
	mux.HandleFunc("POST /api/v1/agent/totp/begin", a.requireAgent(a.handleTOTPBegin))
	mux.HandleFunc("POST /api/v1/agent/totp/enable", a.requireAgent(a.handleTOTPEnable))
	mux.HandleFunc("POST /api/v1/agent/totp/disable", a.requireAgent(a.handleTOTPDisable))
	mux.HandleFunc("POST /api/v1/admin/agents/{id}/totp/reset", a.requireAdmin(a.handleResetAgentTOTP))

	mux.HandleFunc("GET /api/v1/admin/agents", a.requireAdmin(a.handleListAgents))
	mux.HandleFunc("POST /api/v1/admin/agents", a.requireAdmin(a.handleCreateAgent))
	mux.HandleFunc("PATCH /api/v1/admin/agents/{id}", a.requireAdmin(a.handleUpdateAgent))
	mux.HandleFunc("POST /api/v1/admin/agents/{id}/password", a.requireAdmin(a.handleResetAgentPassword))
	mux.HandleFunc("DELETE /api/v1/admin/agents/{id}", a.requireAdmin(a.handleDeleteAgent))
	mux.HandleFunc("GET /api/v1/admin/audit", a.requireAdmin(a.handleAuditLog))
	mux.HandleFunc("GET /api/v1/admin/site-config", a.requireAdmin(a.handleGetSiteConfig))
	mux.HandleFunc("POST /api/v1/admin/site-config", a.requireAdmin(a.handleSaveSiteConfig))
	// Emergency desk controls: the administrator's one-click "end everything"
	// pauses intake and ends every live conversation, and its counterpart
	// resumes intake once the desk has caught up. Both honour the site's
	// emergency-control switch.
	mux.HandleFunc("POST /api/v1/admin/desk-stop", a.requireAdmin(a.requireEmergencyStopEnabled(a.handleDeskStop)))
	mux.HandleFunc("POST /api/v1/admin/desk-resume", a.requireAdmin(a.requireEmergencyStopEnabled(a.handleDeskResume)))
	mux.HandleFunc("GET /api/v1/admin/database", a.requireAdmin(a.handleDBStatus))
	mux.HandleFunc("POST /api/v1/admin/database/test", a.requireAdmin(a.handleDBTest))
	mux.HandleFunc("PUT /api/v1/admin/database", a.requireAdmin(a.handleDBApply))
	mux.HandleFunc("DELETE /api/v1/admin/database", a.requireAdmin(a.handleDBClear))

	// Canned replies: any agent may read them; only admins may mutate.
	mux.HandleFunc("GET /api/v1/agent/canned-replies", a.requireAgent(a.handleListCannedReplies))
	mux.HandleFunc("POST /api/v1/admin/canned-replies", a.requireAdmin(a.handleCreateCannedReply))
	mux.HandleFunc("PATCH /api/v1/admin/canned-replies/{id}", a.requireAdmin(a.handleUpdateCannedReply))
	mux.HandleFunc("DELETE /api/v1/admin/canned-replies/{id}", a.requireAdmin(a.handleDeleteCannedReply))

	// Tickets: a shared work queue any agent may read and update; only admins
	// may delete one. Every route is refused while the site's ticket module is
	// switched off, so the API follows the console switch instead of trusting
	// the client to stay away.
	mux.HandleFunc("GET /api/v1/agent/tickets", a.requireAgent(a.requireTicketEnabled(a.handleListTickets)))
	mux.HandleFunc("POST /api/v1/agent/tickets", a.requireAgent(a.requireTicketEnabled(a.handleCreateTicket)))
	mux.HandleFunc("GET /api/v1/agent/tickets/{id}", a.requireAgent(a.requireTicketEnabled(a.handleTicketDetail)))
	mux.HandleFunc("PATCH /api/v1/agent/tickets/{id}", a.requireAgent(a.requireTicketEnabled(a.handleUpdateTicket)))
	mux.HandleFunc("POST /api/v1/agent/tickets/{id}/messages", a.requireAgent(a.requireTicketEnabled(a.handleAddTicketMessage)))
	mux.HandleFunc("DELETE /api/v1/admin/tickets/{id}", a.requireAdmin(a.requireTicketEnabled(a.handleDeleteTicket)))
	mux.HandleFunc("POST /api/v1/agent/conversations/{id}/ticket", a.requireAgent(a.requireTicketEnabled(a.handleCreateTicketFromConversation)))

	// Leads: capture is public (the visitor widget posts to it); the pipeline
	// is a shared work queue any agent may read and update; deleting and
	// reconfiguring are restricted to administrators.
	mux.HandleFunc("POST /api/v1/visitor/lead", a.handleCaptureLead)
	mux.HandleFunc("GET /api/v1/agent/leads", a.requireAgent(a.handleListLeads))
	mux.HandleFunc("GET /api/v1/agent/leads/{id}", a.requireAgent(a.handleLeadDetail))
	mux.HandleFunc("PATCH /api/v1/agent/leads/{id}", a.requireAgent(a.handleUpdateLead))
	mux.HandleFunc("DELETE /api/v1/admin/leads/{id}", a.requireAdmin(a.handleDeleteLead))
	mux.HandleFunc("GET /api/v1/agent/lead-config", a.requireAgent(a.handleGetLeadConfig))
	mux.HandleFunc("PUT /api/v1/admin/lead-config", a.requireAdmin(a.handleSaveLeadConfig))

	// Native channels: the console reads and edits a site's email/SMS
	// configuration, and the SMS provider posts received texts to the
	// provider-specific inbound route, which verifies the provider signature.
	mux.HandleFunc("GET /api/v1/agent/channel-config", a.requireAgent(a.handleGetChannelConfig))
	mux.HandleFunc("PUT /api/v1/admin/channel-config", a.requireAdmin(a.handleSaveChannelConfig))
	mux.HandleFunc("GET /api/v1/agent/channel-status", a.requireAgent(a.handleGetChannelStatus))
	mux.HandleFunc("POST /api/v1/channels/sms/inbound", a.handleSMSInbound)

	mux.HandleFunc("POST /api/v1/channels/{channel}/inbound", a.handleChannelInbound)

	mux.HandleFunc("GET /ws", a.handleWS)

	return a.cors(a.consoleGuard(a.dbGuard(mux)))
}

// ---------------------------------------------------------------------------
// Middleware
// ---------------------------------------------------------------------------

func (a *API) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && a.originAllowed(origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Add("Vary", "Origin")
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.Header().Set("Access-Control-Max-Age", "600")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *API) originAllowed(origin string) bool {
	if origin == "" {
		return true // non-browser client such as curl
	}
	for _, allowed := range a.cfg.AllowedOrigins {
		if allowed == "*" || strings.EqualFold(allowed, origin) {
			return true
		}
	}
	return false
}

func (a *API) requireAgent(next agentHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, err := a.tokens.Parse(bearerToken(r))
		if err != nil || claims.Role != model.RoleAgent {
			writeError(w, http.StatusUnauthorized, "invalid_token", "agent authentication required")
			return
		}
		agent, err := a.svc.Store().Agent(r.Context(), claims.Subject)
		if err != nil {
			if store.IsConnectionError(err) {
				writeError(w, http.StatusServiceUnavailable, "DB_UNAVAILABLE", dbUnavailableMessage)
				return
			}
			writeError(w, http.StatusUnauthorized, "unknown_agent", "agent no longer exists")
			return
		}
		// Single sign-on: only the account's newest token is honoured, so a
		// console that signed in elsewhere is refused here and returns to login.
		if !a.svc.SessionValid(agent.ID, claims.ID) {
			writeError(w, http.StatusUnauthorized, "session_superseded", "this account signed in somewhere else")
			return
		}
		next(w, r, agent)
	}
}

// requireAdmin narrows an agent handler to administrators.
func (a *API) requireAdmin(next agentHandler) http.HandlerFunc {
	return a.requireAgent(func(w http.ResponseWriter, r *http.Request, agent model.Agent) {
		if agent.Role != "admin" {
			writeError(w, http.StatusForbidden, "forbidden", "administrator role required")
			return
		}
		next(w, r, agent)
	})
}

// ---------------------------------------------------------------------------
// Public endpoints
// ---------------------------------------------------------------------------

func (a *API) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "time": time.Now().UTC()})
}

// FAQItem is one quick answer offered to the visitor. An empty Parent makes it
// a top-level entry; setting Parent to another entry's ID turns it into a
// follow-up question that is only offered after its parent has been answered.
type FAQItem struct {
	ID       string `json:"id"`
	Question string `json:"question"`
	Answer   string `json:"answer"`
	Parent   string `json:"parent"`
}

// A quick-answer tree is capped in both width and depth so the visitor panel
// stays readable no matter what an operator saves. The depth limit is generous
// enough for a long guided flow (ask one, get an answer, be offered the next
// question) while still stopping a runaway chain.
const (
	maxFAQItems = 24
	maxFAQDepth = 10
)

// NavItem is one entry of the agent console navigation bar. An empty Label
// falls back to the console's own translation, and Target is either a built-in
// view key or a link.
type NavItem struct {
	Label  string `json:"label"`
	Target string `json:"target"`
}

// Built-in console views an operator may point a navigation entry at.
const (
	navTargetInbox    = "inbox"
	navTargetSettings = "settings"
)

const maxNavItems = 8

// The welcome message is a single line of visitor-facing copy, so it is capped
// to keep it readable inside the widget bubble.
const maxGreetingRunes = 300

// maxVisitorNameRunes caps a host-supplied visitor name. The name is a display
// label claimed by the embedding page, so it is kept short to protect the
// console layout and to bound what a hostile page can inject.
const maxVisitorNameRunes = 64

// widgetLocales are the locales a site may pin for the visitor widget. "auto"
// follows each visitor's browser language instead of forcing one language on
// everyone.
var widgetLocales = map[string]bool{
	"auto":  true,
	"zh-CN": true,
	"zh-TW": true,
	"en":    true,
	"ja":    true,
	"ko":    true,
	"fr":    true,
	"es":    true,
}

// normalizeLocale coerces an operator-supplied locale to a supported value,
// falling back to "auto" (browser detection) for anything unrecognized.
func normalizeLocale(value string) string {
	value = strings.TrimSpace(value)
	if widgetLocales[value] {
		return value
	}
	return "auto"
}

type WidgetConfig struct {
	Site             string    `json:"site"`
	CompanyName      string    `json:"companyName"`
	Title            string    `json:"title"`
	Subtitle         string    `json:"subtitle"`
	Greeting         string    `json:"greeting"`
	Placeholder      string    `json:"placeholder"`
	PrimaryColor     string    `json:"primaryColor"`
	Position         string    `json:"position"`
	Theme            string    `json:"theme"`
	Locale           string    `json:"locale"`
	OfflineMessage   string    `json:"offlineMessage"`
	PoweredBy        string    `json:"poweredBy"`
	ShowBranding     bool      `json:"showBranding"`
	FAQs             []FAQItem `json:"faqs"`
	Navigation       []NavItem `json:"navigation"`
	WidgetURL        string    `json:"widgetUrl"`
	WebsocketURL     string    `json:"websocketUrl"`
	HistoryPageSize  int       `json:"historyPageSize"`
	AutoReplyEnabled bool      `json:"autoReplyEnabled"`
	// ShowVisitorIP gates whether the console may reveal a visitor's network
	// address. Operators turn it on deliberately for privacy-sensitive
	// deployments; it is off by default so a fresh site reveals nothing.
	ShowVisitorIP bool `json:"showVisitorIp"`
	// UploadEnabled gates the widget's image attachment. It ships on, so every
	// site keeps accepting pictures until an operator switches it off. While it
	// is off the upload endpoint refuses the file; the widget still shows its
	// attach button, and the refusal is how the visitor learns uploads are
	// unavailable.
	UploadEnabled bool `json:"uploadEnabled"`
	// TicketEnabled gates the ticket module. It is off by default so a new
	// site only exposes the tools an operator has switched on.
	TicketEnabled bool `json:"ticketEnabled"`
	// IntakePaused stops the widget from opening new conversations. An
	// administrator flips it on with the emergency "end all conversations"
	// action when the desk is overwhelmed, so arrivals see an unavailable
	// notice and wait instead of joining a queue nobody can serve.
	IntakePaused bool `json:"intakePaused"`
	// EmergencyStopEnabled gates the administrator's one-click "end all
	// conversations and pause intake" control. Unlike the other module
	// switches it ships on: every desk starts with the brake available, and an
	// operator may switch it off for a site that must never clear the board in
	// bulk.
	EmergencyStopEnabled bool `json:"emergencyStopEnabled"`
	// ConsoleIPRestricted gates the company console by caller address. It
	// ships off, so a fresh site is reachable from anywhere; switching it on
	// limits the login, the agent/admin APIs and the console page itself to
	// the addresses in ConsoleIPAllowlist. The visitor widget is never
	// affected, so a customer chatting from any network keeps working.
	ConsoleIPRestricted bool `json:"consoleIpRestricted"`
	// ConsoleIPAllowlist holds the permitted addresses, each an IP or a CIDR
	// block. It is only consulted while ConsoleIPRestricted is on.
	ConsoleIPAllowlist []string `json:"consoleIpAllowlist"`
}

// defaultGreeting is the welcome message shipped to Chinese sites that have not
// set their own. It leads with the 24/7 availability and closes with the safety
// reminder crypto users need most (support never asks for credentials).
const defaultGreeting = "您好！欢迎咨询在线客服，我们 7×24 小时在线为您服务，全力守护您的资产安全。我们绝不会向您索要密码或助记词。"

// greetingForLocale returns the built-in welcome message for a locale. Chinese
// sites get the 24/7 + anti-phishing copy; every other locale starts empty so
// the widget renders its own localised greeting instead.
func greetingForLocale(locale string) string {
	switch locale {
	case "zh-CN", "zh-TW":
		return defaultGreeting
	}
	return ""
}

func defaultWidgetConfig(siteKey string) WidgetConfig {
	// Most visitor-facing copy is localized inside the widget itself, so the
	// server ships no text for those fields. Only the greeting carries a
	// default, and a site may still override any field through its stored
	// config.
	const locale = "en"
	return WidgetConfig{
		Site:            siteKey,
		Greeting:        greetingForLocale(locale),
		PrimaryColor:    "#0b0b0c",
		Position:        "right",
		Theme:           "light",
		Locale:          locale,
		PoweredBy:       "",
		ShowBranding:    false,
		FAQs:            []FAQItem{},
		Navigation:      defaultNavigation(),
		HistoryPageSize: 50,
		// Feature switches ship off: a fresh site exposes only the inbox until
		// an operator turns a module on from the console settings.
		ShowVisitorIP: false,
		TicketEnabled: false,
		// Image attachments ship on: they are part of the base chat experience,
		// so a fresh site accepts pictures until an operator opts out.
		UploadEnabled: true,
		// The emergency desk control is the exception: it ships on so the brake
		// is always at hand when a desk is overwhelmed.
		EmergencyStopEnabled: true,
		// The console is open from every address until an operator opts into
		// the allowlist, so a default install can never lock itself out.
		ConsoleIPRestricted: false,
		ConsoleIPAllowlist:  []string{},
	}
}

func defaultNavigation() []NavItem {
	return []NavItem{{Target: navTargetInbox}, {Target: navTargetSettings}}
}

// normalizeNav keeps the console navigation usable: at most maxNavItems
// entries, only built-in views or links, and the built-in views are always
// present so an operator cannot lock themselves out of the settings page.
func normalizeNav(items []NavItem) []NavItem {
	cleaned := make([]NavItem, 0, len(items)+2)
	seen := make(map[string]bool, len(items)+2)
	for _, item := range items {
		if len(cleaned) >= maxNavItems {
			break
		}
		target := strings.TrimSpace(item.Target)
		if !validNavTarget(target) || seen[target] {
			continue
		}
		seen[target] = true
		cleaned = append(cleaned, NavItem{Label: truncateRunes(strings.TrimSpace(item.Label), 24), Target: target})
	}
	for _, required := range []string{navTargetInbox, navTargetSettings} {
		if seen[required] || len(cleaned) >= maxNavItems {
			continue
		}
		seen[required] = true
		cleaned = append(cleaned, NavItem{Target: required})
	}
	return cleaned
}

func validNavTarget(target string) bool {
	switch target {
	case navTargetInbox, navTargetSettings:
		return true
	}
	if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") {
		return true
	}
	// Site-relative links are allowed, protocol-relative ones are not.
	return strings.HasPrefix(target, "/") && !strings.HasPrefix(target, "//")
}

func truncateRunes(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}

// normalizeFAQs cleans the visitor quick-answer tree. It drops incomplete
// entries, gives every kept entry an id, and rewrites Parent links that point
// at an unknown entry, at themselves, at a cycle or past maxFAQDepth. Those
// entries become top-level questions instead, which keeps the widget able to
// walk the tree without any dangling reference.
func normalizeFAQs(items []FAQItem) []FAQItem {
	cleaned := make([]FAQItem, 0, len(items))
	seen := make(map[string]bool, len(items))
	for _, item := range items {
		if len(cleaned) >= maxFAQItems {
			break
		}
		question := strings.TrimSpace(item.Question)
		answer := strings.TrimSpace(item.Answer)
		if question == "" || answer == "" {
			continue
		}
		itemID := strings.TrimSpace(item.ID)
		if itemID == "" || seen[itemID] {
			itemID = "f" + strconv.Itoa(len(cleaned)+1)
			for seen[itemID] {
				itemID = "f" + itemID
			}
		}
		seen[itemID] = true
		cleaned = append(cleaned, FAQItem{
			ID:       itemID,
			Question: question,
			Answer:   answer,
			Parent:   strings.TrimSpace(item.Parent),
		})
	}

	indexByID := make(map[string]int, len(cleaned))
	for i, item := range cleaned {
		indexByID[item.ID] = i
	}
	for i := range cleaned {
		parent := cleaned[i].Parent
		if parent == "" {
			continue
		}
		if parent == cleaned[i].ID {
			cleaned[i].Parent = ""
			continue
		}
		if _, ok := indexByID[parent]; !ok {
			cleaned[i].Parent = ""
			continue
		}
		if faqDepth(cleaned, indexByID, i) > maxFAQDepth {
			cleaned[i].Parent = ""
		}
	}
	return cleaned
}

// faqDepth returns how many levels below the root an entry sits, counting the
// entry itself as level one. maxFAQDepth+1 is returned for a chain that is too
// long, which is also how a cycle is reported.
func faqDepth(items []FAQItem, indexByID map[string]int, index int) int {
	depth := 1
	visited := make(map[string]bool, depth)
	for current := items[index]; current.Parent != ""; {
		if visited[current.ID] || depth > maxFAQDepth {
			return maxFAQDepth + 1
		}
		visited[current.ID] = true
		next, ok := indexByID[current.Parent]
		if !ok {
			break
		}
		current = items[next]
		depth++
	}
	return depth
}

func (a *API) widgetConfigForSite(r *http.Request, siteKey string) WidgetConfig {
	if siteKey == "" {
		siteKey = a.cfg.DefaultSiteKey
	}
	cfg := defaultWidgetConfig(siteKey)
	if raw, ok, err := a.svc.Store().SiteConfig(r.Context(), siteKey); err == nil && ok && raw != "" {
		if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
			slog.Warn("invalid site widget config", "site", siteKey, "error", err)
		}
	}
	cfg.FAQs = normalizeFAQs(cfg.FAQs)
	cfg.Navigation = normalizeNav(cfg.Navigation)
	cfg.ConsoleIPAllowlist = normalizeConsoleIPs(cfg.ConsoleIPAllowlist)
	cfg.Site = siteKey
	// The widget shows the operator's company name in its popup header. It is
	// read live from the tenant policy so a rename on the platform console
	// takes effect without touching any site config.
	cfg.CompanyName = a.companyName()
	cfg.WidgetURL = a.cfg.PublicURL + "/widget.js?v=" + widgetVersion
	cfg.WebsocketURL = strings.Replace(a.cfg.PublicURL, "http", "ws", 1) + "/ws"
	return cfg
}

func (a *API) handleWidgetConfig(w http.ResponseWriter, r *http.Request) {
	cfg := a.widgetConfigForSite(r, r.URL.Query().Get("siteKey"))
	// The console allowlist is an operator concern and never part of the
	// visitor payload: publishing it would hand out the addresses the console
	// trusts, so it is stripped before the config leaves the building.
	cfg.ConsoleIPRestricted = false
	cfg.ConsoleIPAllowlist = nil
	out := a.withLeadForm(r, cfg)
	// dbSelfService tells the console whether this deployment mounts the
	// dedicated-database self-service at all. It is only wired up on a
	// multi-tenant platform, so a single-tenant install reports false and the
	// console hides the page instead of probing a route that is not there.
	out["dbSelfService"] = a.db != nil
	writeJSON(w, http.StatusOK, out)
}

// showVisitorIP reports whether the console is allowed to reveal a visitor's
// network address. The flag rides along the per-site widget config so an
// operator can switch the feature off tenant-wide; the default site applies
// when the caller does not name one.
func (a *API) showVisitorIP(r *http.Request) bool {
	return a.widgetConfigForSite(r, "").ShowVisitorIP
}

// uploadEnabled reports whether the site allows the widget's image attachment.
// The token carries no site, so a visitor's site is read from their record; an
// agent has no site of its own and falls back to the default site.
func (a *API) uploadEnabled(r *http.Request, role, subject string) bool {
	siteKey := ""
	if role == model.RoleVisitor && subject != "" {
		if v, err := a.svc.Store().Visitor(r.Context(), subject); err == nil {
			siteKey = v.SiteKey
		}
	}
	return a.widgetConfigForSite(r, siteKey).UploadEnabled
}

// ticketEnabled reports whether the ticket module is switched on for the site,
// reading the same per-site flag the console writes.
func (a *API) ticketEnabled(r *http.Request) bool {
	return a.widgetConfigForSite(r, "").TicketEnabled
}

// requireTicketEnabled refuses the ticket routes while an operator has the
// module switched off, so the API honours the console switch rather than
// relying on the client to hide its entry points.
func (a *API) requireTicketEnabled(next agentHandler) agentHandler {
	return func(w http.ResponseWriter, r *http.Request, agent model.Agent) {
		if !a.ticketEnabled(r) {
			writeError(w, http.StatusForbidden, "module_disabled", "the ticket system is switched off for this site")
			return
		}
		next(w, r, agent)
	}
}

// emergencyStopEnabled reports whether the site exposes the administrator's
// one-click "end all conversations" control. It reads the same per-site flag
// the console writes, and ships on by default.
func (a *API) emergencyStopEnabled(r *http.Request) bool {
	return a.widgetConfigForSite(r, "").EmergencyStopEnabled
}

// requireEmergencyStopEnabled refuses the emergency desk routes while an
// operator has the capability switched off, so the API honours the console
// switch rather than relying on the client to hide the button.
func (a *API) requireEmergencyStopEnabled(next agentHandler) agentHandler {
	return func(w http.ResponseWriter, r *http.Request, agent model.Agent) {
		if !a.emergencyStopEnabled(r) {
			writeError(w, http.StatusForbidden, "module_disabled", "the emergency desk control is switched off for this site")
			return
		}
		next(w, r, agent)
	}
}

type siteConfigRequest struct {
	SiteKey              string    `json:"siteKey"`
	Greeting             string    `json:"greeting"`
	Locale               string    `json:"locale"`
	FAQs                 []FAQItem `json:"faqs"`
	Navigation           []NavItem `json:"navigation"`
	AutoReplyEnabled     bool      `json:"autoReplyEnabled"`
	ShowVisitorIP        bool      `json:"showVisitorIp"`
	UploadEnabled        bool      `json:"uploadEnabled"`
	TicketEnabled        bool      `json:"ticketEnabled"`
	EmergencyStopEnabled bool      `json:"emergencyStopEnabled"`
	ConsoleIPRestricted  bool      `json:"consoleIpRestricted"`
	ConsoleIPAllowlist   []string  `json:"consoleIpAllowlist"`
}

func (a *API) handleGetSiteConfig(w http.ResponseWriter, r *http.Request, _ model.Agent) {
	cfg := a.widgetConfigForSite(r, r.URL.Query().Get("siteKey"))
	writeJSON(w, http.StatusOK, cfg)
}

func (a *API) handleSaveSiteConfig(w http.ResponseWriter, r *http.Request, _ model.Agent) {
	var req siteConfigRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	siteKey := strings.TrimSpace(req.SiteKey)
	if siteKey == "" {
		siteKey = a.cfg.DefaultSiteKey
	}
	if err := a.svc.Store().EnsureSite(r.Context(), siteKey, a.cfg.DefaultSite); err != nil {
		writeError(w, http.StatusInternalServerError, "save_failed", err.Error())
		return
	}

	cfg := a.widgetConfigForSite(r, siteKey)
	cfg.Greeting = truncateRunes(strings.TrimSpace(req.Greeting), maxGreetingRunes)
	cfg.Locale = normalizeLocale(req.Locale)
	cfg.FAQs = normalizeFAQs(req.FAQs)
	cfg.Navigation = normalizeNav(req.Navigation)
	cfg.AutoReplyEnabled = req.AutoReplyEnabled
	cfg.ShowVisitorIP = req.ShowVisitorIP
	cfg.UploadEnabled = req.UploadEnabled
	cfg.TicketEnabled = req.TicketEnabled
	cfg.EmergencyStopEnabled = req.EmergencyStopEnabled
	// Switching the emergency control off must never strand the desk in a
	// paused state it can no longer leave, so resume intake as well.
	if !cfg.EmergencyStopEnabled {
		cfg.IntakePaused = false
	}
	cfg.ConsoleIPRestricted = req.ConsoleIPRestricted
	cfg.ConsoleIPAllowlist = normalizeConsoleIPs(req.ConsoleIPAllowlist)
	// An allowlist switched on but holding no usable address would lock every
	// caller out at once, so refuse the save instead of stranding the desk.
	if cfg.ConsoleIPRestricted && len(cfg.ConsoleIPAllowlist) == 0 {
		writeError(w, http.StatusBadRequest, "allowlist_empty", "add at least one address before switching the console allowlist on")
		return
	}

	raw, err := json.Marshal(cfg)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "save_failed", "could not encode site config")
		return
	}
	if err := a.svc.Store().SetSiteConfig(r.Context(), siteKey, string(raw)); err != nil {
		writeError(w, http.StatusInternalServerError, "save_failed", err.Error())
		return
	}
	cfg = a.widgetConfigForSite(r, siteKey)
	writeJSON(w, http.StatusOK, cfg)
}

// setIntakePaused flips the site's "accept new conversations" switch and
// stores it, so the widget and the console observe the change on their next
// request. The rest of the site config is preserved: the loaded config is
// rewritten with only this flag changed.
func (a *API) setIntakePaused(r *http.Request, paused bool) (WidgetConfig, error) {
	siteKey := a.cfg.DefaultSiteKey
	if err := a.svc.Store().EnsureSite(r.Context(), siteKey, a.cfg.DefaultSite); err != nil {
		return WidgetConfig{}, err
	}
	cfg := a.widgetConfigForSite(r, siteKey)
	cfg.IntakePaused = paused
	raw, err := json.Marshal(cfg)
	if err != nil {
		return WidgetConfig{}, err
	}
	if err := a.svc.Store().SetSiteConfig(r.Context(), siteKey, string(raw)); err != nil {
		return WidgetConfig{}, err
	}
	return a.widgetConfigForSite(r, siteKey), nil
}

// handleDeskStop is the administrator's emergency stop: it pauses intake first
// so no new conversation slips in mid-sweep, then ends every live conversation
// and reports how many were closed.
func (a *API) handleDeskStop(w http.ResponseWriter, r *http.Request, _ model.Agent) {
	cfg, err := a.setIntakePaused(r, true)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "save_failed", err.Error())
		return
	}
	closed, err := a.svc.CloseAllConversations(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "close_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"paused": cfg.IntakePaused, "closedCount": closed})
}

// handleDeskResume reopens the desk to new conversations.
func (a *API) handleDeskResume(w http.ResponseWriter, r *http.Request, _ model.Agent) {
	cfg, err := a.setIntakePaused(r, false)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "save_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"paused": cfg.IntakePaused})
}

type sessionRequest struct {
	SiteKey string            `json:"siteKey"`
	Token   string            `json:"token"`
	Name    string            `json:"name"`
	Meta    map[string]string `json:"meta"`
	// VisitorID is the legacy identity field sent by widgets built before the
	// token model. It is never trusted: a token-less request carrying one is
	// treated as an outdated client and rejected.
	VisitorID string `json:"visitorId"`
}

func (a *API) handleVisitorSession(w http.ResponseWriter, r *http.Request) {
	// Throttle new visitor sessions per client IP: the endpoint is publicly
	// reachable and hands out tokens, so a caller could otherwise mint an
	// unlimited number of them and flood the console with empty conversations.
	if !a.visitorLimiter.Allow(ratelimit.ClientIP(r)) {
		writeError(w, http.StatusTooManyRequests, "rate_limited", "too many sessions, please try again later")
		return
	}
	var req sessionRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	// The visitor identity is never taken from the request body. A caller may
	// only resume an existing conversation by presenting the token that session
	// was issued with; without a valid token a brand-new visitor is created, so
	// one visitor can never claim another's identity by guessing an id.
	visitorID := ""
	if raw := strings.TrimSpace(req.Token); raw != "" {
		if claims, err := a.tokens.Parse(raw); err == nil && claims.Role == model.RoleVisitor {
			visitorID = claims.Subject
		}
	}
	// Widgets built before the token model identify themselves with a
	// self-generated visitorId instead of a token, so every call would mint a
	// fresh visitor and flood the console. The id is not honoured (any client
	// could forge it); instead such a request is rejected outright so an
	// outdated client has to be updated rather than being silently accepted as
	// a new visitor over and over. A token-less request WITHOUT a visitorId is
	// the legitimate first visit of a new visitor and still bootstraps a
	// session below.
	if visitorID == "" && strings.TrimSpace(req.VisitorID) != "" {
		slog.Warn("rejected session from a pre-token widget", "site", req.SiteKey, "ip", ratelimit.ClientIP(r))
		writeError(w, http.StatusUpgradeRequired, "client_update_required",
			"this chat widget is out of date, please refresh the page or update the app")
		return
	}
	// The name is a display label claimed by the embedding page, never a proof
	// of identity: it is trimmed and length-capped before it is stored so a
	// hostile host cannot flood the console with an oversized label.
	name := truncateRunes(strings.TrimSpace(req.Name), maxVisitorNameRunes)
	paused := a.widgetConfigForSite(r, req.SiteKey).IntakePaused
	session, err := a.svc.OpenVisitorSession(r.Context(), req.SiteKey, visitorID, name, req.Meta, ratelimit.ClientIP(r), paused)
	if err != nil {
		slog.Error("open visitor session", "error", err)
		writeError(w, http.StatusInternalServerError, "session_failed", "could not open the session")
		return
	}
	writeJSON(w, http.StatusOK, session)
}

type loginRequest struct {
	Username      string `json:"username"`
	Password      string `json:"password"`
	Company       string `json:"company"`
	CaptchaID     string `json:"captchaId"`
	CaptchaAnswer string `json:"captchaAnswer"`
	// TOTPCode carries the authenticator app's rolling code for accounts that
	// have bound one; it is ignored for everyone else.
	TOTPCode string `json:"totpCode"`
}

// handleCaptcha hands out a fresh arithmetic challenge rendered as an SVG. The
// answer stays server-side; the client returns it together with the id when it
// submits the login form. It also reports whether the console must ask for the
// company name, and what that name is, so a multi-tenant host can reveal the
// field already filled in (the operator may still overwrite it).
//
// When the request names an account that has bound an authenticator app, the
// arithmetic challenge is replaced by a rolling-code prompt: the response
// carries method "totp" and no image.
func (a *API) handleCaptcha(w http.ResponseWriter, r *http.Request) {
	name := a.companyName()
	out := map[string]any{"companyRequired": name != "", "companyName": name}

	if username := strings.TrimSpace(r.URL.Query().Get("username")); username != "" && a.svc != nil {
		if enabled, err := a.svc.TOTPState(r.Context(), username); err == nil && enabled {
			out["enabled"] = true
			out["method"] = "totp"
			writeJSON(w, http.StatusOK, out)
			return
		}
	}

	if !a.cfg.CaptchaEnabled {
		out["enabled"] = false
		out["method"] = "none"
		writeJSON(w, http.StatusOK, out)
		return
	}
	captchaID, svg := a.captchas.Issue()
	out["enabled"] = true
	out["method"] = "arithmetic"
	out["id"] = captchaID
	out["image"] = svg
	out["expiresIn"] = int(captcha.TTL.Seconds())
	writeJSON(w, http.StatusOK, out)
}

// companyName is the display name a console login must match. A multi-tenant
// deployment reads it from the live service, so renaming a company on the
// platform console is reflected immediately; the static configuration is the
// single-tenant fallback.
func (a *API) companyName() string {
	if a.svc != nil {
		return a.svc.CompanyName()
	}
	return a.cfg.CompanyName
}

// companyMatches reports whether the name typed on the login form identifies
// the company this host serves. Either the display name or the sub-domain
// label is accepted, compared case-insensitively.
func companyMatches(input, name, label string) bool {
	input = strings.TrimSpace(input)
	if input == "" {
		return false
	}
	return strings.EqualFold(input, name) || strings.EqualFold(input, label)
}

func (a *API) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	ip := ratelimit.ClientIP(r)
	if !a.loginLimiter.Allow(ip) {
		writeError(w, http.StatusTooManyRequests, "rate_limited", "too many login attempts, please try again later")
		return
	}
	username := strings.TrimSpace(req.Username)
	// An account that has bound an authenticator app presents a rolling code
	// instead of the arithmetic challenge, so the captcha step is skipped for
	// it; the code is verified together with the password below.
	totpEnabled, err := a.svc.TOTPState(r.Context(), username)
	if err != nil && store.IsConnectionError(err) {
		writeError(w, http.StatusServiceUnavailable, "DB_UNAVAILABLE", dbUnavailableMessage)
		return
	}
	if a.cfg.CaptchaEnabled && !totpEnabled && !a.captchas.Verify(req.CaptchaID, req.CaptchaAnswer) {
		writeError(w, http.StatusBadRequest, "invalid_captcha", "verification code is invalid or expired")
		return
	}
	name := a.companyName()
	if name != "" && !companyMatches(req.Company, name, a.cfg.CompanyLabel) {
		writeError(w, http.StatusUnauthorized, "company_mismatch", "公司名不正确")
		return
	}
	agent, token, expires, err := a.svc.AgentLogin(r.Context(), username, req.Password, req.TOTPCode)
	if err != nil {
		if errors.Is(err, service.ErrExpired) {
			writeError(w, http.StatusForbidden, "subscription_expired", "公司号已到期，请联系服务商续期")
			return
		}
		if errors.Is(err, service.ErrTOTP) {
			writeError(w, http.StatusUnauthorized, "invalid_totp", "verification code is invalid or expired")
			return
		}
		// A dropped database must read as an outage, not as wrong credentials,
		// otherwise the operator is sent hunting for a password problem.
		if store.IsConnectionError(err) {
			writeError(w, http.StatusServiceUnavailable, "DB_UNAVAILABLE", dbUnavailableMessage)
			return
		}
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "invalid username or password")
		return
	}
	a.loginLimiter.Reset(ip)
	writeJSON(w, http.StatusOK, map[string]any{
		"token":       token,
		"expiresAt":   expires,
		"agent":       agent,
		"companyName": name,
	})
}

// ---------------------------------------------------------------------------
// Agent endpoints
// ---------------------------------------------------------------------------

// handleMe returns the signed-in agent together with the company display name.
// The name is only disclosed to an authenticated operator: it is one of the
// factors the login gate checks, so it must not appear anywhere public.
func (a *API) handleMe(w http.ResponseWriter, _ *http.Request, agent model.Agent) {
	writeJSON(w, http.StatusOK, map[string]any{
		"agent":       agent,
		"companyName": a.companyName(),
	})
}

func (a *API) handleConversations(w http.ResponseWriter, r *http.Request, agent model.Agent) {
	query := r.URL.Query()
	filter := store.ConversationFilter{
		Status: query.Get("status"),
		Search: strings.TrimSpace(query.Get("q")),
		Limit:  parseInt(query.Get("limit"), 100),
	}
	if query.Get("mine") == "true" && filter.Status != model.ConvQueued {
		filter.AgentID = agent.ID
	}
	convs, err := a.svc.Store().Conversations(r.Context(), filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "query_failed", err.Error())
		return
	}
	if convs == nil {
		convs = []model.Conversation{}
	}
	// visitorOnline is live hub state rather than a stored column, so it is
	// stamped on the way out instead of being read from the database.
	for i := range convs {
		convs[i].VisitorOnline = a.svc.Hub().IsVisitorOnline(convs[i].ID)
	}
	// The visitor's address is hidden from the console unless the operator has
	// left the feature on, so a disabled switch never leaks it over the wire.
	if !a.showVisitorIP(r) {
		for i := range convs {
			convs[i].VisitorIP = ""
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"conversations": convs})
}

func (a *API) handleMessages(w http.ResponseWriter, r *http.Request, _ model.Agent) {
	query := r.URL.Query()
	limit := parseInt(query.Get("limit"), 50)
	var before time.Time
	if raw := query.Get("before"); raw != "" {
		if parsed, err := time.Parse(time.RFC3339Nano, raw); err == nil {
			before = parsed
		}
	}
	msgs, err := a.svc.Store().Messages(r.Context(), r.PathValue("id"), before, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "query_failed", err.Error())
		return
	}
	if msgs == nil {
		msgs = []model.Message{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"messages": msgs})
}

func (a *API) handleClaim(w http.ResponseWriter, r *http.Request, agent model.Agent) {
	conv, err := a.svc.ClaimConversation(r.Context(), agent, r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusConflict, "claim_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, conv)
}

type transferRequest struct {
	ToAgentID string `json:"toAgentId"`
}

func (a *API) handleTransfer(w http.ResponseWriter, r *http.Request, _ model.Agent) {
	var req transferRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	conv, err := a.svc.TransferConversation(r.Context(), r.PathValue("id"), req.ToAgentID)
	if err != nil {
		writeError(w, http.StatusConflict, "transfer_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, conv)
}

type assignRequest struct {
	AgentID string `json:"agentId"`
}

// handleAssign is the administrator's dispatch action: it hands a conversation
// to the chosen sub-account even when that agent is offline or busy.
func (a *API) handleAssign(w http.ResponseWriter, r *http.Request, _ model.Agent) {
	var req assignRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	conv, err := a.svc.AssignConversation(r.Context(), r.PathValue("id"), req.AgentID)
	if err != nil {
		writeError(w, http.StatusConflict, "assign_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, conv)
}

func (a *API) handleClose(w http.ResponseWriter, r *http.Request, _ model.Agent) {
	if err := a.svc.CloseConversation(r.Context(), r.PathValue("id")); err != nil {
		writeError(w, http.StatusConflict, "close_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "closed"})
}

func (a *API) handleMarkRead(w http.ResponseWriter, r *http.Request, _ model.Agent) {
	if err := a.svc.MarkRead(r.Context(), r.PathValue("id"), model.RoleAgent); err != nil {
		writeError(w, http.StatusInternalServerError, "read_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "read"})
}

func (a *API) handleAgents(w http.ResponseWriter, r *http.Request, _ model.Agent) {
	agents, err := a.svc.Store().Agents(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "query_failed", err.Error())
		return
	}
	type agentView struct {
		model.Agent
		Online bool `json:"connected"`
	}
	out := make([]agentView, 0, len(agents))
	for _, agent := range agents {
		out = append(out, agentView{Agent: agent, Online: a.svc.Hub().IsAgentOnline(agent.ID)})
	}
	writeJSON(w, http.StatusOK, map[string]any{"agents": out})
}

func (a *API) handleStats(w http.ResponseWriter, r *http.Request, _ model.Agent) {
	stats, err := a.svc.Stats(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "query_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

func (a *API) handleSearch(w http.ResponseWriter, r *http.Request, _ model.Agent) {
	query := r.URL.Query()
	keyword := strings.TrimSpace(query.Get("q"))
	if keyword == "" {
		writeJSON(w, http.StatusOK, map[string]any{"messages": []model.Message{}})
		return
	}
	msgs, err := a.svc.Store().SearchMessages(r.Context(), keyword, query.Get("visitorId"), parseInt(query.Get("limit"), 50))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "query_failed", err.Error())
		return
	}
	if msgs == nil {
		msgs = []model.Message{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"messages": msgs})
}

type statusRequest struct {
	Status string `json:"status"`
}

func (a *API) handleSetStatus(w http.ResponseWriter, r *http.Request, agent model.Agent) {
	var req statusRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if err := a.svc.SetAgentStatus(r.Context(), agent.ID, req.Status); err != nil {
		writeError(w, http.StatusBadRequest, "status_failed", err.Error())
		return
	}
	updated, err := a.svc.Store().Agent(r.Context(), agent.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "status_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

// ---------------------------------------------------------------------------
// Admin endpoints
// ---------------------------------------------------------------------------

type createAgentRequest struct {
	Username      string `json:"username"`
	Password      string `json:"password"`
	DisplayName   string `json:"displayName"`
	Role          string `json:"role"`
	MaxConcurrent int    `json:"maxConcurrent"`
}

func (a *API) handleCreateAgent(w http.ResponseWriter, r *http.Request, actor model.Agent) {
	var req createAgentRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	agent, err := a.svc.CreateAgent(r.Context(), actor, req.Username, req.Password, req.DisplayName, req.Role, req.MaxConcurrent)
	if err != nil {
		writeError(w, http.StatusConflict, "create_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, agent)
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func bearerToken(r *http.Request) string {
	header := r.Header.Get("Authorization")
	if len(header) > 7 && strings.EqualFold(header[:7], "Bearer ") {
		return strings.TrimSpace(header[7:])
	}
	return ""
}

func parseInt(raw string, fallback int) int {
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return n
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		slog.Debug("write response failed", "error", err)
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, model.APIError{Code: code, Message: message})
}
