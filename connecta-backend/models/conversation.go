package models

import "time"

type Conversation struct {
	ID             uint64     `json:"id"`
	Type           string     `json:"type"` // DIRECT, GROUP
	Name           string     `json:"name"`
	AvatarURL      string     `json:"avatar_url"`
	CreatedBy      uint64     `json:"created_by"`
	LastMessageID  *uint64    `json:"last_message_id"`
	LastMessageAt  *time.Time `json:"last_message_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type ConversationMember struct {
	ID             uint64     `json:"id"`
	ConversationID uint64     `json:"conversation_id"`
	UserID         uint64     `json:"user_id"`
	Role           string     `json:"role"` // ADMIN, MEMBER
	JoinedAt       time.Time  `json:"joined_at"`
	LeftAt         *time.Time `json:"left_at"`
}
