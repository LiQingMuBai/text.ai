package api_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/masion/textai/internal/api"
	"github.com/masion/textai/internal/auth"
	"github.com/masion/textai/internal/config"
	"github.com/masion/textai/internal/hub"
	"github.com/masion/textai/internal/id"
	"github.com/masion/textai/internal/model"
	"github.com/masion/textai/internal/routing"
	"github.com/masion/textai/internal/service"
	"github.com/masion/textai/internal/store"
)

func newStack(t *testing.T) (*httptest.Server, *store.Store, *service.Service, *config.Config) {
	t.Helper()

	cfg := &config.Config{
		Addr:           "127.0.0.1:0",
		PublicURL:      "http://localhost",
		Env:            "test",
		JWTSecret:      []byte("test-secret-test-secret-test-secret"),
		JWTTTL:         time.Hour,
		DBPath:         ":memory:",
		AllowedOrigins: []string{"*"},
		DefaultSiteKey: "demo-site",
		DefaultSite:    "Demo",
		MaxConcurrent:  5,
		WSIdleTimeout:  30 * time.Second,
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
	return srv, st, core, cfg
}

func seedAgentCapped(t *testing.T, st *store.Store, username, password, display, role string, maxConcurrent int) model.Agent {
	t.Helper()
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	agent := model.Agent{
		ID:            id.New("agt"),
		Username:      username,
		DisplayName:   display,
		Role:          role,
		Status:        model.StatusOffline,
		MaxConcurrent: maxConcurrent,
		CreatedAt:     time.Now().UTC(),
	}
	if err := st.CreateAgent(context.Background(), agent, hash); err != nil {
		t.Fatalf("create agent: %v", err)
	}
	return agent
}

func seedAgentWithRole(t *testing.T, st *store.Store, username, password, display, role string) model.Agent {
	t.Helper()
	return seedAgentCapped(t, st, username, password, display, role, 5)
}

func seedAgent(t *testing.T, st *store.Store, username, password, display string) model.Agent {
	t.Helper()
	return seedAgentWithRole(t, st, username, password, display, "agent")
}

func postJSON(t *testing.T, url string, body any, out any, headers map[string]string) int {
	t.Helper()
	payload, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("post %s: %v", url, err)
	}
	defer res.Body.Close()
	if out != nil {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			t.Fatalf("decode %s: %v", url, err)
		}
	}
	return res.StatusCode
}

func dial(t *testing.T, base, role, token string) *websocket.Conn {
	t.Helper()
	url := "ws" + strings.TrimPrefix(base, "http") + "/ws?role=" + role
	// The token is carried as a WebSocket subprotocol entry, matching the
	// browser clients, rather than as a query parameter.
	dialer := websocket.Dialer{Subprotocols: []string{"textai", token}}
	conn, _, err := dialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial %s: %v", role, err)
	}
	return conn
}

// readUntil consumes frames until one of the wanted type arrives.
func readUntil(t *testing.T, conn *websocket.Conn, want string, timeout time.Duration) map[string]any {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %q", want)
		}
		_ = conn.SetReadDeadline(deadline)
		_, data, err := conn.ReadMessage()
		if err != nil {
			t.Fatalf("read while waiting for %q: %v", want, err)
		}
		var frame struct {
			Type string          `json:"type"`
			Data json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(data, &frame); err != nil {
			continue
		}
		if frame.Type != want {
			continue
		}
		var out map[string]any
		if err := json.Unmarshal(frame.Data, &out); err != nil {
			t.Fatalf("decode %q payload: %v", want, err)
		}
		return out
	}
}

func waitFor(t *testing.T, timeout time.Duration, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("condition not met before timeout")
}

// TestVisitorSessionLegacyClientRejected covers the pre-token client policy: a
// token-less request that carries the legacy visitorId is refused outright and
// creates no visitor, so an outdated widget stops flooding the console with a
// new conversation on every call.
func TestVisitorSessionLegacyClientRejected(t *testing.T) {
	srv, st, _, _ := newStack(t)

	const legacy = "vis_legacy12345678"
	var res map[string]any
	code := postJSON(t, srv.URL+"/api/v1/visitor/session", map[string]any{"siteKey": "demo-site", "visitorId": legacy}, &res, nil)
	if code != http.StatusUpgradeRequired {
		t.Fatalf("legacy session status = %d, want %d", code, http.StatusUpgradeRequired)
	}
	if _, err := st.Visitor(context.Background(), legacy); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("legacy client must not create a visitor, got err = %v", err)
	}
}

// TestVisitorSessionNewVisitorBootstraps guards the happy path: a token-less
// request WITHOUT a legacy visitorId is a first-time visitor and must still get
// a session (and a token), so new visitors are never locked out.
func TestVisitorSessionNewVisitorBootstraps(t *testing.T) {
	srv, _, _, _ := newStack(t)

	var session service.VisitorSession
	if code := postJSON(t, srv.URL+"/api/v1/visitor/session", map[string]any{"siteKey": "demo-site"}, &session, nil); code != http.StatusOK {
		t.Fatalf("session status = %d, want %d", code, http.StatusOK)
	}
	if session.Visitor.ID == "" || session.Token == "" {
		t.Fatalf("first-time visitor must receive an identity, got visitor=%q token=%q", session.Visitor.ID, session.Token)
	}
}

// TestRealtimeChatFlow exercises the happy path end to end: an agent connects,
// a visitor opens a session which is auto-assigned, and messages travel both
// ways over the websocket.
func TestRealtimeChatFlow(t *testing.T) {
	srv, st, core, _ := newStack(t)
	agent := seedAgent(t, st, "alice", "secret123", "Alice")

	var login struct {
		Token string `json:"token"`
	}
	if code := postJSON(t, srv.URL+"/api/v1/auth/login", map[string]string{"username": "alice", "password": "secret123"}, &login, nil); code != http.StatusOK {
		t.Fatalf("login status = %d", code)
	}

	agentConn := dial(t, srv.URL, "agent", login.Token)
	defer agentConn.Close()
	readUntil(t, agentConn, "ready", 3*time.Second)
	waitFor(t, 2*time.Second, func() bool { return core.Hub().IsAgentOnline(agent.ID) })

	var session service.VisitorSession
	code := postJSON(t, srv.URL+"/api/v1/visitor/session", map[string]any{
		"siteKey": "demo-site",
		"name":    "Bob",
	}, &session, nil)
	if code != http.StatusOK {
		t.Fatalf("session status = %d", code)
	}
	if session.Conversation.AgentID != agent.ID {
		t.Fatalf("conversation agent = %q, want %q", session.Conversation.AgentID, agent.ID)
	}

	visitorConn := dial(t, srv.URL, "visitor", session.Token)
	defer visitorConn.Close()
	readUntil(t, visitorConn, "ready", 3*time.Second)

	// visitor -> agent
	if err := visitorConn.WriteJSON(map[string]any{
		"type": "message.send",
		"data": map[string]any{"tempId": "tmp-1", "content": "hello there"},
	}); err != nil {
		t.Fatalf("visitor send: %v", err)
	}
	ack := readUntil(t, visitorConn, "message.ack", 3*time.Second)
	if ack["tempId"] != "tmp-1" {
		t.Fatalf("ack tempId = %v", ack["tempId"])
	}
	incoming := readUntil(t, agentConn, "message.new", 3*time.Second)
	if incoming["content"] != "hello there" {
		t.Fatalf("agent received %v", incoming["content"])
	}

	// agent -> visitor
	if err := agentConn.WriteJSON(map[string]any{
		"type": "message.send",
		"data": map[string]any{"tempId": "tmp-2", "conversationId": session.Conversation.ID, "content": "hi Bob"},
	}); err != nil {
		t.Fatalf("agent send: %v", err)
	}
	readUntil(t, agentConn, "message.ack", 3*time.Second)
	reply := readUntil(t, visitorConn, "message.new", 3*time.Second)
	if reply["content"] != "hi Bob" {
		t.Fatalf("visitor received %v", reply["content"])
	}

	// history is persisted
	var history struct {
		Messages []model.Message `json:"messages"`
	}
	postJSON(t, srv.URL+"/api/v1/agent/conversations/"+session.Conversation.ID+"/read", map[string]any{}, nil,
		map[string]string{"Authorization": "Bearer " + login.Token})
	getJSON(t, srv.URL+"/api/v1/agent/conversations/"+session.Conversation.ID+"/messages", &history,
		map[string]string{"Authorization": "Bearer " + login.Token})
	if len(history.Messages) < 3 {
		t.Fatalf("history has %d messages, want at least 3", len(history.Messages))
	}
}

// TestVisitorPresenceTracksTab verifies that the agent console is told when a
// visitor tab appears and, after the tab is closed, that the visitor has left.
func TestVisitorPresenceTracksTab(t *testing.T) {
	srv, st, core, _ := newStack(t)
	agent := seedAgent(t, st, "carol", "secret123", "Carol")

	var login struct {
		Token string `json:"token"`
	}
	if code := postJSON(t, srv.URL+"/api/v1/auth/login", map[string]string{"username": "carol", "password": "secret123"}, &login, nil); code != http.StatusOK {
		t.Fatalf("login status = %d", code)
	}
	agentConn := dial(t, srv.URL, "agent", login.Token)
	defer agentConn.Close()
	readUntil(t, agentConn, "ready", 3*time.Second)
	waitFor(t, 2*time.Second, func() bool { return core.Hub().IsAgentOnline(agent.ID) })

	var session service.VisitorSession
	if code := postJSON(t, srv.URL+"/api/v1/visitor/session", map[string]any{
		"siteKey": "demo-site",
		"name":    "Dave",
	}, &session, nil); code != http.StatusOK {
		t.Fatalf("session status = %d", code)
	}
	convID := session.Conversation.ID

	// An open visitor tab is reported as online.
	visitorConn := dial(t, srv.URL, "visitor", session.Token)
	readUntil(t, visitorConn, "ready", 3*time.Second)
	if !core.Hub().IsVisitorOnline(convID) {
		t.Fatal("visitor should be online while its tab is connected")
	}
	waitForConversationPresence(t, agentConn, convID, true, 5*time.Second)

	// Closing the tab is reported as offline once the grace period lapses.
	_ = visitorConn.Close()
	waitFor(t, 3*time.Second, func() bool { return !core.Hub().IsVisitorOnline(convID) })
	waitForConversationPresence(t, agentConn, convID, false, 8*time.Second)
}

// waitForConversationPresence consumes agent frames until a conversation.updated
// for convID carries the wanted visitorOnline flag.
func waitForConversationPresence(t *testing.T, conn *websocket.Conn, convID string, online bool, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s visitorOnline=%v", convID, online)
		}
		_ = conn.SetReadDeadline(deadline)
		_, data, err := conn.ReadMessage()
		if err != nil {
			t.Fatalf("read while waiting for presence: %v", err)
		}
		var frame struct {
			Type string `json:"type"`
			Data struct {
				ID            string `json:"id"`
				VisitorOnline bool   `json:"visitorOnline"`
			} `json:"data"`
		}
		if err := json.Unmarshal(data, &frame); err != nil {
			continue
		}
		if frame.Type == "conversation.updated" && frame.Data.ID == convID && frame.Data.VisitorOnline == online {
			return
		}
	}
}

// TestAdminAssignsConversation covers the administrator's dispatch action: an
// admin can hand a queued conversation to a chosen sub-account even while that
// agent is offline, whereas a regular agent is not allowed to assign at all.
func TestAdminAssignsConversation(t *testing.T) {
	srv, st, _, _ := newStack(t)
	agent := seedAgentWithRole(t, st, "nina", "secret123", "Nina", "agent")
	seedAgentWithRole(t, st, "boss", "secret123", "Boss", "admin")

	var session service.VisitorSession
	if code := postJSON(t, srv.URL+"/api/v1/visitor/session", map[string]any{
		"siteKey": "demo-site",
		"name":    "Erin",
	}, &session, nil); code != http.StatusOK {
		t.Fatalf("session status = %d", code)
	}
	if session.Conversation.Status != model.ConvQueued {
		t.Fatalf("conversation status = %q, want queued", session.Conversation.Status)
	}
	convID := session.Conversation.ID

	var login struct {
		Token string `json:"token"`
	}
	if code := postJSON(t, srv.URL+"/api/v1/auth/login", map[string]string{"username": "nina", "password": "secret123"}, &login, nil); code != http.StatusOK {
		t.Fatalf("login status = %d", code)
	}
	authz := map[string]string{"Authorization": "Bearer " + login.Token}

	// A regular agent may not dispatch queues.
	if code := postJSON(t, srv.URL+"/api/v1/agent/conversations/"+convID+"/assign",
		map[string]string{"agentId": agent.ID}, nil, authz); code != http.StatusForbidden {
		t.Fatalf("agent assign status = %d, want 403", code)
	}

	if code := postJSON(t, srv.URL+"/api/v1/auth/login", map[string]string{"username": "boss", "password": "secret123"}, &login, nil); code != http.StatusOK {
		t.Fatalf("admin login status = %d", code)
	}
	authz["Authorization"] = "Bearer " + login.Token

	var assigned model.Conversation
	if code := postJSON(t, srv.URL+"/api/v1/agent/conversations/"+convID+"/assign",
		map[string]string{"agentId": agent.ID}, &assigned, authz); code != http.StatusOK {
		t.Fatalf("admin assign status = %d", code)
	}
	if assigned.AgentID != agent.ID {
		t.Fatalf("assigned agent = %q, want %q", assigned.AgentID, agent.ID)
	}
	if assigned.Status != model.ConvOpen {
		t.Fatalf("assigned status = %q, want open", assigned.Status)
	}
}

func getJSON(t *testing.T, url string, out any, headers map[string]string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("get %s: %v", url, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("get %s status = %d", url, res.StatusCode)
	}
	if out != nil {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			t.Fatalf("decode %s: %v", url, err)
		}
	}
}

func TestAdminSiteConfigFAQ(t *testing.T) {
	srv, st, _, _ := newStack(t)
	admin := seedAgentWithRole(t, st, "boss", "secret123", "Boss", "admin")
	if admin.Role != "admin" {
		t.Fatalf("admin role = %q", admin.Role)
	}

	var login struct {
		Token string `json:"token"`
	}
	if code := postJSON(t, srv.URL+"/api/v1/auth/login", map[string]string{"username": "boss", "password": "secret123"}, &login, nil); code != http.StatusOK {
		t.Fatalf("login status = %d", code)
	}

	type navEntry struct {
		Label  string `json:"label"`
		Target string `json:"target"`
	}
	var saved map[string]any
	code := postJSON(t, srv.URL+"/api/v1/admin/site-config", map[string]any{
		"faqs": []map[string]string{
			{"question": "How long does setup take?", "answer": "Usually under one day."},
			{"question": "Can I talk to a human?", "answer": "Yes, a human agent can jump in any time."},
		},
		"navigation": []navEntry{
			{Label: "Docs", Target: "https://example.com/docs"},
			{Label: "Broken", Target: "javascript:alert(1)"},
			{Label: "Relative", Target: "//evil.example.com"},
			{Target: "settings"},
		},
	}, &saved, map[string]string{"Authorization": "Bearer " + login.Token})
	if code != http.StatusOK {
		t.Fatalf("save site config status = %d", code)
	}

	var cfg struct {
		FAQs []struct {
			ID       string `json:"id"`
			Question string `json:"question"`
			Answer   string `json:"answer"`
			Parent   string `json:"parent"`
		} `json:"faqs"`
		Navigation []navEntry `json:"navigation"`
	}
	getJSON(t, srv.URL+"/api/v1/widget/config?siteKey=demo-site", &cfg, nil)
	if got := len(cfg.FAQs); got != 2 {
		t.Fatalf("faq count = %d, want 2", got)
	}
	if cfg.FAQs[0].Question != "How long does setup take?" {
		t.Fatalf("faq question = %q", cfg.FAQs[0].Question)
	}
	// Entries saved without ids still come back addressable so an operator can
	// later point a follow-up question at them.
	if cfg.FAQs[0].ID == "" || cfg.FAQs[0].Parent != "" {
		t.Fatalf("faq[0] = %+v, want a top-level entry with an id", cfg.FAQs[0])
	}

	// Invalid targets are dropped, and the built-in views are always kept so
	// an operator cannot lock themselves out of the settings page.
	want := []navEntry{
		{Label: "Docs", Target: "https://example.com/docs"},
		{Target: "settings"},
		{Target: "inbox"},
	}
	if len(cfg.Navigation) != len(want) {
		t.Fatalf("navigation = %+v, want %+v", cfg.Navigation, want)
	}
	for i, item := range want {
		if cfg.Navigation[i] != item {
			t.Fatalf("navigation[%d] = %+v, want %+v", i, cfg.Navigation[i], item)
		}
	}
}

// TestRoutingRandomAcrossSubAccounts verifies that visitors are spread
// randomly across every online account, the administrator included: whenever
// anyone has a live console the visitor gets an owner instead of waiting in
// the queue.
func TestRoutingRandomAcrossSubAccounts(t *testing.T) {
	srv, st, core, _ := newStack(t)
	ctx := context.Background()

	admin := seedAgentCapped(t, st, "boss", "secret123", "Boss", "admin", 1000)
	first := seedAgentCapped(t, st, "a1", "secret123", "A1", "agent", 1000)
	second := seedAgentCapped(t, st, "a2", "secret123", "A2", "agent", 1000)

	// The router only considers accounts with a live connection, so every
	// account opens a real websocket the same way a browser console would.
	for _, name := range []string{"boss", "a1", "a2"} {
		var login struct {
			Token string `json:"token"`
		}
		if code := postJSON(t, srv.URL+"/api/v1/auth/login", map[string]string{"username": name, "password": "secret123"}, &login, nil); code != http.StatusOK {
			t.Fatalf("login %s status = %d", name, code)
		}
		conn := dial(t, srv.URL, "agent", login.Token)
		defer conn.Close()
		readUntil(t, conn, "ready", 3*time.Second)
	}
	waitFor(t, 2*time.Second, func() bool {
		return core.Hub().IsAgentOnline(admin.ID) &&
			core.Hub().IsAgentOnline(first.ID) &&
			core.Hub().IsAgentOnline(second.ID)
	})

	const trials = 120
	owners := map[string]int{}
	for i := 0; i < trials; i++ {
		convID := id.New("conv")
		if err := st.CreateConversation(ctx, model.Conversation{
			ID: convID, SiteKey: "demo-site", VisitorID: id.New("vis"),
			Status: model.ConvQueued, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
		}); err != nil {
			t.Fatalf("create conversation: %v", err)
		}
		agent, ok, err := core.Router().Assign(ctx, convID)
		if err != nil || !ok {
			t.Fatalf("assign failed: ok=%v err=%v", ok, err)
		}
		owners[agent.ID]++
	}

	if owners[admin.ID] == 0 || owners[first.ID] == 0 || owners[second.ID] == 0 {
		t.Fatalf("expected every online account to receive work, got %v", owners)
	}
	// Pure random should still stay within a loose band around an even split.
	if owners[admin.ID] < trials/6 || owners[first.ID] < trials/6 || owners[second.ID] < trials/6 {
		t.Fatalf("distribution too skewed: %v", owners)
	}
}

// pngOnePixel is a valid 1x1 PNG, used to exercise the image-upload path
// without pulling in a fixture file.
var pngOnePixel = func() []byte {
	data, err := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAAC0lEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==")
	if err != nil {
		panic(err)
	}
	return data
}()

// uploadAttachment posts one file to the upload endpoint and returns the status
// together with the URL the server handed back.
func uploadAttachment(t *testing.T, base, token, filename string, data []byte) (int, string) {
	t.Helper()
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("form file: %v", err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatalf("write part: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	req, err := http.NewRequest(http.MethodPost, base+"/api/v1/upload", &buf)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	defer res.Body.Close()
	var body struct {
		URL string `json:"url"`
	}
	_ = json.NewDecoder(res.Body).Decode(&body)
	return res.StatusCode, body.URL
}

// TestImageUploadAndMessage drives the attachment path end to end: an image is
// uploaded, served back, then posted as an image message the agent receives. It
// also pins the guard that rejects a message carrying a foreign URL, plus the
// size and type limits on upload.
func TestImageUploadAndMessage(t *testing.T) {
	srv, st, _, cfg := newStack(t)
	// The default test config leaves the upload fields unset, so wire them to a
	// throwaway directory with a 1 MiB cap.
	cfg.UploadDir = t.TempDir()
	cfg.MaxUploadBytes = 1 << 20

	seedAgent(t, st, "iris", "secret123", "Iris")
	var login struct {
		Token string `json:"token"`
	}
	if code := postJSON(t, srv.URL+"/api/v1/auth/login", map[string]string{"username": "iris", "password": "secret123"}, &login, nil); code != http.StatusOK {
		t.Fatalf("login status = %d", code)
	}
	agentConn := dial(t, srv.URL, "agent", login.Token)
	defer agentConn.Close()
	readUntil(t, agentConn, "ready", 3*time.Second)

	var session service.VisitorSession
	if code := postJSON(t, srv.URL+"/api/v1/visitor/session", map[string]any{"siteKey": "demo-site", "name": "Ada"}, &session, nil); code != http.StatusOK {
		t.Fatalf("session status = %d", code)
	}
	visitorConn := dial(t, srv.URL, "visitor", session.Token)
	defer visitorConn.Close()
	readUntil(t, visitorConn, "ready", 3*time.Second)

	// A valid PNG is accepted and served back with the right content type.
	code, url := uploadAttachment(t, srv.URL, session.Token, "shot.png", pngOnePixel)
	if code != http.StatusOK {
		t.Fatalf("upload status = %d, want 200", code)
	}
	if !strings.HasPrefix(url, "/api/v1/uploads/") {
		t.Fatalf("upload url = %q", url)
	}
	res, err := http.Get(srv.URL + url)
	if err != nil {
		t.Fatalf("get upload: %v", err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK || res.Header.Get("Content-Type") != "image/png" {
		t.Fatalf("serve upload status=%d type=%q", res.StatusCode, res.Header.Get("Content-Type"))
	}

	// A non-image payload is refused by magic-byte sniffing.
	if code, _ := uploadAttachment(t, srv.URL, session.Token, "note.txt", []byte("just text")); code != http.StatusUnsupportedMediaType {
		t.Fatalf("text upload status = %d, want 415", code)
	}
	// An anonymous caller cannot upload at all.
	if code, _ := uploadAttachment(t, srv.URL, "", "shot.png", pngOnePixel); code != http.StatusUnauthorized {
		t.Fatalf("anonymous upload status = %d, want 401", code)
	}
	// A file just past the cap is rejected in the read path.
	if code, _ := uploadAttachment(t, srv.URL, session.Token, "big.png", make([]byte, (1<<20)+1)); code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized upload status = %d, want 413", code)
	}
	// A body large enough to trip the request cap before the file is parsed is
	// rejected the same way rather than as a generic bad request.
	if code, _ := uploadAttachment(t, srv.URL, session.Token, "huge.png", make([]byte, 2<<20)); code != http.StatusRequestEntityTooLarge {
		t.Fatalf("huge upload status = %d, want 413", code)
	}

	// The uploaded URL travels as an image message and reaches the agent.
	if err := visitorConn.WriteJSON(map[string]any{
		"type": "message.send",
		"data": map[string]any{"tempId": "tmp-img", "content": url, "contentType": "image"},
	}); err != nil {
		t.Fatalf("visitor image send: %v", err)
	}
	ack := readUntil(t, visitorConn, "message.ack", 3*time.Second)
	message, _ := ack["message"].(map[string]any)
	if message == nil || message["contentType"] != model.ContentImage || message["content"] != url {
		t.Fatalf("ack message = %v", ack["message"])
	}
	incoming := readUntil(t, agentConn, "message.new", 3*time.Second)
	if incoming["contentType"] != model.ContentImage || incoming["content"] != url {
		t.Fatalf("agent received %v", incoming)
	}

	// A message may not carry an arbitrary remote URL as an image body.
	if err := visitorConn.WriteJSON(map[string]any{
		"type": "message.send",
		"data": map[string]any{"tempId": "tmp-bad", "content": "https://evil.example.com/x.png", "contentType": "image"},
	}); err != nil {
		t.Fatalf("visitor bad image send: %v", err)
	}
	failure := readUntil(t, visitorConn, "error", 3*time.Second)
	if failure["code"] != "invalid_image" {
		t.Fatalf("error code = %v, want invalid_image", failure["code"])
	}
}

// TestUploadDisabledBySiteSwitch pins the per-site upload switch: while an
// operator has file uploads off, the upload endpoint refuses every caller, and
// switching it back on restores the path.
func TestUploadDisabledBySiteSwitch(t *testing.T) {
	srv, st, _, cfg := newStack(t)
	cfg.UploadDir = t.TempDir()
	cfg.MaxUploadBytes = 1 << 20

	seedAgentWithRole(t, st, "boss", "secret123", "Boss", "admin")
	admin := map[string]string{}
	var login struct {
		Token string `json:"token"`
	}
	if code := postJSON(t, srv.URL+"/api/v1/auth/login", map[string]string{"username": "boss", "password": "secret123"}, &login, nil); code != http.StatusOK {
		t.Fatalf("login status = %d", code)
	}
	admin["Authorization"] = "Bearer " + login.Token

	var session service.VisitorSession
	if code := postJSON(t, srv.URL+"/api/v1/visitor/session", map[string]any{"siteKey": "demo-site", "name": "Ada"}, &session, nil); code != http.StatusOK {
		t.Fatalf("session status = %d", code)
	}

	// With the switch on (the default) the visitor's upload is accepted.
	if code, _ := uploadAttachment(t, srv.URL, session.Token, "shot.png", pngOnePixel); code != http.StatusOK {
		t.Fatalf("upload with switch on = %d, want 200", code)
	}
	// Switching uploads off through the admin endpoint refuses the visitor.
	if code := postJSON(t, srv.URL+"/api/v1/admin/site-config", map[string]any{"uploadEnabled": false}, nil, admin); code != http.StatusOK {
		t.Fatalf("save site config status = %d", code)
	}
	if code, _ := uploadAttachment(t, srv.URL, session.Token, "shot.png", pngOnePixel); code != http.StatusForbidden {
		t.Fatalf("upload with switch off = %d, want 403", code)
	}
	// Switching it back on restores the path.
	if code := postJSON(t, srv.URL+"/api/v1/admin/site-config", map[string]any{"uploadEnabled": true}, nil, admin); code != http.StatusOK {
		t.Fatalf("re-enable status = %d", code)
	}
	if code, _ := uploadAttachment(t, srv.URL, session.Token, "shot.png", pngOnePixel); code != http.StatusOK {
		t.Fatalf("upload after re-enable = %d, want 200", code)
	}
}

// A host-supplied visitor name is a display label, not a proof of identity: it
// is trimmed and length-capped before it reaches the console.
func TestVisitorNameIsSanitized(t *testing.T) {
	srv, _, _, _ := newStack(t)

	var session service.VisitorSession
	if code := postJSON(t, srv.URL+"/api/v1/visitor/session", map[string]any{
		"siteKey": "demo-site",
		"name":    "  " + strings.Repeat("张", 100) + "  ",
	}, &session, nil); code != http.StatusOK {
		t.Fatalf("session status = %d", code)
	}

	got := session.Visitor.Name
	if runes := len([]rune(got)); runes != 64 {
		t.Fatalf("visitor name runes = %d, want 64 (%q)", runes, got)
	}
	if got != strings.TrimSpace(got) {
		t.Fatalf("visitor name = %q, want trimmed", got)
	}
}
