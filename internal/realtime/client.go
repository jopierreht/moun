package realtime

import (
	"context"
	"encoding/json"
	"time"

	"moun/internal/cache"
	"moun/internal/common"

	"nhooyr.io/websocket"
	"nhooyr.io/websocket/wsjson"
)

const (
	// Time allowed to write a message to the peer
	writeWait = 10 * time.Second

	// Time allowed to read the next pong message from the peer
	pongWait = 60 * time.Second

	// Send pings to peer with this period (must be less than pongWait)
	pingPeriod = 30 * time.Second

	// Maximum message size allowed from peer
	maxMessageSize = 4096

	// Online status refresh interval
	onlineRefreshPeriod = 2 * time.Minute
)

// NewClient creates a new client
func NewClient(hub *Hub, conn *websocket.Conn, userID uint, username string) *Client {
	ctx, cancel := context.WithCancel(context.Background())
	return &Client{
		UserID:   userID,
		Username: username,
		Conn:     conn,
		Hub:      hub,
		Send:     make(chan []byte, 256),
		ctx:      ctx,
		cancel:   cancel,
	}
}

// Run starts the client's read and write pumps
func (c *Client) Run() {
	go c.writePump()
	go c.readPump()
}

// Close gracefully closes the client connection
func (c *Client) Close() {
	c.cancel()
	c.Hub.unregister <- c
	c.Conn.Close(websocket.StatusNormalClosure, "connection closed")
}

// readPump reads messages from the WebSocket connection
func (c *Client) readPump() {
	defer c.Close()

	c.Conn.SetReadLimit(maxMessageSize)

	for {
		select {
		case <-c.ctx.Done():
			return
		default:
		}

		var msg ClientMessage
		err := wsjson.Read(c.ctx, c.Conn, &msg)
		if err != nil {
			if websocket.CloseStatus(err) == websocket.StatusNormalClosure ||
				websocket.CloseStatus(err) == websocket.StatusGoingAway {
				return
			}
			common.LogError(err, "WebSocket read error")
			return
		}

		c.handleMessage(&msg)
	}
}

// writePump writes messages to the WebSocket connection
func (c *Client) writePump() {
	pingTicker := time.NewTicker(pingPeriod)
	onlineTicker := time.NewTicker(onlineRefreshPeriod)

	defer func() {
		pingTicker.Stop()
		onlineTicker.Stop()
	}()

	for {
		select {
		case <-c.ctx.Done():
			return

		case message, ok := <-c.Send:
			if !ok {
				// Channel closed
				return
			}

			ctx, cancel := context.WithTimeout(c.ctx, writeWait)
			err := c.Conn.Write(ctx, websocket.MessageText, message)
			cancel()

			if err != nil {
				common.LogError(err, "WebSocket write error")
				return
			}

		case <-pingTicker.C:
			c.sendPing()

		case <-onlineTicker.C:
			// Refresh online status in Redis
			cache.SetOnline(c.UserID, 5*time.Minute)
		}
	}
}

// ClientMessage is the format of messages from the client
type ClientMessage struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// TypingPayload represents typing indicator data
type TypingPayload struct {
	RecipientID uint `json:"recipient_id"`
}

// handleMessage processes incoming client messages
func (c *Client) handleMessage(msg *ClientMessage) {
	switch msg.Type {
	case EventPing:
		c.sendPong()

	case EventTypingStart, EventTypingStop:
		c.handleTyping(msg)

	default:
		c.sendError("unknown message type: " + msg.Type)
	}
}

func (c *Client) handleTyping(msg *ClientMessage) {
	var payload TypingPayload
	if err := json.Unmarshal(msg.Payload, &payload); err != nil {
		c.sendError("invalid typing payload")
		return
	}

	// Send typing indicator to the recipient
	event := &Event{
		Type: msg.Type,
		Payload: map[string]interface{}{
			"user_id":  c.UserID,
			"username": c.Username,
		},
		Timestamp: time.Now().UnixMilli(),
	}

	// Publish via Redis for multi-instance support
	if cache.Client != nil {
		c.Hub.PublishEvent([]uint{payload.RecipientID}, event)
	} else {
		c.Hub.SendToUser(payload.RecipientID, event)
	}
}

func (c *Client) sendPing() {
	event := &Event{
		Type:      EventPing,
		Timestamp: time.Now().UnixMilli(),
	}
	data, _ := json.Marshal(event)

	select {
	case c.Send <- data:
	default:
	}
}

func (c *Client) sendPong() {
	event := &Event{
		Type:      EventPong,
		Timestamp: time.Now().UnixMilli(),
	}
	data, _ := json.Marshal(event)

	select {
	case c.Send <- data:
	default:
	}
}

func (c *Client) sendError(message string) {
	event := &Event{
		Type: EventError,
		Payload: map[string]string{
			"message": message,
		},
		Timestamp: time.Now().UnixMilli(),
	}
	data, _ := json.Marshal(event)

	select {
	case c.Send <- data:
	default:
	}
}

