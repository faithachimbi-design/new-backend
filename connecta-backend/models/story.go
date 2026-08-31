package models

import "time"

type Story struct {
	ID             uint64    `json:"id"`
	UserID         uint64    `json:"user_id"`
	MediaURL       string    `json:"media_url"`
	MediaType      string    `json:"media_type"`
	Caption        string    `json:"caption"`
	ExpiresAt      time.Time `json:"expires_at"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	CommentsCount  uint32    `json:"comments_count"`
	Username       string    `json:"username,omitempty"`
	Name           string    `json:"name,omitempty"`
	AvatarURL      string    `json:"avatar_url,omitempty"`
}

type StoryComment struct {
	ID         uint64    `json:"id"`
	StoryID    uint64    `json:"story_id"`
	UserID     uint64    `json:"user_id"`
	Content    string    `json:"content"`
	CreatedAt  time.Time `json:"created_at"`
	Username   string    `json:"username,omitempty"`
	Name       string    `json:"name,omitempty"`
	AvatarURL  string    `json:"avatar_url,omitempty"`
}
