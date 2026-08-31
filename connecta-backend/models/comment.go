package models

import "time"

type Comment struct {
	ID           uint64    `json:"id"`
	PostID       uint64    `json:"post_id"`
	UserID       uint64    `json:"user_id"`
	ParentID     *uint64   `json:"parent_id"`
	Content      string    `json:"content"`
	Likes        uint32    `json:"likes"`
	RepliesCount uint32    `json:"replies_count"`
	IsDeleted    bool      `json:"is_deleted"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	// Joined fields
	Username     string    `json:"username,omitempty"`
	Name         string    `json:"name,omitempty"`
	AvatarURL    string    `json:"avatar_url,omitempty"`
}
