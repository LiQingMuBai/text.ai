package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/masion/textai/internal/model"
	"github.com/masion/textai/internal/store"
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
	// Honour the operator's switch: when the address is not meant to be shown,
	// drop it before the profile leaves the server.
	if !a.showVisitorIP(r) {
		profile.Visitor.IPAddress = ""
	}
	writeJSON(w, http.StatusOK, profile)
}

// maxVisitorNoteRunes caps the private remark an agent may keep about a
// visitor, so one runaway paste cannot dominate the profile panel.
const maxVisitorNoteRunes = 500

type visitorNoteRequest struct {
	Note string `json:"note"`
}

// handleVisitorNote stores the private remark an agent keeps about a visitor.
// The note is internal to the console and never reaches the visitor's widget.
// The refreshed profile is returned so the panel can re-render in one round
// trip.
func (a *API) handleVisitorNote(w http.ResponseWriter, r *http.Request, agent model.Agent) {
	var req visitorNoteRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	author := strings.TrimSpace(agent.DisplayName)
	if author == "" {
		author = agent.Username
	}
	note := truncateRunes(strings.TrimSpace(req.Note), maxVisitorNoteRunes)
	if err := a.svc.SetVisitorNote(r.Context(), r.PathValue("id"), note, author); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "visitor not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "note_failed", err.Error())
		return
	}
	profile, err := a.svc.VisitorProfile(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "note_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, profile)
}
