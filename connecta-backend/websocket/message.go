package websocket

import "time"

type WSMessage struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
	Room string      `json:"room,omitempty"`
	To   string      `json:"to,omitempty"`
	From string      `json:"from,omitempty"`
	Time time.Time   `json:"time"`
}

type WSMessageData struct {
	ID               uint64    `json:"id,omitempty"`
	ConversationID   uint64    `json:"conversation_id"`
	SenderID         uint64    `json:"sender_id"`
	SenderName       string    `json:"sender_name"`
	MessageType      string    `json:"message_type"`
	MessageText      *string   `json:"message_text,omitempty"`
	MediaURL         *string   `json:"media_url,omitempty"`
	ThumbnailURL     *string   `json:"thumbnail_url,omitempty"`
	ReplyToMessageID *uint64   `json:"reply_to_message_id,omitempty"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
}

type WSTypingData struct {
	ConversationID uint64 `json:"conversation_id"`
	UserID         uint64 `json:"user_id"`
	IsTyping       bool   `json:"is_typing"`
}

type WSReadReceiptData struct {
	ConversationID uint64    `json:"conversation_id"`
	MessageID      uint64    `json:"message_id"`
	UserID         uint64    `json:"user_id"`
	ReadAt         time.Time `json:"read_at"`
}
