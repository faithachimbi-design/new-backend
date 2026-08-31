package admin

import (
	"connecta-backend/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterAdminRoutes mounts all administrative endpoints onto the provided router group
func RegisterAdminRoutes(rg *gin.RouterGroup) {
	admin := rg.Group("/admin")
	admin.Use(middleware.AdminAuth())
	{
		// 1. Dashboard & Analytics
		admin.GET("/dashboard", GetDashboardStats)
		admin.GET("/stats", GetDashboardStats)
		admin.GET("/analytics/charts", GetAnalyticsChartData)

		// 2. User Management
		admin.GET("/users", GetUsers)
		admin.GET("/users/:id", GetUserDetail)
		admin.PUT("/users/:id/suspend", SuspendUser)
		admin.PUT("/users/:id/ban", BanUser)
		admin.PUT("/users/:id/activate", ActivateUser)
		admin.PUT("/users/:id/role", UpdateUserRole)

		// 3. Verification Badges
		admin.GET("/verifications", GetVerificationRequests)
		admin.POST("/verifications/:id/approve", ApproveVerificationBadge)
		admin.POST("/verifications/:id/revoke", RevokeVerificationBadge)

		// 4. Content Moderation
		admin.GET("/moderation/flagged", GetFlaggedPosts)
		admin.DELETE("/posts/:id", DeletePostAsAdmin)

		// 5. Marketplace & Orders Oversight
		admin.GET("/orders", GetAllOrdersAdmin)
		admin.GET("/transactions", GetFinancialTransactions)

		// 6. Reports & Abuse
		admin.GET("/reports", GetReports)
		admin.PUT("/reports/:id/resolve", ResolveReport)

		// 7. System Diagnostics & Audit Logs
		admin.GET("/health", GetSystemHealth)
		admin.GET("/audit-logs", GetAuditLogs)

		// 8. Platform System Settings
		admin.GET("/settings", GetSystemSettings)
		admin.PUT("/settings", UpdateSystemSetting)
	}
}
