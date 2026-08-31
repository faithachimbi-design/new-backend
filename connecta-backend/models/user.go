package models

import "time"

type User struct {
	ID                    uint64     `db:"id" json:"id"`
	Username              string     `db:"username" json:"username"`
	Name                  string     `db:"name" json:"name"`
	Email                 string     `db:"email" json:"email"`
	Phone                 *string    `db:"phone" json:"phone,omitempty"`
	PasswordHash          string     `db:"password_hash" json:"-"`
	AccountType           string     `db:"account_type" json:"account_type"`
	Status                string     `db:"status" json:"status"`
	AvatarURL             *string    `db:"avatar_url" json:"avatar_url,omitempty"`
	CoverURL              *string    `db:"cover_url" json:"cover_url,omitempty"`
	IsEmailVerified       bool       `db:"is_email_verified" json:"is_email_verified"`
	IsPhoneVerified       bool       `db:"is_phone_verified" json:"is_phone_verified"`
	IsIdentityVerified    bool       `db:"is_identity_verified" json:"is_identity_verified"`
	VerificationStatus    string     `db:"verification_status" json:"verification_status"`
	VerifiedAt            *time.Time `db:"verified_at" json:"verified_at,omitempty"`
	VerificationExpiresAt *time.Time `db:"verification_expires_at" json:"verification_expires_at,omitempty"`
	LastSeenAt            *time.Time `db:"last_seen_at" json:"last_seen_at,omitempty"`
	PostsCount            uint32     `db:"posts_count" json:"posts_count"`
	FollowersCount        uint32     `db:"followers_count" json:"followers_count"`
	FollowingCount        uint32     `db:"following_count" json:"following_count"`
	FriendsCount          uint32     `db:"friends_count" json:"friends_count"`
	CreatedAt             time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt             time.Time  `db:"updated_at" json:"updated_at"`
}

type UserProfile struct {
	UserID    uint64    `db:"user_id" json:"user_id"`
	Bio       *string   `db:"bio" json:"bio,omitempty"`
	Education *string   `db:"education" json:"education,omitempty"`
	Work      *string   `db:"work" json:"work,omitempty"`
	Location  *string   `db:"location" json:"location,omitempty"`
	Website   *string   `db:"website" json:"website,omitempty"`
	Interests *string   `db:"interests" json:"interests,omitempty"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}

type UserPrivacy struct {
	UserID                uint64 `db:"user_id" json:"user_id"`
	ProfileVisibility     string `db:"profile_visibility" json:"profile_visibility"`
	MessagePermission     string `db:"message_permission" json:"message_permission"`
	FriendRequestPermission string `db:"friend_request_permission" json:"friend_request_permission"`
	ShowEmail             bool   `db:"show_email" json:"show_email"`
	ShowPhone             bool   `db:"show_phone" json:"show_phone"`
	ShowLastSeen          bool   `db:"show_last_seen" json:"show_last_seen"`
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Name     string `json:"name" binding:"required,min=2,max=120"`
	Email    string `json:"email" binding:"required,email"`
	Phone    string `json:"phone"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type UpdateUserRequest struct {
	Name      string `json:"name"`
	Phone     string `json:"phone"`
	Bio       string `json:"bio"`
	Education string `json:"education"`
	Work      string `json:"work"`
	Location  string `json:"location"`
	Website   string `json:"website"`
	Interests string `json:"interests"`
	AvatarURL string `json:"avatar_url"`
	CoverURL  string `json:"cover_url"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=6"`
}
