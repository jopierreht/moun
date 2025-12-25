// Package realtime provides WebSocket-based real-time communication.
package realtime

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"moun/internal/cache"
	"moun/internal/common"

	"nhooyr.io/websocket"
)

// Hub manages WebSocket connections and message broadcasting.
type Hub struct {
	// Registered clients by user ID
	clients    map[uint]map[*Client]bool
	clientsMux sync.RWMutex

	// Channels for client registration/unregistration
	register   chan *Client
	unregister chan *Client

	// Broadcast to specific users
	broadcast chan *UserMessage

}

// Client represents a WebSocket connection
type Client struct {
	UserID   uint
	Username string
	Conn     *websocket.Conn
	Hub      *Hub
	Send     chan []byte
	ctx      context.Context
	cancel   context.CancelFunc
}

// UserMessage is a message targeted at specific users
type UserMessage struct {
	UserIDs []uint
	Event   *Event
}

// Event is the WebSocket message format
type Event struct {
	Type      string      `json:"type"`
	Payload   interface{} `json:"payload"`
	Timestamp int64       `json:"timestamp"`
}

// Event types
const (
	EventMessageNew   = "message.new"
	EventTypingStart  = "typing.start"
	EventTypingStop   = "typing.stop"
	EventStatusOnline = "status.online"
	EventStatusAway   = "status.away"
	EventError        = "error"
	EventPing         = "ping"
	EventPong         = "pong"
)

// Redis pub/sub channel
const redisPubSubChannel = "moun:realtime"

// NewHub creates a new Hub
func NewHub() *Hub {
	return &Hub{
		clients:    make(map[uint]map[*Client]bool),
		register:   make(chan *Client, 256),
		unregister: make(chan *Client, 256),
		broadcast:  make(chan *UserMessage, 256),
	}
}

// Run starts the hub's event loop
func (h *Hub) Run(ctx context.Context) {
	// Start Redis pub/sub listener for multi-instance support
	go h.subscribeToRedis(ctx)

	for {
		select {
		case <-ctx.Done():
			return

		case client := <-h.register:
			h.addClient(client)

		case client := <-h.unregister:
			h.removeClient(client)

		case msg := <-h.broadcast:
			h.broadcastToUsers(msg)
		}
	}
}

func (h *Hub) addClient(client *Client) {
	h.clientsMux.Lock()
	defer h.clientsMux.Unlock()

	if h.clients[client.UserID] == nil {
		h.clients[client.UserID] = make(map[*Client]bool)
	}
	h.clients[client.UserID][client] = true

	// Mark user as online in Redis
	cache.SetOnline(client.UserID, 5*time.Minute)

	common.LogInfo("Client connected: user=%d, total_connections=%d",
		client.UserID, len(h.clients[client.UserID]))
}

func (h *Hub) removeClient(client *Client) {
	h.clientsMux.Lock()
	defer h.clientsMux.Unlock()

	if clients, ok := h.clients[client.UserID]; ok {
		if _, ok := clients[client]; ok {
			delete(clients, client)
			close(client.Send)

			if len(clients) == 0 {
				delete(h.clients, client.UserID)
			}
		}
	}

	common.LogInfo("Client disconnected: user=%d", client.UserID)
}

func (h *Hub) broadcastToUsers(msg *UserMessage) {
	h.clientsMux.RLock()
	defer h.clientsMux.RUnlock()

	data, err := json.Marshal(msg.Event)
	if err != nil {
		common.LogError(err, "Failed to marshal event")
		return
	}

	for _, userID := range msg.UserIDs {
		if clients, ok := h.clients[userID]; ok {
			for client := range clients {
				select {
				case client.Send <- data:
				default:
					// Client buffer full, skip
				}
			}
		}
	}
}

// SendToUser sends an event to all connections of a user
func (h *Hub) SendToUser(userID uint, event *Event) {
	h.broadcast <- &UserMessage{
		UserIDs: []uint{userID},
		Event:   event,
	}
}

// SendToUsers sends an event to multiple users
func (h *Hub) SendToUsers(userIDs []uint, event *Event) {
	h.broadcast <- &UserMessage{
		UserIDs: userIDs,
		Event:   event,
	}
}

// PublishEvent publishes an event via Redis for multi-instance sync
func (h *Hub) PublishEvent(userIDs []uint, event *Event) error {
	msg := &UserMessage{UserIDs: userIDs, Event: event}
	return cache.Publish(redisPubSubChannel, msg)
}

func (h *Hub) subscribeToRedis(ctx context.Context) {
	if cache.Client == nil {
		common.LogWarn("Redis not available, skipping pub/sub")
		return
	}

	pubsub := cache.Subscribe(redisPubSubChannel)
	defer pubsub.Close()

	ch := pubsub.Channel()

	for {
		select {
		case <-ctx.Done():
			return
		case msg := <-ch:
			var userMsg UserMessage
			if err := json.Unmarshal([]byte(msg.Payload), &userMsg); err != nil {
				common.LogError(err, "Failed to unmarshal pub/sub message")
				continue
			}
			h.broadcastToUsers(&userMsg)
		}
	}
}

// GetOnlineCount returns the number of online users
func (h *Hub) GetOnlineCount() int {
	h.clientsMux.RLock()
	defer h.clientsMux.RUnlock()
	return len(h.clients)
}

// IsUserOnline checks if a user has active connections
func (h *Hub) IsUserOnline(userID uint) bool {
	h.clientsMux.RLock()
	defer h.clientsMux.RUnlock()
	_, ok := h.clients[userID]
	return ok
}


