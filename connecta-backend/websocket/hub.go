package websocket

import (
	"encoding/json"
	"sync"
	"time"
)

type Hub struct {
	clients       map[*Client]bool
	rooms         map[string]map[*Client]bool
	users         map[uint64]*Client
	register      chan *Client
	unregister    chan *Client
	broadcast     chan WSMessage
	roomBroadcast chan RoomMessage
	userBroadcast chan UserMessage
	mu            sync.RWMutex
}

type RoomMessage struct {
	Room    string
	Message WSMessage
}

type UserMessage struct {
	UserID  uint64
	Message WSMessage
}

func NewHub() *Hub {
	return &Hub{
		clients:       make(map[*Client]bool),
		rooms:         make(map[string]map[*Client]bool),
		users:         make(map[uint64]*Client),
		register:      make(chan *Client),
		unregister:    make(chan *Client),
		broadcast:     make(chan WSMessage, 256),
		roomBroadcast: make(chan RoomMessage, 256),
		userBroadcast: make(chan UserMessage, 256),
	}
}

func (h *Hub) Run() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case client := <-h.register:
			h.handleRegister(client)
		case client := <-h.unregister:
			h.handleUnregister(client)
		case message := <-h.broadcast:
			h.handleBroadcast(message)
		case roomMsg := <-h.roomBroadcast:
			h.handleRoomBroadcast(roomMsg)
		case userMsg := <-h.userBroadcast:
			h.handleUserBroadcast(userMsg)
		case <-ticker.C:
			h.cleanupInactiveClients()
		}
	}
}

func (h *Hub) handleRegister(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[client] = true
	if client.UserID > 0 {
		h.users[client.UserID] = client
	}
	client.SendJSON(WSMessage{
		Type: "connected",
		Data: map[string]interface{}{
			"user_id":  client.UserID,
			"username": client.Username,
			"total":    len(h.clients),
		},
		Time: time.Now(),
	})
}

func (h *Hub) handleUnregister(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.clients[client]; ok {
		delete(h.clients, client)
		close(client.Send)
		if client.UserID > 0 {
			delete(h.users, client.UserID)
		}
		for room := range client.Rooms {
			if clients, ok := h.rooms[room]; ok {
				delete(clients, client)
				if len(clients) == 0 {
					delete(h.rooms, room)
				}
			}
		}
	}
}

func (h *Hub) handleBroadcast(message WSMessage) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	data, _ := json.Marshal(message)
	for client := range h.clients {
		select {
		case client.Send <- data:
		default:
		}
	}
}

func (h *Hub) handleRoomBroadcast(roomMsg RoomMessage) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	clients, ok := h.rooms[roomMsg.Room]
	if !ok {
		return
	}
	data, _ := json.Marshal(roomMsg.Message)
	for client := range clients {
		select {
		case client.Send <- data:
		default:
		}
	}
}

func (h *Hub) handleUserBroadcast(userMsg UserMessage) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	client, ok := h.users[userMsg.UserID]
	if !ok {
		return
	}
	data, _ := json.Marshal(userMsg.Message)
	select {
	case client.Send <- data:
	default:
	}
}

func (h *Hub) cleanupInactiveClients() {
	h.mu.RLock()
	clients := make([]*Client, 0, len(h.clients))
	for client := range h.clients {
		clients = append(clients, client)
	}
	h.mu.RUnlock()

	for _, client := range clients {
		if !client.IsAlive() {
			h.unregister <- client
		}
	}
}

func (h *Hub) Broadcast(message WSMessage) {
	h.broadcast <- message
}

func (h *Hub) BroadcastToRoom(room string, message WSMessage) {
	h.roomBroadcast <- RoomMessage{Room: room, Message: message}
}

func (h *Hub) SendToUser(userID uint64, message WSMessage) {
	h.userBroadcast <- UserMessage{UserID: userID, Message: message}
}

func (h *Hub) JoinRoom(room string, client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.rooms[room]; !ok {
		h.rooms[room] = make(map[*Client]bool)
	}
	h.rooms[room][client] = true
	client.Rooms[room] = true
}

func (h *Hub) LeaveRoom(room string, client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if clients, ok := h.rooms[room]; ok {
		delete(clients, client)
		if len(clients) == 0 {
			delete(h.rooms, room)
		}
	}
	delete(client.Rooms, room)
}

// RegisterClient registers a client with the hub
func (h *Hub) RegisterClient(client *Client) {
	h.register <- client
}

// UnregisterClient unregisters a client from the hub
func (h *Hub) UnregisterClient(client *Client) {
	h.unregister <- client
}
