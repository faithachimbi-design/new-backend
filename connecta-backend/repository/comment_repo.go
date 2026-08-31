package repository

import (
	"context"
	"database/sql"
	"log"
	"time"

	"connecta-backend/database"
	"connecta-backend/models"
)

type CommentRepository struct{}

func (r *CommentRepository) Create(ctx context.Context, comment *models.Comment) error {
	log.Printf("📝 Creating comment for post %d by user %d", comment.PostID, comment.UserID)

	// Handle parent_id properly - use nil if 0
	var parentID interface{}
	if comment.ParentID != nil && *comment.ParentID > 0 {
		parentID = *comment.ParentID
	} else {
		parentID = nil
	}

	query := `INSERT INTO comments (post_id, user_id, parent_id, content, created_at, updated_at) 
	          VALUES (?, ?, ?, ?, ?, ?)`
	result, err := database.ExecContext(ctx, query,
		comment.PostID, comment.UserID,
		parentID, comment.Content,
		time.Now(), time.Now())
	if err != nil {
		log.Printf("❌ Database error: %v", err)
		return err
	}
	id, _ := result.LastInsertId()
	comment.ID = uint64(id)

	// If this is a reply, increment replies_count on parent comment
	if comment.ParentID != nil && *comment.ParentID > 0 {
		updateQuery := `UPDATE comments SET replies_count = replies_count + 1 WHERE id = ?`
		_, err = database.ExecContext(ctx, updateQuery, *comment.ParentID)
		if err != nil {
			log.Printf("⚠️ Failed to update replies_count: %v", err)
		}
	}

	// Increment comments_count on post
	_, _ = database.ExecContext(ctx,
		`UPDATE posts SET comments_count = comments_count + 1 WHERE id = ?`,
		comment.PostID)

	log.Printf("✅ Comment created with ID: %d", comment.ID)
	return nil
}

func (r *CommentRepository) GetByPostID(ctx context.Context, postID uint64, limit, offset int) ([]models.Comment, error) {
	log.Printf("📝 Getting comments for post %d", postID)

	query := `SELECT c.id, c.post_id, c.user_id, c.parent_id, c.content, c.likes, c.replies_count, c.is_deleted, c.created_at, c.updated_at,
	          u.username, u.name, u.avatar_url
	          FROM comments c
	          JOIN users u ON u.id = c.user_id
	          WHERE c.post_id = ? AND c.parent_id IS NULL AND c.is_deleted = 0
	          ORDER BY c.created_at DESC
	          LIMIT ? OFFSET ?`

	rows, err := database.QueryContext(ctx, query, postID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []models.Comment
	for rows.Next() {
		var c models.Comment
		var parentID sql.NullInt64
		err := rows.Scan(&c.ID, &c.PostID, &c.UserID, &parentID, &c.Content,
			&c.Likes, &c.RepliesCount, &c.IsDeleted, &c.CreatedAt, &c.UpdatedAt,
			&c.Username, &c.Name, &c.AvatarURL)
		if err != nil {
			log.Printf("⚠️ Scan error: %v", err)
			continue
		}
		if parentID.Valid {
			val := uint64(parentID.Int64)
			c.ParentID = &val
		}
		comments = append(comments, c)
	}
	return comments, nil
}

func (r *CommentRepository) GetReplies(ctx context.Context, commentID uint64) ([]models.Comment, error) {
	log.Printf("📝 Getting replies for comment %d", commentID)

	query := `SELECT c.id, c.post_id, c.user_id, c.parent_id, c.content, c.likes, c.replies_count, c.is_deleted, c.created_at, c.updated_at,
	          u.username, u.name, u.avatar_url
	          FROM comments c
	          JOIN users u ON u.id = c.user_id
	          WHERE c.parent_id = ? AND c.is_deleted = 0
	          ORDER BY c.created_at ASC`

	rows, err := database.QueryContext(ctx, query, commentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var replies []models.Comment
	for rows.Next() {
		var c models.Comment
		var parentID sql.NullInt64
		err := rows.Scan(&c.ID, &c.PostID, &c.UserID, &parentID, &c.Content,
			&c.Likes, &c.RepliesCount, &c.IsDeleted, &c.CreatedAt, &c.UpdatedAt,
			&c.Username, &c.Name, &c.AvatarURL)
		if err != nil {
			continue
		}
		if parentID.Valid {
			val := uint64(parentID.Int64)
			c.ParentID = &val
		}
		replies = append(replies, c)
	}
	return replies, nil
}

func (r *CommentRepository) Delete(ctx context.Context, id uint64) error {
	log.Printf("📝 Deleting comment %d", id)
	query := `UPDATE comments SET is_deleted = 1, updated_at = ? WHERE id = ?`
	_, err := database.ExecContext(ctx, query, time.Now(), id)
	return err
}
