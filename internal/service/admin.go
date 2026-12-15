package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/masion/textai/internal/auth"
	"github.com/masion/textai/internal/id"
	"github.com/masion/textai/internal/model"
	"github.com/masion/textai/internal/store"
)

// Agent CRUD, audit trail, ratings, visitor profiles and reports. These are the
// back-office operations layered on top of the core live-chat rules.

// ValidAgentRoles are the roles an administrator may assign.
var ValidAgentRoles = map[string]bool{"agent": true, "admin": true}

// CreateAgent registers a new operator and records the action.
func (s *Service) CreateAgent(ctx context.Context, actor model.Agent, username, password, displayName, role string, maxConcurrent int) (model.Agent, error) {
	username = strings.TrimSpace(username)
	displayName = strings.TrimSpace(displayName)
	if len(username) < 3 {
		return model.Agent{}, fmt.Errorf("username must be at least 3 characters")
	}
	if len(password) < 8 {
		return model.Agent{}, fmt.Errorf("password must be at least 8 characters")
	}
	if !ValidAgentRoles[role] {
		role = "agent"
	}
	if displayName == "" {
		displayName = username
	}
	// Operators (everyone who is not a company administrator) consume a seat.
	// The platform may cap how many a company is allowed to hold.
	if role != "admin" && s.policy != nil {
		if limit := s.policy.SeatLimit(); limit > 0 {
			seats, err := s.store.CountSeats(ctx)
			if err != nil {
				return model.Agent{}, err
			}
			if seats >= limit {
				return model.Agent{}, fmt.Errorf("客服子账号已达上限（%d 个），请升级套餐或删除现有账号", limit)
			}
		}
	}
	if maxConcurrent <= 0 {
		maxConcurrent = s.cfg.MaxConcurrent
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return model.Agent{}, err
	}
	agent := model.Agent{
		ID:            id.New("agt"),
		Username:      username,
		DisplayName:   displayName,
		Role:          role,
		Status:        model.StatusOffline,
		MaxConcurrent: maxConcurrent,
		CreatedAt:     time.Now().UTC(),
	}
	if err := s.store.CreateAgent(ctx, agent, hash); err != nil {
		return model.Agent{}, err
	}
	s.Audit(ctx, actor, "agent.create", agent.ID, "username="+agent.Username+" role="+agent.Role)
	return agent, nil
}

// UpdateAgent edits an operator's profile. The last administrator cannot be
// demoted, so the back office can never lock itself out.
func (s *Service) UpdateAgent(ctx context.Context, actor model.Agent, targetID, displayName, role string, maxConcurrent int) (model.Agent, error) {
	current, err := s.store.Agent(ctx, targetID)
	if err != nil {
		return model.Agent{}, err
	}
	displayName = strings.TrimSpace(displayName)
	if displayName == "" {
		displayName = current.Username
	}
	if !ValidAgentRoles[role] {
		role = current.Role
	}
	if current.Role == "admin" && role != "admin" {
		admins, err := s.store.CountAdmins(ctx)
		if err != nil {
			return model.Agent{}, err
		}
		if admins <= 1 {
			return model.Agent{}, fmt.Errorf("cannot demote the last administrator")
		}
	}
	if maxConcurrent <= 0 {
		maxConcurrent = current.MaxConcurrent
	}
	if err := s.store.UpdateAgent(ctx, targetID, displayName, role, maxConcurrent); err != nil {
		return model.Agent{}, err
	}
	updated, err := s.store.Agent(ctx, targetID)
	if err != nil {
		return model.Agent{}, err
	}
	s.Audit(ctx, actor, "agent.update", targetID, "displayName="+displayName+" role="+role)
	return updated, nil
}

// ResetAgentPassword sets a new password for an operator.
func (s *Service) ResetAgentPassword(ctx context.Context, actor model.Agent, targetID, password string) error {
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters")
	}
	if _, err := s.store.Agent(ctx, targetID); err != nil {
		return err
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	if err := s.store.SetAgentPassword(ctx, targetID, hash); err != nil {
		return err
	}
	s.Audit(ctx, actor, "agent.password", targetID, "")
	return nil
}

// DeleteAgent removes an operator. Their open conversations are pushed back to
// the queue first so no thread is stranded without an owner. The last
// administrator cannot be deleted.
func (s *Service) DeleteAgent(ctx context.Context, actor model.Agent, targetID string) error {
	target, err := s.store.Agent(ctx, targetID)
	if err != nil {
		return err
	}
	if target.Role == "admin" {
		admins, err := s.store.CountAdmins(ctx)
		if err != nil {
			return err
		}
		if admins <= 1 {
			return fmt.Errorf("cannot delete the last administrator")
		}
	}
	convs, err := s.store.Conversations(ctx, store.ConversationFilter{Status: model.ConvOpen, AgentID: targetID, Limit: 200})
	if err != nil {
		return err
	}
	for _, conv := range convs {
		if err := s.store.Requeue(ctx, conv.ID); err != nil {
			continue
		}
		_ = s.systemMessage(ctx, conv.ID, SysOffline)
		s.hub.BroadcastConversation(conv.ID, model.Envelope{
			Type: model.EventQueued,
			Data: map[string]any{"conversationId": conv.ID, "reason": "agent_removed"},
		}, "")
		s.pushPresence(ctx, conv.ID)
	}
	if err := s.store.DeleteAgent(ctx, targetID); err != nil {
		return err
	}
	s.Audit(ctx, actor, "agent.delete", targetID, "username="+target.Username)
	s.ReassignWork(ctx)
	s.broadcastQueueStats(ctx)
	return nil
}

// Audit appends one entry to the audit trail. Failures are swallowed: an audit
// write must never break the action it records.
func (s *Service) Audit(ctx context.Context, actor model.Agent, action, target, detail string) {
	entry := model.AuditEntry{
		ID:        id.New("aud"),
		ActorID:   actor.ID,
		ActorName: actor.DisplayName,
		Action:    action,
		Target:    target,
		Detail:    detail,
		CreatedAt: time.Now().UTC(),
	}
	_ = s.store.InsertAudit(ctx, entry)
}

// AuditEntries lists the newest audit entries.
func (s *Service) AuditEntries(ctx context.Context, limit int) ([]model.AuditEntry, error) {
	return s.store.AuditEntries(ctx, limit)
}

// SubmitRating stores a visitor's satisfaction score for a conversation. The
// score is clamped to 1..5; only the conversation's own visitor may rate it,
// which the caller enforces by resolving the conversation from the token.
func (s *Service) SubmitRating(ctx context.Context, convID string, score int, comment string) (model.Rating, error) {
	if score < 1 || score > 5 {
		return model.Rating{}, fmt.Errorf("score must be between 1 and 5")
	}
	conv, err := s.store.Conversation(ctx, convID)
	if err != nil {
		return model.Rating{}, err
	}
	rating := model.Rating{
		ID:             id.New("rat"),
		ConversationID: conv.ID,
		Score:          score,
		Comment:        strings.TrimSpace(comment),
		CreatedAt:      time.Now().UTC(),
	}
	if err := s.store.SaveRating(ctx, rating); err != nil {
		return model.Rating{}, err
	}
	s.broadcastAgents(s.conversationUpdated(ctx, convID))
	return rating, nil
}

// SetVisitorNote stores the private remark an agent keeps about a visitor. The
// note is agent-facing only: it surfaces in the console's profile panel and is
// never delivered to the visitor's widget.
func (s *Service) SetVisitorNote(ctx context.Context, visitorID, note, author string) error {
	return s.store.SetVisitorNote(ctx, visitorID, strings.TrimSpace(note), strings.TrimSpace(author))
}

// VisitorProfile assembles a visitor's history for the console's detail panel.
func (s *Service) VisitorProfile(ctx context.Context, visitorID string) (model.VisitorProfile, error) {
	visitor, err := s.store.Visitor(ctx, visitorID)
	if err != nil {
		return model.VisitorProfile{}, err
	}
	convs, err := s.store.ConversationsByVisitor(ctx, visitorID, 50)
	if err != nil {
		return model.VisitorProfile{}, err
	}
	for i := range convs {
		convs[i].VisitorOnline = s.hub.IsVisitorOnline(convs[i].ID)
	}
	count, err := s.store.CountMessagesOfVisitor(ctx, visitorID)
	if err != nil {
		return model.VisitorProfile{}, err
	}
	rating, err := s.store.LatestRatingOfVisitor(ctx, visitorID)
	if err != nil {
		return model.VisitorProfile{}, err
	}
	if convs == nil {
		convs = []model.Conversation{}
	}
	return model.VisitorProfile{
		Visitor:           visitor,
		Conversations:     convs,
		ConversationCount: len(convs),
		MessageCount:      count,
		LastRating:        rating,
	}, nil
}

// Report returns the analytics aggregate for the given window.
func (s *Service) Report(ctx context.Context, from, to time.Time) (model.Report, error) {
	if to.IsZero() {
		to = time.Now().UTC()
	}
	if from.IsZero() {
		from = to.AddDate(0, 0, -29)
	}
	if !from.Before(to) {
		return model.Report{}, fmt.Errorf("from must be before to")
	}
	return s.store.Report(ctx, from, to)
}
