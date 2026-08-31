package repository

import (
	"context"
	"log"
	"time"

	"connecta-backend/database"
	"connecta-backend/models"
)

type StoryRepository struct{}

func (r *StoryRepository) Create(ctx context.Context, story *models.Story) error {
	log.Printf("📝 Creating story for user %d", story.UserID)

	query := `INSERT INTO stories (user_id, media_url, media_type, caption, expires_at, created_at) 
	          VALUES (?, ?, ?, ?, ?, ?)`
	result, err := database.ExecContext(ctx, query,
		story.UserID, story.MediaURL, story.MediaType,
		story.Caption, story.ExpiresAt, time.Now())
	if err != nil {
		log.Printf("❌ Database error: %v", err)
		return err
	}
	id, _ := result.LastInsertId()
	story.ID = uint64(id)
	log.Printf("✅ Story created with ID: %d", story.ID)
	return nil
}

func (r *StoryRepository) GetActiveStories(ctx context.Context) ([]models.Story, error) {
	log.Println("📝 Getting active stories")
	query := `SELECT s.id, s.user_id, s.media_url, s.media_type, s.caption, s.expires_at, s.created_at,
	          u.username, u.name, u.avatar_url
	          FROM stories s
	          JOIN users u ON u.id = s.user_id
	          WHERE s.expires_at > NOW()
	          ORDER BY s.created_at DESC`

	rows, err := database.QueryContext(ctx, query)
	if err != nil {
		log.Printf("❌ Query error: %v", err)
		return nil, err
	}
	defer rows.Close()

	var stories []models.Story
	for rows.Next() {
		var s models.Story
		err := rows.Scan(&s.ID, &s.UserID, &s.MediaURL, &s.MediaType, &s.Caption,
			&s.ExpiresAt, &s.CreatedAt, &s.Username, &s.Name, &s.AvatarURL)
		if err != nil {
			log.Printf("⚠️ Scan error: %v", err)
			continue
		}
		stories = append(stories, s)
	}
	log.Printf("✅ Found %d stories", len(stories))
	return stories, nil
}

func (r *StoryRepository) GetUserStories(ctx context.Context, userID uint64) ([]models.Story, error) {
	log.Printf("📝 Getting stories for user %d", userID)
	query := `SELECT id, user_id, media_url, media_type, caption, expires_at, created_at 
	          FROM stories 
	          WHERE user_id = ? AND expires_at > NOW() 
	          ORDER BY created_at DESC`

	rows, err := database.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stories []models.Story
	for rows.Next() {
		var s models.Story
		err := rows.Scan(&s.ID, &s.UserID, &s.MediaURL, &s.MediaType, &s.Caption, &s.ExpiresAt, &s.CreatedAt)
		if err != nil {
			continue
		}
		stories = append(stories, s)
	}
	return stories, nil
}

func (r *StoryRepository) Delete(ctx context.Context, storyID uint64, userID uint64) error {
	log.Printf("📝 Deleting story %d for user %d", storyID, userID)
	query := `DELETE FROM stories WHERE id = ? AND user_id = ?`
	_, err := database.ExecContext(ctx, query, storyID, userID)
	if err != nil {
		log.Printf("❌ Delete error: %v", err)
	}
	return err
}

func (r *StoryRepository) DeleteExpired(ctx context.Context) error {
	log.Println("📝 Deleting expired stories")
	query := `DELETE FROM stories WHERE expires_at <= NOW()`
	_, err := database.ExecContext(ctx, query)
	return err
}
