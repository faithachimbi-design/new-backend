package models

import "time"

type Follow struct {
	ID          uint64    `json:"id"`
	FollowerID  uint64    `json:"follower_id"`
	FollowingID uint64    `json:"following_id"`
	CreatedAt   time.Time `json:"created_at"`
}
