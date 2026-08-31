package models

import "time"

type MetaAdCampaign struct {
	ID          uint64    `db:"id" json:"id"`
	Title       string    `db:"title" json:"title"`
	Headline    string    `db:"headline" json:"headline"`
	Description string    `db:"description" json:"description"`
	MediaURL    string    `db:"media_url" json:"media_url"`
	TargetURL   string    `db:"target_url" json:"target_url"`
	Placement   string    `db:"placement" json:"placement"` // 'FEED_INLINE' | 'STORIES' | 'MARKETPLACE_SIDEBAR'
	Format      string    `db:"format" json:"format"`       // 'BANNER' | 'INTERSTITIAL' | 'NATIVE_CARD'
	Advertiser  string    `db:"advertiser" json:"advertiser"`
	Status      string    `db:"status" json:"status"` // 'ACTIVE' | 'PAUSED' | 'ENDED'
	Impressions uint64    `db:"impressions" json:"impressions"`
	Clicks      uint64    `db:"clicks" json:"clicks"`
	CTR         float64   `json:"ctr"`
	TotalEarned float64   `db:"total_earned" json:"total_earned"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
}

type MetaAdStats struct {
	TotalImpressions uint64  `json:"total_impressions"`
	TotalClicks      uint64  `json:"total_clicks"`
	TotalEarningsUSD float64 `json:"total_earnings_usd"`
	AverageCTR       float64 `json:"average_ctr"`
	RPM              float64 `json:"rpm"`
}
