package models

import "time"

// FriendshipStatus represents the current state of a friendship
type FriendshipStatus string

const (
	FriendshipPending  FriendshipStatus = "PENDING"
	FriendshipAccepted FriendshipStatus = "ACCEPTED"
	FriendshipDeclined FriendshipStatus = "DECLINED"
	FriendshipBlocked  FriendshipStatus = "BLOCKED"
)

// Friendship represents a friend relationship between two users
type Friendship struct {
	ID          uint64           `json:"id"`
	RequesterID uint64           `json:"requester_id"`
	AddresseeID uint64           `json:"addressee_id"`
	Status      FriendshipStatus `json:"status"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
}

// FriendUser represents public friend profile details
type FriendUser struct {
	ID                 uint64    `json:"id"`
	Username           string    `json:"username"`
	Name               string    `json:"name"`
	AvatarURL          string    `json:"avatar_url"`
	Bio                string    `json:"bio,omitempty"`
	VerificationStatus string    `json:"verification_status"`
	MutualFriendsCount int       `json:"mutual_friends_count,omitempty"`
	FriendsSince       time.Time `json:"friends_since,omitempty"`
}

// FriendRequestWithUser represents a pending request with sender info
type FriendRequestWithUser struct {
	ID        uint64     `json:"id"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	Sender    FriendUser `json:"sender"`
}
