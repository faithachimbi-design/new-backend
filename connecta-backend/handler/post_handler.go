package handler

import (
	"context"
	"database/sql"
	"strconv"
	"strings"
	"time"

	"connecta-backend/database"
	"connecta-backend/utils"
	"github.com/gin-gonic/gin"
)

// ============================================================
// CREATE POST
// ============================================================

func CreatePost(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Unauthorized")
		return
	}

	var req struct {
		Content        string  `json:"content" binding:"required"`
		PostType       string  `json:"post_type"`
		Visibility     string  `json:"visibility"`
		MediaURLs      []string `json:"media_urls"`
		BusinessPageID *uint64 `json:"business_page_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	// Set defaults
	if req.PostType == "" {
		req.PostType = "TEXT"
	}

	if req.Visibility == "" {
		req.Visibility = "PUBLIC"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Insert post
	query := `
		INSERT INTO posts (
			user_id,
			business_page_id,
			post_type,
			content,
			visibility,
			created_at,
			updated_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	now := time.Now()

	result, err := database.ExecContext(
		ctx,
		query,
		userID,
		req.BusinessPageID,
		req.PostType,
		req.Content,
		req.Visibility,
		now,
		now,
	)

	if err != nil {
		utils.InternalServerError(c, "Failed to create post")
		return
	}

	postID, err := result.LastInsertId()
	if err != nil {
		utils.InternalServerError(c, "Failed to get created post ID")
		return
	}

	// ========================================================
	// INSERT MEDIA
	// ========================================================

	if len(req.MediaURLs) > 0 {
		mediaQuery := `
			INSERT INTO post_media (
				post_id,
				media_type,
				media_url,
				sort_order,
				created_at
			)
			VALUES (?, ?, ?, ?, ?)
		`

		for i, url := range req.MediaURLs {
			mediaType := "IMAGE"

			lowerURL := strings.ToLower(url)

			if strings.Contains(lowerURL, ".mp4") ||
				strings.Contains(lowerURL, ".mov") ||
				strings.Contains(lowerURL, ".avi") ||
				strings.Contains(lowerURL, ".mkv") ||
				strings.Contains(lowerURL, ".webm") {
				mediaType = "VIDEO"
			}

			if strings.Contains(lowerURL, ".mp3") ||
				strings.Contains(lowerURL, ".wav") ||
				strings.Contains(lowerURL, ".m4a") ||
				strings.Contains(lowerURL, ".aac") {
				mediaType = "AUDIO"
			}

			_, mediaErr := database.ExecContext(
				ctx,
				mediaQuery,
				postID,
				mediaType,
				url,
				i,
				time.Now(),
			)

			if mediaErr != nil {
				// Continue even if one media item fails.
			}
		}
	}

	// ========================================================
	// UPDATE USER POST COUNT
	// ========================================================

	updateQuery := `
		UPDATE users
		SET posts_count = posts_count + 1
		WHERE id = ?
	`

	_, err = database.ExecContext(ctx, updateQuery, userID)
	if err != nil {
		// Continue even if counter update fails.
	}

	// ========================================================
	// GET CREATED POST
	// ========================================================

	post, err := getPostByID(ctx, uint64(postID))
	if err != nil {
		utils.SuccessWithMessage(c, "Post created successfully", gin.H{
			"id": postID,
		})
		return
	}

	utils.SuccessWithMessage(c, "Post created successfully", post)
}

// ============================================================
// GET POSTS
// ============================================================

func GetPosts(c *gin.Context) {
	// Pagination
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	if page < 1 {
		page = 1
	}

	if limit < 1 || limit > 100 {
		limit = 20
	}

	offset := (page - 1) * limit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// ========================================================
	// GET POSTS
	// ========================================================

	query := `
		SELECT
			p.id,
			p.user_id,
			p.business_page_id,
			p.post_type,
			p.content,
			p.visibility,
			p.likes_count,
			p.comments_count,
			p.shares_count,
			p.views_count,
			p.is_sponsored,
			p.is_deleted,
			p.created_at,
			p.updated_at,
			u.username,
			u.name,
			u.avatar_url,
			u.verification_status
		FROM posts p
		JOIN users u ON u.id = p.user_id
		WHERE p.is_deleted = 0
		ORDER BY p.created_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := database.QueryContext(
		ctx,
		query,
		limit,
		offset,
	)

	if err != nil {
		utils.InternalServerError(c, "Failed to get posts")
		return
	}

	defer rows.Close()

	var posts []gin.H

	for rows.Next() {
		var (
			id                 sql.NullInt64
			postUserID         sql.NullInt64
			businessPageID     sql.NullInt64
			postType           string
			content            string
			visibility         string
			likesCount         uint32
			commentsCount      uint32
			sharesCount        uint32
			viewsCount         uint64
			isSponsored        bool
			isDeleted          bool
			createdAt          time.Time
			updatedAt          time.Time
			username           string
			name               string
			avatarURL          string
			verificationStatus string
		)

		err := rows.Scan(
			&id,
			&postUserID,
			&businessPageID,
			&postType,
			&content,
			&visibility,
			&likesCount,
			&commentsCount,
			&sharesCount,
			&viewsCount,
			&isSponsored,
			&isDeleted,
			&createdAt,
			&updatedAt,
			&username,
			&name,
			&avatarURL,
			&verificationStatus,
		)

		if err != nil {
			continue
		}

		post := gin.H{
			"id":               id.Int64,
			"user_id":          postUserID.Int64,
			"business_page_id": businessPageID.Int64,
			"post_type":        postType,
			"content":          content,
			"visibility":       visibility,
			"likes_count":      likesCount,
			"comments_count":   commentsCount,
			"shares_count":     sharesCount,
			"views_count":      viewsCount,
			"is_sponsored":     isSponsored,
			"is_deleted":       isDeleted,
			"created_at":       createdAt,
			"updated_at":       updatedAt,
			"user": gin.H{
				"username":            username,
				"name":                name,
				"avatar_url":          avatarURL,
				"verification_status": verificationStatus,
			},
		}

		// ====================================================
		// GET POST MEDIA
		// ====================================================

		mediaQuery := `
			SELECT
				id,
				media_type,
				media_url,
				thumbnail_url,
				sort_order
			FROM post_media
			WHERE post_id = ?
			ORDER BY sort_order
		`

		mediaRows, mediaErr := database.QueryContext(
			ctx,
			mediaQuery,
			id.Int64,
		)

		if mediaErr == nil {
			var media []gin.H

			for mediaRows.Next() {
				var (
					mediaID      int64
					mediaType    string
					mediaURL     string
					thumbnailURL string
					sortOrder    int
				)

				scanErr := mediaRows.Scan(
					&mediaID,
					&mediaType,
					&mediaURL,
					&thumbnailURL,
					&sortOrder,
				)

				if scanErr != nil {
					continue
				}

				media = append(media, gin.H{
					"id":            mediaID,
					"media_type":    mediaType,
					"media_url":     mediaURL,
					"thumbnail_url": thumbnailURL,
					"sort_order":    sortOrder,
				})
			}

			mediaRows.Close()

			if media == nil {
				media = []gin.H{}
			}

			post["media"] = media
		}

		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		utils.InternalServerError(c, "Failed while reading posts")
		return
	}

	// ========================================================
	// TOTAL COUNT
	// ========================================================

	var total int64

	countQuery := `
		SELECT COUNT(*)
		FROM posts
		WHERE is_deleted = 0
	`

	if err := database.QueryRowContext(
		ctx,
		countQuery,
	).Scan(&total); err != nil {
		utils.InternalServerError(c, "Failed to count posts")
		return
	}

	totalPages := int64(0)

	if limit > 0 {
		totalPages = (total + int64(limit) - 1) / int64(limit)
	}

	if posts == nil {
		posts = []gin.H{}
	}

	utils.SuccessResponse(c, gin.H{
		"posts": posts,
		"pagination": gin.H{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": totalPages,
		},
	})
}

// ============================================================
// GET POST BY ID
// ============================================================

func GetPostByID(c *gin.Context) {
	id := c.Param("id")

	postID, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid post ID")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	post, err := getPostByID(ctx, postID)

	if err != nil {
		if err == sql.ErrNoRows {
			utils.NotFound(c, "Post not found")
			return
		}

		utils.InternalServerError(c, "Failed to get post")
		return
	}

	// Increment view count
	updateQuery := `
		UPDATE posts
		SET views_count = views_count + 1
		WHERE id = ?
	`

	_, _ = database.ExecContext(
		ctx,
		updateQuery,
		postID,
	)

	utils.SuccessResponse(c, post)
}

// ============================================================
// UPDATE POST
// ============================================================

func UpdatePost(c *gin.Context) {
	userID, exists := c.Get("user_id")

	if !exists {
		utils.Unauthorized(c, "Unauthorized")
		return
	}

	id := c.Param("id")

	postID, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid post ID")
		return
	}

	var req struct {
		Content    string `json:"content"`
		Visibility string `json:"visibility"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// ========================================================
	// CHECK POST OWNER
	// ========================================================

	var postUserID uint64

	checkQuery := `
		SELECT user_id
		FROM posts
		WHERE id = ?
		AND is_deleted = 0
	`

	err = database.QueryRowContext(
		ctx,
		checkQuery,
		postID,
	).Scan(&postUserID)

	if err != nil {
		if err == sql.ErrNoRows {
			utils.NotFound(c, "Post not found")
			return
		}

		utils.InternalServerError(c, "Failed to check post")
		return
	}

	// ========================================================
	// CHECK PERMISSION
	// ========================================================

	accountType, _ := c.Get("account_type")

	if postUserID != userID && accountType != "ADMIN" {
		utils.Unauthorized(
			c,
			"You don't have permission to update this post",
		)
		return
	}

	// ========================================================
	// BUILD UPDATE QUERY
	// ========================================================

	var updates []string
	var args []interface{}

	if req.Content != "" {
		updates = append(updates, "content = ?")
		args = append(args, req.Content)
	}

	if req.Visibility != "" {
		updates = append(updates, "visibility = ?")
		args = append(args, req.Visibility)
	}

	if len(updates) == 0 {
		utils.BadRequest(c, "No fields to update")
		return
	}

	updates = append(updates, "updated_at = ?")
	args = append(args, time.Now())

	args = append(args, postID)

	query := `
		UPDATE posts
		SET ` + strings.Join(updates, ", ") + `
		WHERE id = ?
	`

	_, err = database.ExecContext(
		ctx,
		query,
		args...,
	)

	if err != nil {
		utils.InternalServerError(c, "Failed to update post")
		return
	}

	utils.SuccessWithMessage(
		c,
		"Post updated successfully",
		nil,
	)
}

// ============================================================
// DELETE POST
// ============================================================

func DeletePost(c *gin.Context) {
	userID, exists := c.Get("user_id")

	if !exists {
		utils.Unauthorized(c, "Unauthorized")
		return
	}

	id := c.Param("id")

	postID, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid post ID")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// ========================================================
	// CHECK POST OWNER
	// ========================================================

	var postUserID uint64

	checkQuery := `
		SELECT user_id
		FROM posts
		WHERE id = ?
		AND is_deleted = 0
	`

	err = database.QueryRowContext(
		ctx,
		checkQuery,
		postID,
	).Scan(&postUserID)

	if err != nil {
		if err == sql.ErrNoRows {
			utils.NotFound(c, "Post not found")
			return
		}

		utils.InternalServerError(c, "Failed to check post")
		return
	}

	// ========================================================
	// CHECK PERMISSION
	// ========================================================

	accountType, _ := c.Get("account_type")

	if postUserID != userID && accountType != "ADMIN" {
		utils.Unauthorized(
			c,
			"You don't have permission to delete this post",
		)
		return
	}

	// ========================================================
	// SOFT DELETE
	// ========================================================

	query := `
		UPDATE posts
		SET
			is_deleted = 1,
			updated_at = ?
		WHERE id = ?
	`

	_, err = database.ExecContext(
		ctx,
		query,
		time.Now(),
		postID,
	)

	if err != nil {
		utils.InternalServerError(c, "Failed to delete post")
		return
	}

	// ========================================================
	// UPDATE USER POST COUNT
	// ========================================================

	updateQuery := `
		UPDATE users
		SET posts_count = CASE
			WHEN posts_count > 0 THEN posts_count - 1
			ELSE 0
		END
		WHERE id = ?
	`

	_, _ = database.ExecContext(
		ctx,
		updateQuery,
		postUserID,
	)

	utils.SuccessWithMessage(
		c,
		"Post deleted successfully",
		nil,
	)
}

// ============================================================
// GET FEED
// ============================================================

func GetFeed(c *gin.Context) {
	userID, exists := c.Get("user_id")

	if !exists {
		utils.Unauthorized(c, "Unauthorized")
		return
	}

	// ========================================================
	// PAGINATION
	// ========================================================

	page, _ := strconv.Atoi(
		c.DefaultQuery("page", "1"),
	)

	limit, _ := strconv.Atoi(
		c.DefaultQuery("limit", "20"),
	)

	if page < 1 {
		page = 1
	}

	if limit < 1 || limit > 100 {
		limit = 20
	}

	offset := (page - 1) * limit

	ctx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer cancel()

	// ========================================================
	// GET FEED POSTS
	// ========================================================

	query := `
		SELECT
			p.id,
			p.user_id,
			p.business_page_id,
			p.post_type,
			p.content,
			p.visibility,
			p.likes_count,
			p.comments_count,
			p.shares_count,
			p.views_count,
			p.is_sponsored,
			p.is_deleted,
			p.created_at,
			p.updated_at,
			u.username,
			u.name,
			u.avatar_url,
			u.verification_status
		FROM posts p
		JOIN users u ON u.id = p.user_id
		WHERE p.is_deleted = 0
		AND p.visibility IN ('PUBLIC', 'FRIENDS')
		AND (
			p.user_id = ?
			OR p.user_id IN (
				SELECT following_id
				FROM follows
				WHERE follower_id = ?
			)
		)
		ORDER BY
			p.is_sponsored DESC,
			p.created_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := database.QueryContext(
		ctx,
		query,
		userID,
		userID,
		limit,
		offset,
	)

	if err != nil {
		utils.InternalServerError(c, "Failed to get feed")
		return
	}

	defer rows.Close()

	var posts []gin.H

	for rows.Next() {
		var (
			id                 sql.NullInt64
			postUserID         sql.NullInt64
			businessPageID     sql.NullInt64
			postType           string
			content            string
			visibility         string
			likesCount         uint32
			commentsCount      uint32
			sharesCount        uint32
			viewsCount         uint64
			isSponsored        bool
			isDeleted          bool
			createdAt          time.Time
			updatedAt          time.Time
			username           string
			name               string
			avatarURL          string
			verificationStatus string
		)

		err := rows.Scan(
			&id,
			&postUserID,
			&businessPageID,
			&postType,
			&content,
			&visibility,
			&likesCount,
			&commentsCount,
			&sharesCount,
			&viewsCount,
			&isSponsored,
			&isDeleted,
			&createdAt,
			&updatedAt,
			&username,
			&name,
			&avatarURL,
			&verificationStatus,
		)

		if err != nil {
			continue
		}

		post := gin.H{
			"id":               id.Int64,
			"user_id":          postUserID.Int64,
			"business_page_id": businessPageID.Int64,
			"post_type":        postType,
			"content":          content,
			"visibility":       visibility,
			"likes_count":      likesCount,
			"comments_count":   commentsCount,
			"shares_count":     sharesCount,
			"views_count":      viewsCount,
			"is_sponsored":     isSponsored,
			"is_deleted":       isDeleted,
			"created_at":       createdAt,
			"updated_at":       updatedAt,
			"user": gin.H{
				"username":            username,
				"name":                name,
				"avatar_url":          avatarURL,
				"verification_status": verificationStatus,
			},
		}

		// ====================================================
		// GET MEDIA
		// ====================================================

		mediaQuery := `
			SELECT
				id,
				media_type,
				media_url,
				thumbnail_url,
				sort_order
			FROM post_media
			WHERE post_id = ?
			ORDER BY sort_order
		`

		mediaRows, mediaErr := database.QueryContext(
			ctx,
			mediaQuery,
			id.Int64,
		)

		if mediaErr == nil {
			var media []gin.H

			for mediaRows.Next() {
				var (
					mediaID      int64
					mediaType    string
					mediaURL     string
					thumbnailURL string
					sortOrder    int
				)

				scanErr := mediaRows.Scan(
					&mediaID,
					&mediaType,
					&mediaURL,
					&thumbnailURL,
					&sortOrder,
				)

				if scanErr != nil {
					continue
				}

				media = append(media, gin.H{
					"id":            mediaID,
					"media_type":    mediaType,
					"media_url":     mediaURL,
					"thumbnail_url": thumbnailURL,
					"sort_order":    sortOrder,
				})
			}

			mediaRows.Close()

			if media == nil {
				media = []gin.H{}
			}

			post["media"] = media
		}

		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		utils.InternalServerError(c, "Failed while reading feed")
		return
	}

	// ========================================================
	// TOTAL FEED COUNT
	// ========================================================

	var total int64

	countQuery := `
		SELECT COUNT(*)
		FROM posts p
		WHERE p.is_deleted = 0
		AND p.visibility IN ('PUBLIC', 'FRIENDS')
		AND (
			p.user_id = ?
			OR p.user_id IN (
				SELECT following_id
				FROM follows
				WHERE follower_id = ?
			)
		)
	`

	err = database.QueryRowContext(
		ctx,
		countQuery,
		userID,
		userID,
	).Scan(&total)

	if err != nil {
		utils.InternalServerError(c, "Failed to count feed posts")
		return
	}

	totalPages := int64(0)

	if limit > 0 {
		totalPages = (total + int64(limit) - 1) / int64(limit)
	}

	if posts == nil {
		posts = []gin.H{}
	}

	utils.SuccessResponse(c, gin.H{
		"posts": posts,
		"pagination": gin.H{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": totalPages,
		},
	})
}

// ============================================================
// HELPER: GET POST BY ID
// ============================================================

func getPostByID(
	ctx context.Context,
	postID uint64,
) (gin.H, error) {

	query := `
		SELECT
			p.id,
			p.user_id,
			p.business_page_id,
			p.post_type,
			p.content,
			p.visibility,
			p.likes_count,
			p.comments_count,
			p.shares_count,
			p.views_count,
			p.is_sponsored,
			p.is_deleted,
			p.created_at,
			p.updated_at,
			u.username,
			u.name,
			u.avatar_url,
			u.verification_status
		FROM posts p
		JOIN users u ON u.id = p.user_id
		WHERE p.id = ?
		AND p.is_deleted = 0
	`

	var (
		id                 sql.NullInt64
		userID             sql.NullInt64
		businessPageID     sql.NullInt64
		postType           string
		content            string
		visibility         string
		likesCount         uint32
		commentsCount      uint32
		sharesCount        uint32
		viewsCount         uint64
		isSponsored        bool
		isDeleted          bool
		createdAt          time.Time
		updatedAt          time.Time
		username           string
		name               string
		avatarURL          string
		verificationStatus string
	)

	err := database.QueryRowContext(
		ctx,
		query,
		postID,
	).Scan(
		&id,
		&userID,
		&businessPageID,
		&postType,
		&content,
		&visibility,
		&likesCount,
		&commentsCount,
		&sharesCount,
		&viewsCount,
		&isSponsored,
		&isDeleted,
		&createdAt,
		&updatedAt,
		&username,
		&name,
		&avatarURL,
		&verificationStatus,
	)

	if err != nil {
		return nil, err
	}

	post := gin.H{
		"id":               id.Int64,
		"user_id":          userID.Int64,
		"business_page_id": businessPageID.Int64,
		"post_type":        postType,
		"content":          content,
		"visibility":       visibility,
		"likes_count":      likesCount,
		"comments_count":   commentsCount,
		"shares_count":     sharesCount,
		"views_count":      viewsCount,
		"is_sponsored":     isSponsored,
		"is_deleted":       isDeleted,
		"created_at":       createdAt,
		"updated_at":       updatedAt,
		"user": gin.H{
			"username":            username,
			"name":                name,
			"avatar_url":          avatarURL,
			"verification_status": verificationStatus,
		},
	}

	// ========================================================
	// GET MEDIA
	// ========================================================

	mediaQuery := `
		SELECT
			id,
			media_type,
			media_url,
			thumbnail_url,
			sort_order
		FROM post_media
		WHERE post_id = ?
		ORDER BY sort_order
	`

	mediaRows, mediaErr := database.QueryContext(
		ctx,
		mediaQuery,
		postID,
	)

	if mediaErr == nil {
		var media []gin.H

		for mediaRows.Next() {
			var (
				mediaID      int64
				mediaType    string
				mediaURL     string
				thumbnailURL string
				sortOrder    int
			)

			scanErr := mediaRows.Scan(
				&mediaID,
				&mediaType,
				&mediaURL,
				&thumbnailURL,
				&sortOrder,
			)

			if scanErr != nil {
				continue
			}

			media = append(media, gin.H{
				"id":            mediaID,
				"media_type":    mediaType,
				"media_url":     mediaURL,
				"thumbnail_url": thumbnailURL,
				"sort_order":    sortOrder,
			})
		}

		mediaRows.Close()

		if media == nil {
			media = []gin.H{}
		}

		post["media"] = media
	}

	return post, nil
}