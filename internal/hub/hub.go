// Package hub owns every live websocket connection. It indexes clients by
// conversation and by agent so the API layer can push events without knowing
// how many browser tabs are involved.
package hub

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/masion/textai/internal/id"
	"github.com/masion/textai/internal/model"
)

const (
	writeWait      = 10 * time.Second
	maxMessageSize = 16 * 1024
	sendBuffer     = 64
	pingInterval   = 25 * time.Second
	// visitorGrace delays the "visitor left" notification so a page refresh,
	// which drops the old tab and opens a new one a moment later, is not
	// reported as a disconnect followed by a reconnect.
	visitorGrace = 4 * time.Second
)

// Handler receives every raw frame sent by a client. Decoding is left to the
// API layer so it can use strongly typed payloads.
type Handler func(c *Client, raw []byte)

// CloseHandler is invoked exactly once when a client disconnects.
type CloseHandler func(c *Client)

// outbound is one queued frame. closeAfter marks the last frame of a revoked
// connection: the write pump closes the socket right after writing it, which
// is how single sign-on evicts a superseded console without racing the pump.
type outbound struct {
	data       []byte
	closeAfter bool
}

// Client is one websocket peer: either a visitor tab or an agent console.
type Client struct {
	ID      string
	Role    string
	AgentID string
	SiteKey string
	// IsAdmin marks a console whose account holds the admin role. Admins are
	// additionally copied on every visitor message (see BroadcastAdmins) so they
	// are alerted without having to claim the conversation first.
	IsAdmin bool
	// ConvID is the conversation a visitor tab is bound to. Agents leave it
	// empty because they address conversations explicitly.
	ConvID string

	hub       *Hub
	conn      *websocket.Conn
	send      chan outbound
	pongWait  time.Duration
	handler   Handler
	onClose   CloseHandler
	closeOnce sync.Once
}

// NewClient wraps an upgraded connection.
func NewClient(h *Hub, conn *websocket.Conn, role, siteKey, agentID string, idle time.Duration, onMessage Handler, onClose CloseHandler) *Client {
	if idle <= 0 {
		idle = 60 * time.Second
	}
	return &Client{
		Role:     role,
		AgentID:  agentID,
		SiteKey:  siteKey,
		hub:      h,
		conn:     conn,
		send:     make(chan outbound, sendBuffer),
		pongWait: idle,
		handler:  onMessage,
		onClose:  onClose,
	}
}

// Send marshals and queues an envelope. It never blocks.
func (c *Client) Send(env model.Envelope) {
	data, err := json.Marshal(env)
	if err != nil {
		return
	}
	c.SendRaw(data)
}

// SendRaw queues an already encoded frame. Slow consumers are disconnected so
// a stalled browser tab can never back-pressure the hub.
func (c *Client) SendRaw(data []byte) {
	select {
	case c.send <- outbound{data: data}:
	default:
		_ = c.conn.Close()
	}
}

// Close terminates the underlying connection.
func (c *Client) Close() { _ = c.conn.Close() }

// Revoke queues a final notice and closes the connection as soon as that
// notice has been written. Single sign-on uses it to evict a superseded
// console: the peer learns why it was dropped before the socket closes instead
// of waiting for its next request to be refused.
func (c *Client) Revoke(notice model.Envelope) {
	data, err := json.Marshal(notice)
	if err != nil {
		c.Close()
		return
	}
	select {
	case c.send <- outbound{data: data, closeAfter: true}:
	case <-time.After(writeWait):
		// The peer is not draining its queue; drop it rather than block login.
		c.Close()
	}
}

func (c *Client) readPump() {
	defer func() {
		c.hub.Unregister(c)
		_ = c.conn.Close()
		c.closeOnce.Do(func() {
			if c.onClose != nil {
				c.onClose(c)
			}
		})
	}()

	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(c.pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(c.pongWait))
	})

	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		if c.handler != nil {
			c.handler(c, data)
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(pingInterval)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.TextMessage, msg.data); err != nil {
				return
			}
			if msg.closeAfter {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// Hub is the registry of live connections.
type Hub struct {
	mu         sync.RWMutex
	clients    map[string]*Client            // client id -> client
	byConv     map[string]map[string]*Client // conversation id -> client id -> client
	byAgent    map[string]map[string]*Client // agent id -> client id -> client
	byVisitor  map[string]map[string]*Client // conversation id -> client id -> visitor client
	onAgentOn  func(agentID string)
	onAgentOff func(agentID string)
	// onVisitorOn / onVisitorOff report the first and last visitor tab of a
	// conversation; visitorTimers debounces the "left" edge across refreshes.
	onVisitorOn   func(convID string)
	onVisitorOff  func(convID string)
	visitorTimers map[string]*time.Timer
}

// New creates an empty hub. The callbacks are used to maintain agent presence.
func New(onAgentOnline, onAgentOffline func(agentID string)) *Hub {
	return &Hub{
		clients:       map[string]*Client{},
		byConv:        map[string]map[string]*Client{},
		byAgent:       map[string]map[string]*Client{},
		byVisitor:     map[string]map[string]*Client{},
		visitorTimers: map[string]*time.Timer{},
		onAgentOn:     onAgentOnline,
		onAgentOff:    onAgentOffline,
	}
}

// SetPresenceHandlers installs the callbacks fired when an agent's first
// connection opens or its last connection closes.
func (h *Hub) SetPresenceHandlers(onAgentOnline, onAgentOffline func(agentID string)) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.onAgentOn = onAgentOnline
	h.onAgentOff = onAgentOffline
}

// SetVisitorPresenceHandlers installs the callbacks fired when a conversation's
// first visitor tab connects or its last one disconnects. The offline callback
// is delayed by a short grace period so a page refresh is not mistaken for a
// visitor leaving for good.
func (h *Hub) SetVisitorPresenceHandlers(onVisitorOnline, onVisitorOffline func(convID string)) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.onVisitorOn = onVisitorOnline
	h.onVisitorOff = onVisitorOffline
}

// Register starts the pumps of a client and returns its assigned id.
func (h *Hub) Register(c *Client) string {
	c.ID = id.New("conn")

	h.mu.Lock()
	h.clients[c.ID] = c
	if c.Role == model.RoleAgent && c.AgentID != "" {
		if h.byAgent[c.AgentID] == nil {
			h.byAgent[c.AgentID] = map[string]*Client{}
		}
		h.byAgent[c.AgentID][c.ID] = c
	}
	first := c.Role == model.RoleAgent && len(h.byAgent[c.AgentID]) == 1

	// A visitor tab is the first of its conversation only when no sibling tab
	// is live and no "left" notification is already pending; a tab that reopens
	// within the grace window is a refresh, not a new arrival.
	visitorFirst := false
	if c.Role == model.RoleVisitor && c.ConvID != "" {
		set := h.byVisitor[c.ConvID]
		if set == nil {
			set = map[string]*Client{}
			h.byVisitor[c.ConvID] = set
		}
		visitorFirst = len(set) == 0 && h.visitorTimers[c.ConvID] == nil
		set[c.ID] = c
		if timer := h.visitorTimers[c.ConvID]; timer != nil {
			timer.Stop()
			delete(h.visitorTimers, c.ConvID)
		}
	}
	h.mu.Unlock()

	go c.writePump()
	go c.readPump()

	if first && h.onAgentOn != nil {
		h.onAgentOn(c.AgentID)
	}
	if visitorFirst && h.onVisitorOn != nil {
		h.onVisitorOn(c.ConvID)
	}
	return c.ID
}

// Unregister removes a client from every index.
func (h *Hub) Unregister(c *Client) {
	h.mu.Lock()
	delete(h.clients, c.ID)
	if set, ok := h.byConv[c.ID]; ok {
		delete(set, c.ID)
	}
	for convID, set := range h.byConv {
		delete(set, c.ID)
		if len(set) == 0 {
			delete(h.byConv, convID)
		}
	}
	last := false
	if c.Role == model.RoleAgent && c.AgentID != "" {
		if set, ok := h.byAgent[c.AgentID]; ok {
			delete(set, c.ID)
			if len(set) == 0 {
				delete(h.byAgent, c.AgentID)
				last = true
			}
		}
	}
	visitorLast := false
	if c.Role == model.RoleVisitor && c.ConvID != "" {
		if set, ok := h.byVisitor[c.ConvID]; ok {
			delete(set, c.ID)
			if len(set) == 0 {
				delete(h.byVisitor, c.ConvID)
				visitorLast = true
			}
		}
	}
	h.mu.Unlock()

	if last && h.onAgentOff != nil {
		h.onAgentOff(c.AgentID)
	}
	if visitorLast && h.onVisitorOff != nil {
		h.scheduleVisitorOff(c.ConvID)
	}
}

// scheduleVisitorOff fires the visitor-offline callback once the grace period
// elapses without the conversation regaining a visitor tab.
func (h *Hub) scheduleVisitorOff(convID string) {
	h.mu.Lock()
	if timer := h.visitorTimers[convID]; timer != nil {
		timer.Stop()
	}
	h.visitorTimers[convID] = time.AfterFunc(visitorGrace, func() {
		h.mu.Lock()
		delete(h.visitorTimers, convID)
		offline := len(h.byVisitor[convID]) == 0
		h.mu.Unlock()
		if offline && h.onVisitorOff != nil {
			h.onVisitorOff(convID)
		}
	})
	h.mu.Unlock()
}

// Watch subscribes a client to a conversation room.
func (h *Hub) Watch(clientID, convID string) {
	if convID == "" {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.clients[clientID]; !ok {
		return
	}
	if h.byConv[convID] == nil {
		h.byConv[convID] = map[string]*Client{}
	}
	h.byConv[convID][clientID] = h.clients[clientID]
}

// WatchAgent subscribes every connection of an agent to a conversation.
func (h *Hub) WatchAgent(agentID, convID string) {
	if convID == "" || agentID == "" {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.byConv[convID] == nil {
		h.byConv[convID] = map[string]*Client{}
	}
	for cid, c := range h.byAgent[agentID] {
		h.byConv[convID][cid] = c
	}
}

// Unwatch removes a client from a conversation room.
func (h *Hub) Unwatch(clientID, convID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if set, ok := h.byConv[convID]; ok {
		delete(set, clientID)
		if len(set) == 0 {
			delete(h.byConv, convID)
		}
	}
}

// BroadcastConversation pushes an event to every peer watching a conversation.
// `exceptClientID` skips the sender when the client already rendered the
// message optimistically.
func (h *Hub) BroadcastConversation(convID string, env model.Envelope, exceptClientID string) {
	data, err := json.Marshal(env)
	if err != nil {
		return
	}
	h.mu.RLock()
	peers := make([]*Client, 0, len(h.byConv[convID]))
	for cid, c := range h.byConv[convID] {
		if cid == exceptClientID {
			continue
		}
		peers = append(peers, c)
	}
	h.mu.RUnlock()

	for _, c := range peers {
		c.SendRaw(data)
	}
}

// SendAgent pushes an event to every connection owned by an agent.
func (h *Hub) SendAgent(agentID string, env model.Envelope) {
	data, err := json.Marshal(env)
	if err != nil {
		return
	}
	h.mu.RLock()
	peers := make([]*Client, 0, len(h.byAgent[agentID]))
	for _, c := range h.byAgent[agentID] {
		peers = append(peers, c)
	}
	h.mu.RUnlock()

	for _, c := range peers {
		c.SendRaw(data)
	}
}

// KickAgent evicts every live console connection of an agent. Single sign-on
// calls it when the account signs in elsewhere: each superseded console is
// told its session was revoked and then dropped, so only the newest login
// stays connected.
func (h *Hub) KickAgent(agentID string) {
	if agentID == "" {
		return
	}
	h.mu.RLock()
	peers := make([]*Client, 0, len(h.byAgent[agentID]))
	for _, c := range h.byAgent[agentID] {
		peers = append(peers, c)
	}
	h.mu.RUnlock()

	notice := model.Envelope{Type: model.EventSessionRevoked}
	for _, c := range peers {
		c.Revoke(notice)
	}
}

// BroadcastAll pushes an event to every live connection of this hub, agents and
// visitors alike. It is used for notices that must reach every open console
// regardless of who is watching what — such as a dedicated database dropping,
// which the company must learn about even though the database itself is what
// failed.
func (h *Hub) BroadcastAll(env model.Envelope) {
	data, err := json.Marshal(env)
	if err != nil {
		return
	}
	h.mu.RLock()
	peers := make([]*Client, 0, len(h.clients))
	for _, c := range h.clients {
		peers = append(peers, c)
	}
	h.mu.RUnlock()

	for _, c := range peers {
		c.SendRaw(data)
	}
}

// BroadcastAgents pushes an event to every connected agent console.
func (h *Hub) BroadcastAgents(env model.Envelope) {
	data, err := json.Marshal(env)
	if err != nil {
		return
	}
	h.mu.RLock()
	peers := make([]*Client, 0, len(h.clients))
	for _, c := range h.clients {
		if c.Role == model.RoleAgent {
			peers = append(peers, c)
		}
	}
	h.mu.RUnlock()

	for _, c := range peers {
		c.SendRaw(data)
	}
}

// BroadcastAdmins pushes an event to every connected administrator console that
// is not already watching convID. Admins are copied on visitor messages so they
// hear about traffic in conversations they have not claimed; connections that
// do watch the room are skipped to avoid delivering the same message twice.
func (h *Hub) BroadcastAdmins(convID string, env model.Envelope) {
	data, err := json.Marshal(env)
	if err != nil {
		return
	}
	h.mu.RLock()
	watching := h.byConv[convID]
	peers := make([]*Client, 0)
	for cid, c := range h.clients {
		if c.Role != model.RoleAgent || !c.IsAdmin {
			continue
		}
		if watching != nil {
			if _, ok := watching[cid]; ok {
				continue
			}
		}
		peers = append(peers, c)
	}
	h.mu.RUnlock()

	for _, c := range peers {
		c.SendRaw(data)
	}
}

// IsAgentOnline reports whether an agent has at least one live connection.
func (h *Hub) IsAgentOnline(agentID string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.byAgent[agentID]) > 0
}

// IsVisitorOnline reports whether a conversation still has a live visitor tab.
func (h *Hub) IsVisitorOnline(convID string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.byVisitor[convID]) > 0
}

// OnlineAgents returns the ids of the agents currently connected.
func (h *Hub) OnlineAgents() []string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	out := make([]string, 0, len(h.byAgent))
	for agentID := range h.byAgent {
		out = append(out, agentID)
	}
	return out
}

// VisitorCount returns the number of connected visitor tabs.
func (h *Hub) VisitorCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	n := 0
	for _, c := range h.clients {
		if c.Role == model.RoleVisitor {
			n++
		}
	}
	return n
}
