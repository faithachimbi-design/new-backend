package handler

import (
	"log"
	"strconv"

	"github.com/gin-gonic/gin"
	"connecta-backend/database"
	"connecta-backend/models"
	"connecta-backend/repository"
	"connecta-backend/utils"
)

var commentRepo = &repository.CommentRepository{}

// CreateComment - Create a comment or reply
func CreateComment(c *gin.Context) {
	log.Println("💬 CreateComment CALLED")

	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Unauthorized")
		return
	}

	postID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		log.Printf("❌ Invalid post ID: %v", err)
		utils.BadRequest(c, "Invalid post ID")
		return
	}

	var req struct {
		Content  string `json:"content" binding:"required"`
		ParentID uint64 `json:"parent_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("❌ Bind error: %v", err)
		utils.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	log.Printf("📝 Creating comment: post=%d, user=%v, parent=%d", postID, userID, req.ParentID)

	userIDUint, ok := userID.(uint64)
	if !ok {
		utils.Unauthorized(c, "Invalid user ID")
		return
	}

	// If parent_id is provided, verify parent comment exists
	var parentIDPtr *uint64
	if req.ParentID > 0 {
		var exists bool
		checkQuery := `SELECT EXISTS(SELECT 1 FROM comments WHERE id = ? AND is_deleted = 0)`
		err = database.QueryRowContext(c, checkQuery, req.ParentID).Scan(&exists)
		if err != nil || !exists {
			log.Printf("❌ Parent comment %d not found", req.ParentID)
			utils.BadRequest(c, "Parent comment not found")
			return
		}
		parentIDPtr = &req.ParentID
		log.Printf("✅ Parent comment %d exists", req.ParentID)
	}

	comment := &models.Comment{
		PostID:   postID,
		UserID:   userIDUint,
		ParentID: parentIDPtr,
		Content:  req.Content,
	}

	if err := commentRepo.Create(c, comment); err != nil {
		log.Printf("❌ Failed to create comment: %v", err)
		utils.InternalServerError(c, "Failed to create comment")
		return
	}

	// Get the created comment with user info
	var username, name, avatarURL string
	userQuery := `SELECT username, name, avatar_url FROM users WHERE id = ?`
	database.QueryRowContext(c, userQuery, userID).Scan(&username, &name, &avatarURL)

	comment.Username = username
	comment.Name = name
	comment.AvatarURL = avatarURL

	message := "Comment created"
	if parentIDPtr != nil && *parentIDPtr > 0 {
		message = "Reply added"
	}

	log.Printf("✅ %s: ID=%d", message, comment.ID)

	utils.SuccessWithMessage(c, message, gin.H{"comment": comment})
}

func GetComments(c *gin.Context) {
	log.Println("💬 GetComments CALLED")

	postID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid post ID")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset := (page - 1) * limit

	comments, err := commentRepo.GetByPostID(c, postID, limit, offset)
	if err != nil {
		log.Printf("❌ Failed to get comments: %v", err)
		utils.InternalServerError(c, "Failed to get comments")
		return
	}

	if comments == nil {
		comments = []models.Comment{}
	}

	utils.SuccessResponse(c, gin.H{
		"comments": comments,
		"count":    len(comments),
		"page":     page,
		"limit":    limit,
	})
}

func GetCommentReplies(c *gin.Context) {
	log.Println("💬 GetCommentReplies CALLED")

	commentID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid comment ID")
		return
	}

	replies, err := commentRepo.GetReplies(c, commentID)
	if err != nil {
		log.Printf("❌ Failed to get replies: %v", err)
		utils.InternalServerError(c, "Failed to get replies")
		return
	}

	if replies == nil {
		replies = []models.Comment{}
	}

	utils.SuccessResponse(c, gin.H{
		"replies": replies,
		"count":   len(replies),
	})
}

func DeleteComment(c *gin.Context) {
	log.Println("💬 DeleteComment CALLED")

	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Unauthorized")
		return
	}

	commentID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid comment ID")
		return
	}

	// Check ownership
	var ownerID uint64
	checkQuery := "SELECT user_id FROM comments WHERE id = ? AND is_deleted = 0"
	err = database.QueryRowContext(c, checkQuery, commentID).Scan(&ownerID)
	if err != nil {
		utils.NotFound(c, "Comment not found")
		return
	}

	accountType, _ := c.Get("account_type")
	if ownerID != userID && accountType != "ADMIN" {
		utils.Unauthorized(c, "Permission denied")
		return
	}

	if err := commentRepo.Delete(c, commentID); err != nil {
		log.Printf("❌ Failed to delete comment: %v", err)
		utils.InternalServerError(c, "Failed to delete comment")
		return
	}

	// Update post comments count
	_, _ = database.ExecContext(c,
		`UPDATE posts SET comments_count = comments_count - 1 WHERE id = (SELECT post_id FROM comments WHERE id = ?)`,
		commentID)

	utils.SuccessWithMessage(c, "Comment deleted", nil)
}
