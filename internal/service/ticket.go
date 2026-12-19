package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/masion/textai/internal/id"
	"github.com/masion/textai/internal/model"
)

const (
	maxTicketSubject = 200
	maxTicketBody    = 5000
	maxTicketCategor = 64
)

// ticketStatuses and ticketPriorities are the values the console may send. Any
// other value is rejected at the service boundary so the database never holds a
// status the UI cannot render.
var (
	ticketStatuses   = map[string]bool{model.TicketNew: true, model.TicketOpen: true, model.TicketPending: true, model.TicketResolved: true, model.TicketClosed: true}
	ticketPriorities = map[string]bool{model.TicketLow: true, model.TicketNormal: true, model.TicketHigh: true, model.TicketUrgent: true}
)

// TicketDetail is a ticket together with its full thread.
type TicketDetail struct {
	Ticket   model.Ticket          `json:"ticket"`
	Messages []model.TicketMessage `json:"messages"`
}

// TicketPatch describes the fields of a ticket an update may change. A nil
// pointer means "leave as is", so an empty string can be set deliberately.
type TicketPatch struct {
	Subject     *string
	Description *string
	Status      *string
	Priority    *string
	Category    *string
	AssigneeID  *string
	VisitorID   *string
}

// TicketModuleEnabled reports whether the ticket module is switched on for a
// site. It reads the same per-site flag the console writes, so work the
// service starts on its own (such as a lead-driven auto-ticket) can honour the
// switch just like the HTTP layer does.
func (s *Service) TicketModuleEnabled(ctx context.Context, siteKey string) bool {
	if siteKey == "" {
		siteKey = s.cfg.DefaultSiteKey
	}
	raw, ok, err := s.store.SiteConfig(ctx, siteKey)
	if err != nil || !ok || raw == "" {
		return false
	}
	var cfg struct {
		TicketEnabled bool `json:"ticketEnabled"`
	}
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return false
	}
	return cfg.TicketEnabled
}

// CreateTicket opens a new ticket. The creator is the acting agent; the
// visitor and conversation links are optional unless the ticket is born from a
// chat, in which case the caller supplies them. Status starts at "new".
func (s *Service) CreateTicket(ctx context.Context, actor model.Agent, subject, description, priority, category, visitorID, conversationID string) (model.Ticket, error) {
	subject = strings.TrimSpace(subject)
	description = strings.TrimSpace(description)
	priority = strings.TrimSpace(priority)
	category = strings.TrimSpace(category)
	if subject == "" {
		return model.Ticket{}, errors.New("subject is required")
	}
	if len([]rune(subject)) > maxTicketSubject {
		return model.Ticket{}, fmt.Errorf("subject exceeds %d characters", maxTicketSubject)
	}
	if len([]rune(description)) > maxTicketBody {
		return model.Ticket{}, fmt.Errorf("description exceeds %d characters", maxTicketBody)
	}
	if len([]rune(category)) > maxTicketCategor {
		return model.Ticket{}, fmt.Errorf("category exceeds %d characters", maxTicketCategor)
	}
	if priority == "" {
		priority = model.TicketNormal
	}
	if !ticketPriorities[priority] {
		return model.Ticket{}, fmt.Errorf("invalid priority %q", priority)
	}

	now := time.Now().UTC()
	t := model.Ticket{
		ID:             id.New("tk"),
		Subject:        subject,
		Description:    description,
		Status:         model.TicketNew,
		Priority:       priority,
		Category:       category,
		CreatorID:      actor.ID,
		VisitorID:      visitorID,
		ConversationID: conversationID,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := s.store.CreateTicket(ctx, t); err != nil {
		return model.Ticket{}, err
	}
	s.Audit(ctx, actor, "ticket.create", t.ID, subject)
	return s.loadTicket(ctx, t.ID)
}

// UpdateTicket applies a partial change to a ticket and returns the reloaded
// row (so resolved names and the message count are fresh).
func (s *Service) UpdateTicket(ctx context.Context, actor model.Agent, ticketID string, patch TicketPatch) (model.Ticket, error) {
	t, err := s.store.Ticket(ctx, ticketID)
	if err != nil {
		return model.Ticket{}, err
	}

	if patch.Subject != nil {
		subject := strings.TrimSpace(*patch.Subject)
		if subject == "" {
			return model.Ticket{}, errors.New("subject is required")
		}
		if len([]rune(subject)) > maxTicketSubject {
			return model.Ticket{}, fmt.Errorf("subject exceeds %d characters", maxTicketSubject)
		}
		t.Subject = subject
	}
	if patch.Description != nil {
		description := strings.TrimSpace(*patch.Description)
		if len([]rune(description)) > maxTicketBody {
			return model.Ticket{}, fmt.Errorf("description exceeds %d characters", maxTicketBody)
		}
		t.Description = description
	}
	if patch.Priority != nil {
		priority := strings.TrimSpace(*patch.Priority)
		if !ticketPriorities[priority] {
			return model.Ticket{}, fmt.Errorf("invalid priority %q", priority)
		}
		t.Priority = priority
	}
	if patch.Category != nil {
		category := strings.TrimSpace(*patch.Category)
		if len([]rune(category)) > maxTicketCategor {
			return model.Ticket{}, fmt.Errorf("category exceeds %d characters", maxTicketCategor)
		}
		t.Category = category
	}
	if patch.AssigneeID != nil {
		t.AssigneeID = strings.TrimSpace(*patch.AssigneeID)
	}
	if patch.VisitorID != nil {
		t.VisitorID = strings.TrimSpace(*patch.VisitorID)
	}
	if patch.Status != nil {
		status := strings.TrimSpace(*patch.Status)
		if !ticketStatuses[status] {
			return model.Ticket{}, fmt.Errorf("invalid status %q", status)
		}
		// Resolving stamps the time; reopening clears it, so the report of
		// resolution never carries a stale timestamp.
		if status == model.TicketResolved && t.Status != model.TicketResolved {
			now := time.Now().UTC()
			t.ResolvedAt = &now
		} else if status != model.TicketResolved {
			t.ResolvedAt = nil
		}
		t.Status = status
	}
	t.UpdatedAt = time.Now().UTC()

	if err := s.store.UpdateTicket(ctx, t); err != nil {
		return model.Ticket{}, err
	}
	s.Audit(ctx, actor, "ticket.update", t.ID, t.Status)
	return s.loadTicket(ctx, t.ID)
}

// DeleteTicket removes a ticket and its thread. Missing ids surface as
// ErrNotFound.
func (s *Service) DeleteTicket(ctx context.Context, actor model.Agent, ticketID string) error {
	if err := s.store.DeleteTicket(ctx, ticketID); err != nil {
		return err
	}
	s.Audit(ctx, actor, "ticket.delete", ticketID, "")
	return nil
}

// Tickets lists tickets for the console.
func (s *Service) Tickets(ctx context.Context, f model.TicketFilter) ([]model.Ticket, error) {
	return s.store.Tickets(ctx, f)
}

// TicketStatusCounts returns per-status counters for the list badges.
func (s *Service) TicketStatusCounts(ctx context.Context) (map[string]int, error) {
	return s.store.TicketStatusCounts(ctx)
}

// TicketDetail loads one ticket and its whole thread.
func (s *Service) TicketDetail(ctx context.Context, ticketID string) (TicketDetail, error) {
	t, err := s.store.Ticket(ctx, ticketID)
	if err != nil {
		return TicketDetail{}, err
	}
	msgs, err := s.store.TicketMessages(ctx, ticketID)
	if err != nil {
		return TicketDetail{}, err
	}
	if msgs == nil {
		msgs = []model.TicketMessage{}
	}
	return TicketDetail{Ticket: t, Messages: msgs}, nil
}

// AddTicketMessage appends a reply or internal note to a ticket. The first
// message on a "new" ticket moves it to "open", since the team has picked it
// up. An internal note never leaves the console; the service stores the flag
// and lets the API layer keep it away from public responses.
func (s *Service) AddTicketMessage(ctx context.Context, actor model.Agent, ticketID, body string, internal bool) (model.TicketMessage, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return model.TicketMessage{}, errors.New("message body is required")
	}
	if len([]rune(body)) > maxTicketBody {
		return model.TicketMessage{}, fmt.Errorf("message exceeds %d characters", maxTicketBody)
	}
	t, err := s.store.Ticket(ctx, ticketID)
	if err != nil {
		return model.TicketMessage{}, err
	}
	msg := model.TicketMessage{
		ID:         id.New("tmsg"),
		TicketID:   ticketID,
		AuthorID:   actor.ID,
		AuthorName: actor.DisplayName,
		Body:       body,
		Internal:   internal,
		CreatedAt:  time.Now().UTC(),
	}
	if err := s.store.CreateTicketMessage(ctx, msg); err != nil {
		return model.TicketMessage{}, err
	}
	if t.Status == model.TicketNew {
		status := model.TicketOpen
		if _, err := s.UpdateTicket(ctx, actor, ticketID, TicketPatch{Status: &status}); err != nil {
			return msg, err
		}
	}
	action := "ticket.reply"
	if internal {
		action = "ticket.note"
	}
	s.Audit(ctx, actor, action, ticketID, "")
	return msg, nil
}

// loadTicket reloads a ticket so its resolved names and message count are
// current after a write.
func (s *Service) loadTicket(ctx context.Context, ticketID string) (model.Ticket, error) {
	return s.store.Ticket(ctx, ticketID)
}
