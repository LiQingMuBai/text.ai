// Package model contains the domain entities and the realtime protocol
// envelope shared by the REST API, the websocket hub and the browser clients.
package model

import "time"

// Roles of a websocket peer.
const (
	RoleVisitor = "visitor"
	RoleAgent   = "agent"
)

// Agent presence states.
const (
	StatusOnline  = "online"
	StatusBusy    = "busy"
	StatusOffline = "offline"
)

// Conversation lifecycle.
const (
	ConvQueued = "queued"
	ConvOpen   = "open"
	ConvClosed = "closed"
)

// Message delivery states, ordered from weakest to strongest.
const (
	MsgSent      = "sent"
	MsgDelivered = "delivered"
	MsgRead      = "read"
)

// Message senders.
const (
	SenderVisitor = "visitor"
	SenderAgent   = "agent"
	SenderSystem  = "system"
)

// Realtime event names exchanged over the websocket connection.
const (
	// Client -> server.
	EventMessageSend = "message.send"
	EventTyping      = "typing"
	EventRead        = "read"
	EventPing        = "ping"

	// Server -> client.
	EventReady        = "ready"
	EventMessageNew   = "message.new"
	EventMessageAck   = "message.ack"
	EventMessageRead  = "message.read"
	EventTypingState  = "typing.state"
	EventPresence     = "presence"
	EventAssigned     = "conversation.assigned"
	EventQueued       = "conversation.queued"
	EventClosed       = "conversation.closed"
	EventAgentStatus  = "agent.status"
	EventQueueStats   = "queue.stats"
	EventConversation = "conversation.updated"
	EventError        = "error"
	EventPong         = "pong"
)

// Agent is a back-office operator able to serve visitors.
type Agent struct {
	ID            string    `json:"id"`
	Username      string    `json:"username"`
	DisplayName   string    `json:"displayName"`
	Role          string    `json:"role"`
	Status        string    `json:"status"`
	MaxConcurrent int       `json:"maxConcurrent"`
	CreatedAt     time.Time `json:"createdAt"`
}

// Visitor is an anonymous end user identified by a browser fingerprint stored
// on the embedding website.
type Visitor struct {
	ID        string            `json:"id"`
	SiteKey   string            `json:"siteKey"`
	Name      string            `json:"name"`
	Meta      map[string]string `json:"meta,omitempty"`
	FirstSeen time.Time         `json:"firstSeen"`
	LastSeen  time.Time         `json:"lastSeen"`
}

// Conversation links one visitor with at most one agent.
type Conversation struct {
	ID            string     `json:"id"`
	SiteKey       string     `json:"siteKey"`
	VisitorID     string     `json:"visitorId"`
	VisitorName   string     `json:"visitorName,omitempty"`
	AgentID       string     `json:"agentId,omitempty"`
	AgentName     string     `json:"agentName,omitempty"`
	Status        string     `json:"status"`
	LastMessage   string     `json:"lastMessage,omitempty"`
	UnreadAgent   int        `json:"unreadAgent"`
	UnreadVisitor int        `json:"unreadVisitor"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
	LastMessageAt *time.Time `json:"lastMessageAt,omitempty"`
}

// Message is a single chat entry persisted for history search.
type Message struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversationId"`
	SenderType     string    `json:"senderType"`
	SenderID       string    `json:"senderId"`
	SenderName     string    `json:"senderName,omitempty"`
	ContentType    string    `json:"contentType"`
	Content        string    `json:"content"`
	Status         string    `json:"status"`
	ClientMsgID    string    `json:"clientMsgId,omitempty"`
	CreatedAt      time.Time `json:"createdAt"`
}

// Envelope is the wire format of every websocket frame.
type Envelope struct {
	Type string `json:"type"`
	Data any    `json:"data,omitempty"`
}

// SendPayload is the body of a `message.send` frame. Agents must fill
// ConversationID; visitor tabs talk about their own conversation only.
type SendPayload struct {
	TempID         string `json:"tempId"`
	ConversationID string `json:"conversationId,omitempty"`
	Content        string `json:"content"`
	ContentType    string `json:"contentType"`
}

// TypingPayload is the body of a `typing` frame.
type TypingPayload struct {
	IsTyping bool `json:"isTyping"`
}

// TypingState is broadcast to the peer when the other side types.
type TypingState struct {
	From     string `json:"from"`
	IsTyping bool   `json:"isTyping"`
}

// Presence describes the reachability of the service for a conversation.
type Presence struct {
	AgentOnline   bool `json:"agentOnline"`
	QueuePosition int  `json:"queuePosition"`
	QueuedAhead   int  `json:"queuedAhead"`
}

// Ready is the first frame pushed after a successful websocket handshake.
type Ready struct {
	Role         string `json:"role"`
	Conversation string `json:"conversationId,omitempty"`
	AgentID      string `json:"agentId,omitempty"`
	AgentOnline  bool   `json:"agentOnline"`
}

// Ack acknowledges a visitor/agent message that was persisted.
type Ack struct {
	TempID  string   `json:"tempId"`
	Message *Message `json:"message"`
}

// ReadReceipt tells a peer that its messages up to a timestamp were read.
type ReadReceipt struct {
	By     string    `json:"by"`
	UpTo   time.Time `json:"upTo"`
	ConvID string    `json:"conversationId"`
}

// QueueStats summarises the routing state for the back-office dashboard.
type QueueStats struct {
	Queued        int `json:"queued"`
	Open          int `json:"open"`
	OnlineAgents  int `json:"onlineAgents"`
	BusyAgents    int `json:"busyAgents"`
	OfflineAgents int `json:"offlineAgents"`
	Visitors      int `json:"visitors"`
}

// APIError is the uniform error body returned by the REST layer.
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
