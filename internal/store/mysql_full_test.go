package store

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/masion/textai/internal/id"
	"github.com/masion/textai/internal/model"
)

// TestMySQLFull exercises a whole database — not just the messages table — on a
// real MySQL server, which is what a company with a dedicated MySQL instance
// gets. It is skipped unless TEXTAI_TEST_MYSQL_DSN points at a scratch
// database.
//
// It concentrates on the statements that had to be reworded for MySQL: the
// reserved `key` column of sites and settings, the three upserts, and the full
// schema's idempotency. Everything gets a freshly generated id, so re-running
// it against the same database neither collides nor needs a cleanup.
func TestMySQLFull(t *testing.T) {
	dsn := os.Getenv("TEXTAI_TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("TEXTAI_TEST_MYSQL_DSN is not set; skipping the mysql integration test")
	}

	ctx := context.Background()
	st, err := Open(ctx, Options{Driver: DriverMySQL, DSN: dsn})
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	// The full DDL, the inline indexes and the tolerated ADD COLUMNs all have to
	// survive a second application.
	second, err := Open(ctx, Options{Driver: DriverMySQL, DSN: dsn})
	if err != nil {
		t.Fatalf("re-open mysql: %v", err)
	}
	_ = second.Close()

	now := time.Now().UTC()
	suffix := id.New("t")

	// --- agents -----------------------------------------------------------
	agent := model.Agent{
		ID: id.New("agt"), Username: "agent-" + suffix, DisplayName: "MySQL Tester",
		Role: model.RoleAgent, Status: model.StatusOffline, MaxConcurrent: 5, CreatedAt: now,
	}
	if err := st.CreateAgent(ctx, agent, "hash-"+agent.ID); err != nil {
		t.Fatalf("create agent: %v", err)
	}
	if _, hash, err := st.AgentByUsername(ctx, agent.Username); err != nil || hash != "hash-"+agent.ID {
		t.Fatalf("agent by username = %q, %v", hash, err)
	}

	// --- sites (reserved `key` column + INSERT IGNORE) --------------------
	siteKey := "site-" + suffix
	if err := st.EnsureSite(ctx, siteKey, "MySQL"); err != nil {
		t.Fatalf("ensure site: %v", err)
	}
	if err := st.EnsureSite(ctx, siteKey, "MySQL again"); err != nil {
		t.Fatalf("ensure site twice (must be a no-op): %v", err)
	}
	if cfg, ok, err := st.SiteConfig(ctx, siteKey); err != nil || !ok || cfg != "{}" {
		t.Fatalf("site config = %q, %v, %v", cfg, ok, err)
	}
	if err := st.SetSiteConfig(ctx, siteKey, `{"theme":"dark"}`); err != nil {
		t.Fatalf("set site config: %v", err)
	}
	if cfg, _, err := st.SiteConfig(ctx, siteKey); err != nil || cfg != `{"theme":"dark"}` {
		t.Fatalf("site config after set = %q, %v", cfg, err)
	}

	// --- settings (reserved `key` column + ON DUPLICATE KEY UPDATE) -------
	if err := st.SetSetting(ctx, "site."+siteKey, "one"); err != nil {
		t.Fatalf("set setting: %v", err)
	}
	if err := st.SetSetting(ctx, "site."+siteKey, "two"); err != nil {
		t.Fatalf("overwrite setting: %v", err)
	}
	if v, ok, err := st.Setting(ctx, "site."+siteKey); err != nil || !ok || v != "two" {
		t.Fatalf("setting = %q, %v, %v", v, ok, err)
	}
	if err := st.DeleteSetting(ctx, "site."+siteKey); err != nil {
		t.Fatalf("delete setting: %v", err)
	}
	if _, ok, _ := st.Setting(ctx, "site."+siteKey); ok {
		t.Fatalf("a deleted setting must be gone")
	}

	// --- visitors (ON DUPLICATE KEY UPDATE with VALUES) -------------------
	visitor := model.Visitor{
		ID: id.New("vis"), SiteKey: siteKey, Name: "Ada " + suffix,
		Meta: map[string]string{"k": "v"}, FirstSeen: now, LastSeen: now,
	}
	if err := st.UpsertVisitor(ctx, visitor); err != nil {
		t.Fatalf("upsert visitor: %v", err)
	}
	visitor.Name = ""
	visitor.LastSeen = now.Add(time.Minute)
	visitor.Meta = map[string]string{"k": "v2"}
	if err := st.UpsertVisitor(ctx, visitor); err != nil {
		t.Fatalf("upsert visitor again: %v", err)
	}
	stored, err := st.Visitor(ctx, visitor.ID)
	if err != nil {
		t.Fatalf("load visitor: %v", err)
	}
	if stored.Name != "Ada "+suffix {
		t.Fatalf("an empty name must not wipe the stored one, got %q", stored.Name)
	}
	if stored.Meta["k"] != "v2" {
		t.Fatalf("visitor meta was not refreshed: %+v", stored.Meta)
	}

	// --- conversations + messages ----------------------------------------
	conv := model.Conversation{
		ID: id.New("cnv"), SiteKey: siteKey, VisitorID: visitor.ID,
		Channel: model.ChannelWeb, Status: model.ConvQueued, CreatedAt: now, UpdatedAt: now,
	}
	if err := st.CreateConversation(ctx, conv); err != nil {
		t.Fatalf("create conversation: %v", err)
	}
	body := "100%_ready " + suffix
	msg := model.Message{
		ID: id.New("msg"), ConversationID: conv.ID, SenderType: model.SenderVisitor,
		SenderName: "Ada", ContentType: "text", Content: body,
		Status: model.MsgSent, ClientMsgID: id.New("cli"), CreatedAt: now,
	}
	if err := st.CreateMessage(ctx, msg); err != nil {
		t.Fatalf("create message: %v", err)
	}
	if got, err := st.Message(ctx, msg.ID); err != nil || got.Content != body {
		t.Fatalf("message round-trip = %q, %v", got.Content, err)
	}
	if found, err := st.SearchMessages(ctx, body, visitor.ID, 10); err != nil || len(found) != 1 {
		t.Fatalf("search messages = %d, %v", len(found), err)
	}

	// --- ratings (ON DUPLICATE KEY UPDATE on conversation_id) -------------
	rating := model.Rating{ID: id.New("rat"), ConversationID: conv.ID, Score: 3, Comment: "first", CreatedAt: now}
	if err := st.SaveRating(ctx, rating); err != nil {
		t.Fatalf("save rating: %v", err)
	}
	rating.Score = 5
	rating.Comment = "second"
	if err := st.SaveRating(ctx, rating); err != nil {
		t.Fatalf("re-save rating: %v", err)
	}
	latest, err := st.RatingForConversation(ctx, conv.ID)
	if err != nil {
		t.Fatalf("rating for conversation: %v", err)
	}
	if latest == nil || latest.Score != 5 || latest.Comment != "second" {
		t.Fatalf("rating = %+v", latest)
	}

	// --- audit ------------------------------------------------------------
	entry := model.AuditEntry{
		ID: id.New("aud"), ActorID: agent.ID, ActorName: "MySQL Tester",
		Action: "test.mysql", Target: conv.ID, Detail: "ran", CreatedAt: now,
	}
	if err := st.InsertAudit(ctx, entry); err != nil {
		t.Fatalf("insert audit: %v", err)
	}
	if list, err := st.AuditEntries(ctx, 20); err != nil || len(list) == 0 {
		t.Fatalf("audit entries = %d, %v", len(list), err)
	}
}
