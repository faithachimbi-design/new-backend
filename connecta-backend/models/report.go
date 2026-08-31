package models

import "time"

type Report struct {
	ID          uint64    `json:"id"`
	ReporterID  uint64    `json:"reporter_id"`
	PostID      *uint64   `json:"post_id"`
	CommentID   *uint64   `json:"comment_id"`
	UserID      *uint64   `json:"user_id"`
	Reason      string    `json:"reason"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
