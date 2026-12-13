package api

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/masion/textai/internal/service"
)

// Inbound webhook for the external chat channels (email, WhatsApp, WeChat, app
// push). An external bridge posts a user's message here and TextAI turns it
// into a normal conversation, so agents serve every channel from one console.

type channelInboundRequest struct {
	SiteKey     string `json:"siteKey"`
	ExternalID  string `json:"externalId"`
	Name        string `json:"name"`
	Content     string `json:"content"`
	ContentType string `json:"contentType"`
	Secret      string `json:"secret"`
}

func (a *API) handleChannelInbound(w http.ResponseWriter, r *http.Request) {
	if a.cfg.ChannelSecret == "" {
		writeError(w, http.StatusServiceUnavailable, "channel_disabled", "channel inbound is not configured")
		return
	}

	var req channelInboundRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}

	// The secret may travel in the header (preferred) or the body.
	secret := r.Header.Get("X-TextAI-Secret")
	if secret == "" {
		secret = req.Secret
	}
	if subtle.ConstantTimeCompare([]byte(secret), []byte(a.cfg.ChannelSecret)) != 1 {
		writeError(w, http.StatusUnauthorized, "invalid_secret", "invalid channel secret")
		return
	}

	if len([]rune(req.Content)) > maxContentLength {
		writeError(w, http.StatusBadRequest, "message_too_long", "message exceeds "+strconv.Itoa(maxContentLength)+" characters")
		return
	}

	conv, msg, err := a.svc.InboundChannelMessage(r.Context(), service.InboundChannel{
		Channel:     r.PathValue("channel"),
		SiteKey:     req.SiteKey,
		ExternalID:  req.ExternalID,
		Name:        req.Name,
		Content:     req.Content,
		ContentType: req.ContentType,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, "inbound_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"conversation": conv, "message": msg})
}
