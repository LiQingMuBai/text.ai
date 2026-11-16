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
)

// Handler receives every raw frame sent by a client. Decoding is left to the
// API layer so it can use strongly typed payloads.
type Handler func(c *Client, raw []byte)

// CloseHandler is invoked exactly once when a client disconnects.
type CloseHandler func(c *Client)

// Client is one websocket peer: either a visitor tab or an agent console.
type Client struct {
	ID      string
	Role    string
	AgentID string
	SiteKey string
	// ConvID is the conversation a visitor tab is bound to. Agents leave it
	// empty because they address conversations explicitly.
	ConvID string

	hub       *Hub
	conn      *websocket.Conn
	send      chan []byte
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
		send:     make(chan []byte, sendBuffer),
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
	case c.send <- data:
	default:
		_ = c.conn.Close()
	}
}

// Close terminates the underlying connection.
func (c *Client) Close() { _ = c.conn.Close() }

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
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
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
	onAgentOn  func(agentID string)
	onAgentOff func(agentID string)
}

// New creates an empty hub. The callbacks are used to maintain agent presence.
func New(onAgentOnline, onAgentOffline func(agentID string)) *Hub {
	return &Hub{
		clients:    map[string]*Client{},
		byConv:     map[string]map[string]*Client{},
		byAgent:    map[string]map[string]*Client{},
		onAgentOn:  onAgentOnline,
		onAgentOff: onAgentOffline,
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
	h.mu.Unlock()

	go c.writePump()
	go c.readPump()

	if first && h.onAgentOn != nil {
		h.onAgentOn(c.AgentID)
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
	h.mu.Unlock()

	if last && h.onAgentOff != nil {
		h.onAgentOff(c.AgentID)
	}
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

// IsAgentOnline reports whether an agent has at least one live connection.
func (h *Hub) IsAgentOnline(agentID string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.byAgent[agentID]) > 0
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
