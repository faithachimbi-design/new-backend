package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"connecta-backend/database"
	"connecta-backend/utils"
)

func LikePost(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Unauthorized")
		return
	}

	postID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid post ID")
		return
	}

	// Insert like
	query := `INSERT IGNORE INTO likes (user_id, post_id, created_at) VALUES (?, ?, NOW())`
	_, err = database.ExecContext(c, query, userID, postID)
	if err != nil {
		utils.InternalServerError(c, "Failed to like post")
		return
	}

	// Update like count
	_, _ = database.ExecContext(c, `UPDATE posts SET likes_count = likes_count + 1 WHERE id = ?`, postID)

	utils.SuccessWithMessage(c, "Post liked", gin.H{"post_id": postID})
}

func UnlikePost(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Unauthorized")
		return
	}

	postID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid post ID")
		return
	}

	// Delete like
	query := `DELETE FROM likes WHERE user_id = ? AND post_id = ?`
	_, err = database.ExecContext(c, query, userID, postID)
	if err != nil {
		utils.InternalServerError(c, "Failed to unlike post")
		return
	}

	// Update like count
	_, _ = database.ExecContext(c, `UPDATE posts SET likes_count = likes_count - 1 WHERE id = ? AND likes_count > 0`, postID)

	utils.SuccessWithMessage(c, "Post unliked", gin.H{"post_id": postID})
}

func GetPostLikes(c *gin.Context) {
	postID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid post ID")
		return
	}

	query := `SELECT u.id, u.username, u.name, u.avatar_url 
	          FROM likes l JOIN users u ON u.id = l.user_id 
	          WHERE l.post_id = ? ORDER BY l.created_at DESC`
	rows, err := database.QueryContext(c, query, postID)
	if err != nil {
		utils.InternalServerError(c, "Failed to get likes")
		return
	}
	defer rows.Close()

	var users []gin.H
	for rows.Next() {
		var id uint64
		var username, name, avatarURL string
		rows.Scan(&id, &username, &name, &avatarURL)
		users = append(users, gin.H{
			"id":         id,
			"username":   username,
			"name":       name,
			"avatar_url": avatarURL,
		})
	}

	utils.SuccessResponse(c, gin.H{
		"likes": users,
		"count": len(users),
	})
}
