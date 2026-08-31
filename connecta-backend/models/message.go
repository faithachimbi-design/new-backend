package models

import "time"

type Message struct {
	ID               uint64     `json:"id"`
	ConversationID   uint64     `json:"conversation_id"`
	SenderID         uint64     `json:"sender_id"`
	MessageType      string     `json:"message_type"`
	MessageText      string     `json:"message_text"`
	ReplyToMessageID *uint64    `json:"reply_to_message_id"`
	MediaURLs        string     `json:"media_urls"`
	MediaType        string     `json:"media_type"`
	Status           string     `json:"status"`
	IsDeleted        bool       `json:"is_deleted"`
	CreatedAt        time.Time  `json:"created_at"`
	DeliveredAt      *time.Time `json:"delivered_at"`
	ReadAt           *time.Time `json:"read_at"`
}

type MessageMedia struct {
	ID          uint64 `json:"id"`
	MessageID   uint64 `json:"message_id"`
	MediaType   string `json:"media_type"`
	MediaURL    string `json:"media_url"`
	Thumbnail   string `json:"thumbnail"`
	FileName    string `json:"file_name"`
	FileSize    int64  `json:"file_size"`
	MimeType    string `json:"mime_type"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	Duration    int    `json:"duration"`
	SortOrder   int    `json:"sort_order"`
	CreatedAt   string `json:"created_at"`
}
