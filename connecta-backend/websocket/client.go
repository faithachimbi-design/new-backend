package websocket

import (
	"encoding/json"
	"strconv"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type Client struct {
	ID       string
	UserID   uint64
	Username string
	Conn     *websocket.Conn
	Hub      *Hub
	Send     chan []byte
	Rooms    map[string]bool
	LastPing time.Time
	mu       sync.RWMutex
	IsActive bool
}

type ClientMessage struct {
	Type string          `json:"type"`
	Room string          `json:"room,omitempty"`
	Data json.RawMessage `json:"data"`
	To   string          `json:"to,omitempty"`
}

func NewClient(hub *Hub, conn *websocket.Conn, userID uint64, username string) *Client {
	return &Client{
		ID:       conn.RemoteAddr().String(),
		UserID:   userID,
		Username: username,
		Conn:     conn,
		Hub:      hub,
		Send:     make(chan []byte, 256),
		Rooms:    make(map[string]bool),
		LastPing: time.Now(),
		IsActive: true,
	}
}

func (c *Client) ReadPump() {
	defer func() {
		c.Hub.UnregisterClient(c)
		c.Conn.Close()
	}()

	c.Conn.SetReadLimit(512 * 1024)
	c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.Conn.SetPongHandler(func(string) error {
		c.mu.Lock()
		c.LastPing = time.Now()
		c.mu.Unlock()
		c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			break
		}
		c.HandleMessage(message)
	}
}

func (c *Client) WritePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			w, err := c.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)
			n := len(c.Send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-c.Send)
			}
			if err := w.Close(); err != nil {
				return
			}
		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *Client) HandleMessage(message []byte) {
	var msg ClientMessage
	if err := json.Unmarshal(message, &msg); err != nil {
		c.SendError("Invalid message format")
		return
	}

	switch msg.Type {
	case "ping":
		c.HandlePing()
	case "message":
		c.HandleChatMessage(msg)
	case "typing":
		c.HandleTyping(msg)
	case "read_receipt":
		c.HandleReadReceipt(msg)
	case "join_room":
		c.HandleJoinRoom(msg)
	case "leave_room":
		c.HandleLeaveRoom(msg)
	case "notification":
		c.HandleNotification(msg)
	case "call_signal", "webrtc_signal", "call-user", "call-accepted", "call-rejected", "call-ended", "ice-candidate", "offer", "answer":
		c.HandleCallSignal(msg)
	default:
		c.SendError("Unknown message type: " + msg.Type)
	}
}

func (c *Client) HandleCallSignal(msg ClientMessage) {
	callMsg := WSMessage{
		Type: msg.Type,
		Data: msg.Data,
		From: strconv.FormatUint(c.UserID, 10),
		To:   msg.To,
		Room: msg.Room,
		Time: time.Now(),
	}

	if msg.To != "" {
		targetUserID, err := strconv.ParseUint(msg.To, 10, 64)
		if err == nil {
			c.Hub.SendToUser(targetUserID, callMsg)
			return
		}
	}
	if msg.Room != "" {
		c.Hub.BroadcastToRoom(msg.Room, callMsg)
		return
	}
	c.Hub.Broadcast(callMsg)
}

func (c *Client) HandlePing() {
	c.mu.Lock()
	c.LastPing = time.Now()
	c.mu.Unlock()
	c.SendJSON(WSMessage{
		Type: "pong",
		Time: time.Now(),
	})
}

func (c *Client) HandleChatMessage(msg ClientMessage) {
	var data WSMessageData
	if err := json.Unmarshal(msg.Data, &data); err != nil {
		c.SendError("Invalid message data")
		return
	}

	message := WSMessage{
		Type: "message",
		Data: data,
		Time: time.Now(),
	}

	if msg.Room != "" {
		c.Hub.BroadcastToRoom(msg.Room, message)
		return
	}
	if msg.To != "" {
		userID, err := strconv.ParseUint(msg.To, 10, 64)
		if err == nil {
			c.Hub.SendToUser(userID, message)
		}
		return
	}
	c.Hub.Broadcast(message)
}

func (c *Client) HandleTyping(msg ClientMessage) {
	var data WSTypingData
	if err := json.Unmarshal(msg.Data, &data); err != nil {
		c.SendError("Invalid typing data")
		return
	}

	typingMsg := WSMessage{
		Type: "typing",
		Data: data,
		Time: time.Now(),
	}

	if msg.Room != "" {
		c.Hub.BroadcastToRoom(msg.Room, typingMsg)
	} else if msg.To != "" {
		userID, err := strconv.ParseUint(msg.To, 10, 64)
		if err == nil {
			c.Hub.SendToUser(userID, typingMsg)
		}
	}
}

func (c *Client) HandleReadReceipt(msg ClientMessage) {
	var data WSReadReceiptData
	if err := json.Unmarshal(msg.Data, &data); err != nil {
		c.SendError("Invalid read receipt data")
		return
	}

	receiptMsg := WSMessage{
		Type: "read_receipt",
		Data: data,
		Time: time.Now(),
	}

	if msg.Room != "" {
		c.Hub.BroadcastToRoom(msg.Room, receiptMsg)
	} else if msg.To != "" {
		userID, err := strconv.ParseUint(msg.To, 10, 64)
		if err == nil {
			c.Hub.SendToUser(userID, receiptMsg)
		}
	}
}

func (c *Client) HandleJoinRoom(msg ClientMessage) {
	if msg.Room == "" {
		c.SendError("Room name is required")
		return
	}
	c.Hub.JoinRoom(msg.Room, c)
	c.Rooms[msg.Room] = true
	c.SendJSON(WSMessage{
		Type: "joined_room",
		Data: map[string]interface{}{"room": msg.Room},
		Time: time.Now(),
	})
}

func (c *Client) HandleLeaveRoom(msg ClientMessage) {
	if msg.Room == "" {
		c.SendError("Room name is required")
		return
	}
	c.Hub.LeaveRoom(msg.Room, c)
	delete(c.Rooms, msg.Room)
	c.SendJSON(WSMessage{
		Type: "left_room",
		Data: map[string]interface{}{"room": msg.Room},
		Time: time.Now(),
	})
}

func (c *Client) HandleNotification(msg ClientMessage) {
	if msg.To != "" {
		userID, err := strconv.ParseUint(msg.To, 10, 64)
		if err == nil {
			c.Hub.SendToUser(userID, WSMessage{
				Type: "notification",
				Data: msg.Data,
				Time: time.Now(),
			})
		}
	}
}

func (c *Client) SendJSON(message interface{}) {
	data, err := json.Marshal(message)
	if err != nil {
		return
	}
	select {
	case c.Send <- data:
	default:
	}
}

func (c *Client) SendError(message string) {
	c.SendJSON(WSMessage{
		Type: "error",
		Data: map[string]string{"message": message},
		Time: time.Now(),
	})
}

func (c *Client) IsAlive() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.IsActive && time.Since(c.LastPing) < 60*time.Second
}
