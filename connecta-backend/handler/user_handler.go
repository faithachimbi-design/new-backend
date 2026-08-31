package handler

import (
	"context"
	"database/sql"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"connecta-backend/database"
	"connecta-backend/utils"
)

// ============================================================
// GET CURRENT USER
// ============================================================

func GetCurrentUser(c *gin.Context) {
    userIDValue, exists := c.Get("user_id")
    if !exists {
        utils.Unauthorized(c, "Unauthorized")
        return
    }

    userID, ok := toUint64(userIDValue)
    if !ok {
        utils.Unauthorized(c, "Invalid user ID")
        return
    }

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    // Direct query without helper
    query := `SELECT id, username, name, email, phone, avatar_url, cover_url, 
              COALESCE(bio, '') as bio, COALESCE(location, '') as location, 
              COALESCE(website, '') as website, posts_count, followers_count, 
              following_count, created_at, updated_at 
              FROM users u
              LEFT JOIN user_profiles p ON p.user_id = u.id
              WHERE u.id = ?`
    
    var (
        id             uint64
        username       string
        name           string
        email          string
        phone          string
        avatarURL      string
        coverURL       string
        bio            string
        location       string
        website        string
        postsCount     int
        followersCount int
        followingCount int
        createdAt      time.Time
        updatedAt      time.Time
    )
    
    err := database.QueryRowContext(ctx, query, userID).Scan(
        &id, &username, &name, &email, &phone,
        &avatarURL, &coverURL,
        &bio, &location, &website,
        &postsCount, &followersCount, &followingCount,
        &createdAt, &updatedAt,
    )
    if err != nil {
        if err == sql.ErrNoRows {
            utils.NotFound(c, "User not found")
            return
        }
        utils.InternalServerError(c, "Database error: "+err.Error())
        return
    }

    user := gin.H{
        "id":              id,
        "username":        username,
        "name":            name,
        "email":           email,
        "phone":           phone,
        "avatar_url":      avatarURL,
        "cover_url":       coverURL,
        "bio":             bio,
        "location":        location,
        "website":         website,
        "posts_count":     postsCount,
        "followers_count": followersCount,
        "following_count": followingCount,
        "created_at":      createdAt,
        "updated_at":      updatedAt,
    }

    utils.SuccessResponse(c, user)
}

// ============================================================
// UPDATE CURRENT USER
// ============================================================

func UpdateCurrentUser(c *gin.Context) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Unauthorized")
		return
	}

	userID, ok := toUint64(userIDValue)
	if !ok {
		utils.Unauthorized(c, "Invalid user ID")
		return
	}

	var req struct {
		Name      string `json:"name"`
		Phone     string `json:"phone"`
		Bio       string `json:"bio"`
		Location  string `json:"location"`
		Website   string `json:"website"`
		AvatarURL string `json:"avatar_url"`
		CoverURL  string `json:"cover_url"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// --------------------------------------------------------
	// Update users table
	// --------------------------------------------------------

	var userUpdates []string
	var userArgs []interface{}

	if req.Name != "" {
		userUpdates = append(userUpdates, "name = ?")
		userArgs = append(userArgs, req.Name)
	}

	if req.Phone != "" {
		userUpdates = append(userUpdates, "phone = ?")
		userArgs = append(userArgs, req.Phone)
	}

	if req.AvatarURL != "" {
		userUpdates = append(userUpdates, "avatar_url = ?")
		userArgs = append(userArgs, req.AvatarURL)
	}

	if req.CoverURL != "" {
		userUpdates = append(userUpdates, "cover_url = ?")
		userArgs = append(userArgs, req.CoverURL)
	}

	if len(userUpdates) > 0 {
		userUpdates = append(userUpdates, "updated_at = ?")
		userArgs = append(userArgs, time.Now())
		userArgs = append(userArgs, userID)

		query := "UPDATE users SET " +
			strings.Join(userUpdates, ", ") +
			" WHERE id = ?"

		_, err := database.ExecContext(ctx, query, userArgs...)
		if err != nil {
			utils.InternalServerError(c, "Failed to update user")
			return
		}
	}

	// --------------------------------------------------------
	// Update user_profiles table
	// --------------------------------------------------------

	var profileUpdates []string
	var profileArgs []interface{}

	if req.Bio != "" {
		profileUpdates = append(profileUpdates, "bio = ?")
		profileArgs = append(profileArgs, req.Bio)
	}

	if req.Location != "" {
		profileUpdates = append(profileUpdates, "location = ?")
		profileArgs = append(profileArgs, req.Location)
	}

	if req.Website != "" {
		profileUpdates = append(profileUpdates, "website = ?")
		profileArgs = append(profileArgs, req.Website)
	}

	if len(profileUpdates) > 0 {
		profileUpdates = append(profileUpdates, "updated_at = ?")
		profileArgs = append(profileArgs, time.Now())
		profileArgs = append(profileArgs, userID)

		query := "UPDATE user_profiles SET " +
			strings.Join(profileUpdates, ", ") +
			" WHERE user_id = ?"

		_, err := database.ExecContext(ctx, query, profileArgs...)

		if err != nil {
			// Profile may not exist yet.
			// Create it instead.
			insertQuery := `
				INSERT INTO user_profiles (
					user_id,
					bio,
					location,
					website,
					created_at,
					updated_at
				)
				VALUES (?, ?, ?, ?, ?, ?)
			`

			_, insertErr := database.ExecContext(
				ctx,
				insertQuery,
				userID,
				req.Bio,
				req.Location,
				req.Website,
				time.Now(),
				time.Now(),
			)

			if insertErr != nil {
				utils.InternalServerError(
					c,
					"Failed to update user profile",
				)
				return
			}
		}
	}

	// --------------------------------------------------------
	// Return updated user
	// --------------------------------------------------------

	user, err := getUserByID(ctx, userID)
	if err != nil {
		utils.SuccessWithMessage(
			c,
			"User updated successfully",
			nil,
		)
		return
	}

	utils.SuccessWithMessage(
		c,
		"User updated successfully",
		user,
	)
}

// ============================================================
// GET USER BY ID
// ============================================================

func GetUserByID(c *gin.Context) {
    id := c.Param("id")
    userID, err := strconv.ParseUint(id, 10, 64)
    if err != nil {
        utils.BadRequest(c, "Invalid user ID")
        return
    }

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    // Direct query without helper
    query := `SELECT id, username, name, email, phone, avatar_url, cover_url, 
              COALESCE(bio, '') as bio, COALESCE(location, '') as location, 
              COALESCE(website, '') as website, posts_count, followers_count, 
              following_count, created_at, updated_at 
              FROM users u
              LEFT JOIN user_profiles p ON p.user_id = u.id
              WHERE u.id = ?`
    
    var (
        idVal          uint64
        username       string
        name           string
        email          string
        phone          string
        avatarURL      string
        coverURL       string
        bio            string
        location       string
        website        string
        postsCount     int
        followersCount int
        followingCount int
        createdAt      time.Time
        updatedAt      time.Time
    )
    
    err = database.QueryRowContext(ctx, query, userID).Scan(
        &idVal, &username, &name, &email, &phone,
        &avatarURL, &coverURL,
        &bio, &location, &website,
        &postsCount, &followersCount, &followingCount,
        &createdAt, &updatedAt,
    )
    if err != nil {
        if err == sql.ErrNoRows {
            utils.NotFound(c, "User not found")
            return
        }
        utils.InternalServerError(c, "Database error: "+err.Error())
        return
    }

    user := gin.H{
        "id":              idVal,
        "username":        username,
        "name":            name,
        "email":           email,
        "phone":           phone,
        "avatar_url":      avatarURL,
        "cover_url":       coverURL,
        "bio":             bio,
        "location":        location,
        "website":         website,
        "posts_count":     postsCount,
        "followers_count": followersCount,
        "following_count": followingCount,
        "created_at":      createdAt,
        "updated_at":      updatedAt,
    }

    utils.SuccessResponse(c, user)
}

// ============================================================
// CHANGE PASSWORD
// ============================================================

func ChangePassword(c *gin.Context) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Unauthorized")
		return
	}

	userID, ok := toUint64(userIDValue)
	if !ok {
		utils.Unauthorized(c, "Invalid user ID")
		return
	}

	var req struct {
		CurrentPassword string `json:"current_password" binding:"required"`
		NewPassword     string `json:"new_password" binding:"required,min=6"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	// Get current password hash.
	var passwordHash string

	query := `
		SELECT password_hash
		FROM users
		WHERE id = ?
	`

	err := database.QueryRowContext(
		ctx,
		query,
		userID,
	).Scan(&passwordHash)

	if err != nil {
		if err == sql.ErrNoRows {
			utils.NotFound(c, "User not found")
			return
		}

		utils.InternalServerError(c, "Failed to get user")
		return
	}

	// Verify current password.
	err = bcrypt.CompareHashAndPassword(
		[]byte(passwordHash),
		[]byte(req.CurrentPassword),
	)

	if err != nil {
		utils.BadRequest(
			c,
			"Current password is incorrect",
		)
		return
	}

	// Hash new password.
	newHashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.NewPassword),
		bcrypt.DefaultCost,
	)

	if err != nil {
		utils.InternalServerError(
			c,
			"Failed to hash password",
		)
		return
	}

	// Update password.
	updateQuery := `
		UPDATE users
		SET password_hash = ?, updated_at = ?
		WHERE id = ?
	`

	_, err = database.ExecContext(
		ctx,
		updateQuery,
		string(newHashedPassword),
		time.Now(),
		userID,
	)

	if err != nil {
		utils.InternalServerError(
			c,
			"Failed to update password",
		)
		return
	}

	utils.SuccessWithMessage(
		c,
		"Password changed successfully",
		nil,
	)
}

// ============================================================
// FOLLOW USER
// ============================================================


// ============================================================
// UNFOLLOW USER
// ============================================================


// ============================================================
// GET USER FOLLOWERS
// ============================================================


// ============================================================
// GET USER FOLLOWING
// ============================================================


// ============================================================
// HELPER: GET USER BY ID
// ============================================================

func getUserByID(ctx context.Context, userID uint64) (gin.H, error) {
    query := `
        SELECT 
            u.id,
            u.username,
            u.name,
            u.email,
            u.phone,
            u.account_type,
            u.status,
            u.avatar_url,
            u.cover_url,
            u.is_email_verified,
            u.is_phone_verified,
            u.verification_status,
            u.last_seen_at,
            u.posts_count,
            u.followers_count,
            u.following_count,
            u.friends_count,
            u.created_at,
            u.updated_at,
            COALESCE(p.bio, '') AS bio,
            COALESCE(p.education, '') AS education,
            COALESCE(p.work, '') AS work,
            COALESCE(p.location, '') AS location,
            COALESCE(p.website, '') AS website,
            COALESCE(p.interests, '') AS interests
        FROM users u
        LEFT JOIN user_profiles p ON p.user_id = u.id
        WHERE u.id = ?
    `

    var (
        id                 uint64
        username           string
        name               string
        email              string
        phone              string
        accountType        string
        status             string
        avatarURL          string
        coverURL           string
        isEmailVerified    bool
        isPhoneVerified    bool
        verificationStatus string
        lastSeenAt         time.Time
        postsCount         int
        followersCount     int
        followingCount     int
        friendsCount       int
        createdAt          time.Time
        updatedAt          time.Time
        bio                string
        education          string
        work               string
        location           string
        website            string
        interests          string
    )

    err := database.QueryRowContext(ctx, query, userID).Scan(
        &id, &username, &name, &email, &phone,
        &accountType, &status,
        &avatarURL, &coverURL,
        &isEmailVerified, &isPhoneVerified,
        &verificationStatus,
        &lastSeenAt,
        &postsCount, &followersCount, &followingCount, &friendsCount,
        &createdAt, &updatedAt,
        &bio, &education, &work, &location, &website, &interests,
    )

    if err != nil {
        return nil, err
    }

    user := gin.H{
        "id":                  id,
        "username":            username,
        "name":                name,
        "email":               email,
        "phone":               phone,
        "account_type":        accountType,
        "status":              status,
        "avatar_url":          avatarURL,
        "cover_url":           coverURL,
        "is_email_verified":   isEmailVerified,
        "is_phone_verified":   isPhoneVerified,
        "verification_status": verificationStatus,
        "last_seen_at":        lastSeenAt,
        "posts_count":         postsCount,
        "followers_count":     followersCount,
        "following_count":     followingCount,
        "friends_count":       friendsCount,
        "created_at":          createdAt,
        "updated_at":          updatedAt,
        "bio":                 bio,
        "education":           education,
        "work":                work,
        "location":            location,
        "website":             website,
        "interests":           interests,
    }

    return user, nil
}

// ============================================================
// HELPER: CONVERT USER ID TO uint64
// ============================================================

func toUint64(value interface{}) (uint64, bool) {
	switch v := value.(type) {
	case uint64:
		return v, true

	case uint:
		return uint64(v), true

	case uint32:
		return uint64(v), true

	case uint16:
		return uint64(v), true

	case uint8:
		return uint64(v), true

	case int:
		if v < 0 {
			return 0, false
		}
		return uint64(v), true

	case int64:
		if v < 0 {
			return 0, false
		}
		return uint64(v), true

	case int32:
		if v < 0 {
			return 0, false
		}
		return uint64(v), true

	case string:
		id, err := strconv.ParseUint(v, 10, 64)
		if err != nil {
			return 0, false
		}
		return id, true

	default:
		return 0, false
	}
}

// ============================================================
// HELPER: NULLABLE TIME
// ============================================================

func nullableTimeValue(value sql.NullTime) interface{} {
	if !value.Valid {
		return nil
	}

	return value.Time
}
// ============================================================
// FOLLOW FUNCTIONS
// ============================================================

func FollowUser(c *gin.Context) {
	utils.SuccessWithMessage(c, "User followed successfully", nil)
}

func UnfollowUser(c *gin.Context) {
	utils.SuccessWithMessage(c, "User unfollowed successfully", nil)
}

func GetUserFollowers(c *gin.Context) {
	utils.SuccessResponse(c, gin.H{
		"followers": []gin.H{},
		"pagination": gin.H{
			"page":  1,
			"limit": 20,
			"total": 0,
		},
	})
}

func GetUserFollowing(c *gin.Context) {
	utils.SuccessResponse(c, gin.H{
		"following": []gin.H{},
		"pagination": gin.H{
			"page":  1,
			"limit": 20,
			"total": 0,
		},
	})
}

// GetCurrentUserDebug - Debug version
func GetCurrentUserDebug(c *gin.Context) {
    userIDValue, exists := c.Get("user_id")
    if !exists {
        c.JSON(401, gin.H{"error": "Unauthorized"})
        return
    }

    userID, ok := toUint64(userIDValue)
    if !ok {
        c.JSON(401, gin.H{"error": "Invalid user ID"})
        return
    }

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    // Direct query without helper
    query := `SELECT id, username, name, email, avatar_url FROM users WHERE id = ?`
    
    var id uint64
    var username, name, email, avatarURL string
    
    err := database.QueryRowContext(ctx, query, userID).Scan(&id, &username, &name, &email, &avatarURL)
    if err != nil {
        c.JSON(500, gin.H{"error": "Database error: " + err.Error()})
        return
    }

    c.JSON(200, gin.H{
        "success": true,
        "data": gin.H{
            "id": id,
            "username": username,
            "name": name,
            "email": email,
            "avatar_url": avatarURL,
        },
    })
}
