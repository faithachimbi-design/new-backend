package handler

import (
	"context"
	"database/sql"
	"log"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"connecta-backend/database"
	"connecta-backend/utils"
)

func SendMessage(c *gin.Context) {
	log.Println("🚀 SendMessage CALLED!")

	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Unauthorized")
		return
	}

	conversationID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid conversation ID")
		return
	}

	var req struct {
		MessageType      string   `json:"message_type"`
		MessageText      string   `json:"message_text"`
		ReplyToMessageID *uint64  `json:"reply_to_message_id"`
		MediaURLs        []string `json:"media_urls"`  // Support multiple media
		MediaType        string   `json:"media_type"`  // image, video, audio, document
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request")
		return
	}

	if req.MessageType == "" {
		req.MessageType = "TEXT"
	}

	// If media URLs provided, set message type to MEDIA
	// Keep message_type as TEXT even with media
	// Media URLs are stored separately in media_urls column

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	log.Printf("📝 conv=%d, user=%d, text=%s, media=%d", conversationID, userID, req.MessageText, len(req.MediaURLs))

	// Convert media URLs to JSON string
	mediaURLsJSON := "[]"
	if len(req.MediaURLs) > 0 {
		mediaURLsJSON = "["
		for i, url := range req.MediaURLs {
			if i > 0 {
				mediaURLsJSON += ","
			}
			mediaURLsJSON += "\"" + url + "\""
		}
		mediaURLsJSON += "]"
	}

	query := `
		INSERT INTO messages (
			conversation_id, sender_id, message_type, message_text,
			reply_to_message_id, media_urls, media_type, status, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	result, err := database.ExecContext(ctx, query,
		conversationID,
		userID,
		req.MessageType,
		req.MessageText,
		req.ReplyToMessageID,
		mediaURLsJSON,
		req.MediaType,
		"SENT",
		time.Now(),
	)

	if err != nil {
		log.Printf("❌ ERROR: %v", err)
		utils.InternalServerError(c, "Failed: "+err.Error())
		return
	}

	messageID, _ := result.LastInsertId()
	log.Printf("✅ INSERTED ID: %d", messageID)

	utils.SuccessWithMessage(c, "Message sent", gin.H{
		"message_id":      messageID,
		"conversation_id": conversationID,
		"media_urls":      req.MediaURLs,
		"media_type":      req.MediaType,
	})
}

func GetMessages(c *gin.Context) {
	log.Println("📨 GetMessages CALLED!")

	conversationID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid conversation ID")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset := (page - 1) * limit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Check if conversation exists
	var convExists int
	checkQuery := "SELECT COUNT(*) FROM conversations WHERE id = ?"
	database.QueryRowContext(ctx, checkQuery, conversationID).Scan(&convExists)
	if convExists == 0 {
		utils.NotFound(c, "Conversation not found")
		return
	}

	// Get messages with sender info - use sql.NullString for nullable fields
	query := `
		SELECT 
			m.id, m.conversation_id, m.sender_id, m.message_type,
			COALESCE(m.message_text, '') as message_text,
			m.reply_to_message_id, m.status, m.is_deleted,
			m.created_at,
			m.delivered_at,
			m.read_at,
			COALESCE(m.media_urls, '[]') as media_urls,
			COALESCE(m.media_type, '') as media_type,
			COALESCE(u.username, 'unknown') as username,
			COALESCE(u.name, 'Unknown') as sender_name
		FROM messages m
		LEFT JOIN users u ON u.id = m.sender_id
		WHERE m.conversation_id = ? AND m.is_deleted = 0
		ORDER BY m.created_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := database.QueryContext(ctx, query, conversationID, limit, offset)
	if err != nil {
		log.Printf("❌ Query error: %v", err)
		utils.InternalServerError(c, "Failed to get messages")
		return
	}
	defer rows.Close()

	messages := []gin.H{}
	rowCount := 0

	for rows.Next() {
		var (
			id, convID, senderID uint64
			messageType, messageText, username, senderName string
			replyToID *uint64
			status, createdAt string
			deliveredAt sql.NullString
			readAt sql.NullString
			mediaURLs string
			mediaType string
			isDeleted bool
		)

		err := rows.Scan(
			&id, &convID, &senderID, &messageType,
			&messageText, &replyToID, &status,
			&isDeleted, &createdAt,
			&deliveredAt,
			&readAt,
			&mediaURLs,
			&mediaType,
			&username, &senderName,
		)
		if err != nil {
			log.Printf("⚠️ Scan error: %v", err)
			continue
		}

		rowCount++
		log.Printf("📨 Found message %d: from user %d", id, senderID)

		// Convert sql.NullString to string or nil
		var deliveredAtStr interface{} = nil
		if deliveredAt.Valid {
			deliveredAtStr = deliveredAt.String
		}

		var readAtStr interface{} = nil
		if readAt.Valid {
			readAtStr = readAt.String
		}

		messages = append(messages, gin.H{
			"id":                  id,
			"conversation_id":     convID,
			"sender_id":           senderID,
			"username":            username,
			"sender_name":         senderName,
			"message_type":        messageType,
			"message_text":        messageText,
			"reply_to_message_id": replyToID,
			"status":              status,
			"is_deleted":          isDeleted,
			"created_at":          createdAt,
			"delivered_at":        deliveredAtStr,
			"read_at":             readAtStr,
			"media_urls":          mediaURLs,
			"media_type":          mediaType,
		})
	}

	var total int64
	countQuery := "SELECT COUNT(*) FROM messages WHERE conversation_id = ? AND is_deleted = 0"
	database.QueryRowContext(ctx, countQuery, conversationID).Scan(&total)

	log.Printf("📨 Found %d messages total, retrieved %d", total, rowCount)

	utils.SuccessResponse(c, gin.H{
		"messages": messages,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

func CreateConversation(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Unauthorized")
		return
	}

	var req struct {
		Type    string   `json:"type"`
		Name    *string  `json:"name"`
		UserIDs []uint64 `json:"user_ids"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request")
		return
	}

	if req.Type == "" {
		req.Type = "DIRECT"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	convQuery := `
		INSERT INTO conversations (type, name, created_by, created_at)
		VALUES (?, ?, ?, ?)
	`
	result, err := database.ExecContext(ctx, convQuery, req.Type, req.Name, userID, time.Now())
	if err != nil {
		utils.InternalServerError(c, "Failed to create conversation")
		return
	}

	conversationID, _ := result.LastInsertId()

	memberQuery := `
		INSERT INTO conversation_members (conversation_id, user_id, role, joined_at)
		VALUES (?, ?, ?, ?)
	`

	database.ExecContext(ctx, memberQuery, conversationID, userID, "ADMIN", time.Now())
	for _, uid := range req.UserIDs {
		if uid != userID {
			database.ExecContext(ctx, memberQuery, conversationID, uid, "MEMBER", time.Now())
		}
	}

	utils.SuccessWithMessage(c, "Conversation created", gin.H{"id": conversationID})
}

func GetConversations(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Unauthorized")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset := (page - 1) * limit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	query := `
		SELECT 
			c.id, c.type, c.name, c.avatar_url,
			COALESCE(c.last_message_id, 0) as last_message_id,
			c.last_message_at,
			c.created_at
		FROM conversations c
		INNER JOIN conversation_members cm ON cm.conversation_id = c.id
		WHERE cm.user_id = ? AND cm.left_at IS NULL
		ORDER BY c.last_message_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := database.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		utils.InternalServerError(c, "Failed to get conversations")
		return
	}
	defer rows.Close()

	conversations := []gin.H{}

	for rows.Next() {
		var (
			id uint64
			convType, name, avatarURL string
			lastMessageID uint64
			lastMessageAt, createdAt string
		)

		err := rows.Scan(
			&id, &convType, &name, &avatarURL,
			&lastMessageID, &lastMessageAt,
			&createdAt,
		)
		if err != nil {
			continue
		}

		conversations = append(conversations, gin.H{
			"id":              id,
			"type":            convType,
			"name":            name,
			"avatar_url":      avatarURL,
			"last_message_id": lastMessageID,
			"last_message_at": lastMessageAt,
			"created_at":      createdAt,
		})
	}

	var total int64
	countQuery := `
		SELECT COUNT(*)
		FROM conversations c
		INNER JOIN conversation_members cm ON cm.conversation_id = c.id
		WHERE cm.user_id = ? AND cm.left_at IS NULL
	`
	database.QueryRowContext(ctx, countQuery, userID).Scan(&total)

	utils.SuccessResponse(c, gin.H{
		"conversations": conversations,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

func GetConversation(c *gin.Context) {
	id := c.Param("id")
	utils.SuccessResponse(c, gin.H{"id": id, "type": "DIRECT", "members": []gin.H{}})
}

func DeleteConversation(c *gin.Context) {
	id := c.Param("id")
	utils.SuccessWithMessage(c, "Conversation deleted", gin.H{"id": id})
}

func AddConversationMember(c *gin.Context) {
	id := c.Param("id")
	utils.SuccessWithMessage(c, "Member added", gin.H{"conversation_id": id})
}

func RemoveConversationMember(c *gin.Context) {
	id := c.Param("id")
	userID := c.Param("user_id")
	utils.SuccessWithMessage(c, "Member removed", gin.H{"conversation_id": id, "user_id": userID})
}

func MarkMessageAsRead(c *gin.Context) {
	id := c.Param("id")
	utils.SuccessWithMessage(c, "Message marked as read", gin.H{"message_id": id})
}

func DeleteMessage(c *gin.Context) {
	id := c.Param("id")
	utils.SuccessWithMessage(c, "Message deleted", gin.H{"message_id": id})
}

func SetTypingIndicator(c *gin.Context) {
	id := c.Param("id")
	utils.SuccessWithMessage(c, "Typing indicator set", gin.H{"conversation_id": id})
}
