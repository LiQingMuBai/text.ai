package api

import (
	"crypto/subtle"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/masion/textai/internal/channel"
	"github.com/masion/textai/internal/model"
	"github.com/masion/textai/internal/service"
)

// This file is the console side of the native email and SMS channels: reading
// and writing a site's channel configuration, reporting a channel's state, and
// accepting the inbound callbacks the SMS providers post for a received text.

// channelConfigRequest carries an edited channel configuration together with
// the site it belongs to.
type channelConfigRequest struct {
	model.ChannelConfig
	SiteKey string `json:"siteKey"`
}

// handleGetChannelConfig returns a site's channel configuration for the
// console editor. Credentials are never included; the Has* flags say whether
// one is already on file.
func (a *API) handleGetChannelConfig(w http.ResponseWriter, r *http.Request, _ model.Agent) {
	siteKey := strings.TrimSpace(r.URL.Query().Get("siteKey"))
	writeJSON(w, http.StatusOK, a.svc.ChannelConfig(r.Context(), siteKey))
}

// handleSaveChannelConfig validates, encrypts and persists a site's channel
// configuration. Only administrators may change it.
func (a *API) handleSaveChannelConfig(w http.ResponseWriter, r *http.Request, agent model.Agent) {
	var req channelConfigRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	cfg, err := a.svc.SaveChannelConfig(r.Context(), agent, strings.TrimSpace(req.SiteKey), req.ChannelConfig)
	if err != nil {
		writeError(w, http.StatusBadRequest, "save_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

// handleGetChannelStatus reports the observed state of a site's native
// channels, so the console can show more than the stored configuration.
func (a *API) handleGetChannelStatus(w http.ResponseWriter, r *http.Request, _ model.Agent) {
	siteKey := strings.TrimSpace(r.URL.Query().Get("siteKey"))
	writeJSON(w, http.StatusOK, a.svc.ChannelStatus(r.Context(), siteKey))
}

// handleSMSInbound accepts a received text from the configured SMS provider.
// The provider posts to /api/v1/channels/sms/inbound?site=<siteKey>; the
// request is authenticated either by the provider's own request signature
// (Twilio) or by the shared webhook secret the operator configured.
func (a *API) handleSMSInbound(w http.ResponseWriter, r *http.Request) {
	siteKey := strings.TrimSpace(r.URL.Query().Get("site"))
	enabled, provider, webhookSecret, twilioAuthToken := a.svc.SMSInboundAuth(r.Context(), siteKey)
	if !enabled {
		writeError(w, http.StatusNotFound, "channel_disabled", "sms channel is not enabled")
		return
	}

	var in service.InboundChannel
	switch provider {
	case model.SMSProviderTwilio:
		if err := r.ParseForm(); err != nil {
			writeError(w, http.StatusBadRequest, "bad_request", "invalid form body")
			return
		}
		signature := r.Header.Get("X-Twilio-Signature")
		signed := channel.VerifyTwilioSignature(twilioAuthToken, a.smsWebhookURL(r), r.PostForm, signature)
		if !signed && !a.sharedSecretMatches(r, webhookSecret) {
			writeError(w, http.StatusUnauthorized, "invalid_signature", "invalid provider signature")
			return
		}
		msg := channel.ParseTwilioInbound(r.PostForm)
		in = service.InboundChannel{
			Channel:    model.ChannelSMS,
			SiteKey:    siteKey,
			ExternalID: channel.NormalizePhone(msg.From),
			Content:    msg.Body,
		}
	default: // aliyun and any future provider without a request signature
		if !a.sharedSecretMatches(r, webhookSecret) {
			writeError(w, http.StatusUnauthorized, "invalid_secret", "invalid webhook secret")
			return
		}
		raw, _ := io.ReadAll(io.LimitReader(r.Body, 64<<10))
		msg := channel.ParseAliyunInbound(raw, r.URL.Query())
		in = service.InboundChannel{
			Channel:    model.ChannelSMS,
			SiteKey:    siteKey,
			ExternalID: channel.NormalizePhone(msg.From),
			Content:    msg.Body,
		}
	}

	if strings.TrimSpace(in.ExternalID) == "" || strings.TrimSpace(in.Content) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "sender and content are required")
		return
	}
	if len([]rune(in.Content)) > maxContentLength {
		writeError(w, http.StatusBadRequest, "message_too_long", "message exceeds the length limit")
		return
	}

	if _, _, err := a.svc.InboundChannelMessage(r.Context(), in); err != nil {
		writeError(w, http.StatusBadRequest, "inbound_failed", err.Error())
		return
	}
	// Providers expect an empty 2xx acknowledgement.
	w.WriteHeader(http.StatusNoContent)
}

// sharedSecretMatches compares the optional shared webhook secret supplied in
// the header or the query string against the configured one. An unset secret
// never matches, so the authentication always falls back to the provider
// signature.
func (a *API) sharedSecretMatches(r *http.Request, expected string) bool {
	if expected == "" {
		return false
	}
	given := r.Header.Get("X-TextAI-Secret")
	if given == "" {
		given = r.URL.Query().Get("secret")
	}
	return subtle.ConstantTimeCompare([]byte(given), []byte(expected)) == 1
}

// smsWebhookURL reconstructs the absolute URL a provider called, which Twilio
// signs. The configured public URL wins when set so the signature still
// verifies behind a reverse proxy.
func (a *API) smsWebhookURL(r *http.Request) string {
	if base := strings.TrimRight(strings.TrimSpace(a.cfg.PublicURL), "/"); base != "" {
		return base + r.URL.RequestURI()
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if proto := r.Header.Get("X-Forwarded-Proto"); proto != "" {
		scheme = proto
	}
	host := r.Host
	if forwarded := r.Header.Get("X-Forwarded-Host"); forwarded != "" {
		host = forwarded
	}
	return scheme + "://" + host + r.URL.RequestURI()
}
