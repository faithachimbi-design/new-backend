package handler

import (
	"context"
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"connecta-backend/database"
	"connecta-backend/middleware"
	"connecta-backend/models"
	"connecta-backend/utils"

	"github.com/gin-gonic/gin"
)

// ============================================================
// 1. SEND FRIEND REQUEST (Add Friend)
// ============================================================

// SendFriendRequest sends a friend request from authenticated user to target user
func SendFriendRequest(c *gin.Context) {
	currentUserID, ok := middleware.GetAuthUserID(c)
	if !ok {
		utils.Unauthorized(c, "Authentication required")
		return
	}

	targetIDStr := c.Param("user_id")
	targetUserID, err := strconv.ParseUint(targetIDStr, 10, 64)
	if err != nil || targetUserID == 0 {
		utils.BadRequest(c, "Invalid target user ID")
		return
	}

	if currentUserID == targetUserID {
		utils.BadRequest(c, "You cannot send a friend request to yourself")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// Check if target user exists
	var targetExists bool
	var targetName string
	err = database.QueryRowContext(ctx, "SELECT true, name FROM users WHERE id = ? AND status = 'ACTIVE'", targetUserID).Scan(&targetExists, &targetName)
	if err != nil || !targetExists {
		utils.NotFound(c, "Target user not found or is inactive")
		return
	}

	// Check if already friends or if a request is pending in either direction
	var existingID uint64
	var existingStatus string
	var requesterID uint64
	row := database.QueryRowContext(ctx, `
		SELECT id, requester_id, status FROM friendships 
		WHERE (requester_id = ? AND addressee_id = ?) 
		   OR (requester_id = ? AND addressee_id = ?)
	`, currentUserID, targetUserID, targetUserID, currentUserID)

	err = row.Scan(&existingID, &requesterID, &existingStatus)
	if err == nil {
		if existingStatus == "ACCEPTED" {
			utils.BadRequest(c, "You are already friends with this user")
			return
		}
		if existingStatus == "PENDING" {
			if requesterID == currentUserID {
				utils.BadRequest(c, "Friend request already sent and is pending")
				return
			} else {
				// The other person already sent a request, auto-accept it!
				_, _ = database.ExecContext(ctx, "UPDATE friendships SET status = 'ACCEPTED', updated_at = CURRENT_TIMESTAMP WHERE id = ?", existingID)
				
				// Update counts
				_, _ = database.ExecContext(ctx, "UPDATE users SET friends_count = friends_count + 1 WHERE id IN (?, ?)", currentUserID, targetUserID)

				utils.SuccessWithMessage(c, "You both sent requests! You are now friends.", gin.H{
					"friendship_id": existingID,
					"status":        "ACCEPTED",
				})
				return
			}
		}
		if existingStatus == "BLOCKED" {
			utils.Forbidden(c, "Unable to send friend request to this user")
			return
		}
	}

	// Insert friend request
	query := `
		INSERT INTO friendships (requester_id, addressee_id, status, created_at, updated_at)
		VALUES (?, ?, 'PENDING', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON DUPLICATE KEY UPDATE status = 'PENDING', requester_id = VALUES(requester_id), addressee_id = VALUES(addressee_id), updated_at = CURRENT_TIMESTAMP
	`
	res, err := database.ExecContext(ctx, query, currentUserID, targetUserID)
	var newID int64
	if err == nil && res != nil {
		newID, _ = res.LastInsertId()
	}

	// Trigger in-app notification if notifications table exists
	_ = createNotification(ctx, targetUserID, currentUserID, "FRIEND_REQUEST", "New Friend Request", "sent you a friend request", "FRIENDSHIP", uint64(newID))

	utils.SuccessWithMessage(c, "Friend request sent successfully", gin.H{
		"target_user_id": targetUserID,
		"target_name":    targetName,
		"status":         "PENDING",
	})
}

// ============================================================
// 2. ACCEPT FRIEND REQUEST
// ============================================================

// AcceptFriendRequest accepts a pending friend request
func AcceptFriendRequest(c *gin.Context) {
	currentUserID, ok := middleware.GetAuthUserID(c)
	if !ok {
		utils.Unauthorized(c, "Authentication required")
		return
	}

	targetIDStr := c.Param("user_id")
	targetUserID, err := strconv.ParseUint(targetIDStr, 10, 64)
	if err != nil || targetUserID == 0 {
		utils.BadRequest(c, "Invalid user ID")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// Update status to ACCEPTED where current user is addressee and status is PENDING
	query := `
		UPDATE friendships 
		SET status = 'ACCEPTED', updated_at = CURRENT_TIMESTAMP 
		WHERE requester_id = ? AND addressee_id = ? AND status = 'PENDING'
	`
	res, err := database.ExecContext(ctx, query, targetUserID, currentUserID)
	if err != nil {
		utils.InternalServerError(c, "Failed to accept friend request")
		return
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		utils.NotFound(c, "No pending friend request found from this user")
		return
	}

	// Increment friends_count for both users
	_, _ = database.ExecContext(ctx, "UPDATE users SET friends_count = friends_count + 1 WHERE id IN (?, ?)", currentUserID, targetUserID)

	// Send notification back to requester
	_ = createNotification(ctx, targetUserID, currentUserID, "FRIEND_ACCEPTED", "Friend Request Accepted", "accepted your friend request", "USER", currentUserID)

	utils.SuccessWithMessage(c, "Friend request accepted successfully", gin.H{
		"friend_user_id": targetUserID,
		"status":         "ACCEPTED",
	})
}

// ============================================================
// 3. DECLINE / REJECT FRIEND REQUEST
// ============================================================

// DeclineFriendRequest declines a pending friend request
func DeclineFriendRequest(c *gin.Context) {
	currentUserID, ok := middleware.GetAuthUserID(c)
	if !ok {
		utils.Unauthorized(c, "Authentication required")
		return
	}

	targetIDStr := c.Param("user_id")
	targetUserID, err := strconv.ParseUint(targetIDStr, 10, 64)
	if err != nil || targetUserID == 0 {
		utils.BadRequest(c, "Invalid user ID")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
		DELETE FROM friendships 
		WHERE requester_id = ? AND addressee_id = ? AND status = 'PENDING'
	`
	res, err := database.ExecContext(ctx, query, targetUserID, currentUserID)
	if err != nil {
		utils.InternalServerError(c, "Failed to decline friend request")
		return
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		utils.NotFound(c, "No pending friend request found to decline")
		return
	}

	utils.SuccessWithMessage(c, "Friend request declined", gin.H{
		"declined_user_id": targetUserID,
	})
}

// ============================================================
// 4. CANCEL OUTGOING FRIEND REQUEST
// ============================================================

// CancelFriendRequest cancels a friend request sent by current user
func CancelFriendRequest(c *gin.Context) {
	currentUserID, ok := middleware.GetAuthUserID(c)
	if !ok {
		utils.Unauthorized(c, "Authentication required")
		return
	}

	targetIDStr := c.Param("user_id")
	targetUserID, err := strconv.ParseUint(targetIDStr, 10, 64)
	if err != nil || targetUserID == 0 {
		utils.BadRequest(c, "Invalid user ID")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
		DELETE FROM friendships 
		WHERE requester_id = ? AND addressee_id = ? AND status = 'PENDING'
	`
	_, _ = database.ExecContext(ctx, query, currentUserID, targetUserID)

	utils.SuccessWithMessage(c, "Friend request cancelled", gin.H{
		"cancelled_user_id": targetUserID,
	})
}

// ============================================================
// 5. UNFRIEND / REMOVE FRIEND
// ============================================================

// RemoveFriend un-friends an existing friend
func RemoveFriend(c *gin.Context) {
	currentUserID, ok := middleware.GetAuthUserID(c)
	if !ok {
		utils.Unauthorized(c, "Authentication required")
		return
	}

	targetIDStr := c.Param("user_id")
	targetUserID, err := strconv.ParseUint(targetIDStr, 10, 64)
	if err != nil || targetUserID == 0 {
		utils.BadRequest(c, "Invalid user ID")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
		DELETE FROM friendships 
		WHERE status = 'ACCEPTED' AND (
			(requester_id = ? AND addressee_id = ?) OR 
			(requester_id = ? AND addressee_id = ?)
		)
	`
	res, err := database.ExecContext(ctx, query, currentUserID, targetUserID, targetUserID, currentUserID)
	if err != nil {
		utils.InternalServerError(c, "Failed to remove friend")
		return
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected > 0 {
		// Decrement friends_count (ensuring it doesn't go below 0)
		_, _ = database.ExecContext(ctx, "UPDATE users SET friends_count = GREATEST(0, friends_count - 1) WHERE id IN (?, ?)", currentUserID, targetUserID)
	}

	utils.SuccessWithMessage(c, "Friend removed successfully", gin.H{
		"removed_user_id": targetUserID,
	})
}

// ============================================================
// 6. GET FRIENDS LIST
// ============================================================

// GetMyFriends retrieves friends of authenticated user
func GetMyFriends(c *gin.Context) {
	currentUserID, ok := middleware.GetAuthUserID(c)
	if !ok {
		utils.Unauthorized(c, "Authentication required")
		return
	}

	getFriendsForUser(c, currentUserID)
}

// GetUserFriends retrieves friends of a specific user ID
func GetUserFriends(c *gin.Context) {
	idStr := c.Param("id")
	userID, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || userID == 0 {
		utils.BadRequest(c, "Invalid user ID")
		return
	}

	getFriendsForUser(c, userID)
}

func getFriendsForUser(c *gin.Context, userID uint64) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	query := `
		SELECT 
			u.id, u.username, u.name, COALESCE(u.avatar_url, '') as avatar_url, 
			u.verification_status, COALESCE(p.bio, '') as bio, f.updated_at as friends_since
		FROM friendships f
		INNER JOIN users u ON (
			(f.requester_id = ? AND f.addressee_id = u.id) OR 
			(f.addressee_id = ? AND f.requester_id = u.id)
		)
		LEFT JOIN user_profiles p ON p.user_id = u.id
		WHERE f.status = 'ACCEPTED' AND u.status = 'ACTIVE'
		ORDER BY f.updated_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := database.QueryContext(ctx, query, userID, userID, limit, offset)
	if err != nil {
		utils.InternalServerError(c, "Failed to load friends")
		return
	}
	defer rows.Close()

	friends := []models.FriendUser{}
	for rows.Next() {
		var f models.FriendUser
		if err := rows.Scan(&f.ID, &f.Username, &f.Name, &f.AvatarURL, &f.VerificationStatus, &f.Bio, &f.FriendsSince); err == nil {
			friends = append(friends, f)
		}
	}

	// Count total
	var total int
	_ = database.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM friendships 
		WHERE status = 'ACCEPTED' AND (requester_id = ? OR addressee_id = ?)
	`, userID, userID).Scan(&total)

	utils.SuccessResponse(c, gin.H{
		"friends": friends,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

// ============================================================
// 7. GET PENDING FRIEND REQUESTS (Incoming & Outgoing)
// ============================================================

// GetPendingFriendRequests returns incoming requests waiting for acceptance
func GetPendingFriendRequests(c *gin.Context) {
	currentUserID, ok := middleware.GetAuthUserID(c)
	if !ok {
		utils.Unauthorized(c, "Authentication required")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
		SELECT 
			f.id, f.created_at, u.id, u.username, u.name, 
			COALESCE(u.avatar_url, '') as avatar_url, u.verification_status, COALESCE(p.bio, '') as bio
		FROM friendships f
		INNER JOIN users u ON f.requester_id = u.id
		LEFT JOIN user_profiles p ON p.user_id = u.id
		WHERE f.addressee_id = ? AND f.status = 'PENDING' AND u.status = 'ACTIVE'
		ORDER BY f.created_at DESC
	`

	rows, err := database.QueryContext(ctx, query, currentUserID)
	if err != nil {
		utils.InternalServerError(c, "Failed to load friend requests")
		return
	}
	defer rows.Close()

	requests := []models.FriendRequestWithUser{}
	for rows.Next() {
		var req models.FriendRequestWithUser
		var sender models.FriendUser
		if err := rows.Scan(&req.ID, &req.CreatedAt, &sender.ID, &sender.Username, &sender.Name, &sender.AvatarURL, &sender.VerificationStatus, &sender.Bio); err == nil {
			req.Status = "PENDING"
			req.Sender = sender
			requests = append(requests, req)
		}
	}

	utils.SuccessResponse(c, gin.H{
		"pending_requests": requests,
		"total":            len(requests),
	})
}

// ============================================================
// 8. GET FRIENDSHIP STATUS WITH A USER
// ============================================================

// GetFriendshipStatus checks status: NONE, PENDING_SENT, PENDING_RECEIVED, FRIENDS, BLOCKED
func GetFriendshipStatus(c *gin.Context) {
	currentUserID, ok := middleware.GetAuthUserID(c)
	if !ok {
		utils.Unauthorized(c, "Authentication required")
		return
	}

	targetIDStr := c.Param("user_id")
	targetUserID, err := strconv.ParseUint(targetIDStr, 10, 64)
	if err != nil || targetUserID == 0 {
		utils.BadRequest(c, "Invalid target user ID")
		return
	}

	if currentUserID == targetUserID {
		utils.SuccessResponse(c, gin.H{
			"status": "SELF",
		})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var requesterID uint64
	var status string
	row := database.QueryRowContext(ctx, `
		SELECT requester_id, status FROM friendships 
		WHERE (requester_id = ? AND addressee_id = ?) OR (requester_id = ? AND addressee_id = ?)
	`, currentUserID, targetUserID, targetUserID, currentUserID)

	err = row.Scan(&requesterID, &status)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.SuccessResponse(c, gin.H{
				"status": "NONE", // No connection yet (can show "Add Friend" button)
			})
			return
		}
		utils.InternalServerError(c, "Database error")
		return
	}

	var computedStatus string
	switch status {
	case "ACCEPTED":
		computedStatus = "FRIENDS"
	case "PENDING":
		if requesterID == currentUserID {
			computedStatus = "PENDING_SENT" // Waiting for them to accept
		} else {
			computedStatus = "PENDING_RECEIVED" // They sent request to you
		}
	case "BLOCKED":
		computedStatus = "BLOCKED"
	default:
		computedStatus = "NONE"
	}

	utils.SuccessResponse(c, gin.H{
		"status": computedStatus,
	})
}

// Helper to create notifications safely
func createNotification(ctx context.Context, userID, actorID uint64, notifType, title, message, entityType string, entityID uint64) error {
	query := `
		INSERT INTO notifications (user_id, actor_user_id, type, title, message, entity_type, entity_id, is_read, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 0, CURRENT_TIMESTAMP)
	`
	_, err := database.ExecContext(ctx, query, userID, actorID, notifType, title, message, entityType, entityID)
	return err
}
