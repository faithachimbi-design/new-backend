package handler

import (
	"log"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"connecta-backend/database"
	"connecta-backend/models"
	"connecta-backend/repository"
	"connecta-backend/utils"
)

var storyRepo = &repository.StoryRepository{}

// CreateStory - Create a new story
func CreateStory(c *gin.Context) {
	log.Println("📸 CreateStory CALLED")

	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Unauthorized")
		return
	}

	var req struct {
		MediaURL  string `json:"media_url" binding:"required"`
		MediaType string `json:"media_type" binding:"required"`
		Caption   string `json:"caption"`
		Duration  int    `json:"duration"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("❌ Bind error: %v", err)
		utils.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	log.Printf("📝 Story request: user=%v, media_url=%s, type=%s", userID, req.MediaURL, req.MediaType)

	if req.Duration == 0 {
		req.Duration = 24
	}

	userIDUint, ok := userID.(uint64)
	if !ok {
		utils.Unauthorized(c, "Invalid user ID")
		return
	}

	story := &models.Story{
		UserID:    userIDUint,
		MediaURL:  req.MediaURL,
		MediaType: req.MediaType,
		Caption:   req.Caption,
		ExpiresAt: time.Now().Add(time.Duration(req.Duration) * time.Hour),
	}

	if err := storyRepo.Create(c, story); err != nil {
		log.Printf("❌ Failed to create story: %v", err)
		utils.InternalServerError(c, "Failed to create story: "+err.Error())
		return
	}

	log.Printf("✅ Story created: ID=%d", story.ID)

	utils.SuccessWithMessage(c, "Story created successfully", gin.H{
		"story": story,
	})
}

func GetStories(c *gin.Context) {
	log.Println("📸 GetStories CALLED")
	stories, err := storyRepo.GetActiveStories(c)
	if err != nil {
		log.Printf("❌ Failed to get stories: %v", err)
		utils.InternalServerError(c, "Failed to get stories")
		return
	}

	if stories == nil {
		stories = []models.Story{}
	}

	utils.SuccessResponse(c, gin.H{
		"stories": stories,
		"count":   len(stories),
	})
}

func GetUserStories(c *gin.Context) {
	log.Println("📸 GetUserStories CALLED")
	userID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid user ID")
		return
	}

	stories, err := storyRepo.GetUserStories(c, userID)
	if err != nil {
		log.Printf("❌ Failed to get user stories: %v", err)
		utils.InternalServerError(c, "Failed to get user stories")
		return
	}

	if stories == nil {
		stories = []models.Story{}
	}

	utils.SuccessResponse(c, gin.H{
		"stories": stories,
		"count":   len(stories),
	})
}

func DeleteStory(c *gin.Context) {
	log.Println("📸 DeleteStory CALLED")
	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Unauthorized")
		return
	}

	userIDUint, ok := userID.(uint64)
	if !ok {
		utils.Unauthorized(c, "Invalid user ID")
		return
	}

	storyID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid story ID")
		return
	}

	var ownerID uint64
	checkQuery := "SELECT user_id FROM stories WHERE id = ?"
	err = database.QueryRowContext(c, checkQuery, storyID).Scan(&ownerID)
	if err != nil {
		utils.NotFound(c, "Story not found")
		return
	}

	accountType, _ := c.Get("account_type")
	if ownerID != userIDUint && accountType != "ADMIN" {
		utils.Unauthorized(c, "Permission denied")
		return
	}

	if err := storyRepo.Delete(c, storyID, userIDUint); err != nil {
		log.Printf("❌ Failed to delete story: %v", err)
		utils.InternalServerError(c, "Failed to delete story")
		return
	}

	utils.SuccessWithMessage(c, "Story deleted successfully", nil)
}
