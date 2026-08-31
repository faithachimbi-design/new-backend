package handler

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"connecta-backend/database"
	"connecta-backend/models"
	"connecta-backend/utils"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// ============================================================
// REGISTER HANDLER
// ============================================================

func Register(c *gin.Context) {
	var req models.RegisterRequest

	// Validate request body
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Check if user already exists
	var exists bool

	query := `
		SELECT EXISTS(
			SELECT 1
			FROM users
			WHERE email = ? OR username = ?
		)
	`

	err := database.QueryRowContext(
		ctx,
		query,
		req.Email,
		req.Username,
	).Scan(&exists)

	if err != nil {
		utils.InternalServerError(c, "Failed to check user existence")
		return
	}

	if exists {
		utils.BadRequest(
			c,
			"User with this email or username already exists",
		)
		return
	}

	// ========================================================
	// HASH PASSWORD
	// ========================================================

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		utils.InternalServerError(c, "Failed to hash password")
		return
	}

	// ========================================================
	// INSERT USER
	// ========================================================

	insertQuery := `
		INSERT INTO users (
			username,
			name,
			email,
			phone,
			password_hash,
			account_type,
			status,
			created_at,
			updated_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	now := time.Now()

	result, err := database.ExecContext(
		ctx,
		insertQuery,
		req.Username,
		req.Name,
		req.Email,
		req.Phone,
		string(hashedPassword),
		"REGULAR",
		"ACTIVE",
		now,
		now,
	)

	if err != nil {
		utils.InternalServerError(c, "Failed to create user")
		return
	}

	userID, err := result.LastInsertId()

	if err != nil {
		utils.InternalServerError(c, "Failed to get created user ID")
		return
	}

	// ========================================================
	// CREATE USER PROFILE
	// ========================================================

	profileQuery := `
		INSERT INTO user_profiles (
			user_id,
			created_at,
			updated_at
		)
		VALUES (?, ?, ?)
	`

	_, err = database.ExecContext(
		ctx,
		profileQuery,
		userID,
		now,
		now,
	)

	if err != nil {
		// Do not fail registration.
		// Profile can be created later.
	}

	// ========================================================
	// CREATE USER PRIVACY SETTINGS
	// ========================================================

	privacyQuery := `
		INSERT INTO user_privacy (
			user_id
		)
		VALUES (?)
	`

	_, err = database.ExecContext(
		ctx,
		privacyQuery,
		userID,
	)

	if err != nil {
		// Do not fail registration.
	}

	// ========================================================
	// GENERATE TOKENS
	// ========================================================

	accessToken, refreshToken, err := utils.GenerateTokenPair(
		uint64(userID),
		req.Username,
		req.Email,
	)

	if err != nil {
		utils.InternalServerError(c, "Failed to generate tokens")
		return
	}

	// ========================================================
	// STORE REFRESH TOKEN IN REDIS
	// ========================================================

	refreshKey := "refresh_token:" + refreshToken

	err = database.CacheSet(
		ctx,
		refreshKey,
		userID,
		7*24*time.Hour,
	)

	if err != nil {
		// Continue even if Redis fails.
	}

	// ========================================================
	// RESPONSE
	// ========================================================

	utils.SuccessResponse(c, gin.H{
		"user": gin.H{
			"id":       userID,
			"username": req.Username,
			"name":     req.Name,
			"email":    req.Email,
		},
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"token_type":    "Bearer",
		"expires_in":    86400,
	})
}

// ============================================================
// LOGIN HANDLER
// ============================================================

func Login(c *gin.Context) {
	var req models.LoginRequest

	// Validate request body
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	// ========================================================
	// GET USER BY EMAIL
	// ========================================================

	var user models.User

	query := `
		SELECT
			id,
			username,
			name,
			email,
			phone,
			password_hash,
			account_type,
			status,
			avatar_url,
			cover_url,
			is_email_verified,
			is_phone_verified,
			verification_status,
			last_seen_at,
			posts_count,
			followers_count,
			following_count,
			friends_count,
			created_at,
			updated_at
		FROM users
		WHERE email = ?
		AND status != 'BANNED'
	`

	err := database.QueryRowContext(
		ctx,
		query,
		req.Email,
	).Scan(
		&user.ID,
		&user.Username,
		&user.Name,
		&user.Email,
		&user.Phone,
		&user.PasswordHash,
		&user.AccountType,
		&user.Status,
		&user.AvatarURL,
		&user.CoverURL,
		&user.IsEmailVerified,
		&user.IsPhoneVerified,
		&user.VerificationStatus,
		&user.LastSeenAt,
		&user.PostsCount,
		&user.FollowersCount,
		&user.FollowingCount,
		&user.FriendsCount,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			utils.Unauthorized(
				c,
				"Invalid email or password",
			)
			return
		}

		utils.InternalServerError(
			c,
			"Failed to get user",
		)
		return
	}

	// ========================================================
	// CHECK ACCOUNT STATUS
	// ========================================================

	if user.Status == "DEACTIVATED" {
		utils.Unauthorized(
			c,
			"Account deactivated. Please contact support.",
		)
		return
	}

	// ========================================================
	// VERIFY PASSWORD
	// ========================================================

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(req.Password),
	)

	if err != nil {
		utils.Unauthorized(
			c,
			"Invalid email or password",
		)
		return
	}

	// ========================================================
	// UPDATE LAST SEEN
	// ========================================================

	updateQuery := `
		UPDATE users
		SET last_seen_at = ?
		WHERE id = ?
	`

	_, err = database.ExecContext(
		ctx,
		updateQuery,
		time.Now(),
		user.ID,
	)

	if err != nil {
		// Do not fail login.
	}

	// ========================================================
	// GENERATE TOKENS
	// ========================================================

	accessToken, refreshToken, err := utils.GenerateTokenPair(
		user.ID,
		user.Username,
		user.Email,
	)

	if err != nil {
		utils.InternalServerError(
			c,
			"Failed to generate tokens",
		)
		return
	}

	// ========================================================
	// STORE REFRESH TOKEN
	// ========================================================

	refreshKey := "refresh_token:" + refreshToken

	err = database.CacheSet(
		ctx,
		refreshKey,
		user.ID,
		7*24*time.Hour,
	)

	if err != nil {
		// Continue even if Redis fails.
	}

	// ========================================================
	// RESPONSE
	// ========================================================

	utils.SuccessResponse(c, gin.H{
		"user": gin.H{
			"id":                  user.ID,
			"username":            user.Username,
			"name":                user.Name,
			"email":               user.Email,
			"phone":               user.Phone,
			"account_type":        user.AccountType,
			"status":              user.Status,
			"avatar_url":          user.AvatarURL,
			"cover_url":           user.CoverURL,
			"is_email_verified":   user.IsEmailVerified,
			"is_phone_verified":   user.IsPhoneVerified,
			"verification_status": user.VerificationStatus,
			"last_seen_at":        user.LastSeenAt,
			"posts_count":         user.PostsCount,
			"followers_count":     user.FollowersCount,
			"following_count":     user.FollowingCount,
			"friends_count":       user.FriendsCount,
			"created_at":          user.CreatedAt,
			"updated_at":          user.UpdatedAt,
		},
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"token_type":    "Bearer",
		"expires_in":    86400,
	})
}

// ============================================================
// REFRESH TOKEN HANDLER
// ============================================================

func RefreshToken(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(
			c,
			"Refresh token required",
		)
		return
	}

	// ========================================================
	// VALIDATE REFRESH TOKEN
	// ========================================================

	claims, err := utils.ValidateToken(req.RefreshToken)

	if err != nil {
		utils.Unauthorized(
			c,
			"Invalid refresh token",
		)
		return
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	// ========================================================
	// CHECK REFRESH TOKEN IN REDIS
	// ========================================================

	refreshKey := "refresh_token:" + req.RefreshToken

	exists, err := database.CacheExists(
		ctx,
		refreshKey,
	)

	if err != nil || !exists {
		utils.Unauthorized(
			c,
			"Invalid refresh token",
		)
		return
	}

	// ========================================================
	// GENERATE NEW ACCESS TOKEN
	// ========================================================

	accessToken, err := utils.GenerateAccessToken(
		claims.UserID,
		claims.Username,
		claims.Email,
	)

	if err != nil {
		utils.InternalServerError(
			c,
			"Failed to generate access token",
		)
		return
	}

	utils.SuccessResponse(c, gin.H{
		"access_token": accessToken,
		"token_type":   "Bearer",
		"expires_in":   86400,
	})
}

// ============================================================
// LOGOUT HANDLER
// ============================================================

func Logout(c *gin.Context) {
	// ========================================================
	// GET TOKEN FROM HEADER
	// ========================================================

	authHeader := c.GetHeader("Authorization")

	if authHeader == "" {
		utils.BadRequest(
			c,
			"Authorization header required",
		)
		return
	}

	parts := strings.SplitN(authHeader, " ", 2)

	if len(parts) != 2 || parts[0] != "Bearer" {
		utils.BadRequest(
			c,
			"Invalid authorization format",
		)
		return
	}

	token := parts[1]

	// ========================================================
	// GET USER ID FROM CONTEXT
	// ========================================================

	userID, exists := c.Get("user_id")

	if !exists {
		utils.Unauthorized(
			c,
			"Unauthorized",
		)
		return
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	// ========================================================
	// DELETE REFRESH TOKEN FROM REDIS
	// ========================================================

	refreshKey := "refresh_token:" + token

	err := database.CacheDelete(
		ctx,
		refreshKey,
	)

	if err != nil {
		// Continue logout even if Redis fails.
	}

	// ========================================================
	// BLACKLIST ACCESS TOKEN
	// ========================================================

	blacklistKey := "blacklist:" + token

	err = database.CacheSet(
		ctx,
		blacklistKey,
		"true",
		24*time.Hour,
	)

	if err != nil {
		// Continue logout even if Redis fails.
	}

	// ========================================================
	// UPDATE LAST SEEN
	// ========================================================

	updateQuery := `
		UPDATE users
		SET last_seen_at = ?
		WHERE id = ?
	`

	_, err = database.ExecContext(
		ctx,
		updateQuery,
		time.Now(),
		userID,
	)

	if err != nil {
		// Do not fail logout.
	}

	// ========================================================
	// RESPONSE
	// ========================================================

	utils.SuccessWithMessage(
		c,
		"Logged out successfully",
		nil,
	)
}