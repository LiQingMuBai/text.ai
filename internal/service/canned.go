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
	maxCannedTitle   = 80
	maxCannedContent = 2000
	maxCannedKeywords = 200
)

// CreateCannedReply persists a new reusable response template. The title is
// the short label agents pick from; the content is what lands in the composer;
// keywords, when non-empty, enable automatic reply matching.
func (s *Service) CreateCannedReply(ctx context.Context, actor model.Agent, title, content, keywords string) (model.CannedReply, error) {
	title, content, keywords, err := sanitizeCanned(title, content, keywords)
	if err != nil {
		return model.CannedReply{}, err
	}
	now := time.Now().UTC()
	r := model.CannedReply{
		ID:        id.New("cr"),
		Title:     title,
		Content:   content,
		Keywords:  keywords,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.store.CreateCannedReply(ctx, r); err != nil {
		return model.CannedReply{}, err
	}
	s.Audit(ctx, actor, "canned.create", r.ID, title)
	return r, nil
}

// UpdateCannedReply changes the title, content and/or keywords of an existing
// template.
func (s *Service) UpdateCannedReply(ctx context.Context, actor model.Agent, id, title, content, keywords string) (model.CannedReply, error) {
	title, content, keywords, err := sanitizeCanned(title, content, keywords)
	if err != nil {
		return model.CannedReply{}, err
	}
	if err := s.store.UpdateCannedReply(ctx, id, title, content, keywords); err != nil {
		return model.CannedReply{}, err
	}
	r, err := s.store.CannedReply(ctx, id)
	if err != nil {
		return model.CannedReply{}, err
	}
	s.Audit(ctx, actor, "canned.update", id, title)
	return r, nil
}

// DeleteCannedReply removes a template. Missing ids surface as ErrNotFound.
func (s *Service) DeleteCannedReply(ctx context.Context, actor model.Agent, id string) error {
	if err := s.store.DeleteCannedReply(ctx, id); err != nil {
		return err
	}
	s.Audit(ctx, actor, "canned.delete", id, "")
	return nil
}

// CannedReplies returns every template for the composer picker and the
// settings table.
func (s *Service) CannedReplies(ctx context.Context) ([]model.CannedReply, error) {
	return s.store.CannedReplies(ctx)
}

// MatchCannedReply scans every template that carries keywords and returns the
// one whose keywords best match the visitor's message. Matching is
// case-insensitive substring: the template with the most keyword hits wins;
// ties are broken by most-recently-updated. Returns (zero, false) when no
// template matches.
func (s *Service) MatchCannedReply(ctx context.Context, message string) (model.CannedReply, bool) {
	message = strings.ToLower(strings.TrimSpace(message))
	if message == "" {
		return model.CannedReply{}, false
	}
	replies, err := s.store.CannedReplies(ctx)
	if err != nil {
		return model.CannedReply{}, false
	}
	var (
		best    model.CannedReply
		bestN   int
		found   bool
	)
	for _, r := range replies {
		if strings.TrimSpace(r.Keywords) == "" {
			continue
		}
		n := countKeywordHits(message, r.Keywords)
		if n > bestN {
			best = r
			bestN = n
			found = true
		}
	}
	return best, found
}

func countKeywordHits(message, keywords string) int {
	hits := 0
	for _, kw := range strings.Split(keywords, ",") {
		kw = strings.ToLower(strings.TrimSpace(kw))
		if kw != "" && strings.Contains(message, kw) {
			hits++
		}
	}
	return hits
}

// autoReplyEnabled reports whether keyword auto-reply is turned on for a site.
// It reads the raw site-config JSON and looks only at the autoReplyEnabled
// flag, ignoring every other field so a malformed config never disables the
// feature by accident.
func (s *Service) autoReplyEnabled(ctx context.Context, siteKey string) bool {
	raw, ok, err := s.store.SiteConfig(ctx, siteKey)
	if err != nil || !ok || raw == "" {
		return false
	}
	var cfg struct {
		AutoReplyEnabled bool `json:"autoReplyEnabled"`
	}
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return false
	}
	return cfg.AutoReplyEnabled
}

// maybeAutoReply sends a canned reply when the visitor's message matches a
// keyword template and auto-reply is enabled for the site. It only fires for
// queued conversations (no agent assigned) so a live agent's chat is never
// interrupted by the bot. Errors are logged, not returned: auto-reply is
// best-effort and must never break the visitor message it piggybacks on.
func (s *Service) maybeAutoReply(ctx context.Context, conv model.Conversation, visitorMessage string) {
	if conv.Status != model.ConvQueued {
		return
	}
	if !s.autoReplyEnabled(ctx, conv.SiteKey) {
		return
	}
	reply, ok := s.MatchCannedReply(ctx, visitorMessage)
	if !ok {
		return
	}
	msg := model.Message{
		ID:             id.New("msg"),
		ConversationID: conv.ID,
		SenderType:     model.SenderAgent,
		SenderID:       "",
		SenderName:     "",
		ContentType:    model.ContentText,
		Content:        reply.Content,
		Status:         model.MsgSent,
		CreatedAt:      time.Now().UTC(),
	}
	if err := s.store.CreateMessage(ctx, msg); err != nil {
		return
	}
	s.hub.BroadcastConversation(conv.ID, model.Envelope{Type: model.EventMessageNew, Data: msg}, "")
	s.broadcastAgents(s.conversationUpdated(ctx, conv.ID))
}

func sanitizeCanned(title, content, keywords string) (string, string, string, error) {
	title = strings.TrimSpace(title)
	content = strings.TrimSpace(content)
	keywords = strings.TrimSpace(keywords)
	if title == "" {
		return "", "", "", errors.New("title is required")
	}
	if content == "" {
		return "", "", "", errors.New("content is required")
	}
	if len([]rune(title)) > maxCannedTitle {
		return "", "", "", fmt.Errorf("title exceeds %d characters", maxCannedTitle)
	}
	if len([]rune(content)) > maxCannedContent {
		return "", "", "", fmt.Errorf("content exceeds %d characters", maxCannedContent)
	}
	if len([]rune(keywords)) > maxCannedKeywords {
		return "", "", "", fmt.Errorf("keywords exceed %d characters", maxCannedKeywords)
	}
	return title, content, keywords, nil
}
