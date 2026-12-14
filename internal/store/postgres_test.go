package store

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/masion/textai/internal/id"
	"github.com/masion/textai/internal/model"
)

// TestPostgres exercises the store against a real PostgreSQL server. It is
// skipped unless TEXTAI_TEST_PG_DSN points at a scratch database, because the
// everyday build and test run only have SQLite available.
//
// Everything gets a freshly generated id, so re-running it against the same
// database neither collides with the previous run nor needs a cleanup.
func TestPostgres(t *testing.T) {
	dsn := os.Getenv("TEXTAI_TEST_PG_DSN")
	if dsn == "" {
		t.Skip("TEXTAI_TEST_PG_DSN is not set; skipping the postgres integration test")
	}

	ctx := context.Background()
	st, err := Open(ctx, Options{Driver: DriverPostgres, DSN: dsn})
	if err != nil {
		t.Fatalf("open postgres: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	// Opening a second time must be a no-op: the DDL has to be idempotent.
	second, err := Open(ctx, Options{Driver: DriverPostgres, DSN: dsn})
	if err != nil {
		t.Fatalf("re-open postgres: %v", err)
	}
	_ = second.Close()

	now := time.Now().UTC()
	suffix := id.New("t")

	// --- agents -----------------------------------------------------------
	admin := model.Agent{
		ID: id.New("agt"), Username: "admin-" + suffix, DisplayName: "Owner",
		Role: "admin", Status: model.StatusOffline, MaxConcurrent: 5, CreatedAt: now,
	}
	agent := model.Agent{
		ID: id.New("agt"), Username: "agent-" + suffix, DisplayName: "Postgres Tester",
		Role: model.RoleAgent, Status: model.StatusOffline, MaxConcurrent: 5, CreatedAt: now.Add(time.Millisecond),
	}
	for _, a := range []model.Agent{admin, agent} {
		if err := st.CreateAgent(ctx, a, "hash-"+a.ID); err != nil {
			t.Fatalf("create agent %s: %v", a.Username, err)
		}
	}
	got, hash, err := st.AgentByUsername(ctx, agent.Username)
	if err != nil {
		t.Fatalf("agent by username: %v", err)
	}
	if got.ID != agent.ID || hash != "hash-"+agent.ID {
		t.Fatalf("agent by username returned %+v / %q", got, hash)
	}
	if !got.CreatedAt.Equal(agent.CreatedAt) {
		t.Fatalf("created_at round-trip: got %s want %s", got.CreatedAt, agent.CreatedAt)
	}
	if n, err := st.AgentCount(ctx); err != nil || n < 2 {
		t.Fatalf("agent count = %d, %v", n, err)
	}
	if n, err := st.CountAdmins(ctx); err != nil || n < 1 {
		t.Fatalf("count admins = %d, %v", n, err)
	}
	if _, err := st.CountSeats(ctx); err != nil {
		t.Fatalf("count seats: %v", err)
	}

	// --- sites (ON CONFLICT DO NOTHING) -----------------------------------
	siteKey := "site-" + suffix
	if err := st.EnsureSite(ctx, siteKey, "Postgres"); err != nil {
		t.Fatalf("ensure site: %v", err)
	}
	if err := st.EnsureSite(ctx, siteKey, "Postgres again"); err != nil {
		t.Fatalf("ensure site twice: %v", err)
	}
	if cfg, ok, err := st.SiteConfig(ctx, siteKey); err != nil || !ok || cfg != "{}" {
		t.Fatalf("site config = %q, %v, %v", cfg, ok, err)
	}
	if err := st.SetSiteConfig(ctx, siteKey, `{"theme":"dark"}`); err != nil {
		t.Fatalf("set site config: %v", err)
	}

	// --- visitors (ON CONFLICT DO UPDATE with excluded.*) -----------------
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
	if stored.Channel != model.ChannelWeb || stored.Meta["k"] != "v2" {
		t.Fatalf("visitor round-trip: %+v", stored)
	}

	// --- conversations (COALESCE sub-selects + closed-conversation filter) -
	conv := model.Conversation{
		ID: id.New("cnv"), SiteKey: siteKey, VisitorID: visitor.ID,
		Channel: model.ChannelWeb, Status: model.ConvQueued, CreatedAt: now, UpdatedAt: now,
	}
	if err := st.CreateConversation(ctx, conv); err != nil {
		t.Fatalf("create conversation: %v", err)
	}
	if _, err := st.Conversation(ctx, conv.ID); err != nil {
		t.Fatalf("load conversation: %v", err)
	}
	if err := st.AssignAgent(ctx, conv.ID, agent.ID); err != nil {
		t.Fatalf("assign agent: %v", err)
	}
	loads, err := st.OpenLoadPerAgent(ctx)
	if err != nil {
		t.Fatalf("open load per agent: %v", err)
	}
	if loads[agent.ID] < 1 {
		t.Fatalf("open load for %s = %d", agent.ID, loads[agent.ID])
	}
	if _, err := st.ConversationStatusCounts(ctx); err != nil {
		t.Fatalf("conversation status counts: %v", err)
	}
	if list, err := st.Conversations(ctx, ConversationFilter{Search: visitor.ID, Limit: 10}); err != nil || len(list) == 0 {
		t.Fatalf("search conversations = %d, %v", len(list), err)
	}
	if list, err := st.ConversationsByVisitor(ctx, visitor.ID, 10); err != nil || len(list) == 0 {
		t.Fatalf("conversations by visitor = %d, %v", len(list), err)
	}
	if list, err := st.ConversationsBetween(ctx, now.Add(-time.Hour), now.Add(time.Hour)); err != nil || len(list) == 0 {
		t.Fatalf("conversations between = %d, %v", len(list), err)
	}

	// --- messages (transaction + LIKE ... ESCAPE) -------------------------
	// The body carries the LIKE wildcards so the escape clause is really used.
	body := "100%_ready " + suffix
	msg := model.Message{
		ID: id.New("msg"), ConversationID: conv.ID, SenderType: model.SenderVisitor,
		SenderName: "Ada", ContentType: "text", Content: body,
		Status: model.MsgSent, ClientMsgID: id.New("cli"), CreatedAt: now,
	}
	if err := st.CreateMessage(ctx, msg); err != nil {
		t.Fatalf("create message: %v", err)
	}
	reply := msg
	reply.ID = id.New("msg")
	reply.SenderType = model.SenderAgent
	reply.SenderID = agent.ID
	reply.Content = "on it"
	reply.CreatedAt = now.Add(time.Second)
	if err := st.CreateMessage(ctx, reply); err != nil {
		t.Fatalf("create reply: %v", err)
	}

	after, err := st.Conversation(ctx, conv.ID)
	if err != nil {
		t.Fatalf("reload conversation: %v", err)
	}
	if after.LastMessage != "on it" || after.LastMessageType != "text" {
		t.Fatalf("last message = %q / %q", after.LastMessage, after.LastMessageType)
	}
	if after.LastMessageAt == nil || !after.LastMessageAt.Equal(reply.CreatedAt) {
		t.Fatalf("last_message_at = %v want %v", after.LastMessageAt, reply.CreatedAt)
	}
	if after.UnreadAgent != 1 || after.UnreadVisitor != 1 {
		t.Fatalf("unread counters: agent=%d visitor=%d", after.UnreadAgent, after.UnreadVisitor)
	}

	history, err := st.Messages(ctx, conv.ID, time.Time{}, 10)
	if err != nil {
		t.Fatalf("messages: %v", err)
	}
	if len(history) != 2 || history[0].ID != msg.ID {
		t.Fatalf("history = %d entries, first %s", len(history), history[0].ID)
	}
	if history[0].CreatedAt.IsZero() || !history[1].CreatedAt.After(history[0].CreatedAt) {
		t.Fatalf("history ordering: %s then %s", history[0].CreatedAt, history[1].CreatedAt)
	}

	found, err := st.SearchMessages(ctx, body, visitor.ID, 10)
	if err != nil {
		t.Fatalf("search messages: %v", err)
	}
	if len(found) != 1 || found[0].ID != msg.ID {
		t.Fatalf("search messages = %d hits", len(found))
	}
	// An underscore is a LIKE wildcard, so an unescaped search for "0_ready"
	// would match too; the escape clause has to keep it literal.
	if loose, err := st.SearchMessages(ctx, "0_ready", visitor.ID, 10); err != nil || len(loose) != 0 {
		t.Fatalf("underscore must stay literal: %d hits, %v", len(loose), err)
	}
	if n, err := st.CountMessagesOfVisitor(ctx, visitor.ID); err != nil || n < 2 {
		t.Fatalf("count visitor messages = %d, %v", n, err)
	}
	if err := st.MarkReadUpTo(ctx, conv.ID, model.SenderAgent, now.Add(time.Hour)); err != nil {
		t.Fatalf("mark read: %v", err)
	}
	if err := st.ClearUnread(ctx, conv.ID, model.SenderVisitor); err != nil {
		t.Fatalf("clear unread: %v", err)
	}
	if err := st.BumpUnread(ctx, conv.ID, model.SenderVisitor, now.Add(2*time.Second)); err != nil {
		t.Fatalf("bump unread: %v", err)
	}

	// --- ratings (ON CONFLICT(conversation_id) DO UPDATE) -----------------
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
	if v, err := st.LatestRatingOfVisitor(ctx, visitor.ID); err != nil || v == nil || v.Score != 5 {
		t.Fatalf("latest rating of visitor = %+v, %v", v, err)
	}

	// --- reporting --------------------------------------------------------
	rep, err := st.Report(ctx, now.Add(-time.Hour), now.Add(time.Hour))
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	var seen int
	for _, ar := range rep.PerAgent {
		if ar.AgentID == agent.ID {
			seen = ar.Messages
		}
	}
	if seen < 1 {
		t.Fatalf("per-agent messages = %d", seen)
	}
	if rep.AvgRating <= 0 {
		t.Fatalf("average rating = %v", rep.AvgRating)
	}

	// --- audit ------------------------------------------------------------
	entry := model.AuditEntry{
		ID: id.New("aud"), ActorID: agent.ID, ActorName: "Postgres Tester",
		Action: "test.postgres", Target: conv.ID, Detail: "ran", CreatedAt: now,
	}
	if err := st.InsertAudit(ctx, entry); err != nil {
		t.Fatalf("insert audit: %v", err)
	}
	if list, err := st.AuditEntries(ctx, 20); err != nil || len(list) == 0 {
		t.Fatalf("audit entries = %d, %v", len(list), err)
	}

	// --- queue sweep (MAX sub-select + conditional close) ------------------
	// Deliberately ancient, so the sweep's oldest-first limit can never push it
	// out behind leftovers from an earlier run of this test.
	old := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	stale := model.Conversation{
		ID: id.New("cnv"), SiteKey: siteKey, VisitorID: visitor.ID,
		Channel: model.ChannelWeb, Status: model.ConvQueued, CreatedAt: old, UpdatedAt: old,
	}
	if err := st.CreateConversation(ctx, stale); err != nil {
		t.Fatalf("create stale conversation: %v", err)
	}
	queued, err := st.StaleQueuedConversations(ctx, now.Add(-time.Hour), 50)
	if err != nil {
		t.Fatalf("stale queue: %v", err)
	}
	var foundStale bool
	for _, c := range queued {
		if c.ID == stale.ID {
			foundStale = true
		}
	}
	if !foundStale {
		t.Fatalf("the stale conversation is missing from the sweep list")
	}
	closed, err := st.CloseStaleQueued(ctx, stale.ID, now.Add(-time.Hour))
	if err != nil || !closed {
		t.Fatalf("close stale queued = %v, %v", closed, err)
	}
	if closed, err := st.CloseStaleQueued(ctx, stale.ID, now.Add(-time.Hour)); err != nil || closed {
		t.Fatalf("a conversation must only be closed once: %v, %v", closed, err)
	}

	// --- recall (hard delete + MAX sub-select repair) ---------------------
	if err := st.DeleteMessage(ctx, conv.ID, reply.ID); err != nil {
		t.Fatalf("delete message: %v", err)
	}
	if _, err := st.Message(ctx, reply.ID); err != ErrNotFound {
		t.Fatalf("a recalled message must be gone, got %v", err)
	}
	repaired, err := st.Conversation(ctx, conv.ID)
	if err != nil {
		t.Fatalf("reload conversation after recall: %v", err)
	}
	if repaired.LastMessageAt == nil || !repaired.LastMessageAt.Equal(msg.CreatedAt) {
		t.Fatalf("last_message_at after recall = %v want %v", repaired.LastMessageAt, msg.CreatedAt)
	}

	// --- closing a conversation ------------------------------------------
	if err := st.Requeue(ctx, conv.ID); err != nil {
		t.Fatalf("requeue: %v", err)
	}
	if err := st.CloseConversation(ctx, conv.ID); err != nil {
		t.Fatalf("close conversation: %v", err)
	}

	// --- agent maintenance ------------------------------------------------
	if err := st.UpdateAgent(ctx, agent.ID, "Renamed", model.RoleAgent, 9); err != nil {
		t.Fatalf("update agent: %v", err)
	}
	if err := st.SetAgentPassword(ctx, agent.ID, "new-hash"); err != nil {
		t.Fatalf("set agent password: %v", err)
	}
	if err := st.SetAgentStatus(ctx, agent.ID, model.StatusOnline); err != nil {
		t.Fatalf("set agent status: %v", err)
	}
	if err := st.ResetAgentStatuses(ctx); err != nil {
		t.Fatalf("reset agent statuses: %v", err)
	}
	online, err := st.Agent(ctx, agent.ID)
	if err != nil {
		t.Fatalf("reload agent: %v", err)
	}
	if online.DisplayName != "Renamed" || online.Status != model.StatusOffline || online.MaxConcurrent != 9 {
		t.Fatalf("agent after update: %+v", online)
	}
	if agents, err := st.Agents(ctx); err != nil || len(agents) == 0 {
		t.Fatalf("list agents = %d, %v", len(agents), err)
	}
	if err := st.DeleteAgent(ctx, admin.ID); err != nil {
		t.Fatalf("delete agent: %v", err)
	}
	if err := st.DeleteAgent(ctx, admin.ID); err != ErrNotFound {
		t.Fatalf("deleting twice must report a missing row, got %v", err)
	}
}
