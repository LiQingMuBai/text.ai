package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/masion/textai/internal/model"
	"github.com/masion/textai/internal/service"
	"github.com/masion/textai/internal/store"
)

// Ticket handlers. Every authenticated agent may read, create and update
// tickets (it is a shared work queue); only administrators may delete one.

type ticketCreateRequest struct {
	Subject        string `json:"subject"`
	Description    string `json:"description"`
	Priority       string `json:"priority"`
	Category       string `json:"category"`
	VisitorID      string `json:"visitorId"`
	ConversationID string `json:"conversationId"`
}

// ticketUpdateRequest uses pointers so an omitted field is left untouched and
// an explicit empty string still clears it.
type ticketUpdateRequest struct {
	Subject     *string `json:"subject"`
	Description *string `json:"description"`
	Status      *string `json:"status"`
	Priority    *string `json:"priority"`
	Category    *string `json:"category"`
	AssigneeID  *string `json:"assigneeId"`
	VisitorID   *string `json:"visitorId"`
}

type ticketMessageRequest struct {
	Body     string `json:"body"`
	Internal bool   `json:"internal"`
}

func (a *API) handleListTickets(w http.ResponseWriter, r *http.Request, agent model.Agent) {
	q := r.URL.Query()
	filter := model.TicketFilter{
		Status:   q.Get("status"),
		Priority: q.Get("priority"),
		Search:   strings.TrimSpace(q.Get("q")),
		Limit:    parseInt(q.Get("limit"), 200),
	}
	if q.Get("mine") == "true" {
		filter.AssigneeID = agent.ID
	} else if v := q.Get("assignee"); v != "" {
		filter.AssigneeID = v
	}
	tickets, err := a.svc.Tickets(r.Context(), filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "query_failed", err.Error())
		return
	}
	if tickets == nil {
		tickets = []model.Ticket{}
	}
	resp := map[string]any{"tickets": tickets}
	if q.Get("counts") == "true" {
		if counts, err := a.svc.TicketStatusCounts(r.Context()); err == nil {
			resp["counts"] = counts
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

func (a *API) handleCreateTicket(w http.ResponseWriter, r *http.Request, agent model.Agent) {
	var req ticketCreateRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	ticket, err := a.svc.CreateTicket(r.Context(), agent, req.Subject, req.Description,
		req.Priority, req.Category, req.VisitorID, req.ConversationID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "create_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, ticket)
}

// handleCreateTicketFromConversation opens a ticket seeded with the chat's
// context: the visitor and conversation are linked and the last few messages
// are quoted into the description, so the assignee sees what prompted it.
func (a *API) handleCreateTicketFromConversation(w http.ResponseWriter, r *http.Request, agent model.Agent) {
	convID := r.PathValue("id")
	conv, err := a.svc.Store().Conversation(r.Context(), convID)
	if err != nil {
		if err == store.ErrNotFound {
			writeError(w, http.StatusNotFound, "not_found", "conversation does not exist")
			return
		}
		writeError(w, http.StatusInternalServerError, "query_failed", err.Error())
		return
	}

	var req ticketCreateRequest
	_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req)

	subject := strings.TrimSpace(req.Subject)
	if subject == "" {
		name := conv.VisitorName
		if name == "" {
			name = "访客"
		}
		subject = fmt.Sprintf("%s · 对话跟进", name)
	}
	description := strings.TrimSpace(req.Description)
	if description == "" {
		description = a.conversationTranscript(r, convID)
	}

	ticket, err := a.svc.CreateTicket(r.Context(), agent, subject, description,
		req.Priority, req.Category, conv.VisitorID, convID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "create_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, ticket)
}

// conversationTranscript renders the last messages of a conversation as a
// plain-text quote block for a fresh ticket description.
func (a *API) conversationTranscript(r *http.Request, convID string) string {
	msgs, err := a.svc.Store().Messages(r.Context(), convID, time.Time{}, 30)
	if err != nil || len(msgs) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("—— 以下为对话记录 ——\n")
	for _, m := range msgs {
		if m.ContentType == model.ContentImage {
			fmt.Fprintf(&b, "%s: [图片]\n", senderLabel(m))
			continue
		}
		fmt.Fprintf(&b, "%s: %s\n", senderLabel(m), m.Content)
	}
	return strings.TrimSpace(b.String())
}

// senderLabel names the author of a transcript line.
func senderLabel(m model.Message) string {
	if m.SenderName != "" {
		return m.SenderName
	}
	switch m.SenderType {
	case model.SenderVisitor:
		return "访客"
	case model.SenderAgent:
		return "客服"
	default:
		return "系统"
	}
}

func (a *API) handleTicketDetail(w http.ResponseWriter, r *http.Request, _ model.Agent) {
	detail, err := a.svc.TicketDetail(r.Context(), r.PathValue("id"))
	if err != nil {
		if err == store.ErrNotFound {
			writeError(w, http.StatusNotFound, "not_found", "ticket does not exist")
			return
		}
		writeError(w, http.StatusInternalServerError, "query_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (a *API) handleUpdateTicket(w http.ResponseWriter, r *http.Request, agent model.Agent) {
	var req ticketUpdateRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	patch := service.TicketPatch{
		Subject:     req.Subject,
		Description: req.Description,
		Status:      req.Status,
		Priority:    req.Priority,
		Category:    req.Category,
		AssigneeID:  req.AssigneeID,
		VisitorID:   req.VisitorID,
	}
	ticket, err := a.svc.UpdateTicket(r.Context(), agent, r.PathValue("id"), patch)
	if err != nil {
		if err == store.ErrNotFound {
			writeError(w, http.StatusNotFound, "not_found", "ticket does not exist")
			return
		}
		writeError(w, http.StatusBadRequest, "update_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, ticket)
}

func (a *API) handleDeleteTicket(w http.ResponseWriter, r *http.Request, agent model.Agent) {
	if err := a.svc.DeleteTicket(r.Context(), agent, r.PathValue("id")); err != nil {
		if err == store.ErrNotFound {
			writeError(w, http.StatusNotFound, "not_found", "ticket does not exist")
			return
		}
		writeError(w, http.StatusConflict, "delete_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (a *API) handleAddTicketMessage(w http.ResponseWriter, r *http.Request, agent model.Agent) {
	var req ticketMessageRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	msg, err := a.svc.AddTicketMessage(r.Context(), agent, r.PathValue("id"), req.Body, req.Internal)
	if err != nil {
		if err == store.ErrNotFound {
			writeError(w, http.StatusNotFound, "not_found", "ticket does not exist")
			return
		}
		writeError(w, http.StatusBadRequest, "message_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, msg)
}
