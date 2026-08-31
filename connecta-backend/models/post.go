package models

import "time"

type Post struct {
	ID             uint64     `db:"id" json:"id"`
	UserID         uint64     `db:"user_id" json:"user_id"`
	BusinessPageID *uint64    `db:"business_page_id" json:"business_page_id,omitempty"`
	PostType       string     `db:"post_type" json:"post_type"`
	Content        *string    `db:"content" json:"content,omitempty"`
	Visibility     string     `db:"visibility" json:"visibility"`
	LikesCount     uint32     `db:"likes_count" json:"likes_count"`
	CommentsCount  uint32     `db:"comments_count" json:"comments_count"`
	SharesCount    uint32     `db:"shares_count" json:"shares_count"`
	ViewsCount     uint64     `db:"views_count" json:"views_count"`
	IsSponsored    bool       `db:"is_sponsored" json:"is_sponsored"`
	IsDeleted      bool       `db:"is_deleted" json:"is_deleted"`
	CreatedAt      time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt      time.Time  `db:"updated_at" json:"updated_at"`
}

type PostMedia struct {
	ID           uint64     `db:"id" json:"id"`
	PostID       uint64     `db:"post_id" json:"post_id"`
	MediaType    string     `db:"media_type" json:"media_type"`
	MediaURL     string     `db:"media_url" json:"media_url"`
	ThumbnailURL *string    `db:"thumbnail_url" json:"thumbnail_url,omitempty"`
	Width        *uint      `db:"width" json:"width,omitempty"`
	Height       *uint      `db:"height" json:"height,omitempty"`
	Duration     *uint      `db:"duration_seconds" json:"duration_seconds,omitempty"`
	SortOrder    int        `db:"sort_order" json:"sort_order"`
	CreatedAt    time.Time  `db:"created_at" json:"created_at"`
}

type PostReaction struct {
	ID           uint64    `db:"id" json:"id"`
	PostID       uint64    `db:"post_id" json:"post_id"`
	UserID       uint64    `db:"user_id" json:"user_id"`
	ReactionType string    `db:"reaction_type" json:"reaction_type"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
}

type PostComment struct {
	ID              uint64     `db:"id" json:"id"`
	PostID          uint64     `db:"post_id" json:"post_id"`
	UserID          uint64     `db:"user_id" json:"user_id"`
	ParentCommentID *uint64    `db:"parent_comment_id" json:"parent_comment_id,omitempty"`
	CommentText     string     `db:"comment_text" json:"comment_text"`
	LikesCount      uint32     `db:"likes_count" json:"likes_count"`
	IsDeleted       bool       `db:"is_deleted" json:"is_deleted"`
	CreatedAt       time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at" json:"updated_at"`
}

type CreatePostRequest struct {
	Content        string   `json:"content" binding:"required"`
	PostType       string   `json:"post_type"`
	Visibility     string   `json:"visibility"`
	MediaURLs      []string `json:"media_urls"`
	BusinessPageID *uint64  `json:"business_page_id"`
}

type UpdatePostRequest struct {
	Content    string `json:"content"`
	Visibility string `json:"visibility"`
}

const (
	ReactionTypeLike  = "LIKE"
	ReactionTypeLove  = "LOVE"
	ReactionTypeHaha  = "HAHA"
	ReactionTypeWow   = "WOW"
	ReactionTypeSad   = "SAD"
	ReactionTypeAngry = "ANGRY"

	PostTypeText    = "TEXT"
	PostTypePhoto   = "PHOTO"
	PostTypeVideo   = "VIDEO"
	PostTypePoll    = "POLL"
	PostTypeReel    = "REEL"
	PostTypeProduct = "PRODUCT"

	VisibilityPublic  = "PUBLIC"
	VisibilityFriends = "FRIENDS"
	VisibilityPrivate = "PRIVATE"
)
