package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"connecta-backend/database"
	"connecta-backend/utils"
)

// ============================================================
// JWT AUTHENTICATION MIDDLEWARE
// ============================================================

func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "Authorization header required",
			})
			c.Abort()
			return
		}

		// Check Bearer format
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "Invalid authorization format. Use Bearer token",
			})
			c.Abort()
			return
		}

		token := parts[1]

		// Check if token is blacklisted
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		blacklistKey := "blacklist:" + token
		exists, err := database.CacheExists(ctx, blacklistKey)
		if err == nil && exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "Token has been revoked",
			})
			c.Abort()
			return
		}

		// Validate token
		claims, err := utils.ValidateToken(token)
		if err != nil {
			if err == utils.ErrExpiredToken {
				c.JSON(http.StatusUnauthorized, gin.H{
					"success": false,
					"error":   "Token has expired",
					"code":    "token_expired",
				})
			} else {
				c.JSON(http.StatusUnauthorized, gin.H{
					"success": false,
					"error":   "Invalid token",
				})
			}
			c.Abort()
			return
		}

		// Set user info in context
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("email", claims.Email)
		c.Set("token", token)

		// Get user account type from database
		var accountType string
		query := "SELECT account_type FROM users WHERE id = ? AND status = 'ACTIVE'"
		err = database.QueryRowContext(ctx, query, claims.UserID).Scan(&accountType)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "User not found or inactive",
			})
			c.Abort()
			return
		}

		c.Set("account_type", accountType)

		c.Next()
	}
}

// ============================================================
// OPTIONAL AUTHENTICATION (Allow both authenticated and guest)
// ============================================================

func OptionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Next()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.Next()
			return
		}

		token := parts[1]

		// Check blacklist
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		blacklistKey := "blacklist:" + token
		exists, err := database.CacheExists(ctx, blacklistKey)
		if err == nil && exists {
			c.Next()
			return
		}

		// Validate token
		claims, err := utils.ValidateToken(token)
		if err != nil {
			c.Next()
			return
		}

		// Set user info in context
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("email", claims.Email)
		c.Set("token", token)

		// Get user account type
		var accountType string
		query := "SELECT account_type FROM users WHERE id = ? AND status = 'ACTIVE'"
		err = database.QueryRowContext(ctx, query, claims.UserID).Scan(&accountType)
		if err == nil {
			c.Set("account_type", accountType)
		}

		c.Next()
	}
}

// ============================================================
// ADMIN AUTHENTICATION MIDDLEWARE
// ============================================================

func AdminAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// First run standard auth
		Auth()(c)

		// Check if auth was aborted
		if c.IsAborted() {
			return
		}

		// Check if user is admin
		accountType, exists := c.Get("account_type")
		if !exists || accountType != "ADMIN" {
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"error":   "Admin access required",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// ============================================================
// SELLER AUTHENTICATION MIDDLEWARE
// ============================================================

func SellerAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// First run standard auth
		Auth()(c)

		// Check if auth was aborted
		if c.IsAborted() {
			return
		}

		// Check if user is seller or admin
		accountType, exists := c.Get("account_type")
		if !exists || (accountType != "SELLER" && accountType != "BUSINESS" && accountType != "ADMIN") {
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"error":   "Seller or admin access required",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// ============================================================
// PERMISSION CHECK HELPERS
// ============================================================

// GetUserIDFromContext returns the user ID from context
func GetUserIDFromContext(c *gin.Context) (uint64, bool) {
	userID, exists := c.Get("user_id")
	if !exists {
		return 0, false
	}
	return userID.(uint64), true
}

// GetUsernameFromContext returns the username from context
func GetUsernameFromContext(c *gin.Context) (string, bool) {
	username, exists := c.Get("username")
	if !exists {
		return "", false
	}
	return username.(string), true
}

// GetEmailFromContext returns the email from context
func GetEmailFromContext(c *gin.Context) (string, bool) {
	email, exists := c.Get("email")
	if !exists {
		return "", false
	}
	return email.(string), true
}

// GetAccountTypeFromContext returns the account type from context
func GetAccountTypeFromContext(c *gin.Context) (string, bool) {
	accountType, exists := c.Get("account_type")
	if !exists {
		return "", false
	}
	return accountType.(string), true
}

// IsAdmin checks if current user is admin
func IsAdmin(c *gin.Context) bool {
	accountType, exists := c.Get("account_type")
	if !exists {
		return false
	}
	return accountType == "ADMIN"
}

// IsSeller checks if current user is seller
func IsSeller(c *gin.Context) bool {
	accountType, exists := c.Get("account_type")
	if !exists {
		return false
	}
	return accountType == "SELLER" || accountType == "BUSINESS"
}

// IsUserOwner checks if current user owns the resource
func IsUserOwner(c *gin.Context, resourceUserID uint64) bool {
	userID, exists := c.Get("user_id")
	if !exists {
		return false
	}
	return userID.(uint64) == resourceUserID
}

// ============================================================
// AUTHENTICATION REQUIRED HELPERS
// ============================================================

// RequireAuth is a helper to check if user is authenticated
func RequireAuth(c *gin.Context) (uint64, bool) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "Authentication required",
		})
		c.Abort()
		return 0, false
	}
	return userID.(uint64), true
}

// RequireAdmin is a helper to check if user is admin
func RequireAdmin(c *gin.Context) bool {
	if !IsAdmin(c) {
		c.JSON(http.StatusForbidden, gin.H{
			"success": false,
			"error":   "Admin access required",
		})
		c.Abort()
		return false
	}
	return true
}

// RequireSeller is a helper to check if user is seller
func RequireSeller(c *gin.Context) bool {
	if !IsSeller(c) && !IsAdmin(c) {
		c.JSON(http.StatusForbidden, gin.H{
			"success": false,
			"error":   "Seller access required",
		})
		c.Abort()
		return false
	}
	return true
}

// RequireOwner is a helper to check if user owns the resource
func RequireOwner(c *gin.Context, resourceUserID uint64) bool {
	if !IsUserOwner(c, resourceUserID) && !IsAdmin(c) {
		c.JSON(http.StatusForbidden, gin.H{
			"success": false,
			"error":   "You don't have permission to access this resource",
		})
		c.Abort()
		return false
	}
	return true
}
