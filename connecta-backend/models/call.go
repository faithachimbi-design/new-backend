package models

import "time"

type CallSession struct {
	ID         uint64     `db:"id" json:"id"`
	CallerID   uint64     `db:"caller_id" json:"caller_id"`
	ReceiverID uint64     `db:"receiver_id" json:"receiver_id"`
	CallType   string     `db:"call_type" json:"call_type"` // 'AUDIO' | 'VIDEO'
	Status     string     `db:"status" json:"status"`       // 'INITIATED' | 'RINGING' | 'ACCEPTED' | 'REJECTED' | 'ENDED' | 'MISSED'
	RoomID     string     `db:"room_id" json:"room_id"`
	StartedAt  *time.Time `db:"started_at" json:"started_at,omitempty"`
	EndedAt    *time.Time `db:"ended_at" json:"ended_at,omitempty"`
	DurationSec uint32    `db:"duration_sec" json:"duration_sec"`
	CreatedAt  time.Time  `db:"created_at" json:"created_at"`
	Caller     *User      `json:"caller,omitempty"`
	Receiver   *User      `json:"receiver,omitempty"`
}

type WebRTCSignal struct {
	Type     string      `json:"type"` // 'offer' | 'answer' | 'ice-candidate' | 'call-user' | 'call-ended' | 'call-accepted' | 'call-rejected'
	RoomID   string      `json:"room_id"`
	FromUser uint64      `json:"from_user"`
	ToUser   uint64      `json:"to_user"`
	Payload  interface{} `json:"payload,omitempty"`
}
