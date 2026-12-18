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

// Ticket lifecycle. A ticket is a durable work item that outlives a chat: it
// carries a status, a priority and an owner until it is resolved and closed.
const (
	TicketNew      = "new"
	TicketOpen     = "open"
	TicketPending  = "pending"
	TicketResolved = "resolved"
	TicketClosed   = "closed"
)

// Ticket priorities, ordered from least to most urgent.
const (
	TicketLow    = "low"
	TicketNormal = "normal"
	TicketHigh   = "high"
	TicketUrgent = "urgent"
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

// Message content types. `image` carries the URL of an uploaded attachment in
// the Content field instead of free text.
const (
	ContentText   = "text"
	ContentImage  = "image"
	ContentSystem = "system"
)

// Realtime event names exchanged over the websocket connection.
const (
	// Client -> server.
	EventMessageSend   = "message.send"
	EventMessageRecall = "message.recall"
	EventTyping        = "typing"
	EventRead          = "read"
	EventPing          = "ping"

	// Server -> client.
	EventReady           = "ready"
	EventMessageNew      = "message.new"
	EventMessageAck      = "message.ack"
	EventMessageRead     = "message.read"
	EventMessageRecalled = "message.recalled"
	EventTypingState     = "typing.state"
	EventPresence        = "presence"
	EventAssigned        = "conversation.assigned"
	EventQueued          = "conversation.queued"
	EventClosed          = "conversation.closed"
	EventAgentStatus     = "agent.status"
	EventQueueStats      = "queue.stats"
	EventConversation    = "conversation.updated"
	// EventDBStatus reports the reachability of a company's dedicated database.
	// It is pushed to every connection of the company when that database goes
	// down or recovers, so the console can raise (and later clear) its warning
	// banner without waiting for the next failed request.
	EventDBStatus = "system.db_status"
	EventError    = "error"
	EventPong     = "pong"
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
	Channel   string            `json:"channel,omitempty"`
	Meta      map[string]string `json:"meta,omitempty"`
	FirstSeen time.Time         `json:"firstSeen"`
	LastSeen  time.Time         `json:"lastSeen"`
	// Note is the private remark an agent keeps about this visitor. It is
	// agent-facing only: it is never pushed to the visitor's widget. NoteUpdatedBy
	// and NoteUpdatedAt record who last edited it and when.
	Note          string     `json:"note,omitempty"`
	NoteUpdatedBy string     `json:"noteUpdatedBy,omitempty"`
	NoteUpdatedAt *time.Time `json:"noteUpdatedAt,omitempty"`
}

// Conversation links one visitor with at most one agent. VisitorOnline is a
// live flag derived from the hub rather than a stored column: it reports
// whether the visitor still has a browser tab connected.
type Conversation struct {
	ID            string     `json:"id"`
	SiteKey       string     `json:"siteKey"`
	VisitorID     string     `json:"visitorId"`
	VisitorName   string     `json:"visitorName,omitempty"`
	// VisitorNote mirrors the agent's private remark so the console can append
	// a short tag to the visitor name without a second lookup. Agent-facing only.
	VisitorNote   string     `json:"visitorNote,omitempty"`
	AgentID       string     `json:"agentId,omitempty"`
	AgentName     string     `json:"agentName,omitempty"`
	Channel       string     `json:"channel,omitempty"`
	Status        string     `json:"status"`
	LastMessage   string     `json:"lastMessage,omitempty"`
	// LastMessageType lets the console render a placeholder (e.g. "[image]")
	// instead of the raw attachment URL in the conversation list.
	LastMessageType string     `json:"lastMessageType,omitempty"`
	UnreadAgent   int        `json:"unreadAgent"`
	UnreadVisitor int        `json:"unreadVisitor"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
	LastMessageAt *time.Time `json:"lastMessageAt,omitempty"`
	VisitorOnline bool       `json:"visitorOnline"`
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

// RecallPayload is the body of a `message.recall` frame. An agent must also
// carry the conversation id; a visitor tab always talks about its own thread.
type RecallPayload struct {
	MessageID      string `json:"messageId"`
	ConversationID string `json:"conversationId,omitempty"`
}

// RecalledMessage tells every open tab to drop a message that its author
// withdrew.
type RecalledMessage struct {
	ConversationID string `json:"conversationId"`
	MessageID      string `json:"messageId"`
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
	VisitorOnline bool `json:"visitorOnline"`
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

// Chat channels a conversation may arrive through. `web` is the embedded
// widget; the others are inbound integrations.
const (
	ChannelWeb      = "web"
	ChannelEmail    = "email"
	ChannelWhatsApp = "whatsapp"
	ChannelWeChat   = "wechat"
	ChannelApp      = "app"
)

// Rating is a visitor's satisfaction score for a finished conversation. At most
// one rating is stored per conversation.
type Rating struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversationId"`
	Score          int       `json:"score"`
	Comment        string    `json:"comment,omitempty"`
	CreatedAt      time.Time `json:"createdAt"`
}

// AuditEntry records a privileged action so the back office can answer "who
// changed what, and when".
type AuditEntry struct {
	ID        string    `json:"id"`
	ActorID   string    `json:"actorId,omitempty"`
	ActorName string    `json:"actorName,omitempty"`
	Action    string    `json:"action"`
	Target    string    `json:"target,omitempty"`
	Detail    string    `json:"detail,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

// VisitorProfile aggregates one visitor with their history for the console's
// detail panel.
type VisitorProfile struct {
	Visitor           Visitor        `json:"visitor"`
	Conversations     []Conversation `json:"conversations"`
	ConversationCount int            `json:"conversationCount"`
	MessageCount      int            `json:"messageCount"`
	LastRating        *Rating        `json:"lastRating,omitempty"`
}

// AgentReport is the per-agent slice of a report.
type AgentReport struct {
	AgentID         string  `json:"agentId"`
	AgentName       string  `json:"agentName"`
	Conversations   int     `json:"conversations"`
	Messages        int     `json:"messages"`
	AvgResponseSec  float64 `json:"avgResponseSec"`
	AvgRating       float64 `json:"avgRating"`
}

// DailyPoint is one day of the report trend.
type DailyPoint struct {
	Date          string `json:"date"`
	Conversations int    `json:"conversations"`
	Messages      int    `json:"messages"`
}

// Report is the aggregate analytics payload of the back office.
type Report struct {
	From              time.Time     `json:"from"`
	To                time.Time     `json:"to"`
	Conversations     int           `json:"conversations"`
	Closed            int           `json:"closed"`
	Messages          int           `json:"messages"`
	Ratings           int           `json:"ratings"`
	AvgRating         float64       `json:"avgRating"`
	AvgFirstResponse  float64       `json:"avgFirstResponseSec"`
	AvgResolution     float64       `json:"avgResolutionSec"`
	PerAgent          []AgentReport `json:"perAgent"`
	Daily             []DailyPoint  `json:"daily"`
}

// CannedReply is a reusable response template an agent can drop into the
// composer with one click. Title is the short label shown in the picker;
// Content is the full text inserted into the message box. Keywords, when set,
// enable automatic matching: a visitor message containing any keyword triggers
// an automated reply with this template's content.
type CannedReply struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Keywords  string    `json:"keywords"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Ticket is a durable work item behind the chat: something that needs to be
// tracked, assigned and followed up over days rather than resolved in one
// conversation. A ticket may be linked to the conversation and visitor it came
// from, but it stands on its own once created.
type Ticket struct {
	ID          string `json:"id"`
	Subject     string `json:"subject"`
	Description string `json:"description"`
	Status      string `json:"status"`
	Priority    string `json:"priority"`
	Category    string `json:"category"`
	// AssigneeID is the agent who owns the ticket; empty means unassigned.
	// AssigneeName is resolved for display and never written back.
	AssigneeID   string `json:"assigneeId,omitempty"`
	AssigneeName string `json:"assigneeName,omitempty"`
	CreatorID    string `json:"creatorId,omitempty"`
	CreatorName  string `json:"creatorName,omitempty"`
	// VisitorID links the ticket to the end user it concerns, when known.
	VisitorID      string     `json:"visitorId,omitempty"`
	VisitorName    string     `json:"visitorName,omitempty"`
	ConversationID string     `json:"conversationId,omitempty"`
	MessageCount   int        `json:"messageCount"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
	ResolvedAt     *time.Time `json:"resolvedAt,omitempty"`
}

// TicketMessage is one entry in a ticket's thread: either a public reply sent
// to the requester or an internal note only the team can see.
type TicketMessage struct {
	ID         string    `json:"id"`
	TicketID   string    `json:"ticketId"`
	AuthorID   string    `json:"authorId,omitempty"`
	AuthorName string    `json:"authorName,omitempty"`
	Body       string    `json:"body"`
	// Internal marks a note that must never reach the requester.
	Internal  bool      `json:"internal"`
	CreatedAt time.Time `json:"createdAt"`
}

// TicketFilter narrows the back-office ticket list.
type TicketFilter struct {
	Status     string
	Priority   string
	AssigneeID string
	Search     string
	Limit      int
}

// APIError is the uniform error body returned by the REST layer.
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
