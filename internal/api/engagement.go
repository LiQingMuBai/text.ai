package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/masion/textai/internal/model"
)

// Visitor satisfaction ratings and the agent-side visitor profile panel.

type ratingRequest struct {
	ConversationID string `json:"conversationId"`
	Score          int    `json:"score"`
	Comment        string `json:"comment"`
	Token          string `json:"token"`
}

// handleVisitorRating stores the satisfaction score a visitor left for a
// conversation. It is a public endpoint, so the caller must present the visitor
// token handed out with the session; that token is what proves ownership of the
// conversation.
func (a *API) handleVisitorRating(w http.ResponseWriter, r *http.Request) {
	var req ratingRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}

	token := strings.TrimSpace(req.Token)
	if token == "" {
		token = bearerToken(r)
	}
	claims, err := a.tokens.Parse(token)
	if err != nil || claims.Role != model.RoleVisitor {
		writeError(w, http.StatusUnauthorized, "invalid_token", "a valid visitor token is required")
		return
	}

	convID := strings.TrimSpace(req.ConversationID)
	if convID == "" {
		conv, err := a.svc.Store().ActiveConversationForVisitor(r.Context(), claims.Subject)
		if err != nil {
			writeError(w, http.StatusNotFound, "no_conversation", "no conversation to rate")
			return
		}
		convID = conv.ID
	}

	conv, err := a.svc.Store().Conversation(r.Context(), convID)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "conversation not found")
		return
	}
	if conv.VisitorID != claims.Subject {
		writeError(w, http.StatusForbidden, "forbidden", "conversation belongs to another visitor")
		return
	}

	rating, err := a.svc.SubmitRating(r.Context(), convID, req.Score, req.Comment)
	if err != nil {
		writeError(w, http.StatusBadRequest, "rating_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, rating)
}

// handleVisitorProfile returns the history of one visitor for the console's
// detail panel.
func (a *API) handleVisitorProfile(w http.ResponseWriter, r *http.Request, _ model.Agent) {
	profile, err := a.svc.VisitorProfile(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "visitor not found")
		return
	}
	writeJSON(w, http.StatusOK, profile)
}
