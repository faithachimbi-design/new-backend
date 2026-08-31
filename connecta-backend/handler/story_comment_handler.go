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

var storyCommentRepo = &repository.StoryCommentRepository{}

// CreateStoryComment - Add comment to a story
func CreateStoryComment(c *gin.Context) {
	log.Println("💬 CreateStoryComment CALLED")

	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Unauthorized")
		return
	}

	storyID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid story ID")
		return
	}

	// Check if story exists and is not expired
	var storyExists bool
	checkQuery := `SELECT EXISTS(SELECT 1 FROM stories WHERE id = ? AND expires_at > NOW())`
	err = database.QueryRowContext(c, checkQuery, storyID).Scan(&storyExists)
	if err != nil || !storyExists {
		utils.NotFound(c, "Story not found or expired")
		return
	}

	var req struct {
		Content string `json:"content" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("❌ Bind error: %v", err)
		utils.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	userIDUint, ok := userID.(uint64)
	if !ok {
		utils.Unauthorized(c, "Invalid user ID")
		return
	}

	comment := &models.StoryComment{
		StoryID: storyID,
		UserID:  userIDUint,
		Content: req.Content,
	}

	if err := storyCommentRepo.Create(c, comment); err != nil {
		log.Printf("❌ Failed to create story comment: %v", err)
		utils.InternalServerError(c, "Failed to add comment")
		return
	}

	// Get user info
	var username, name, avatarURL string
	userQuery := `SELECT username, name, avatar_url FROM users WHERE id = ?`
	database.QueryRowContext(c, userQuery, userID).Scan(&username, &name, &avatarURL)

	comment.Username = username
	comment.Name = name
	comment.AvatarURL = avatarURL

	utils.SuccessWithMessage(c, "Comment added to story", gin.H{
		"comment": comment,
	})
}

// GetStoryComments - Get all comments for a story
func GetStoryComments(c *gin.Context) {
	log.Println("💬 GetStoryComments CALLED")

	storyID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid story ID")
		return
	}

	comments, err := storyCommentRepo.GetByStoryID(c, storyID)
	if err != nil {
		log.Printf("❌ Failed to get story comments: %v", err)
		utils.InternalServerError(c, "Failed to get comments")
		return
	}

	if comments == nil {
		comments = []models.StoryComment{}
	}

	utils.SuccessResponse(c, gin.H{
		"comments": comments,
		"count":    len(comments),
	})
}

// DeleteStoryComment - Delete a story comment
func DeleteStoryComment(c *gin.Context) {
	log.Println("💬 DeleteStoryComment CALLED")

	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Unauthorized")
		return
	}

	commentID, err := strconv.ParseUint(c.Param("comment_id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid comment ID")
		return
	}

	// Check ownership
	var ownerID uint64
	checkQuery := "SELECT user_id FROM story_comments WHERE id = ?"
	err = database.QueryRowContext(c, checkQuery, commentID).Scan(&ownerID)
	if err != nil {
		utils.NotFound(c, "Comment not found")
		return
	}

	userIDUint, ok := userID.(uint64)
	if !ok {
		utils.Unauthorized(c, "Invalid user ID")
		return
	}

	accountType, _ := c.Get("account_type")
	if ownerID != userIDUint && accountType != "ADMIN" {
		utils.Unauthorized(c, "Permission denied")
		return
	}

	if err := storyCommentRepo.Delete(c, commentID, userIDUint); err != nil {
		log.Printf("❌ Failed to delete story comment: %v", err)
		utils.InternalServerError(c, "Failed to delete comment")
		return
	}

	utils.SuccessWithMessage(c, "Comment deleted", nil)
}
