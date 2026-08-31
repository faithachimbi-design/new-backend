package models

import "time"

// SystemSetting represents a platform-wide configuration parameter
type SystemSetting struct {
	ID          uint64    `json:"id"`
	SettingKey  string    `json:"setting_key"`
	SettingValue string   `json:"setting_value"`
	SettingType string    `json:"setting_type"` // STRING, NUMBER, BOOLEAN, JSON
	Category    string    `json:"category"`     // GENERAL, PAYMENTS, SECURITY, ADS, MEDIA
	Description string    `json:"description,omitempty"`
	IsPublic    bool      `json:"is_public"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// UserSettings represents individual user preferences
type UserSettings struct {
	UserID               uint64    `json:"user_id"`
	Theme                string    `json:"theme"` // LIGHT, DARK, SYSTEM
	Language             string    `json:"language"`
	NotificationsEmail   bool      `json:"notifications_email"`
	NotificationsPush    bool      `json:"notifications_push"`
	NotificationsSMS     bool      `json:"notifications_sms"`
	SoundEffectsEnabled  bool      `json:"sound_effects_enabled"`
	AutoplayVideos       bool      `json:"autoplay_videos"`
	TwoFactorAuthEnabled bool      `json:"two_factor_auth_enabled"`
	AllowTagging         string    `json:"allow_tagging"` // EVERYONE, FOLLOWING, NOBODY
	CurrencyPreference   string    `json:"currency_preference"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}
