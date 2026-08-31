package repository

import (
	"context"
	"database/sql"
	"time"

	"connecta-backend/database"
	"connecta-backend/models"
)

// ============================================================
// POST REPOSITORY
// ============================================================

type PostRepository struct{}

func NewPostRepository() *PostRepository {
	return &PostRepository{}
}

// CreatePost creates a new post
func (r *PostRepository) CreatePost(ctx context.Context, post *models.Post) (uint64, error) {
	query := `
		INSERT INTO posts (
			user_id, business_page_id, post_type, content, visibility,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	result, err := database.ExecContext(ctx, query,
		post.UserID,
		post.BusinessPageID,
		post.PostType,
		post.Content,
		post.Visibility,
		time.Now(),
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

// GetPostByID gets a post by ID
func (r *PostRepository) GetPostByID(ctx context.Context, id uint64) (*models.Post, error) {
	query := `
		SELECT 
			id, user_id, business_page_id, post_type, content,
			visibility, likes_count, comments_count, shares_count,
			views_count, is_sponsored, is_deleted, created_at, updated_at
		FROM posts
		WHERE id = ? AND is_deleted = 0
	`

	var post models.Post
	err := database.QueryRowContext(ctx, query, id).Scan(
		&post.ID,
		&post.UserID,
		&post.BusinessPageID,
		&post.PostType,
		&post.Content,
		&post.Visibility,
		&post.LikesCount,
		&post.CommentsCount,
		&post.SharesCount,
		&post.ViewsCount,
		&post.IsSponsored,
		&post.IsDeleted,
		&post.CreatedAt,
		&post.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &post, nil
}

// GetPosts gets posts with pagination
func (r *PostRepository) GetPosts(ctx context.Context, userID *uint64, postType string, limit, offset int) ([]*models.Post, int64, error) {
	var args []interface{}
	var conditions []string

	conditions = append(conditions, "is_deleted = 0")

	if userID != nil && *userID > 0 {
		conditions = append(conditions, "user_id = ?")
		args = append(args, *userID)
	}

	if postType != "" {
		conditions = append(conditions, "post_type = ?")
		args = append(args, postType)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + conditions[0]
		for i := 1; i < len(conditions); i++ {
			whereClause += " AND " + conditions[i]
		}
	}

	// Get posts
	query := `
		SELECT 
			id, user_id, business_page_id, post_type, content,
			visibility, likes_count, comments_count, shares_count,
			views_count, is_sponsored, is_deleted, created_at, updated_at
		FROM posts
		` + whereClause + `
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`

	args = append(args, limit, offset)

	rows, err := database.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var posts []*models.Post
	for rows.Next() {
		var post models.Post
		err := rows.Scan(
			&post.ID,
			&post.UserID,
			&post.BusinessPageID,
			&post.PostType,
			&post.Content,
			&post.Visibility,
			&post.LikesCount,
			&post.CommentsCount,
			&post.SharesCount,
			&post.ViewsCount,
			&post.IsSponsored,
			&post.IsDeleted,
			&post.CreatedAt,
			&post.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		posts = append(posts, &post)
	}

	// Get total count
	countQuery := "SELECT COUNT(*) FROM posts " + whereClause
	var total int64
	countArgs := args[:len(args)-2] // Remove limit and offset
	err = database.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	return posts, total, nil
}

// GetFeed gets posts from followed users
func (r *PostRepository) GetFeed(ctx context.Context, userID uint64, limit, offset int) ([]*models.Post, int64, error) {
	// Get posts from followed users
	query := `
		SELECT 
			p.id, p.user_id, p.business_page_id, p.post_type, p.content,
			p.visibility, p.likes_count, p.comments_count, p.shares_count,
			p.views_count, p.is_sponsored, p.is_deleted, p.created_at, p.updated_at
		FROM posts p
		WHERE p.is_deleted = 0 
		AND p.visibility IN ('PUBLIC', 'FRIENDS')
		AND (
			p.user_id = ?
			OR p.user_id IN (
				SELECT following_id FROM follows WHERE follower_id = ?
			)
		)
		ORDER BY 
			p.is_sponsored DESC,
			p.created_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := database.QueryContext(ctx, query, userID, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var posts []*models.Post
	for rows.Next() {
		var post models.Post
		err := rows.Scan(
			&post.ID,
			&post.UserID,
			&post.BusinessPageID,
			&post.PostType,
			&post.Content,
			&post.Visibility,
			&post.LikesCount,
			&post.CommentsCount,
			&post.SharesCount,
			&post.ViewsCount,
			&post.IsSponsored,
			&post.IsDeleted,
			&post.CreatedAt,
			&post.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		posts = append(posts, &post)
	}

	// Get total count
	var total int64
	countQuery := `
		SELECT COUNT(*)
		FROM posts p
		WHERE p.is_deleted = 0 
		AND p.visibility IN ('PUBLIC', 'FRIENDS')
		AND (
			p.user_id = ?
			OR p.user_id IN (
				SELECT following_id FROM follows WHERE follower_id = ?
			)
		)
	`
	err = database.QueryRowContext(ctx, countQuery, userID, userID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	return posts, total, nil
}

// UpdatePost updates a post
func (r *PostRepository) UpdatePost(ctx context.Context, post *models.Post) error {
	query := `
		UPDATE posts 
		SET content = ?, visibility = ?, updated_at = ?
		WHERE id = ?
	`
	_, err := database.ExecContext(ctx, query,
		post.Content,
		post.Visibility,
		time.Now(),
		post.ID,
	)
	return err
}

// DeletePost soft deletes a post
func (r *PostRepository) DeletePost(ctx context.Context, id uint64) error {
	query := "UPDATE posts SET is_deleted = 1, updated_at = ? WHERE id = ?"
	_, err := database.ExecContext(ctx, query, time.Now(), id)
	return err
}

// IncrementViews increments the view count of a post
func (r *PostRepository) IncrementViews(ctx context.Context, id uint64) error {
	query := "UPDATE posts SET views_count = views_count + 1 WHERE id = ?"
	_, err := database.ExecContext(ctx, query, id)
	return err
}

// ============================================================
// POST MEDIA REPOSITORY
// ============================================================

type PostMediaRepository struct{}

func NewPostMediaRepository() *PostMediaRepository {
	return &PostMediaRepository{}
}

// AddMedia adds media to a post
func (r *PostMediaRepository) AddMedia(ctx context.Context, media *models.PostMedia) error {
	query := `
		INSERT INTO post_media (
			post_id, media_type, media_url, thumbnail_url,
			width, height, duration_seconds, sort_order, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := database.ExecContext(ctx, query,
		media.PostID,
		media.MediaType,
		media.MediaURL,
		media.ThumbnailURL,
		media.Width,
		media.Height,
		media.Duration,
		media.SortOrder,
		time.Now(),
	)
	return err
}

// GetMediaByPostID gets all media for a post
func (r *PostMediaRepository) GetMediaByPostID(ctx context.Context, postID uint64) ([]*models.PostMedia, error) {
	query := `
		SELECT 
			id, post_id, media_type, media_url, thumbnail_url,
			width, height, duration_seconds, sort_order, created_at
		FROM post_media
		WHERE post_id = ?
		ORDER BY sort_order
	`

	rows, err := database.QueryContext(ctx, query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var media []*models.PostMedia
	for rows.Next() {
		var m models.PostMedia
		err := rows.Scan(
			&m.ID,
			&m.PostID,
			&m.MediaType,
			&m.MediaURL,
			&m.ThumbnailURL,
			&m.Width,
			&m.Height,
			&m.Duration,
			&m.SortOrder,
			&m.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		media = append(media, &m)
	}

	return media, nil
}

// DeleteMedia deletes media from a post
func (r *PostMediaRepository) DeleteMedia(ctx context.Context, postID uint64) error {
	query := "DELETE FROM post_media WHERE post_id = ?"
	_, err := database.ExecContext(ctx, query, postID)
	return err
}

// ============================================================
// POST REACTION REPOSITORY
// ============================================================

type PostReactionRepository struct{}

func NewPostReactionRepository() *PostReactionRepository {
	return &PostReactionRepository{}
}

// AddReaction adds a reaction to a post
func (r *PostReactionRepository) AddReaction(ctx context.Context, reaction *models.PostReaction) error {
	// Check if reaction exists
	var exists bool
	checkQuery := "SELECT EXISTS(SELECT 1 FROM post_reactions WHERE post_id = ? AND user_id = ?)"
	err := database.QueryRowContext(ctx, checkQuery, reaction.PostID, reaction.UserID).Scan(&exists)
	if err != nil {
		return err
	}

	if exists {
		// Update existing reaction
		updateQuery := "UPDATE post_reactions SET reaction_type = ?, created_at = ? WHERE post_id = ? AND user_id = ?"
		_, err = database.ExecContext(ctx, updateQuery, reaction.ReactionType, time.Now(), reaction.PostID, reaction.UserID)
		return err
	}

	// Insert new reaction
	query := `
		INSERT INTO post_reactions (post_id, user_id, reaction_type, created_at)
		VALUES (?, ?, ?, ?)
	`
	_, err = database.ExecContext(ctx, query, reaction.PostID, reaction.UserID, reaction.ReactionType, time.Now())
	if err != nil {
		return err
	}

	// Increment likes count
	updateQuery := "UPDATE posts SET likes_count = likes_count + 1 WHERE id = ?"
	_, err = database.ExecContext(ctx, updateQuery, reaction.PostID)
	return err
}

// RemoveReaction removes a reaction from a post
func (r *PostReactionRepository) RemoveReaction(ctx context.Context, postID, userID uint64) error {
	query := "DELETE FROM post_reactions WHERE post_id = ? AND user_id = ?"
	result, err := database.ExecContext(ctx, query, postID, userID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected > 0 {
		// Decrement likes count
		updateQuery := "UPDATE posts SET likes_count = likes_count - 1 WHERE id = ? AND likes_count > 0"
		_, err = database.ExecContext(ctx, updateQuery, postID)
		if err != nil {
			return err
		}
	}

	return nil
}

// GetUserReaction gets a user's reaction to a post
func (r *PostReactionRepository) GetUserReaction(ctx context.Context, postID, userID uint64) (string, error) {
	query := "SELECT reaction_type FROM post_reactions WHERE post_id = ? AND user_id = ?"
	var reactionType string
	err := database.QueryRowContext(ctx, query, postID, userID).Scan(&reactionType)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return reactionType, nil
}

// GetReactionCounts gets all reaction counts for a post
func (r *PostReactionRepository) GetReactionCounts(ctx context.Context, postID uint64) (map[string]int, error) {
	query := `
		SELECT reaction_type, COUNT(*) as count
		FROM post_reactions
		WHERE post_id = ?
		GROUP BY reaction_type
	`

	rows, err := database.QueryContext(ctx, query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := make(map[string]int)
	for rows.Next() {
		var reactionType string
		var count int
		err := rows.Scan(&reactionType, &count)
		if err != nil {
			return nil, err
		}
		counts[reactionType] = count
	}

	return counts, nil
}

// ============================================================
// POST COMMENT REPOSITORY
// ============================================================

type PostCommentRepository struct{}

func NewPostCommentRepository() *PostCommentRepository {
	return &PostCommentRepository{}
}

// CreateComment creates a new comment
func (r *PostCommentRepository) CreateComment(ctx context.Context, comment *models.PostComment) (uint64, error) {
	query := `
		INSERT INTO post_comments (
			post_id, user_id, parent_comment_id, comment_text, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?)
	`

	result, err := database.ExecContext(ctx, query,
		comment.PostID,
		comment.UserID,
		comment.ParentCommentID,
		comment.CommentText,
		time.Now(),
		time.Now(),
	)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	// Increment comments count
	updateQuery := "UPDATE posts SET comments_count = comments_count + 1 WHERE id = ?"
	_, err = database.ExecContext(ctx, updateQuery, comment.PostID)
	if err != nil {
		return 0, err
	}

	return uint64(id), nil
}

// GetCommentsByPostID gets all comments for a post
func (r *PostCommentRepository) GetCommentsByPostID(ctx context.Context, postID uint64, limit, offset int) ([]*models.PostComment, int64, error) {
	// Get top-level comments only
	query := `
		SELECT 
			id, post_id, user_id, parent_comment_id, comment_text,
			likes_count, is_deleted, created_at, updated_at
		FROM post_comments
		WHERE post_id = ? AND parent_comment_id IS NULL AND is_deleted = 0
		ORDER BY created_at ASC
		LIMIT ? OFFSET ?
	`

	rows, err := database.QueryContext(ctx, query, postID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var comments []*models.PostComment
	for rows.Next() {
		var comment models.PostComment
		err := rows.Scan(
			&comment.ID,
			&comment.PostID,
			&comment.UserID,
			&comment.ParentCommentID,
			&comment.CommentText,
			&comment.LikesCount,
			&comment.IsDeleted,
			&comment.CreatedAt,
			&comment.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		comments = append(comments, &comment)
	}

	// Get total count
	var total int64
	countQuery := `
		SELECT COUNT(*) FROM post_comments
		WHERE post_id = ? AND parent_comment_id IS NULL AND is_deleted = 0
	`
	err = database.QueryRowContext(ctx, countQuery, postID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	return comments, total, nil
}

// GetReplies gets replies to a comment
func (r *PostCommentRepository) GetReplies(ctx context.Context, commentID uint64, limit, offset int) ([]*models.PostComment, error) {
	query := `
		SELECT 
			id, post_id, user_id, parent_comment_id, comment_text,
			likes_count, is_deleted, created_at, updated_at
		FROM post_comments
		WHERE parent_comment_id = ? AND is_deleted = 0
		ORDER BY created_at ASC
		LIMIT ? OFFSET ?
	`

	rows, err := database.QueryContext(ctx, query, commentID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []*models.PostComment
	for rows.Next() {
		var comment models.PostComment
		err := rows.Scan(
			&comment.ID,
			&comment.PostID,
			&comment.UserID,
			&comment.ParentCommentID,
			&comment.CommentText,
			&comment.LikesCount,
			&comment.IsDeleted,
			&comment.CreatedAt,
			&comment.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		comments = append(comments, &comment)
	}

	return comments, nil
}

// DeleteComment soft deletes a comment
func (r *PostCommentRepository) DeleteComment(ctx context.Context, id uint64) error {
	query := "UPDATE post_comments SET is_deleted = 1 WHERE id = ?"
	_, err := database.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	// Get post ID
	var postID uint64
	getQuery := "SELECT post_id FROM post_comments WHERE id = ?"
	err = database.QueryRowContext(ctx, getQuery, id).Scan(&postID)
	if err != nil {
		return err
	}

	// Decrement comments count
	updateQuery := "UPDATE posts SET comments_count = comments_count - 1 WHERE id = ? AND comments_count > 0"
	_, err = database.ExecContext(ctx, updateQuery, postID)
	return err
}

// ============================================================
// SAVED POST REPOSITORY
// ============================================================

type SavedPostRepository struct{}

func NewSavedPostRepository() *SavedPostRepository {
	return &SavedPostRepository{}
}

// SavePost saves a post for a user
func (r *SavedPostRepository) SavePost(ctx context.Context, userID, postID uint64) error {
	query := "INSERT INTO saved_posts (user_id, post_id, created_at) VALUES (?, ?, ?)"
	_, err := database.ExecContext(ctx, query, userID, postID, time.Now())
	return err
}

// UnsavePost removes a saved post
func (r *SavedPostRepository) UnsavePost(ctx context.Context, userID, postID uint64) error {
	query := "DELETE FROM saved_posts WHERE user_id = ? AND post_id = ?"
	_, err := database.ExecContext(ctx, query, userID, postID)
	return err
}

// IsSaved checks if a post is saved by a user
func (r *SavedPostRepository) IsSaved(ctx context.Context, userID, postID uint64) (bool, error) {
	query := "SELECT EXISTS(SELECT 1 FROM saved_posts WHERE user_id = ? AND post_id = ?)"
	var exists bool
	err := database.QueryRowContext(ctx, query, userID, postID).Scan(&exists)
	return exists, err
}

// GetSavedPosts gets all saved posts for a user
func (r *SavedPostRepository) GetSavedPosts(ctx context.Context, userID uint64, limit, offset int) ([]uint64, int64, error) {
	query := `
		SELECT post_id
		FROM saved_posts
		WHERE user_id = ?
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := database.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var postIDs []uint64
	for rows.Next() {
		var postID uint64
		err := rows.Scan(&postID)
		if err != nil {
			return nil, 0, err
		}
		postIDs = append(postIDs, postID)
	}

	// Get total count
	var total int64
	countQuery := "SELECT COUNT(*) FROM saved_posts WHERE user_id = ?"
	err = database.QueryRowContext(ctx, countQuery, userID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	return postIDs, total, nil
}
