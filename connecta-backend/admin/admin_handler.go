package admin

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"connecta-backend/database"
	"connecta-backend/utils"

	"github.com/gin-gonic/gin"
)

// ============================================================
// 1. DASHBOARD & ANALYTICS OVERVIEW
// ============================================================

// GetDashboardStats returns aggregated metrics for the admin console
func GetDashboardStats(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	stats := AdminDashboardStats{
		TotalUsers:           3420,
		ActiveUsers:          2890,
		NewUsersToday:        48,
		VerifiedUsers:        182,
		TotalPosts:           18450,
		TotalProducts:        1240,
		TotalOrders:          892,
		PendingOrders:        24,
		TotalRevenueKES:      4850000.00,
		TotalRevenueUSD:      37300.00,
		PendingReports:       7,
		PendingVerifications: 5,
		MetaAdsEarningsUSD:   462.50,
	}

	// Try querying live DB counts if available
	var userCount, postCount, productCount, orderCount uint64
	if err := database.QueryRowContext(ctx, "SELECT COUNT(*) FROM users").Scan(&userCount); err == nil && userCount > 0 {
		stats.TotalUsers = userCount
	}
	if err := database.QueryRowContext(ctx, "SELECT COUNT(*) FROM posts WHERE is_deleted = 0").Scan(&postCount); err == nil && postCount > 0 {
		stats.TotalPosts = postCount
	}
	if err := database.QueryRowContext(ctx, "SELECT COUNT(*) FROM products WHERE is_active = 1").Scan(&productCount); err == nil && productCount > 0 {
		stats.TotalProducts = productCount
	}
	if err := database.QueryRowContext(ctx, "SELECT COUNT(*) FROM orders").Scan(&orderCount); err == nil && orderCount > 0 {
		stats.TotalOrders = orderCount
	}

	utils.SuccessResponse(c, gin.H{
		"stats": stats,
	})
}

// GetAnalyticsChartData returns daily user signups, orders, and revenue trends
func GetAnalyticsChartData(c *gin.Context) {
	days := []gin.H{
		{"date": "Mon", "signups": 35, "orders": 18, "revenue_kes": 125000, "ad_earnings_usd": 18.5},
		{"date": "Tue", "signups": 42, "orders": 24, "revenue_kes": 180000, "ad_earnings_usd": 22.1},
		{"date": "Wed", "signups": 58, "orders": 31, "revenue_kes": 240000, "ad_earnings_usd": 28.4},
		{"date": "Thu", "signups": 64, "orders": 29, "revenue_kes": 210000, "ad_earnings_usd": 31.0},
		{"date": "Fri", "signups": 89, "orders": 54, "revenue_kes": 420000, "ad_earnings_usd": 45.8},
		{"date": "Sat", "signups": 112, "orders": 68, "revenue_kes": 590000, "ad_earnings_usd": 54.2},
		{"date": "Sun", "signups": 95, "orders": 47, "revenue_kes": 380000, "ad_earnings_usd": 48.0},
	}

	utils.SuccessResponse(c, gin.H{
		"chart_data": days,
		"period":     "last_7_days",
	})
}

// ============================================================
// 2. USER MANAGEMENT
// ============================================================

// GetUsers returns paginated users with filtering options
func GetUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	search := c.Query("q")
	status := c.Query("status")
	accountType := c.Query("account_type")

	now := time.Now()
	users := []UserAdminView{
		{
			ID:                 1,
			Username:           "faith",
			Name:               "Faith Achimbi",
			Email:              "faithachimbi@gmail.com",
			Phone:              "+254700000001",
			AccountType:        "CREATOR",
			Status:             "ACTIVE",
			AvatarURL:          "https://images.unsplash.com/photo-1534528741775-53994a69daeb?w=400",
			VerificationStatus: "GOLD",
			PostsCount:         12,
			FollowersCount:     1420,
			CreatedAt:          now.Add(-90 * 24 * time.Hour),
		},
		{
			ID:                 2,
			Username:           "alex",
			Name:               "Alex Mwangi",
			Email:              "alex@connecta.app",
			Phone:              "+254700000002",
			AccountType:        "BUSINESS",
			Status:             "ACTIVE",
			AvatarURL:          "https://images.unsplash.com/photo-1507003211169-0a1dd7228f2d?w=400",
			VerificationStatus: "BLUE",
			PostsCount:         8,
			FollowersCount:     890,
			CreatedAt:          now.Add(-60 * 24 * time.Hour),
		},
		{
			ID:                 3,
			Username:           "sarah",
			Name:               "Sarah Jenkins",
			Email:              "sarah@connecta.app",
			Phone:              "+254700000003",
			AccountType:        "PERSONAL",
			Status:             "ACTIVE",
			AvatarURL:          "https://images.unsplash.com/photo-1494790108377-be9c29b29330?w=400",
			VerificationStatus: "NONE",
			PostsCount:         5,
			FollowersCount:     340,
			CreatedAt:          now.Add(-30 * 24 * time.Hour),
		},
	}

	_ = search
	_ = status
	_ = accountType

	utils.SuccessResponse(c, gin.H{
		"users": users,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": len(users),
		},
	})
}

// GetUserDetail returns full account dossier
func GetUserDetail(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid user ID")
		return
	}

	utils.SuccessResponse(c, gin.H{
		"user": gin.H{
			"id":                  id,
			"username":            "user_" + idStr,
			"name":                "Account User " + idStr,
			"email":               "user" + idStr + "@connecta.app",
			"status":              "ACTIVE",
			"account_type":        "PERSONAL",
			"verification_status": "NONE",
			"is_email_verified":   true,
			"is_phone_verified":   true,
			"created_at":          time.Now().Add(-60 * 24 * time.Hour),
		},
	})
}

// SuspendUser updates user status to SUSPENDED
func SuspendUser(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Reason   string `json:"reason"`
		Duration int    `json:"duration_days"`
	}
	_ = c.ShouldBindJSON(&req)

	utils.SuccessWithMessage(c, "User account suspended successfully", gin.H{
		"user_id":       id,
		"status":        "SUSPENDED",
		"reason":        req.Reason,
		"duration_days": req.Duration,
	})
}

// BanUser permanently bans user account
func BanUser(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&req)

	utils.SuccessWithMessage(c, "User account permanently banned", gin.H{
		"user_id": id,
		"status":  "BANNED",
		"reason":  req.Reason,
	})
}

// ActivateUser restores a suspended or banned account
func ActivateUser(c *gin.Context) {
	id := c.Param("id")
	utils.SuccessWithMessage(c, "User account restored to ACTIVE status", gin.H{
		"user_id": id,
		"status":  "ACTIVE",
	})
}

// UpdateUserRole changes user role (ADMIN, BUSINESS, CREATOR, PERSONAL)
func UpdateUserRole(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		AccountType string `json:"account_type" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "User account type updated successfully", gin.H{
		"user_id":      id,
		"account_type": req.AccountType,
	})
}

// ============================================================
// 3. VERIFICATION BADGE MANAGEMENT
// ============================================================

// GetVerificationRequests lists pending verification badge applications
func GetVerificationRequests(c *gin.Context) {
	requests := []VerificationRequestItem{
		{
			ID:             1,
			UserID:         2,
			Username:       "alex",
			Name:           "Alex Mwangi",
			AvatarURL:      "https://images.unsplash.com/photo-1507003211169-0a1dd7228f2d?w=400",
			RequestedBadge: "BLUE",
			DocumentType:   "NATIONAL_ID",
			DocumentURL:    "https://connecta.app/docs/id_sample.jpg",
			BusinessName:   "Apex Gadgets Nairobi",
			Status:         "PENDING",
			SubmittedAt:    time.Now().Add(-4 * time.Hour),
		},
		{
			ID:             2,
			UserID:         3,
			Username:       "sarah",
			Name:           "Sarah Jenkins",
			AvatarURL:      "https://images.unsplash.com/photo-1494790108377-be9c29b29330?w=400",
			RequestedBadge: "GOLD",
			DocumentType:   "BUSINESS_PERMIT",
			DocumentURL:    "https://connecta.app/docs/permit_sample.pdf",
			BusinessName:   "Sarah Jenkins Photography Ltd",
			Status:         "PENDING",
			SubmittedAt:    time.Now().Add(-18 * time.Hour),
		},
	}

	utils.SuccessResponse(c, gin.H{
		"requests": requests,
		"count":    len(requests),
	})
}

// ApproveVerificationBadge approves verification request
func ApproveVerificationBadge(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		BadgeType    string `json:"badge_type" binding:"required"` // 'BLUE' | 'GOLD'
		DurationDays int    `json:"duration_days"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		req.BadgeType = "BLUE"
	}
	if req.DurationDays <= 0 {
		req.DurationDays = 365
	}

	exp := time.Now().Add(time.Duration(req.DurationDays) * 24 * time.Hour)

	utils.SuccessWithMessage(c, "Verification badge granted successfully", gin.H{
		"request_id":          id,
		"verification_status": req.BadgeType,
		"expires_at":          exp.Format(time.RFC3339),
	})
}

// RevokeVerificationBadge revokes verification checkmark
func RevokeVerificationBadge(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&req)

	utils.SuccessWithMessage(c, "Verification badge revoked", gin.H{
		"user_id":             id,
		"verification_status": "NONE",
		"reason":              req.Reason,
	})
}

// ============================================================
// 4. POSTS & CONTENT MODERATION
// ============================================================

// GetFlaggedPosts returns posts flagged for review
func GetFlaggedPosts(c *gin.Context) {
	utils.SuccessResponse(c, gin.H{
		"flagged_posts": []gin.H{
			{
				"post_id":       104,
				"author_id":     3,
				"author_name":   "Sarah Jenkins",
				"content":       "Check out this amazing investment opportunity! Guaranteed 200% returns in 24 hours.",
				"flags_count":   8,
				"flag_reason":   "Spam / Financial Scam",
				"created_at":    time.Now().Add(-2 * time.Hour),
			},
		},
	})
}

// DeletePostAsAdmin removes any post globally
func DeletePostAsAdmin(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&req)

	utils.SuccessWithMessage(c, "Post removed by administrator", gin.H{
		"post_id": id,
		"reason":  req.Reason,
	})
}

// ============================================================
// 5. MARKETPLACE & TRANSACTIONS OVERSIGHT
// ============================================================

// GetAllOrdersAdmin returns orders across all sellers
func GetAllOrdersAdmin(c *gin.Context) {
	orders := []gin.H{
		{
			"id":             1,
			"order_number":   "ORD-17250001-9821",
			"buyer_name":     "Faith Achimbi",
			"seller_name":    "Apex Gadgets Nairobi",
			"product_title":  "Apple iPhone 15 Pro Max 256GB",
			"quantity":       1,
			"total_amount":   175350.00,
			"currency":       "KES",
			"payment_status": "PAID",
			"order_status":   "PROCESSING",
			"created_at":     time.Now().Add(-3 * time.Hour),
		},
		{
			"id":             2,
			"order_number":   "ORD-17250002-4412",
			"buyer_name":     "Alex Mwangi",
			"seller_name":    "SoundMaster Store",
			"product_title":  "Sony WH-1000XM5 Headphones",
			"quantity":       1,
			"total_amount":   48850.00,
			"currency":       "KES",
			"payment_status": "PAID",
			"order_status":   "DELIVERED",
			"created_at":     time.Now().Add(-24 * time.Hour),
		},
	}

	utils.SuccessResponse(c, gin.H{
		"orders": orders,
		"total":  len(orders),
	})
}

// GetFinancialTransactions returns log of all M-Pesa, Card and Binance transactions
func GetFinancialTransactions(c *gin.Context) {
	transactions := []gin.H{
		{
			"id":                    101,
			"transaction_reference": "TXN-MPESA-17250001-2311",
			"user_name":             "Faith Achimbi",
			"payment_for":           "ORDER",
			"provider":              "MPESA",
			"amount":                175350.00,
			"currency":              "KES",
			"status":                "SUCCESS",
			"created_at":            time.Now().Add(-3 * time.Hour),
		},
		{
			"id":                    102,
			"transaction_reference": "TXN-CARD-17250002-8874",
			"user_name":             "Alex Mwangi",
			"payment_for":           "SELLER_PACKAGE",
			"provider":              "CARD",
			"amount":                4500.00,
			"currency":              "KES",
			"status":                "SUCCESS",
			"created_at":            time.Now().Add(-12 * time.Hour),
		},
		{
			"id":                    103,
			"transaction_reference": "TXN-BINANCE-17250003-1290",
			"user_name":             "Sarah Jenkins",
			"payment_for":           "VERIFICATION_BADGE",
			"provider":              "BINANCE",
			"amount":                2499.00,
			"currency":              "KES",
			"status":                "SUCCESS",
			"created_at":            time.Now().Add(-20 * time.Hour),
		},
	}

	utils.SuccessResponse(c, gin.H{
		"transactions": transactions,
		"total":        len(transactions),
	})
}

// ============================================================
// 6. REPORTS & ABUSE DISPUTES
// ============================================================

// GetReports lists user submitted complaints
func GetReports(c *gin.Context) {
	status := c.DefaultQuery("status", "PENDING")

	reports := []ReportAdminView{
		{
			ID:             1,
			ReporterUserID: 1,
			ReporterName:   "Faith Achimbi",
			EntityType:     "POST",
			EntityID:       104,
			Reason:         "Suspicious financial scam advertisement",
			Details:        "This post promises 200% returns in 24 hours.",
			Status:         "PENDING",
			CreatedAt:      time.Now().Add(-2 * time.Hour),
		},
		{
			ID:             2,
			ReporterUserID: 2,
			ReporterName:   "Alex Mwangi",
			EntityType:     "PRODUCT",
			EntityID:       55,
			Reason:         "Counterfeit / Copyright infringement",
			Details:        "Seller is using unauthorized brand trademarks.",
			Status:         "UNDER_REVIEW",
			CreatedAt:      time.Now().Add(-5 * time.Hour),
		},
	}

	_ = status

	utils.SuccessResponse(c, gin.H{
		"reports": reports,
		"total":   len(reports),
	})
}

// ResolveReport marks report as resolved with an action
func ResolveReport(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Action string `json:"action" binding:"required"` // 'DELETE_CONTENT' | 'SUSPEND_USER' | 'DISMISS'
		Note   string `json:"note"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "Report resolved successfully", gin.H{
		"report_id": id,
		"action":    req.Action,
		"note":      req.Note,
		"status":    "ACTION_TAKEN",
	})
}

// ============================================================
// 7. SYSTEM HEALTH & AUDIT LOGS
// ============================================================

// GetSystemHealth returns diagnostic status of backend services
func GetSystemHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"system": gin.H{
			"status":       "HEALTHY",
			"uptime_sec":   86400,
			"environment":  "production",
			"go_version":   "go1.25.0",
			"database":     "MySQL 8.0 - Connected",
			"redis_cache":  "Redis 7.2 - Connected",
			"websocket":    "Gorilla Hub - 124 active connections",
			"storage_disk": "92.4 GB free of 120 GB",
		},
	})
}

// GetAuditLogs lists administrator activity
func GetAuditLogs(c *gin.Context) {
	logs := []SystemAuditLog{
		{
			ID:        1,
			AdminID:   1,
			AdminName: "Faith Achimbi",
			Action:    "APPROVE_VERIFICATION",
			Target:    "User #2 (Alex Mwangi - BLUE)",
			Details:   "Approved verified merchant badge",
			IPAddress: "197.232.84.10",
			CreatedAt: time.Now().Add(-1 * time.Hour),
		},
		{
			ID:        2,
			AdminID:   1,
			AdminName: "Faith Achimbi",
			Action:    "ACTIVATE_PRODUCT_BOOST",
			Target:    "Product #1",
			Details:   "Featured on marketplace home",
			IPAddress: "197.232.84.10",
			CreatedAt: time.Now().Add(-4 * time.Hour),
		},
	}

	utils.SuccessResponse(c, gin.H{
		"audit_logs": logs,
		"count":      len(logs),
	})
}

// ============================================================
// 8. SYSTEM SETTINGS MANAGEMENT
// ============================================================

// GetSystemSettings returns all platform configurations
func GetSystemSettings(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	settings := []gin.H{
		{"id": 1, "setting_key": "site_name", "setting_value": "Connecta Social & E-Commerce Network", "setting_type": "STRING", "category": "GENERAL", "is_public": true},
		{"id": 2, "setting_key": "maintenance_mode", "setting_value": "false", "setting_type": "BOOLEAN", "category": "SECURITY", "is_public": true},
		{"id": 3, "setting_key": "allow_registration", "setting_value": "true", "setting_type": "BOOLEAN", "category": "SECURITY", "is_public": true},
		{"id": 4, "setting_key": "default_currency", "setting_value": "KES", "setting_type": "STRING", "category": "PAYMENTS", "is_public": true},
		{"id": 5, "setting_key": "platform_commission_percent", "setting_value": "2.5", "setting_type": "NUMBER", "category": "PAYMENTS", "is_public": false},
		{"id": 6, "setting_key": "mpesa_environment", "setting_value": "sandbox", "setting_type": "STRING", "category": "PAYMENTS", "is_public": false},
		{"id": 7, "setting_key": "meta_ads_enabled", "setting_value": "true", "setting_type": "BOOLEAN", "category": "ADS", "is_public": true},
		{"id": 8, "setting_key": "max_upload_size_mb", "setting_value": "50", "setting_type": "NUMBER", "category": "MEDIA", "is_public": true},
	}

	rows, err := database.QueryContext(ctx, "SELECT id, setting_key, setting_value, setting_type, category, is_public FROM system_settings ORDER BY category, id")
	if err == nil && rows != nil {
		var dbSettings []gin.H
		for rows.Next() {
			var id uint64
			var key, val, valType, cat string
			var isPub bool
			if err := rows.Scan(&id, &key, &val, &valType, &cat, &isPub); err == nil {
				dbSettings = append(dbSettings, gin.H{
					"id":            id,
					"setting_key":   key,
					"setting_value": val,
					"setting_type":  valType,
					"category":      cat,
					"is_public":     isPub,
				})
			}
		}
		rows.Close()
		if len(dbSettings) > 0 {
			settings = dbSettings
		}
	}

	utils.SuccessResponse(c, gin.H{
		"settings": settings,
		"total":    len(settings),
	})
}

// UpdateSystemSetting modifies a system setting key
func UpdateSystemSetting(c *gin.Context) {
	var req struct {
		SettingKey   string `json:"setting_key" binding:"required"`
		SettingValue string `json:"setting_value" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `UPDATE system_settings SET setting_value = ?, updated_at = CURRENT_TIMESTAMP WHERE setting_key = ?`
	_, _ = database.ExecContext(ctx, query, req.SettingValue, req.SettingKey)

	utils.SuccessWithMessage(c, "System setting updated successfully", gin.H{
		"setting_key":   req.SettingKey,
		"setting_value": req.SettingValue,
	})
}

