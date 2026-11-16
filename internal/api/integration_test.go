package api_test

import (
	"bytes"
	"context"
	"encoding/json"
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

	st, err := store.Open(context.Background(), cfg.DBPath)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	connections := hub.New(nil, nil)
	router := routing.New(st, connections)
	tokens := auth.New(cfg.JWTSecret, cfg.JWTTTL)
	core := service.New(cfg, st, connections, router, tokens)

	srv := httptest.NewServer(api.New(cfg, core, tokens).Handler())
	t.Cleanup(srv.Close)
	return srv, st, core, cfg
}

func seedAgentWithRole(t *testing.T, st *store.Store, username, password, display, role string) model.Agent {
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
		MaxConcurrent: 5,
		CreatedAt:     time.Now().UTC(),
	}
	if err := st.CreateAgent(context.Background(), agent, hash); err != nil {
		t.Fatalf("create agent: %v", err)
	}
	return agent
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
	url := "ws" + strings.TrimPrefix(base, "http") + "/ws?role=" + role + "&token=" + token
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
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
		"siteKey":   "demo-site",
		"visitorId": "vis_test",
		"name":      "Bob",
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

// TestRoutingBalancesLoad verifies the least-load strategy with a round-robin
// tie-break across two online agents.
func TestRoutingBalancesLoad(t *testing.T) {
	srv, st, core, _ := newStack(t)
	ctx := context.Background()

	first := seedAgent(t, st, "a1", "secret123", "A1")
	second := seedAgent(t, st, "a2", "secret123", "A2")
	for _, a := range []model.Agent{first, second} {
		if err := st.SetAgentStatus(ctx, a.ID, model.StatusOnline); err != nil {
			t.Fatalf("set status: %v", err)
		}
	}
	// The router only considers agents with a live connection, so both agents
	// open a real websocket the same way a browser console would.
	for _, name := range []string{"a1", "a2"} {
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
		return core.Hub().IsAgentOnline(first.ID) && core.Hub().IsAgentOnline(second.ID)
	})

	owners := map[string]int{}
	for i := 0; i < 4; i++ {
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

	if owners[first.ID] != 2 || owners[second.ID] != 2 {
		t.Fatalf("expected an even split, got %v", owners)
	}
}
