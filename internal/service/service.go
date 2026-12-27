// Package service holds the business rules of the live-chat: opening visitor
// sessions, persisting and fanning out messages, routing conversations and
// maintaining agent presence.
package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/masion/textai/internal/auth"
	"github.com/masion/textai/internal/config"
	"github.com/masion/textai/internal/hub"
	"github.com/masion/textai/internal/id"
	"github.com/masion/textai/internal/model"
	"github.com/masion/textai/internal/routing"
	"github.com/masion/textai/internal/store"
	"github.com/masion/textai/internal/totp"
)

// System message codes persisted with `contentType = "system"`. The browser
// renders a localised sentence for each code.
const (
	SysQueued      = "queued"
	SysAssigned    = "assigned"
	SysTransferred = "transferred"
	SysClosed      = "closed"
	SysOffline     = "agent_offline"
	SysTimeout     = "queue_timeout"
	SysIdleClose   = "idle_timeout"
)

const historyWindow = 50

// ErrExpired is returned when a company subscription has lapsed and the
// console therefore refuses to sign anybody in.
var ErrExpired = errors.New("company subscription expired")

// ErrTOTP is returned when an account that has bound an authenticator presents
// a missing or wrong rolling code.
var ErrTOTP = errors.New("invalid verification code")

// TenantPolicy lets a multi-tenant deployment enforce per-company limits: the
// subscription expiry date and how many operator accounts the company may
// hold. A nil policy means "no limit", so the classic single-tenant mode is
// completely unaffected.
type TenantPolicy interface {
	// SeatLimit caps the number of non-administrator accounts. A value <= 0
	// means unlimited.
	SeatLimit() int
	// Expired reports whether the company subscription has lapsed.
	Expired() bool
}

// Service is the application core shared by the REST API and the websocket hub.
type Service struct {
	cfg    *config.Config
	store  *store.Store
	hub    *hub.Hub
	router *routing.Router
	auth   *auth.Manager
	policy TenantPolicy
	// channelHealth remembers the last observed state of the native email and
	// SMS channels so the console can show more than a static configuration.
	channelHealth channelHealth
	// sessions maps an agent id to the session id of its current token. Single
	// sign-on keeps only the newest entry, so signing in again overwrites it and
	// every earlier token is refused from then on. A Service belongs to exactly
	// one tenant, so the rule never crosses company boundaries.
	sessionsMu sync.Mutex
	sessions   map[string]string
}

// New builds the service.
func New(cfg *config.Config, st *store.Store, h *hub.Hub, r *routing.Router, a *auth.Manager) *Service {
	s := &Service{cfg: cfg, store: st, hub: h, router: r, auth: a, sessions: map[string]string{}}
	h.SetPresenceHandlers(s.onAgentOnline, s.onAgentOffline)
	h.SetVisitorPresenceHandlers(s.onVisitorPresence, s.onVisitorPresence)
	return s
}

// SetPolicy installs the per-company limits enforced on login and account
// creation. Only multi-tenant deployments call it.
func (s *Service) SetPolicy(p TenantPolicy) { s.policy = p }

// CompanyName reports the display name the console login gate must match. In a
// multi-tenant deployment the name lives on the per-company policy, which the
// platform console may change at runtime, so a rename takes effect without a
// restart. A single-tenant deployment falls back to the static configuration.
func (s *Service) CompanyName() string {
	if p, ok := s.policy.(interface{ CompanyName() string }); ok {
		return p.CompanyName()
	}
	return s.cfg.CompanyName
}

// Store exposes the persistence layer.
func (s *Service) Store() *store.Store { return s.store }

// Hub exposes the connection registry.
func (s *Service) Hub() *hub.Hub { return s.hub }

// Router exposes the assignment strategy.
func (s *Service) Router() *routing.Router { return s.router }

// ---------------------------------------------------------------------------
// Sessions
// ---------------------------------------------------------------------------

// VisitorSession is the payload returned when a visitor opens the widget.
type VisitorSession struct {
	Visitor       model.Visitor      `json:"visitor"`
	Conversation  model.Conversation `json:"conversation"`
	History       []model.Message    `json:"history"`
	AgentOnline   bool               `json:"agentOnline"`
	QueuePosition int                `json:"queuePosition"`
	Token         string             `json:"token"`
	ExpiresAt     time.Time          `json:"expiresAt"`
	// Paused reports that the desk has stopped intake, so the widget shows its
	// unavailable notice and waits instead of opening a new conversation.
	Paused bool `json:"paused,omitempty"`
}

// OpenVisitorSession restores or creates the conversation of a visitor. The
// visitor id is derived from a browser fingerprint kept in localStorage, so a
// page refresh silently resumes the same thread. ip is the caller's resolved
// network address; it is recorded on the visitor for the console. When paused
// is true the desk has stopped intake, so the visitor is acknowledged without
// opening a thread and the widget shows its paused notice instead.
func (s *Service) OpenVisitorSession(ctx context.Context, siteKey, visitorID, name string, meta map[string]string, ip string, paused bool) (*VisitorSession, error) {
	if siteKey == "" {
		siteKey = s.cfg.DefaultSiteKey
	}
	if err := s.store.EnsureSite(ctx, siteKey, s.cfg.DefaultSite); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	if visitorID == "" {
		visitorID = id.New("vis")
	}
	visitor := model.Visitor{
		ID:        visitorID,
		SiteKey:   siteKey,
		Name:      strings.TrimSpace(name),
		IPAddress: strings.TrimSpace(ip),
		Meta:      meta,
		FirstSeen: now,
		LastSeen:  now,
	}
	if existing, err := s.store.Visitor(ctx, visitorID); err == nil {
		visitor.FirstSeen = existing.FirstSeen
		if visitor.Name == "" {
			visitor.Name = existing.Name
		}
	} else if !errors.Is(err, store.ErrNotFound) {
		return nil, err
	}
	if err := s.store.UpsertVisitor(ctx, visitor); err != nil {
		return nil, err
	}

	conv, err := s.store.ActiveConversationForVisitor(ctx, visitorID)
	if errors.Is(err, store.ErrNotFound) {
		if paused {
			// Intake has stopped: acknowledge the visitor and hand back an
			// empty session so the widget shows its unavailable notice and
			// waits, without adding a thread the desk would only have to end.
			token, expires, terr := s.auth.Issue(visitorID, model.RoleVisitor)
			if terr != nil {
				return nil, terr
			}
			return &VisitorSession{
				Visitor: visitor,
				Conversation: model.Conversation{
					ID:        "",
					SiteKey:   siteKey,
					VisitorID: visitorID,
					Status:    model.ConvQueued,
					CreatedAt: now,
					UpdatedAt: now,
				},
				History:   []model.Message{},
				Token:     token,
				ExpiresAt: expires,
				Paused:    true,
			}, nil
		}
		conv = model.Conversation{
			ID:        id.New("conv"),
			SiteKey:   siteKey,
			VisitorID: visitorID,
			Status:    model.ConvQueued,
			CreatedAt: now,
			UpdatedAt: now,
		}
		if err := s.store.CreateConversation(ctx, conv); err != nil {
			return nil, err
		}
		if err := s.systemMessage(ctx, conv.ID, SysQueued); err != nil {
			return nil, err
		}
		conv.AgentID = ""
	} else if err != nil {
		return nil, err
	}

	if conv.Status == model.ConvQueued {
		if assigned, ok := s.assignIfQueued(ctx, conv.ID); ok {
			conv = assigned
		}
	}

	history, err := s.store.Messages(ctx, conv.ID, time.Time{}, historyWindow)
	if err != nil {
		return nil, err
	}
	position, _, err := s.router.QueuePosition(ctx, conv.ID)
	if err != nil {
		return nil, err
	}

	token, expires, err := s.auth.Issue(visitorID, model.RoleVisitor)
	if err != nil {
		return nil, err
	}

	return &VisitorSession{
		Visitor:       visitor,
		Conversation:  conv,
		History:       history,
		AgentOnline:   conv.AgentID != "" && s.hub.IsAgentOnline(conv.AgentID),
		QueuePosition: position,
		Token:         token,
		ExpiresAt:     expires,
		Paused:        paused,
	}, nil
}

// AgentLogin validates credentials and returns a token. When the account has
// bound an authenticator app the rolling code must match as well, so a stolen
// password alone is no longer enough to sign in.
func (s *Service) AgentLogin(ctx context.Context, username, password, totpCode string) (model.Agent, string, time.Time, error) {
	agent, hash, err := s.store.AgentByUsername(ctx, username)
	if errors.Is(err, store.ErrNotFound) {
		return model.Agent{}, "", time.Time{}, fmt.Errorf("invalid credentials")
	}
	if err != nil {
		return model.Agent{}, "", time.Time{}, err
	}
	if !auth.CheckPassword(hash, password) {
		return model.Agent{}, "", time.Time{}, fmt.Errorf("invalid credentials")
	}
	if agent.TOTPEnabled {
		secret, err := s.store.AgentTOTPSecret(ctx, agent.ID)
		if err != nil {
			return model.Agent{}, "", time.Time{}, err
		}
		if !totp.Verify(secret, totpCode, time.Now().UTC()) {
			return model.Agent{}, "", time.Time{}, ErrTOTP
		}
	}
	if s.policy != nil && s.policy.Expired() {
		return model.Agent{}, "", time.Time{}, ErrExpired
	}
	// Single sign-on: every login gets a fresh session id, becomes the account's
	// only active session, and evicts any console still holding the previous
	// token.
	sessionID := id.New("sess")
	token, expires, err := s.auth.IssueSession(agent.ID, model.RoleAgent, sessionID)
	if err != nil {
		return model.Agent{}, "", time.Time{}, err
	}
	s.bindSession(agent.ID, sessionID)
	s.hub.KickAgent(agent.ID)
	return agent, token, expires, nil
}

// bindSession records sessionID as the agent's current login, replacing any
// earlier one.
func (s *Service) bindSession(agentID, sessionID string) {
	s.sessionsMu.Lock()
	s.sessions[agentID] = sessionID
	s.sessionsMu.Unlock()
}

// SessionValid reports whether a token carrying sessionID is still the agent's
// active login. A token without a session id, or an agent with no recorded
// session (for instance right after a restart), is accepted, so the rule can
// never lock an operator out of their own account.
func (s *Service) SessionValid(agentID, sessionID string) bool {
	s.sessionsMu.Lock()
	current, ok := s.sessions[agentID]
	s.sessionsMu.Unlock()
	if !ok || current == "" {
		return true
	}
	return current == sessionID
}

// ---------------------------------------------------------------------------
// Messaging
// ---------------------------------------------------------------------------

// SendVisitorMessage persists and fans out a message written by a visitor.
// contentType is "text" or "image"; for an image the content is the URL of an
// already-uploaded attachment.
func (s *Service) SendVisitorMessage(ctx context.Context, convID, clientMsgID, content, contentType string) (model.Message, error) {
	conv, err := s.store.Conversation(ctx, convID)
	if err != nil {
		return model.Message{}, err
	}
	if conv.Status == model.ConvClosed {
		return model.Message{}, fmt.Errorf("conversation is closed")
	}

	visitor, err := s.store.Visitor(ctx, conv.VisitorID)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return model.Message{}, err
	}

	msg := model.Message{
		ID:             id.New("msg"),
		ConversationID: convID,
		SenderType:     model.SenderVisitor,
		SenderID:       conv.VisitorID,
		SenderName:     visitor.Name,
		ContentType:    contentType,
		Content:        content,
		Status:         model.MsgSent,
		ClientMsgID:    clientMsgID,
		CreatedAt:      time.Now().UTC(),
	}
	if err := s.store.CreateMessage(ctx, msg); err != nil {
		return model.Message{}, err
	}

	env := model.Envelope{Type: model.EventMessageNew, Data: msg}
	s.hub.BroadcastConversation(convID, env, "")
	// Admins are copied on every visitor message, claimed or not, so their
	// console can chime even for conversations nobody has picked up yet.
	s.hub.BroadcastAdmins(convID, env)
	s.broadcastAgents(s.conversationUpdated(ctx, convID))

	// Keyword auto-reply: if the conversation is unassigned and a canned
	// template matches the visitor's message, the bot answers immediately.
	s.maybeAutoReply(ctx, conv, content)

	return msg, nil
}

// SendAgentMessage persists and fans out a message written by an agent. A
// queued conversation is claimed by the agent on the fly.
func (s *Service) SendAgentMessage(ctx context.Context, agent model.Agent, convID, clientMsgID, content, contentType string) (model.Message, error) {
	conv, err := s.store.Conversation(ctx, convID)
	if err != nil {
		return model.Message{}, err
	}
	if conv.Status == model.ConvClosed {
		return model.Message{}, fmt.Errorf("conversation is closed")
	}
	if conv.AgentID == "" {
		if err := s.store.AssignAgent(ctx, convID, agent.ID); err != nil {
			return model.Message{}, err
		}
		s.announceAssignment(ctx, convID)
	} else if conv.AgentID != agent.ID && agent.Role != "admin" {
		return model.Message{}, fmt.Errorf("conversation belongs to another agent")
	}

	msg := model.Message{
		ID:             id.New("msg"),
		ConversationID: convID,
		SenderType:     model.SenderAgent,
		SenderID:       agent.ID,
		SenderName:     agent.DisplayName,
		ContentType:    contentType,
		Content:        content,
		Status:         model.MsgSent,
		ClientMsgID:    clientMsgID,
		CreatedAt:      time.Now().UTC(),
	}
	if err := s.store.CreateMessage(ctx, msg); err != nil {
		return model.Message{}, err
	}

	s.hub.BroadcastConversation(convID, model.Envelope{Type: model.EventMessageNew, Data: msg}, "")
	s.broadcastAgents(s.conversationUpdated(ctx, convID))
	s.notifyChannel(conv, msg)
	return msg, nil
}

// RecallVisitorMessage withdraws a message the visitor themself sent. A
// conversation has a single visitor, so matching the conversation is enough to
// prove authorship.
func (s *Service) RecallVisitorMessage(ctx context.Context, convID, messageID string) error {
	msg, err := s.store.Message(ctx, messageID)
	if err != nil {
		return err
	}
	if msg.ConversationID != convID {
		return fmt.Errorf("message does not belong to this conversation")
	}
	if msg.SenderType != model.SenderVisitor {
		return fmt.Errorf("only the sender can recall a message")
	}
	return s.recall(ctx, convID, messageID)
}

// RecallAgentMessage withdraws a message at an agent's request. The agent must
// be handling the conversation (or be an admin) and may retract any entry in it
// — the visitor's, their own, or a colleague's from an earlier assignment — so
// the thread can be kept clean.
func (s *Service) RecallAgentMessage(ctx context.Context, agent model.Agent, convID, messageID string) error {
	conv, err := s.store.Conversation(ctx, convID)
	if err != nil {
		return err
	}
	if conv.AgentID != "" && conv.AgentID != agent.ID && agent.Role != "admin" {
		return fmt.Errorf("conversation belongs to another agent")
	}
	msg, err := s.store.Message(ctx, messageID)
	if err != nil {
		return err
	}
	if msg.ConversationID != convID {
		return fmt.Errorf("message does not belong to this conversation")
	}
	return s.recall(ctx, convID, messageID)
}

// recall removes the row and fans the deletion out to every open tab. Authorship
// is enforced by the callers. There is no time limit, so a message can be
// withdrawn at any point in the thread.
func (s *Service) recall(ctx context.Context, convID, messageID string) error {
	if err := s.store.DeleteMessage(ctx, convID, messageID); err != nil {
		return err
	}
	s.hub.BroadcastConversation(convID, model.Envelope{
		Type: model.EventMessageRecalled,
		Data: model.RecalledMessage{ConversationID: convID, MessageID: messageID},
	}, "")
	s.broadcastAgents(s.conversationUpdated(ctx, convID))
	return nil
}

// MarkRead promotes messages of the given side to `read` and notifies peers.
func (s *Service) MarkRead(ctx context.Context, convID, reader string) error {
	sender := model.SenderVisitor
	if reader == model.RoleVisitor {
		sender = model.SenderAgent
	}
	upTo := time.Now().UTC()
	if err := s.store.MarkReadUpTo(ctx, convID, sender, upTo); err != nil {
		return err
	}
	s.hub.BroadcastConversation(convID, model.Envelope{
		Type: model.EventMessageRead,
		Data: model.ReadReceipt{By: reader, UpTo: upTo, ConvID: convID},
	}, "")
	return nil
}

// ---------------------------------------------------------------------------
// Routing
// ---------------------------------------------------------------------------

// ClaimConversation assigns a conversation to an agent, either from the queue
// or by taking it over from a colleague.
func (s *Service) ClaimConversation(ctx context.Context, agent model.Agent, convID string) (model.Conversation, error) {
	conv, err := s.store.Conversation(ctx, convID)
	if err != nil {
		return conv, err
	}
	if conv.Status == model.ConvClosed {
		return conv, fmt.Errorf("conversation is closed")
	}
	if err := s.store.AssignAgent(ctx, convID, agent.ID); err != nil {
		return conv, err
	}
	s.announceAssignment(ctx, convID)
	return s.store.Conversation(ctx, convID)
}

// TransferConversation hands a conversation over to another agent.
func (s *Service) TransferConversation(ctx context.Context, convID, toAgentID string) (model.Conversation, error) {
	target, err := s.router.ValidateTransferTarget(ctx, toAgentID)
	if err != nil {
		return model.Conversation{}, err
	}
	if err := s.store.AssignAgent(ctx, convID, target.ID); err != nil {
		return model.Conversation{}, err
	}
	if err := s.systemMessage(ctx, convID, SysTransferred); err != nil {
		return model.Conversation{}, err
	}
	s.announceAssignment(ctx, convID)
	return s.store.Conversation(ctx, convID)
}

// AssignConversation routes a conversation to a chosen agent on behalf of an
// administrator. Unlike a transfer it does not require the target to be online
// or to have spare capacity: the owner is recorded right away and an offline
// agent picks the conversation up as soon as they connect.
func (s *Service) AssignConversation(ctx context.Context, convID, agentID string) (model.Conversation, error) {
	if agentID == "" {
		return model.Conversation{}, fmt.Errorf("agent id is required")
	}
	target, err := s.store.Agent(ctx, agentID)
	if err != nil {
		return model.Conversation{}, err
	}
	conv, err := s.store.Conversation(ctx, convID)
	if err != nil {
		return model.Conversation{}, err
	}
	if conv.Status == model.ConvClosed {
		return conv, fmt.Errorf("conversation is closed")
	}
	if conv.AgentID == target.ID {
		conv.VisitorOnline = s.hub.IsVisitorOnline(conv.ID)
		return conv, nil
	}
	if err := s.store.AssignAgent(ctx, convID, target.ID); err != nil {
		return conv, err
	}
	// A first assignment reads differently from a hand-over between colleagues.
	notice := SysAssigned
	if conv.AgentID != "" {
		notice = SysTransferred
	}
	if err := s.systemMessage(ctx, convID, notice); err != nil {
		return conv, err
	}
	s.announceAssignment(ctx, convID)
	return s.store.Conversation(ctx, convID)
}

// CloseConversation ends a thread. Closing frees the owner's capacity, so the
// waiting queue is flushed immediately and the freed slot is handed to the
// next visitor instead of waiting for the agent to act by hand.
func (s *Service) CloseConversation(ctx context.Context, convID string) error {
	if err := s.endConversation(ctx, convID); err != nil {
		return err
	}
	s.ReassignWork(ctx)
	return nil
}

// endConversation ends a thread: it persists the closed status, tells the
// visitor the conversation is over and nudges every console to refetch. It
// leaves the queue-stats broadcast to its caller so a bulk sweep can report
// the totals once instead of after every conversation.
func (s *Service) endConversation(ctx context.Context, convID string) error {
	if err := s.store.CloseConversation(ctx, convID); err != nil {
		return err
	}
	if err := s.systemMessage(ctx, convID, SysClosed); err != nil {
		return err
	}
	s.hub.BroadcastConversation(convID, model.Envelope{
		Type: model.EventClosed,
		Data: map[string]string{"conversationId": convID},
	}, "")
	s.broadcastAgents(model.Envelope{Type: model.EventConversation, Data: map[string]string{"conversationId": convID}})
	return nil
}

// CloseAllConversations ends every conversation that is still live — waiting in
// the queue or under way — in one sweep. It backs the administrator's
// emergency stop: when a hundred visitors are queued and the desk cannot keep
// up, a single action clears the board so the team can restart from a clean
// slate. It returns how many conversations were ended.
func (s *Service) CloseAllConversations(ctx context.Context) (int, error) {
	active, err := s.store.ActiveConversations(ctx, 5000)
	if err != nil {
		return 0, err
	}
	closed := 0
	for _, conv := range active {
		if err := s.endConversation(ctx, conv.ID); err != nil {
			continue
		}
		closed++
	}
	s.broadcastQueueStats(ctx)
	return closed, nil
}

// ReassignWork flushes the waiting queue into the available agents.
func (s *Service) ReassignWork(ctx context.Context) {
	assigned, err := s.router.DrainQueue(ctx)
	if err != nil {
		return
	}
	for _, conv := range assigned {
		s.announceAssignment(ctx, conv.ID)
	}
	s.broadcastQueueStats(ctx)
}

// SweepQueued closes conversations that are still waiting in the queue after
// the visitor has been idle for longer than the configured timeout. It keeps
// visitors who gave up from occupying the queue forever. A no-op when the
// timeout is disabled.
func (s *Service) SweepQueued(ctx context.Context) {
	timeout := s.cfg.QueueTimeout
	if timeout <= 0 {
		return
	}
	cutoff := time.Now().UTC().Add(-timeout)

	stale, err := s.store.StaleQueuedConversations(ctx, cutoff, 200)
	if err != nil || len(stale) == 0 {
		return
	}
	for _, conv := range stale {
		closed, err := s.store.CloseStaleQueued(ctx, conv.ID, cutoff)
		if err != nil || !closed {
			continue
		}
		if err := s.systemMessage(ctx, conv.ID, SysTimeout); err != nil {
			continue
		}
		s.hub.BroadcastConversation(conv.ID, model.Envelope{
			Type: model.EventClosed,
			Data: map[string]string{"conversationId": conv.ID},
		}, "")
		s.broadcastAgents(model.Envelope{Type: model.EventConversation, Data: map[string]string{"conversationId": conv.ID}})
	}
	s.broadcastQueueStats(ctx)
}

// SweepOpen closes in-progress conversations whose visitor has gone away and
// stayed silent for longer than the configured timeout. It stops a thread an
// operator forgot to end from holding that agent's capacity forever. A visitor
// that is still connected is always left alone. A no-op when the timeout is
// disabled.
func (s *Service) SweepOpen(ctx context.Context) {
	timeout := s.cfg.OpenTimeout
	if timeout <= 0 {
		return
	}
	cutoff := time.Now().UTC().Add(-timeout)

	stale, err := s.store.StaleOpenConversations(ctx, cutoff, 200)
	if err != nil || len(stale) == 0 {
		return
	}
	ended := 0
	for _, conv := range stale {
		// Never end a conversation the visitor is still watching.
		if s.hub.IsVisitorOnline(conv.ID) {
			continue
		}
		closed, err := s.store.CloseStaleOpen(ctx, conv.ID, cutoff)
		if err != nil || !closed {
			continue
		}
		if err := s.systemMessage(ctx, conv.ID, SysIdleClose); err != nil {
			continue
		}
		s.hub.BroadcastConversation(conv.ID, model.Envelope{
			Type: model.EventClosed,
			Data: map[string]string{"conversationId": conv.ID},
		}, "")
		s.broadcastAgents(model.Envelope{Type: model.EventConversation, Data: map[string]string{"conversationId": conv.ID}})
		ended++
	}
	if ended > 0 {
		// Ending an open conversation frees a slot; hand it to the queue.
		s.ReassignWork(ctx)
		return
	}
	s.broadcastQueueStats(ctx)
}

// SetAgentStatus lets an agent toggle between online and busy.
func (s *Service) SetAgentStatus(ctx context.Context, agentID, status string) error {
	switch status {
	case model.StatusOnline, model.StatusBusy, model.StatusOffline:
	default:
		return fmt.Errorf("unsupported status %q", status)
	}
	return s.store.SetAgentStatus(ctx, agentID, status)
}

// Stats aggregates the dashboard counters.
func (s *Service) Stats(ctx context.Context) (model.QueueStats, error) {
	counts, err := s.store.ConversationStatusCounts(ctx)
	if err != nil {
		return model.QueueStats{}, err
	}
	agents, err := s.store.Agents(ctx)
	if err != nil {
		return model.QueueStats{}, err
	}

	var stats model.QueueStats
	stats.Queued = counts[model.ConvQueued]
	stats.Open = counts[model.ConvOpen]
	stats.Visitors = s.hub.VisitorCount()
	for _, a := range agents {
		switch a.Status {
		case model.StatusOnline:
			stats.OnlineAgents++
		case model.StatusBusy:
			stats.BusyAgents++
		default:
			stats.OfflineAgents++
		}
	}
	return stats, nil
}

// ---------------------------------------------------------------------------
// Presence callbacks wired into the hub
// ---------------------------------------------------------------------------

func (s *Service) onAgentOnline(agentID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if agent, err := s.store.Agent(ctx, agentID); err == nil && agent.Status == model.StatusOffline {
		_ = s.store.SetAgentStatus(ctx, agentID, model.StatusOnline)
	}
	s.broadcastAgentStatus(ctx, agentID)
	s.ReassignWork(ctx)
	s.notifyAgentConversations(ctx, agentID)
}

func (s *Service) onAgentOffline(agentID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_ = s.store.SetAgentStatus(ctx, agentID, model.StatusOffline)
	s.broadcastAgentStatus(ctx, agentID)

	// Push the conversations owned by the agent back to the queue and let the
	// router redistribute them.
	convs, err := s.store.Conversations(ctx, store.ConversationFilter{Status: model.ConvOpen, AgentID: agentID, Limit: 200})
	if err != nil {
		return
	}
	for _, conv := range convs {
		if err := s.store.Requeue(ctx, conv.ID); err != nil {
			continue
		}
		if err := s.systemMessage(ctx, conv.ID, SysOffline); err != nil {
			continue
		}
		s.hub.BroadcastConversation(conv.ID, model.Envelope{
			Type: model.EventQueued,
			Data: map[string]any{"conversationId": conv.ID, "reason": "agent_offline"},
		}, "")
		s.pushPresence(ctx, conv.ID)
	}
	s.ReassignWork(ctx)
}

// onVisitorPresence reacts to a visitor tab appearing or leaving. It refreshes
// the live presence of the conversation for the visitor side and pushes an
// updated conversation to every agent console so the roster reflects that the
// visitor is no longer connected.
func (s *Service) onVisitorPresence(convID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	s.pushPresence(ctx, convID)
	s.broadcastAgents(s.conversationUpdated(ctx, convID))
	s.broadcastQueueStats(ctx)
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func (s *Service) assignIfQueued(ctx context.Context, convID string) (model.Conversation, bool) {
	conv, err := s.store.Conversation(ctx, convID)
	if err != nil || conv.Status != model.ConvQueued {
		return conv, false
	}
	if _, ok, err := s.router.Assign(ctx, convID); err != nil || !ok {
		return conv, false
	}
	if err := s.systemMessage(ctx, convID, SysAssigned); err != nil {
		return conv, false
	}
	s.announceAssignment(ctx, convID)
	updated, err := s.store.Conversation(ctx, convID)
	if err != nil {
		return conv, false
	}
	return updated, true
}

// announceAssignment informs the visitor (and every agent console) that the
// conversation now has an owner.
func (s *Service) announceAssignment(ctx context.Context, convID string) {
	conv, err := s.store.Conversation(ctx, convID)
	if err != nil {
		return
	}
	conv.VisitorOnline = s.hub.IsVisitorOnline(conv.ID)
	s.hub.BroadcastConversation(convID, model.Envelope{
		Type: model.EventAssigned,
		Data: map[string]any{
			"conversationId": conv.ID,
			"agent":          map[string]string{"id": conv.AgentID, "name": conv.AgentName},
		},
	}, "")
	s.pushPresence(ctx, convID)
	s.hub.WatchAgent(conv.AgentID, convID)
	s.broadcastAgents(model.Envelope{Type: model.EventConversation, Data: conv})
	s.broadcastQueueStats(ctx)

	if conv.AgentID != "" {
		msgs, err := s.store.Messages(ctx, convID, time.Time{}, historyWindow)
		if err == nil {
			s.hub.SendAgent(conv.AgentID, model.Envelope{
				Type: model.EventReady,
				Data: map[string]any{"conversationId": convID, "messages": msgs, "conversation": conv},
			})
		}
	}
}

func (s *Service) pushPresence(ctx context.Context, convID string) {
	conv, err := s.store.Conversation(ctx, convID)
	if err != nil {
		return
	}
	position, ahead, err := s.router.QueuePosition(ctx, convID)
	if err != nil {
		return
	}
	s.hub.BroadcastConversation(convID, model.Envelope{
		Type: model.EventPresence,
		Data: model.Presence{
			AgentOnline:   conv.AgentID != "" && s.hub.IsAgentOnline(conv.AgentID),
			VisitorOnline: s.hub.IsVisitorOnline(convID),
			QueuePosition: position,
			QueuedAhead:   ahead,
		},
	}, "")
}

func (s *Service) broadcastAgentStatus(ctx context.Context, agentID string) {
	agent, err := s.store.Agent(ctx, agentID)
	if err != nil {
		return
	}
	s.hub.BroadcastAgents(model.Envelope{Type: model.EventAgentStatus, Data: agent})

	convs, err := s.store.Conversations(ctx, store.ConversationFilter{Status: model.ConvOpen, AgentID: agentID, Limit: 200})
	if err != nil {
		return
	}
	for _, conv := range convs {
		s.pushPresence(ctx, conv.ID)
	}
}

func (s *Service) notifyAgentConversations(ctx context.Context, agentID string) {
	convs, err := s.store.Conversations(ctx, store.ConversationFilter{Status: model.ConvOpen, AgentID: agentID, Limit: 200})
	if err != nil {
		return
	}
	for _, conv := range convs {
		s.pushPresence(ctx, conv.ID)
	}
}

func (s *Service) broadcastQueueStats(ctx context.Context) {
	stats, err := s.Stats(ctx)
	if err != nil {
		return
	}
	s.hub.BroadcastAgents(model.Envelope{Type: model.EventQueueStats, Data: stats})
}

func (s *Service) conversationUpdated(ctx context.Context, convID string) model.Envelope {
	conv, err := s.store.Conversation(ctx, convID)
	if err != nil {
		return model.Envelope{Type: model.EventConversation, Data: map[string]string{"conversationId": convID}}
	}
	conv.VisitorOnline = s.hub.IsVisitorOnline(conv.ID)
	return model.Envelope{Type: model.EventConversation, Data: conv}
}

func (s *Service) broadcastAgents(env model.Envelope) {
	s.hub.BroadcastAgents(env)
}

func (s *Service) systemMessage(ctx context.Context, convID, code string) error {
	msg := model.Message{
		ID:             id.New("msg"),
		ConversationID: convID,
		SenderType:     model.SenderSystem,
		ContentType:    model.ContentSystem,
		Content:        code,
		Status:         model.MsgRead,
		CreatedAt:      time.Now().UTC(),
	}
	if err := s.store.CreateMessage(ctx, msg); err != nil {
		return err
	}
	s.hub.BroadcastConversation(convID, model.Envelope{Type: model.EventMessageNew, Data: msg}, "")
	return nil
}
