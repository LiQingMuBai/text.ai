package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"github.com/masion/textai/internal/hub"
	"github.com/masion/textai/internal/model"
	"github.com/masion/textai/internal/store"
)

const maxContentLength = 4000

// wsSubprotocol is the subprotocol the browser clients negotiate. The token is
// carried as a second, throwaway subprotocol entry during the handshake so it
// never appears in the request URL (and therefore never in access logs,
// referrers or browser history).
const wsSubprotocol = "textai"

// inbound is the generic frame received from a browser.
type inbound struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

// handleWS upgrades a request and wires the peer into the hub.
//
//	GET /ws?role=visitor  with the visitor token
//	GET /ws?role=agent    with the agent jwt
//
// The token is read from the Authorization header (non-browser clients) or,
// for browser clients that cannot set headers, from the Sec-WebSocket-Protocol
// handshake entry. It is never accepted from the query string.
func (a *API) handleWS(w http.ResponseWriter, r *http.Request) {
	role := r.URL.Query().Get("role")
	if role != model.RoleVisitor && role != model.RoleAgent {
		writeError(w, http.StatusBadRequest, "invalid_role", "role must be visitor or agent")
		return
	}

	token := bearerToken(r)
	if token == "" {
		token = wsSubprotocolToken(r)
	}
	claims, err := a.tokens.Parse(token)
	if err != nil || claims.Role != role {
		writeError(w, http.StatusUnauthorized, "invalid_token", "a valid token is required")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var convID, siteKey string
	var agent model.Agent
	switch role {
	case model.RoleVisitor:
		conv, err := a.svc.Store().ActiveConversationForVisitor(ctx, claims.Subject)
		if err != nil {
			writeError(w, http.StatusConflict, "no_session", "open a visitor session before connecting")
			return
		}
		convID = conv.ID
		siteKey = conv.SiteKey
	case model.RoleAgent:
		// Resolve the account before upgrading so a stale token — or one
		// superseded by a newer login (single sign-on) — is refused with a clean
		// HTTP error instead of a half-open socket.
		loaded, err := a.svc.Store().Agent(ctx, claims.Subject)
		if err != nil {
			if store.IsConnectionError(err) {
				writeError(w, http.StatusServiceUnavailable, "DB_UNAVAILABLE", dbUnavailableMessage)
				return
			}
			writeError(w, http.StatusUnauthorized, "unknown_agent", "agent no longer exists")
			return
		}
		if !a.svc.SessionValid(loaded.ID, claims.ID) {
			writeError(w, http.StatusUnauthorized, "session_superseded", "this account signed in somewhere else")
			return
		}
		agent = loaded
	}

	conn, err := a.upgrader.Upgrade(w, r, nil)
	if err != nil {
		slog.Debug("websocket upgrade failed", "error", err)
		return
	}

	agentID := ""
	if role == model.RoleAgent {
		agentID = agent.ID
	}

	client := hub.NewClient(a.svc.Hub(), conn, role, siteKey, agentID, a.cfg.WSIdleTimeout, a.onFrame, nil)
	client.ConvID = convID
	// Set before Register so broadcasts never race on the flag. Admins are copied
	// on every visitor message even before they have claimed a conversation.
	client.IsAdmin = agent.Role == "admin"
	a.svc.Hub().Register(client)

	switch role {
	case model.RoleVisitor:
		a.bootstrapVisitor(ctx, client)
	case model.RoleAgent:
		a.bootstrapAgent(ctx, client, agent)
	}
}

func (a *API) bootstrapVisitor(ctx context.Context, client *hub.Client) {
	a.svc.Hub().Watch(client.ID, client.ConvID)

	conv, err := a.svc.Store().Conversation(ctx, client.ConvID)
	if err != nil {
		client.Send(model.Envelope{Type: model.EventError, Data: model.APIError{Code: "no_conversation", Message: "conversation not found"}})
		return
	}

	client.Send(model.Envelope{Type: model.EventReady, Data: model.Ready{
		Role:         model.RoleVisitor,
		Conversation: conv.ID,
		AgentOnline:  conv.AgentID != "" && a.svc.Hub().IsAgentOnline(conv.AgentID),
	}})

	// The visitor is looking at the thread: flag the agent side as read.
	if err := a.svc.MarkRead(ctx, conv.ID, model.RoleVisitor); err != nil {
		slog.Debug("mark read failed", "error", err)
	}
}

func (a *API) bootstrapAgent(ctx context.Context, client *hub.Client, agent model.Agent) {
	// Follow every conversation currently owned by the agent and flush the
	// waiting queue before announcing readiness, so `ready` is a true barrier:
	// once the console sees it, no bootstrap work is still in flight.
	convs, err := a.svc.Store().Conversations(ctx, store.ConversationFilter{Status: model.ConvOpen, AgentID: agent.ID, Limit: 200})
	if err == nil {
		for _, conv := range convs {
			a.svc.Hub().Watch(client.ID, conv.ID)
		}
	}
	a.svc.ReassignWork(ctx)

	client.Send(model.Envelope{Type: model.EventReady, Data: model.Ready{
		Role:    model.RoleAgent,
		AgentID: agent.ID,
	}})
}

func (a *API) onFrame(client *hub.Client, raw []byte) {
	var frame inbound
	if err := json.Unmarshal(raw, &frame); err != nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	switch frame.Type {
	case model.EventPing:
		client.Send(model.Envelope{Type: model.EventPong})

	case model.EventMessageSend:
		var payload model.SendPayload
		if err := json.Unmarshal(frame.Data, &payload); err != nil {
			a.sendError(client, "bad_payload", "invalid message payload")
			return
		}
		a.dispatchMessage(ctx, client, payload)

	case model.EventMessageRecall:
		var payload model.RecallPayload
		if err := json.Unmarshal(frame.Data, &payload); err != nil {
			a.sendError(client, "bad_payload", "invalid recall payload")
			return
		}
		a.dispatchRecall(ctx, client, payload)

	case model.EventTyping:
		var payload model.TypingPayload
		_ = json.Unmarshal(frame.Data, &payload)
		a.dispatchTyping(client, payload)

	case model.EventRead:
		a.dispatchRead(ctx, client)
	}
}

func (a *API) dispatchMessage(ctx context.Context, client *hub.Client, payload model.SendPayload) {
	// An image message carries the URL of an uploaded attachment rather than
	// free text, so it is validated differently: the URL must be one this
	// server handed out, and the plain-text length cap does not apply.
	contentType := model.ContentText
	if payload.ContentType == model.ContentImage {
		contentType = model.ContentImage
	}

	content := strings.TrimSpace(payload.Content)
	if content == "" {
		a.sendError(client, "empty_message", "message content must not be empty")
		return
	}
	if contentType == model.ContentImage {
		if !isOwnedImageURL(content) {
			a.sendError(client, "invalid_image", "image content must reference an uploaded attachment")
			return
		}
	} else if len([]rune(content)) > maxContentLength {
		a.sendError(client, "message_too_long", "message exceeds "+strconv.Itoa(maxContentLength)+" characters")
		return
	}

	convID := client.ConvID
	if client.Role == model.RoleAgent {
		convID = payload.ConversationID
	}
	if convID == "" {
		a.sendError(client, "missing_conversation", "conversationId is required")
		return
	}

	var (
		msg model.Message
		err error
	)
	switch client.Role {
	case model.RoleVisitor:
		msg, err = a.svc.SendVisitorMessage(ctx, convID, payload.TempID, content, contentType)
	case model.RoleAgent:
		var agent model.Agent
		agent, err = a.svc.Store().Agent(ctx, client.AgentID)
		if err == nil {
			msg, err = a.svc.SendAgentMessage(ctx, agent, convID, payload.TempID, content, contentType)
		}
	}
	if err != nil {
		a.sendError(client, "send_failed", err.Error())
		return
	}

	client.Send(model.Envelope{Type: model.EventMessageAck, Data: model.Ack{TempID: payload.TempID, Message: &msg}})
}

func (a *API) dispatchRecall(ctx context.Context, client *hub.Client, payload model.RecallPayload) {
	if payload.MessageID == "" {
		a.sendError(client, "missing_message", "messageId is required")
		return
	}

	convID := client.ConvID
	if client.Role == model.RoleAgent {
		convID = payload.ConversationID
	}
	if convID == "" {
		a.sendError(client, "missing_conversation", "conversationId is required")
		return
	}

	var err error
	switch client.Role {
	case model.RoleVisitor:
		err = a.svc.RecallVisitorMessage(ctx, convID, payload.MessageID)
	case model.RoleAgent:
		var agent model.Agent
		agent, err = a.svc.Store().Agent(ctx, client.AgentID)
		if err == nil {
			err = a.svc.RecallAgentMessage(ctx, agent, convID, payload.MessageID)
		}
	}
	if err != nil {
		a.sendError(client, "recall_failed", err.Error())
	}
}

func (a *API) dispatchTyping(client *hub.Client, payload model.TypingPayload) {
	convID := client.ConvID
	if convID == "" {
		return
	}
	a.svc.Hub().BroadcastConversation(convID, model.Envelope{
		Type: model.EventTypingState,
		Data: model.TypingState{From: client.Role, IsTyping: payload.IsTyping},
	}, client.ID)
}

func (a *API) dispatchRead(ctx context.Context, client *hub.Client) {
	if client.ConvID == "" {
		return
	}
	if err := a.svc.MarkRead(ctx, client.ConvID, client.Role); err != nil {
		slog.Debug("mark read failed", "error", err)
	}
}

func (a *API) sendError(client *hub.Client, code, message string) {
	client.Send(model.Envelope{Type: model.EventError, Data: model.APIError{Code: code, Message: message}})
}

// upgrader allows the widget to connect from any whitelisted origin; the
// origin policy is enforced by the CORS middleware and by CheckOrigin below.
// The `textai` subprotocol is advertised so the handshake can carry the token
// as an extra subprotocol entry without echoing it back.
func (a *API) newUpgrader() websocket.Upgrader {
	return websocket.Upgrader{
		ReadBufferSize:  4096,
		WriteBufferSize: 4096,
		Subprotocols:    []string{wsSubprotocol},
		CheckOrigin: func(r *http.Request) bool {
			return a.originAllowed(r.Header.Get("Origin"))
		},
	}
}

// wsSubprotocolToken pulls the token out of the Sec-WebSocket-Protocol
// handshake header. Browser clients cannot set an Authorization header on a
// WebSocket, so they request `['textai', <token>]`; the server answers with the
// plain `textai` subprotocol and reads the token from the second entry.
func wsSubprotocolToken(r *http.Request) string {
	for _, header := range r.Header.Values("Sec-WebSocket-Protocol") {
		for _, entry := range strings.Split(header, ",") {
			if value := strings.TrimSpace(entry); value != "" && value != wsSubprotocol {
				return value
			}
		}
	}
	return ""
}
