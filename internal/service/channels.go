package service

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/masion/textai/internal/id"
	"github.com/masion/textai/internal/model"
	"github.com/masion/textai/internal/store"
)

// ValidInboundChannels are the non-web channels that may push a message in
// through the inbound webhook.
var ValidInboundChannels = map[string]bool{
	model.ChannelEmail:    true,
	model.ChannelSMS:      true,
	model.ChannelWhatsApp: true,
	model.ChannelWeChat:   true,
	model.ChannelApp:      true,
}

// channelHTTP delivers agent replies to the external bridge. A dedicated client
// keeps the timeout bounded and independent of any caller.
var channelHTTP = &http.Client{Timeout: 10 * time.Second}

// InboundChannel is a message pushed in from an external bridge (email server,
// WhatsApp/WeChat gateway or an app push worker).
type InboundChannel struct {
	Channel     string
	SiteKey     string
	ExternalID  string
	Name        string
	Content     string
	ContentType string
}

// InboundChannelMessage records an inbound message on a channel conversation,
// creating the visitor and conversation on first contact. The visitor id is
// derived deterministically from the channel and the external id so the same
// person always maps to the same thread.
func (s *Service) InboundChannelMessage(ctx context.Context, in InboundChannel) (model.Conversation, model.Message, error) {
	in.Channel = strings.TrimSpace(in.Channel)
	if !ValidInboundChannels[in.Channel] {
		return model.Conversation{}, model.Message{}, fmt.Errorf("unsupported channel %q", in.Channel)
	}
	in.ExternalID = strings.TrimSpace(in.ExternalID)
	if in.ExternalID == "" {
		return model.Conversation{}, model.Message{}, fmt.Errorf("externalId is required")
	}
	in.Content = strings.TrimSpace(in.Content)
	if in.Content == "" {
		return model.Conversation{}, model.Message{}, fmt.Errorf("content is required")
	}
	if in.SiteKey == "" {
		in.SiteKey = s.cfg.DefaultSiteKey
	}
	if err := s.store.EnsureSite(ctx, in.SiteKey, s.cfg.DefaultSite); err != nil {
		return model.Conversation{}, model.Message{}, err
	}

	now := time.Now().UTC()
	visitorID := channelVisitorID(in.Channel, in.ExternalID)
	visitor := model.Visitor{
		ID:        visitorID,
		SiteKey:   in.SiteKey,
		Name:      strings.TrimSpace(in.Name),
		Channel:   in.Channel,
		Meta:      map[string]string{"externalId": in.ExternalID},
		FirstSeen: now,
		LastSeen:  now,
	}
	if existing, err := s.store.Visitor(ctx, visitorID); err == nil {
		visitor.FirstSeen = existing.FirstSeen
		if visitor.Name == "" {
			visitor.Name = existing.Name
		}
	} else if !errors.Is(err, store.ErrNotFound) {
		return model.Conversation{}, model.Message{}, err
	}
	if err := s.store.UpsertVisitor(ctx, visitor); err != nil {
		return model.Conversation{}, model.Message{}, err
	}

	conv, err := s.store.ActiveConversationForVisitor(ctx, visitorID)
	if errors.Is(err, store.ErrNotFound) {
		conv = model.Conversation{
			ID:        id.New("conv"),
			SiteKey:   in.SiteKey,
			VisitorID: visitorID,
			Channel:   in.Channel,
			Status:    model.ConvQueued,
			CreatedAt: now,
			UpdatedAt: now,
		}
		if err := s.store.CreateConversation(ctx, conv); err != nil {
			return model.Conversation{}, model.Message{}, err
		}
		if err := s.systemMessage(ctx, conv.ID, SysQueued); err != nil {
			return model.Conversation{}, model.Message{}, err
		}
	} else if err != nil {
		return model.Conversation{}, model.Message{}, err
	}

	contentType := model.ContentText
	if in.ContentType == model.ContentImage {
		contentType = model.ContentImage
	}
	msg, err := s.SendVisitorMessage(ctx, conv.ID, "", in.Content, contentType)
	if err != nil {
		return conv, model.Message{}, err
	}
	if conv.Status == model.ConvQueued {
		if assigned, ok := s.assignIfQueued(ctx, conv.ID); ok {
			conv = assigned
		}
	}
	return conv, msg, nil
}

// notifyChannel forwards an agent reply on a non-web conversation to the
// configured bridge so it can deliver the message to the end user. When the
// conversation's channel is served natively (email or SMS), that transport
// takes over and the bridge is skipped. Delivery is best effort and never
// blocks the chat.
func (s *Service) notifyChannel(conv model.Conversation, msg model.Message) {
	if conv.Channel == "" || conv.Channel == model.ChannelWeb {
		return
	}
	if s.deliverNative(conv, msg) {
		return
	}
	if s.cfg.ChannelWebhookURL == "" {
		return
	}
	payload := map[string]any{
		"channel":        conv.Channel,
		"conversationId": conv.ID,
		"visitorId":      conv.VisitorID,
		"content":        msg.Content,
		"contentType":    msg.ContentType,
		"agentName":      msg.SenderName,
	}
	if v, err := s.store.Visitor(context.Background(), conv.VisitorID); err == nil {
		payload["externalId"] = v.Meta["externalId"]
		payload["name"] = v.Name
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.ChannelWebhookURL, bytes.NewReader(body))
		if err != nil {
			return
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-TextAI-Secret", s.cfg.ChannelSecret)
		resp, err := channelHTTP.Do(req)
		if err != nil {
			slog.Warn("channel webhook delivery failed", "channel", conv.Channel, "error", err)
			return
		}
		_ = resp.Body.Close()
	}()
}

// channelVisitorID derives a stable visitor id from a channel identity so an
// external user always resolves to one visitor and one thread.
func channelVisitorID(channel, externalID string) string {
	sum := sha1.Sum([]byte(channel + ":" + externalID))
	return "vis_" + channel + "_" + hex.EncodeToString(sum[:8])
}
