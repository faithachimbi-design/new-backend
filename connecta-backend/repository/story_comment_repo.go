package repository

import (
	"context"
	"log"
	"time"

	"connecta-backend/database"
	"connecta-backend/models"
)

type StoryCommentRepository struct{}

func (r *StoryCommentRepository) Create(ctx context.Context, comment *models.StoryComment) error {
	log.Printf("📝 Creating story comment for story %d by user %d", comment.StoryID, comment.UserID)

	query := `INSERT INTO story_comments (story_id, user_id, content, created_at) 
	          VALUES (?, ?, ?, ?)`
	result, err := database.ExecContext(ctx, query,
		comment.StoryID, comment.UserID, comment.Content, time.Now())
	if err != nil {
		log.Printf("❌ Database error: %v", err)
		return err
	}
	id, _ := result.LastInsertId()
	comment.ID = uint64(id)

	// Increment comments_count on story
	_, _ = database.ExecContext(ctx,
		`UPDATE stories SET comments_count = comments_count + 1 WHERE id = ?`,
		comment.StoryID)

	log.Printf("✅ Story comment created with ID: %d", comment.ID)
	return nil
}

func (r *StoryCommentRepository) GetByStoryID(ctx context.Context, storyID uint64) ([]models.StoryComment, error) {
	log.Printf("📝 Getting comments for story %d", storyID)

	query := `SELECT sc.id, sc.story_id, sc.user_id, sc.content, sc.created_at,
	          u.username, u.name, u.avatar_url
	          FROM story_comments sc
	          JOIN users u ON u.id = sc.user_id
	          WHERE sc.story_id = ?
	          ORDER BY sc.created_at ASC`

	rows, err := database.QueryContext(ctx, query, storyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []models.StoryComment
	for rows.Next() {
		var c models.StoryComment
		err := rows.Scan(&c.ID, &c.StoryID, &c.UserID, &c.Content, &c.CreatedAt,
			&c.Username, &c.Name, &c.AvatarURL)
		if err != nil {
			log.Printf("⚠️ Scan error: %v", err)
			continue
		}
		comments = append(comments, c)
	}
	return comments, nil
}

func (r *StoryCommentRepository) Delete(ctx context.Context, commentID uint64, userID uint64) error {
	log.Printf("📝 Deleting story comment %d", commentID)
	
	// Get story_id first to update count
	var storyID uint64
	query := `SELECT story_id FROM story_comments WHERE id = ?`
	err := database.QueryRowContext(ctx, query, commentID).Scan(&storyID)
	if err != nil {
		return err
	}

	query = `DELETE FROM story_comments WHERE id = ? AND user_id = ?`
	_, err = database.ExecContext(ctx, query, commentID, userID)
	if err != nil {
		return err
	}

	// Decrement comments_count on story
	_, _ = database.ExecContext(ctx,
		`UPDATE stories SET comments_count = comments_count - 1 WHERE id = ? AND comments_count > 0`,
		storyID)

	return nil
}
