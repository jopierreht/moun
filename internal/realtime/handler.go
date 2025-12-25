package realtime

import (
	"net/http"
	"time"

	"moun/internal/auth"
	"moun/internal/common"

	"nhooyr.io/websocket"
)

// Handler handles WebSocket upgrade requests
type Handler struct {
	hub          *Hub
	tokenService *auth.TokenService
}

// NewHandler creates a new WebSocket handler
func NewHandler(hub *Hub, tokenService *auth.TokenService) *Handler {
	return &Handler{
		hub:          hub,
		tokenService: tokenService,
	}
}

// ServeHTTP upgrades HTTP to WebSocket
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Get token from query parameter or Authorization header
	token := r.URL.Query().Get("token")
	if token == "" {
		token = r.Header.Get("Authorization")
		if len(token) > 7 && token[:7] == "Bearer " {
			token = token[7:]
		}
	}

	if token == "" {
		http.Error(w, "missing authentication token", http.StatusUnauthorized)
		return
	}

	// Validate token
	claims, err := h.tokenService.ValidateToken(token)
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	// Upgrade to WebSocket
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		OriginPatterns: []string{"*"}, // Configure for production
	})
	if err != nil {
		common.LogError(err, "WebSocket upgrade failed")
		return
	}

	// Create client
	client := NewClient(h.hub, conn, claims.UserID, claims.Username)

	// Register client
	h.hub.register <- client

	// Start client pumps
	client.Run()
}

// NotifyNewMessage sends a new message notification
func NotifyNewMessage(hub *Hub, senderID, recipientID uint, messageID uint) {
	event := &Event{
		Type: EventMessageNew,
		Payload: map[string]interface{}{
			"sender_id":  senderID,
			"message_id": messageID,
		},
		Timestamp: time.Now().UnixMilli(),
	}

	hub.PublishEvent([]uint{recipientID}, event)
}

// NotifyOnlineStatus sends online status to friends
func NotifyOnlineStatus(hub *Hub, userID uint, friendIDs []uint, online bool) {
	eventType := EventStatusOnline
	if !online {
		eventType = EventStatusAway
	}

	event := &Event{
		Type: eventType,
		Payload: map[string]interface{}{
			"user_id": userID,
		},
		Timestamp: time.Now().UnixMilli(),
	}

	hub.PublishEvent(friendIDs, event)
}

