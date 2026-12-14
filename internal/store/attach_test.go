package store

import (
	"context"
	"testing"
	"time"

	"github.com/masion/textai/internal/id"
	"github.com/masion/textai/internal/model"
)

// TestAttachedMessagesBackend exercises the split deployment: conversations and
// everything else stay in the main database while messages live in a separate
// one. Both are SQLite here, which is enough to prove that no query joins the
// two, and it runs everywhere without a server.
func TestAttachedMessagesBackend(t *testing.T) {
	ctx := context.Background()

	main, err := Open(ctx, Options{DSN: ":memory:"})
	if err != nil {
		t.Fatalf("open main store: %v", err)
	}
	t.Cleanup(func() { _ = main.Close() })

	backend, err := OpenMessages(ctx, Options{DSN: t.TempDir() + "/messages.db"})
	if err != nil {
		t.Fatalf("open message backend: %v", err)
	}
	t.Cleanup(func() { _ = backend.Close() })

	main.AttachMessages(backend)

	now := time.Now().UTC()
	siteKey := "site-" + id.New("t")
	if err := main.EnsureSite(ctx, siteKey, "Split"); err != nil {
		t.Fatalf("ensure site: %v", err)
	}
	agent := model.Agent{
		ID: id.New("agt"), Username: "agent-" + id.New("t"), DisplayName: "Split Tester",
		Role: model.RoleAgent, Status: model.StatusOffline, MaxConcurrent: 5, CreatedAt: now,
	}
	if err := main.CreateAgent(ctx, agent, "hash"); err != nil {
		t.Fatalf("create agent: %v", err)
	}
	visitor := model.Visitor{
		ID: id.New("vis"), SiteKey: siteKey, Name: "Ada", Meta: map[string]string{},
		FirstSeen: now, LastSeen: now,
	}
	if err := main.UpsertVisitor(ctx, visitor); err != nil {
		t.Fatalf("upsert visitor: %v", err)
	}
	conv := model.Conversation{
		ID: id.New("cnv"), SiteKey: siteKey, VisitorID: visitor.ID,
		Channel: model.ChannelWeb, Status: model.ConvQueued, CreatedAt: now, UpdatedAt: now,
	}
	if err := main.CreateConversation(ctx, conv); err != nil {
		t.Fatalf("create conversation: %v", err)
	}
	if err := main.AssignAgent(ctx, conv.ID, agent.ID); err != nil {
		t.Fatalf("assign agent: %v", err)
	}

	body := "100%_ready " + id.New("t")
	msg := model.Message{
		ID: id.New("msg"), ConversationID: conv.ID, SenderType: model.SenderVisitor,
		SenderName: "Ada", ContentType: "text", Content: body,
		Status: model.MsgSent, ClientMsgID: id.New("cli"), CreatedAt: now,
	}
	if err := main.CreateMessage(ctx, msg); err != nil {
		t.Fatalf("create message: %v", err)
	}
	reply := msg
	reply.ID = id.New("msg")
	reply.SenderType = model.SenderAgent
	reply.SenderID = agent.ID
	reply.Content = "on it"
	reply.ClientMsgID = id.New("cli")
	reply.CreatedAt = now.Add(time.Second)
	if err := main.CreateMessage(ctx, reply); err != nil {
		t.Fatalf("create reply: %v", err)
	}

	// The messages must be in the backend and nowhere else.
	if n := countRows(t, ctx, backend.db, `SELECT COUNT(*) FROM messages`); n != 2 {
		t.Fatalf("backend holds %d messages, want 2", n)
	}
	if n := countRows(t, ctx, main.db, `SELECT COUNT(*) FROM messages`); n != 0 {
		t.Fatalf("the main database must not keep new messages, found %d", n)
	}

	// The preview and counters are derived state and stay in the main database.
	after, err := main.Conversation(ctx, conv.ID)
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

	// Reading history goes to the backend.
	history, err := main.Messages(ctx, conv.ID, time.Time{}, 10)
	if err != nil {
		t.Fatalf("messages: %v", err)
	}
	if len(history) != 2 || history[0].ID != msg.ID || history[1].ID != reply.ID {
		t.Fatalf("history = %d entries", len(history))
	}
	if _, err := main.Message(ctx, reply.ID); err != nil {
		t.Fatalf("load reply: %v", err)
	}

	// Search: with a visitor filter (resolved in the main database) and without.
	found, err := main.SearchMessages(ctx, body, visitor.ID, 10)
	if err != nil {
		t.Fatalf("search by visitor: %v", err)
	}
	if len(found) != 1 || found[0].ID != msg.ID {
		t.Fatalf("search by visitor = %d hits", len(found))
	}
	if all, err := main.SearchMessages(ctx, body, "", 10); err != nil || len(all) != 1 {
		t.Fatalf("search across conversations = %d hits, %v", len(all), err)
	}
	if loose, err := main.SearchMessages(ctx, "0_ready", visitor.ID, 10); err != nil || len(loose) != 0 {
		t.Fatalf("underscore must stay literal: %d hits, %v", len(loose), err)
	}
	if n, err := main.CountMessagesOfVisitor(ctx, visitor.ID); err != nil || n != 2 {
		t.Fatalf("count visitor messages = %d, %v", n, err)
	}

	// Reporting reads the window from the backend and the agents from the main
	// database.
	rep, err := main.Report(ctx, now.Add(-time.Hour), now.Add(time.Hour))
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	if rep.Messages != 2 || rep.Conversations != 1 {
		t.Fatalf("report messages = %d, conversations = %d", rep.Messages, rep.Conversations)
	}
	var perAgent int
	for _, ar := range rep.PerAgent {
		if ar.AgentID == agent.ID {
			perAgent = ar.Messages
		}
	}
	// Both messages belong to a conversation assigned to this agent, and the
	// report attributes every message to the conversation's agent.
	if perAgent != 2 {
		t.Fatalf("per-agent messages = %d, want 2", perAgent)
	}

	// Marking read touches the backend and then the counter here.
	if err := main.MarkReadUpTo(ctx, conv.ID, model.SenderAgent, now.Add(time.Hour)); err != nil {
		t.Fatalf("mark read: %v", err)
	}
	stored, err := backend.messageByID(ctx, reply.ID)
	if err != nil {
		t.Fatalf("reload reply: %v", err)
	}
	if stored.Status != model.MsgRead {
		t.Fatalf("reply status = %q, want %q", stored.Status, model.MsgRead)
	}
	after, err = main.Conversation(ctx, conv.ID)
	if err != nil {
		t.Fatalf("reload conversation: %v", err)
	}
	// Marking the agent's messages read clears the visitor's unread counter, the
	// one that tracks the side which just read them.
	if after.UnreadVisitor != 0 || after.UnreadAgent != 1 {
		t.Fatalf("counters after mark-read: agent=%d visitor=%d", after.UnreadAgent, after.UnreadVisitor)
	}

	// Recalling the newest message repairs the preview from the backend.
	if err := main.DeleteMessage(ctx, conv.ID, reply.ID); err != nil {
		t.Fatalf("delete message: %v", err)
	}
	if _, err := main.Message(ctx, reply.ID); err != ErrNotFound {
		t.Fatalf("a recalled message must be gone, got %v", err)
	}
	after, err = main.Conversation(ctx, conv.ID)
	if err != nil {
		t.Fatalf("reload conversation after recall: %v", err)
	}
	if after.LastMessage != body {
		t.Fatalf("preview after recall = %q, want %q", after.LastMessage, body)
	}
	if after.LastMessageAt == nil || !after.LastMessageAt.Equal(msg.CreatedAt) {
		t.Fatalf("last_message_at after recall = %v want %v", after.LastMessageAt, msg.CreatedAt)
	}
	if err := main.DeleteMessage(ctx, conv.ID, reply.ID); err != ErrNotFound {
		t.Fatalf("deleting twice must report a missing row, got %v", err)
	}
}

// TestAttachedMessagesBackendRefusesToFallBack pins the failure semantics: when
// a company has configured its own database and that database is unavailable, a
// send fails instead of quietly landing in the built-in one.
func TestAttachedMessagesBackendRefusesToFallBack(t *testing.T) {
	ctx := context.Background()

	main, err := Open(ctx, Options{DSN: ":memory:"})
	if err != nil {
		t.Fatalf("open main store: %v", err)
	}
	t.Cleanup(func() { _ = main.Close() })

	backend, err := OpenMessages(ctx, Options{DSN: t.TempDir() + "/messages.db"})
	if err != nil {
		t.Fatalf("open message backend: %v", err)
	}
	// Closing the pool stands in for an unreachable customer database: the
	// backend stays attached but every statement against it now fails.
	if err := backend.Close(); err != nil {
		t.Fatalf("close backend: %v", err)
	}
	main.AttachMessages(backend)

	now := time.Now().UTC()
	siteKey := "site-" + id.New("t")
	if err := main.EnsureSite(ctx, siteKey, "Split"); err != nil {
		t.Fatalf("ensure site: %v", err)
	}
	visitor := model.Visitor{
		ID: id.New("vis"), SiteKey: siteKey, Name: "Ada", Meta: map[string]string{},
		FirstSeen: now, LastSeen: now,
	}
	if err := main.UpsertVisitor(ctx, visitor); err != nil {
		t.Fatalf("upsert visitor: %v", err)
	}
	conv := model.Conversation{
		ID: id.New("cnv"), SiteKey: siteKey, VisitorID: visitor.ID,
		Channel: model.ChannelWeb, Status: model.ConvQueued, CreatedAt: now, UpdatedAt: now,
	}
	if err := main.CreateConversation(ctx, conv); err != nil {
		t.Fatalf("create conversation: %v", err)
	}

	msg := model.Message{
		ID: id.New("msg"), ConversationID: conv.ID, SenderType: model.SenderVisitor,
		SenderName: "Ada", ContentType: "text", Content: "hello",
		Status: model.MsgSent, ClientMsgID: id.New("cli"), CreatedAt: now,
	}
	if err := main.CreateMessage(ctx, msg); err == nil {
		t.Fatal("a send must fail when the customer database is unreachable")
	}
	if n := countRows(t, ctx, main.db, `SELECT COUNT(*) FROM messages`); n != 0 {
		t.Fatalf("a failed send must not fall back to the built-in database, found %d rows", n)
	}
}

func countRows(t *testing.T, ctx context.Context, d *db, query string) int {
	t.Helper()
	var n int
	if err := d.QueryRowContext(ctx, query).Scan(&n); err != nil {
		t.Fatalf("count rows: %v", err)
	}
	return n
}
