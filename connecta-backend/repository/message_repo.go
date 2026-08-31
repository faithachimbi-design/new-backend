package repository

import (
	"context"
	"database/sql"
	"time"

	"connecta-backend/database"
	"connecta-backend/models"
)

// ============================================================
// CONVERSATION REPOSITORY
// ============================================================

type ConversationRepository struct{}

func NewConversationRepository() *ConversationRepository {
	return &ConversationRepository{}
}

// CreateConversation creates a new conversation
func (r *ConversationRepository) CreateConversation(ctx context.Context, conv *models.Conversation) (uint64, error) {
	query := `
		INSERT INTO conversations (
			type, name, avatar_url, created_by, created_at
		) VALUES (?, ?, ?, ?, ?)
	`

	result, err := database.ExecContext(ctx, query,
		conv.Type,
		conv.Name,
		conv.AvatarURL,
		conv.CreatedBy,
		time.Now(),
	)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return uint64(id), nil
}

// GetConversationByID gets a conversation by ID
func (r *ConversationRepository) GetConversationByID(ctx context.Context, id uint64) (*models.Conversation, error) {
	query := `
		SELECT 
			id, type, name, avatar_url, created_by,
			last_message_id, last_message_at, created_at
		FROM conversations
		WHERE id = ?
	`

	var conv models.Conversation
	err := database.QueryRowContext(ctx, query, id).Scan(
		&conv.ID,
		&conv.Type,
		&conv.Name,
		&conv.AvatarURL,
		&conv.CreatedBy,
		&conv.LastMessageID,
		&conv.LastMessageAt,
		&conv.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &conv, nil
}

// GetUserConversations gets all conversations for a user
func (r *ConversationRepository) GetUserConversations(ctx context.Context, userID uint64, limit, offset int) ([]*models.Conversation, int64, error) {
	// Get conversations
	query := `
		SELECT 
			c.id, c.type, c.name, c.avatar_url, c.created_by,
			c.last_message_id, c.last_message_at, c.created_at
		FROM conversations c
		INNER JOIN conversation_members cm ON cm.conversation_id = c.id
		WHERE cm.user_id = ? AND cm.left_at IS NULL
		ORDER BY c.last_message_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := database.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var conversations []*models.Conversation
	for rows.Next() {
		var conv models.Conversation
		err := rows.Scan(
			&conv.ID,
			&conv.Type,
			&conv.Name,
			&conv.AvatarURL,
			&conv.CreatedBy,
			&conv.LastMessageID,
			&conv.LastMessageAt,
			&conv.CreatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		conversations = append(conversations, &conv)
	}

	// Get total count
	var total int64
	countQuery := `
		SELECT COUNT(*)
		FROM conversations c
		INNER JOIN conversation_members cm ON cm.conversation_id = c.id
		WHERE cm.user_id = ? AND cm.left_at IS NULL
	`
	err = database.QueryRowContext(ctx, countQuery, userID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	return conversations, total, nil
}

// UpdateConversationLastMessage updates the last message info in conversation
func (r *ConversationRepository) UpdateConversationLastMessage(ctx context.Context, conversationID, messageID uint64) error {
	query := `
		UPDATE conversations 
		SET last_message_id = ?, last_message_at = ?
		WHERE id = ?
	`
	_, err := database.ExecContext(ctx, query, messageID, time.Now(), conversationID)
	return err
}

// ============================================================
// CONVERSATION MEMBER REPOSITORY
// ============================================================

type ConversationMemberRepository struct{}

func NewConversationMemberRepository() *ConversationMemberRepository {
	return &ConversationMemberRepository{}
}

// AddMember adds a user to a conversation
func (r *ConversationMemberRepository) AddMember(ctx context.Context, conversationID, userID uint64, role string) error {
	query := `
		INSERT INTO conversation_members (conversation_id, user_id, role, joined_at)
		VALUES (?, ?, ?, ?)
	`
	_, err := database.ExecContext(ctx, query, conversationID, userID, role, time.Now())
	return err
}

// RemoveMember removes a user from a conversation
func (r *ConversationMemberRepository) RemoveMember(ctx context.Context, conversationID, userID uint64) error {
	query := `
		UPDATE conversation_members 
		SET left_at = ?
		WHERE conversation_id = ? AND user_id = ?
	`
	_, err := database.ExecContext(ctx, query, time.Now(), conversationID, userID)
	return err
}

// IsMember checks if a user is a member of a conversation
func (r *ConversationMemberRepository) IsMember(ctx context.Context, conversationID, userID uint64) (bool, error) {
	query := `
		SELECT EXISTS(
			SELECT 1 FROM conversation_members 
			WHERE conversation_id = ? AND user_id = ? AND left_at IS NULL
		)
	`
	var exists bool
	err := database.QueryRowContext(ctx, query, conversationID, userID).Scan(&exists)
	return exists, err
}

// GetMembers gets all members of a conversation
func (r *ConversationMemberRepository) GetMembers(ctx context.Context, conversationID uint64) ([]*models.ConversationMember, error) {
	query := `
		SELECT conversation_id, user_id, role, joined_at, left_at
		FROM conversation_members
		WHERE conversation_id = ? AND left_at IS NULL
	`

	rows, err := database.QueryContext(ctx, query, conversationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []*models.ConversationMember
	for rows.Next() {
		var member models.ConversationMember
		err := rows.Scan(
			&member.ConversationID,
			&member.UserID,
			&member.Role,
			&member.JoinedAt,
			&member.LeftAt,
		)
		if err != nil {
			return nil, err
		}
		members = append(members, &member)
	}

	return members, nil
}

// GetDirectConversation gets a direct conversation between two users
func (r *ConversationMemberRepository) GetDirectConversation(ctx context.Context, user1, user2 uint64) (uint64, error) {
	query := `
		SELECT cm1.conversation_id
		FROM conversation_members cm1
		INNER JOIN conversation_members cm2 ON cm2.conversation_id = cm1.conversation_id
		INNER JOIN conversations c ON c.id = cm1.conversation_id
		WHERE cm1.user_id = ? 
			AND cm2.user_id = ?
			AND cm1.left_at IS NULL 
			AND cm2.left_at IS NULL
			AND c.type = 'DIRECT'
		LIMIT 1
	`

	var conversationID uint64
	err := database.QueryRowContext(ctx, query, user1, user2).Scan(&conversationID)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return conversationID, nil
}

// ============================================================
// MESSAGE REPOSITORY
// ============================================================

type MessageRepository struct{}

func NewMessageRepository() *MessageRepository {
	return &MessageRepository{}
}

// CreateMessage creates a new message
func (r *MessageRepository) CreateMessage(ctx context.Context, msg *models.Message) (uint64, error) {
	query := `
		INSERT INTO messages (
			conversation_id, sender_id, message_type, message_text,
			reply_to_message_id, status, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	result, err := database.ExecContext(ctx, query,
		msg.ConversationID,
		msg.SenderID,
		msg.MessageType,
		msg.MessageText,
		msg.ReplyToMessageID,
		msg.Status,
		time.Now(),
	)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return uint64(id), nil
}

// GetMessageByID gets a message by ID
func (r *MessageRepository) GetMessageByID(ctx context.Context, id uint64) (*models.Message, error) {
	query := `
		SELECT 
			id, conversation_id, sender_id, message_type, message_text,
			reply_to_message_id, status, is_deleted, created_at,
			delivered_at, read_at
		FROM messages
		WHERE id = ? AND is_deleted = 0
	`

	var msg models.Message
	err := database.QueryRowContext(ctx, query, id).Scan(
		&msg.ID,
		&msg.ConversationID,
		&msg.SenderID,
		&msg.MessageType,
		&msg.MessageText,
		&msg.ReplyToMessageID,
		&msg.Status,
		&msg.IsDeleted,
		&msg.CreatedAt,
		&msg.DeliveredAt,
		&msg.ReadAt,
	)
	if err != nil {
		return nil, err
	}

	return &msg, nil
}

// GetConversationMessages gets messages from a conversation
func (r *MessageRepository) GetConversationMessages(ctx context.Context, conversationID uint64, limit, offset int) ([]*models.Message, int64, error) {
	// Get messages
	query := `
		SELECT 
			id, conversation_id, sender_id, message_type, message_text,
			reply_to_message_id, status, is_deleted, created_at,
			delivered_at, read_at
		FROM messages
		WHERE conversation_id = ? AND is_deleted = 0
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := database.QueryContext(ctx, query, conversationID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var messages []*models.Message
	for rows.Next() {
		var msg models.Message
		err := rows.Scan(
			&msg.ID,
			&msg.ConversationID,
			&msg.SenderID,
			&msg.MessageType,
			&msg.MessageText,
			&msg.ReplyToMessageID,
			&msg.Status,
			&msg.IsDeleted,
			&msg.CreatedAt,
			&msg.DeliveredAt,
			&msg.ReadAt,
		)
		if err != nil {
			return nil, 0, err
		}
		messages = append(messages, &msg)
	}

	// Get total count
	var total int64
	countQuery := `
		SELECT COUNT(*) FROM messages
		WHERE conversation_id = ? AND is_deleted = 0
	`
	err = database.QueryRowContext(ctx, countQuery, conversationID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	return messages, total, nil
}

// GetMessagesBefore gets messages before a specific message ID
func (r *MessageRepository) GetMessagesBefore(ctx context.Context, conversationID uint64, beforeID uint64, limit int) ([]*models.Message, error) {
	query := `
		SELECT 
			id, conversation_id, sender_id, message_type, message_text,
			reply_to_message_id, status, is_deleted, created_at,
			delivered_at, read_at
		FROM messages
		WHERE conversation_id = ? AND id < ? AND is_deleted = 0
		ORDER BY created_at DESC
		LIMIT ?
	`

	rows, err := database.QueryContext(ctx, query, conversationID, beforeID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []*models.Message
	for rows.Next() {
		var msg models.Message
		err := rows.Scan(
			&msg.ID,
			&msg.ConversationID,
			&msg.SenderID,
			&msg.MessageType,
			&msg.MessageText,
			&msg.ReplyToMessageID,
			&msg.Status,
			&msg.IsDeleted,
			&msg.CreatedAt,
			&msg.DeliveredAt,
			&msg.ReadAt,
		)
		if err != nil {
			return nil, err
		}
		messages = append(messages, &msg)
	}

	return messages, nil
}

// UpdateMessageStatus updates the status of a message
func (r *MessageRepository) UpdateMessageStatus(ctx context.Context, messageID uint64, status string) error {
	query := `
		UPDATE messages 
		SET status = ?, 
			delivered_at = CASE WHEN ? = 'DELIVERED' THEN NOW() ELSE delivered_at END,
			read_at = CASE WHEN ? = 'READ' THEN NOW() ELSE read_at END
		WHERE id = ?
	`
	_, err := database.ExecContext(ctx, query, status, status, status, messageID)
	return err
}

// MarkMessagesAsRead marks all messages in a conversation as read for a user
func (r *MessageRepository) MarkMessagesAsRead(ctx context.Context, conversationID, userID uint64) error {
	query := `
		UPDATE messages 
		SET status = 'READ', read_at = NOW()
		WHERE conversation_id = ? 
			AND sender_id != ? 
			AND status != 'READ'
	`
	_, err := database.ExecContext(ctx, query, conversationID, userID)
	return err
}

// GetUnreadCount gets the number of unread messages for a user in a conversation
func (r *MessageRepository) GetUnreadCount(ctx context.Context, conversationID, userID uint64) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM messages
		WHERE conversation_id = ? 
			AND sender_id != ? 
			AND status != 'READ'
			AND is_deleted = 0
	`
	var count int
	err := database.QueryRowContext(ctx, query, conversationID, userID).Scan(&count)
	return count, err
}

// GetTotalUnreadCount gets the total number of unread messages for a user across all conversations
func (r *MessageRepository) GetTotalUnreadCount(ctx context.Context, userID uint64) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM messages m
		INNER JOIN conversation_members cm ON cm.conversation_id = m.conversation_id
		WHERE cm.user_id = ? 
			AND m.sender_id != ? 
			AND m.status != 'READ'
			AND m.is_deleted = 0
			AND cm.left_at IS NULL
	`
	var count int
	err := database.QueryRowContext(ctx, query, userID, userID).Scan(&count)
	return count, err
}

// DeleteMessage soft deletes a message
func (r *MessageRepository) DeleteMessage(ctx context.Context, messageID uint64) error {
	query := "UPDATE messages SET is_deleted = 1 WHERE id = ?"
	_, err := database.ExecContext(ctx, query, messageID)
	return err
}

// ============================================================
// MESSAGE MEDIA REPOSITORY
// ============================================================

type MessageMediaRepository struct{}

func NewMessageMediaRepository() *MessageMediaRepository {
	return &MessageMediaRepository{}
}

// AddMedia adds media to a message
func (r *MessageMediaRepository) AddMedia(ctx context.Context, messageID uint64, mediaType, mediaURL string) error {
	query := `
		INSERT INTO message_media (message_id, media_type, media_url, created_at)
		VALUES (?, ?, ?, ?)
	`
	_, err := database.ExecContext(ctx, query, messageID, mediaType, mediaURL, time.Now())
	return err
}

// GetMediaByMessageID gets all media for a message
func (r *MessageMediaRepository) GetMediaByMessageID(ctx context.Context, messageID uint64) ([]*models.MessageMedia, error) {
	query := `
		SELECT 
			id, message_id, media_type, media_url, thumbnail_url,
			file_name, file_size, mime_type, width, height,
			duration, sort_order, created_at
		FROM message_media
		WHERE message_id = ?
		ORDER BY sort_order
	`

	rows, err := database.QueryContext(ctx, query, messageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var media []*models.MessageMedia
	for rows.Next() {
		var m models.MessageMedia
		err := rows.Scan(
			&m.ID,
			&m.MessageID,
			&m.MediaType,
			&m.MediaURL,
			&m.Thumbnail,
			&m.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		media = append(media, &m)
	}

	return media, nil
}

// GetMessageMedia - Get media for a message
func (r *MessageRepository) GetMessageMedia(ctx context.Context, messageID uint64) ([]models.MessageMedia, error) {
	query := `SELECT id, message_id, media_type, media_url, thumbnail, size, created_at 
	          FROM message_media WHERE message_id = ? ORDER BY id ASC`
	rows, err := database.QueryContext(ctx, query, messageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var media []models.MessageMedia
	for rows.Next() {
		var m models.MessageMedia
		err := rows.Scan(&m.ID, &m.MessageID, &m.MediaType, &m.MediaURL, &m.Thumbnail, &m.FileSize, &m.CreatedAt)
		if err != nil {
			continue
		}
		media = append(media, m)
	}
	return media, nil
}

// SaveMessageMedia - Save media for a message
func (r *MessageRepository) SaveMessageMedia(ctx context.Context, media *models.MessageMedia) error {
	query := `INSERT INTO message_media (message_id, media_type, media_url, thumbnail, size, created_at) 
	          VALUES (?, ?, ?, ?, ?, NOW())`
	_, err := database.ExecContext(ctx, query, media.MessageID, media.MediaType, media.MediaURL, media.Thumbnail, media.FileSize)
	return err
}
