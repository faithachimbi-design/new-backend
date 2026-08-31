package admin

import "time"

// AdminDashboardStats summarizes high-level application metrics
type AdminDashboardStats struct {
	TotalUsers         uint64  `json:"total_users"`
	ActiveUsers        uint64  `json:"active_users"`
	NewUsersToday      uint64  `json:"new_users_today"`
	VerifiedUsers      uint64  `json:"verified_users"`
	TotalPosts         uint64  `json:"total_posts"`
	TotalProducts      uint64  `json:"total_products"`
	TotalOrders        uint64  `json:"total_orders"`
	PendingOrders      uint64  `json:"pending_orders"`
	TotalRevenueKES    float64 `json:"total_revenue_kes"`
	TotalRevenueUSD    float64 `json:"total_revenue_usd"`
	PendingReports     uint64  `json:"pending_reports"`
	PendingVerifications uint64 `json:"pending_verifications"`
	MetaAdsEarningsUSD float64 `json:"meta_ads_earnings_usd"`
}

// UserAdminView provides detailed user account state for moderation
type UserAdminView struct {
	ID                  uint64     `json:"id"`
	Username            string     `json:"username"`
	Name                string     `json:"name"`
	Email               string     `json:"email"`
	Phone               string     `json:"phone"`
	AccountType         string     `json:"account_type"`
	Status              string     `json:"status"` // 'ACTIVE' | 'SUSPENDED' | 'BANNED'
	AvatarURL           string     `json:"avatar_url"`
	VerificationStatus  string     `json:"verification_status"` // 'NONE' | 'PENDING' | 'BLUE' | 'GOLD'
	VerifiedAt          *time.Time `json:"verified_at,omitempty"`
	VerificationExpires *time.Time `json:"verification_expires,omitempty"`
	PostsCount          uint32     `json:"posts_count"`
	FollowersCount      uint32     `json:"followers_count"`
	CreatedAt           time.Time  `json:"created_at"`
	LastSeenAt          *time.Time `json:"last_seen_at,omitempty"`
}

// VerificationRequestItem represents pending badge applications
type VerificationRequestItem struct {
	ID             uint64    `json:"id"`
	UserID         uint64    `json:"user_id"`
	Username       string    `json:"username"`
	Name           string    `json:"name"`
	AvatarURL      string    `json:"avatar_url"`
	RequestedBadge string    `json:"requested_badge"` // 'BLUE' | 'GOLD'
	DocumentType   string    `json:"document_type"`   // 'NATIONAL_ID' | 'PASSPORT' | 'BUSINESS_PERMIT'
	DocumentURL    string    `json:"document_url"`
	BusinessName   string    `json:"business_name,omitempty"`
	Status         string    `json:"status"` // 'PENDING' | 'APPROVED' | 'REJECTED'
	SubmittedAt    time.Time `json:"submitted_at"`
}

// ReportAdminView represents user complaints and flagged content
type ReportAdminView struct {
	ID             uint64     `json:"id"`
	ReporterUserID uint64     `json:"reporter_user_id"`
	ReporterName   string     `json:"reporter_name"`
	ReportedUserID *uint64    `json:"reported_user_id,omitempty"`
	ReportedName   string     `json:"reported_name,omitempty"`
	EntityType     string     `json:"entity_type"` // 'POST' | 'COMMENT' | 'PRODUCT' | 'USER' | 'MESSAGE'
	EntityID       uint64     `json:"entity_id"`
	Reason         string     `json:"reason"`
	Details        string     `json:"details"`
	Status         string     `json:"status"` // 'PENDING' | 'UNDER_REVIEW' | 'ACTION_TAKEN' | 'DISMISSED'
	CreatedAt      time.Time  `json:"created_at"`
	ReviewedBy     *uint64    `json:"reviewed_by,omitempty"`
	ReviewedAt     *time.Time `json:"reviewed_at,omitempty"`
}

// SystemAuditLog records administrative actions
type SystemAuditLog struct {
	ID        uint64    `json:"id"`
	AdminID   uint64    `json:"admin_id"`
	AdminName string    `json:"admin_name"`
	Action    string    `json:"action"`
	Target    string    `json:"target"`
	Details   string    `json:"details"`
	IPAddress string    `json:"ip_address"`
	CreatedAt time.Time `json:"created_at"`
}
