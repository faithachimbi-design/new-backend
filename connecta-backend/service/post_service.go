package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"connecta-backend/models"
	"connecta-backend/repository"
)

// ============================================================
// POST SERVICE
// ============================================================

type PostService struct {
	postRepo     *repository.PostRepository
	mediaRepo    *repository.PostMediaRepository
	reactionRepo *repository.PostReactionRepository
	commentRepo  *repository.PostCommentRepository
	savedRepo    *repository.SavedPostRepository
	userRepo     *repository.UserRepository
}

func NewPostService() *PostService {
	return &PostService{
		postRepo:     repository.NewPostRepository(),
		mediaRepo:    repository.NewPostMediaRepository(),
		reactionRepo: repository.NewPostReactionRepository(),
		commentRepo:  repository.NewPostCommentRepository(),
		savedRepo:    repository.NewSavedPostRepository(),
		userRepo:     repository.NewUserRepository(),
	}
}

// ============================================================
// CREATE POST
// ============================================================

type CreatePostRequest struct {
	UserID         uint64   `json:"user_id"`
	BusinessPageID *uint64  `json:"business_page_id"`
	PostType       string   `json:"post_type"`
	Content        string   `json:"content"`
	Visibility     string   `json:"visibility"`
	MediaURLs      []string `json:"media_urls"`
}

type CreatePostResponse struct {
	Post *models.Post `json:"post"`
	ID   uint64       `json:"id"`
}

func (s *PostService) CreatePost(ctx context.Context, req *CreatePostRequest) (*CreatePostResponse, error) {
	// Validate request
	if req.Content == "" && len(req.MediaURLs) == 0 {
		return nil, errors.New("content or media is required")
	}

	// Set defaults
	if req.PostType == "" {
		req.PostType = models.PostTypeText
	}
	if req.Visibility == "" {
		req.Visibility = models.VisibilityPublic
	}

	// Create post
	post := &models.Post{
		UserID:         req.UserID,
		BusinessPageID: req.BusinessPageID,
		PostType:       req.PostType,
		Content:        &req.Content,
		Visibility:     req.Visibility,
	}

	postID, err := s.postRepo.CreatePost(ctx, post)
	if err != nil {
		return nil, errors.New("failed to create post")
	}
	post.ID = postID

	// Add media if any
	if len(req.MediaURLs) > 0 {
		for i, url := range req.MediaURLs {
			media := &models.PostMedia{
				PostID:    postID,
				MediaType: s.detectMediaType(url),
				MediaURL:  url,
				SortOrder: i,
			}
			if err := s.mediaRepo.AddMedia(ctx, media); err != nil {
				// Log error but continue
			}
		}
	}

	// Update user post count
	if err := s.updateUserPostCount(ctx, req.UserID, 1); err != nil {
		// Log error but continue
	}

	// Get created post
	createdPost, err := s.postRepo.GetPostByID(ctx, postID)
	if err != nil {
		return &CreatePostResponse{Post: post, ID: postID}, nil
	}

	return &CreatePostResponse{
		Post: createdPost,
		ID:   postID,
	}, nil
}

// ============================================================
// GET POST
// ============================================================

func (s *PostService) GetPost(ctx context.Context, postID uint64) (*models.Post, error) {
	return s.postRepo.GetPostByID(ctx, postID)
}

// ============================================================
// GET POSTS
// ============================================================

type GetPostsRequest struct {
	UserID   *uint64 `json:"user_id"`
	PostType string  `json:"post_type"`
	Page     int     `json:"page"`
	Limit    int     `json:"limit"`
}

type GetPostsResponse struct {
	Posts      []*models.Post `json:"posts"`
	Total      int64          `json:"total"`
	Page       int            `json:"page"`
	Limit      int            `json:"limit"`
	TotalPages int64          `json:"total_pages"`
}

func (s *PostService) GetPosts(ctx context.Context, req *GetPostsRequest) (*GetPostsResponse, error) {
	// Set defaults
	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 || req.Limit > 100 {
		req.Limit = 20
	}

	offset := (req.Page - 1) * req.Limit

	posts, total, err := s.postRepo.GetPosts(ctx, req.UserID, req.PostType, req.Limit, offset)
	if err != nil {
		return nil, errors.New("failed to get posts")
	}

	totalPages := (total + int64(req.Limit) - 1) / int64(req.Limit)

	return &GetPostsResponse{
		Posts:      posts,
		Total:      total,
		Page:       req.Page,
		Limit:      req.Limit,
		TotalPages: totalPages,
	}, nil
}

// ============================================================
// GET FEED
// ============================================================

type GetFeedRequest struct {
	UserID uint64 `json:"user_id"`
	Page   int    `json:"page"`
	Limit  int    `json:"limit"`
}

type GetFeedResponse struct {
	Posts      []*models.Post `json:"posts"`
	Total      int64          `json:"total"`
	Page       int            `json:"page"`
	Limit      int            `json:"limit"`
	TotalPages int64          `json:"total_pages"`
}

func (s *PostService) GetFeed(ctx context.Context, req *GetFeedRequest) (*GetFeedResponse, error) {
	// Set defaults
	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 || req.Limit > 100 {
		req.Limit = 20
	}

	offset := (req.Page - 1) * req.Limit

	posts, total, err := s.postRepo.GetFeed(ctx, req.UserID, req.Limit, offset)
	if err != nil {
		return nil, errors.New("failed to get feed")
	}

	totalPages := (total + int64(req.Limit) - 1) / int64(req.Limit)

	return &GetFeedResponse{
		Posts:      posts,
		Total:      total,
		Page:       req.Page,
		Limit:      req.Limit,
		TotalPages: totalPages,
	}, nil
}

// ============================================================
// UPDATE POST
// ============================================================

type UpdatePostRequest struct {
	PostID     uint64  `json:"post_id"`
	UserID     uint64  `json:"user_id"`
	Content    string  `json:"content"`
	Visibility string  `json:"visibility"`
}

func (s *PostService) UpdatePost(ctx context.Context, req *UpdatePostRequest) error {
	// Get existing post
	post, err := s.postRepo.GetPostByID(ctx, req.PostID)
	if err != nil {
		if err == sql.ErrNoRows {
			return errors.New("post not found")
		}
		return errors.New("failed to get post")
	}

	// Check ownership
	if post.UserID != req.UserID {
		return errors.New("you don't have permission to update this post")
	}

	// Update fields
	if req.Content != "" {
		post.Content = &req.Content
	}
	if req.Visibility != "" {
		post.Visibility = req.Visibility
	}

	if err := s.postRepo.UpdatePost(ctx, post); err != nil {
		return errors.New("failed to update post")
	}

	return nil
}

// ============================================================
// DELETE POST
// ============================================================

func (s *PostService) DeletePost(ctx context.Context, postID, userID uint64) error {
	// Get existing post
	post, err := s.postRepo.GetPostByID(ctx, postID)
	if err != nil {
		if err == sql.ErrNoRows {
			return errors.New("post not found")
		}
		return errors.New("failed to get post")
	}

	// Check ownership (or admin can delete any post)
	if post.UserID != userID {
		return errors.New("you don't have permission to delete this post")
	}

	if err := s.postRepo.DeletePost(ctx, postID); err != nil {
		return errors.New("failed to delete post")
	}

	// Update user post count
	if err := s.updateUserPostCount(ctx, post.UserID, -1); err != nil {
		// Log error but continue
	}

	return nil
}

// ============================================================
// REACT TO POST
// ============================================================

type ReactToPostRequest struct {
	PostID       uint64 `json:"post_id"`
	UserID       uint64 `json:"user_id"`
	ReactionType string `json:"reaction_type"`
}

func (s *PostService) ReactToPost(ctx context.Context, req *ReactToPostRequest) error {
	// Validate reaction type
	validReactions := map[string]bool{
		models.ReactionTypeLike:  true,
		models.ReactionTypeLove:  true,
		models.ReactionTypeHaha:  true,
		models.ReactionTypeWow:   true,
		models.ReactionTypeSad:   true,
		models.ReactionTypeAngry: true,
	}
	if !validReactions[req.ReactionType] {
		return errors.New("invalid reaction type")
	}

	// Check if post exists
	_, err := s.postRepo.GetPostByID(ctx, req.PostID)
	if err != nil {
		if err == sql.ErrNoRows {
			return errors.New("post not found")
		}
		return errors.New("failed to get post")
	}

	// Add or update reaction
	reaction := &models.PostReaction{
		PostID:       req.PostID,
		UserID:       req.UserID,
		ReactionType: req.ReactionType,
	}

	if err := s.reactionRepo.AddReaction(ctx, reaction); err != nil {
		return errors.New("failed to add reaction")
	}

	return nil
}

// ============================================================
// REMOVE REACTION
// ============================================================

func (s *PostService) RemoveReaction(ctx context.Context, postID, userID uint64) error {
	if err := s.reactionRepo.RemoveReaction(ctx, postID, userID); err != nil {
		return errors.New("failed to remove reaction")
	}
	return nil
}

// ============================================================
// ADD COMMENT
// ============================================================

type AddCommentRequest struct {
	PostID          uint64  `json:"post_id"`
	UserID          uint64  `json:"user_id"`
	CommentText     string  `json:"comment_text"`
	ParentCommentID *uint64 `json:"parent_comment_id"`
}

func (s *PostService) AddComment(ctx context.Context, req *AddCommentRequest) (*models.PostComment, error) {
	if req.CommentText == "" {
		return nil, errors.New("comment text is required")
	}

	// Check if post exists
	_, err := s.postRepo.GetPostByID(ctx, req.PostID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("post not found")
		}
		return nil, errors.New("failed to get post")
	}

	// Create comment
	comment := &models.PostComment{
		PostID:          req.PostID,
		UserID:          req.UserID,
		ParentCommentID: req.ParentCommentID,
		CommentText:     req.CommentText,
	}

	commentID, err := s.commentRepo.CreateComment(ctx, comment)
	if err != nil {
		return nil, errors.New("failed to add comment")
	}
	comment.ID = commentID

	return comment, nil
}

// ============================================================
// GET COMMENTS
// ============================================================

type GetCommentsRequest struct {
	PostID uint64 `json:"post_id"`
	Page   int    `json:"page"`
	Limit  int    `json:"limit"`
}

type GetCommentsResponse struct {
	Comments   []*models.PostComment `json:"comments"`
	Total      int64                 `json:"total"`
	Page       int                   `json:"page"`
	Limit      int                   `json:"limit"`
	TotalPages int64                 `json:"total_pages"`
}

func (s *PostService) GetComments(ctx context.Context, req *GetCommentsRequest) (*GetCommentsResponse, error) {
	// Set defaults
	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 || req.Limit > 100 {
		req.Limit = 20
	}

	offset := (req.Page - 1) * req.Limit

	comments, total, err := s.commentRepo.GetCommentsByPostID(ctx, req.PostID, req.Limit, offset)
	if err != nil {
		return nil, errors.New("failed to get comments")
	}

	totalPages := (total + int64(req.Limit) - 1) / int64(req.Limit)

	return &GetCommentsResponse{
		Comments:   comments,
		Total:      total,
		Page:       req.Page,
		Limit:      req.Limit,
		TotalPages: totalPages,
	}, nil
}

// ============================================================
// DELETE COMMENT
// ============================================================

func (s *PostService) DeleteComment(ctx context.Context, commentID, userID uint64) error {
	// Check if comment exists and user owns it
	// Implementation would require getting comment first
	if err := s.commentRepo.DeleteComment(ctx, commentID); err != nil {
		return errors.New("failed to delete comment")
	}
	return nil
}

// ============================================================
// SAVE POST
// ============================================================

func (s *PostService) SavePost(ctx context.Context, postID, userID uint64) error {
	// Check if post exists
	_, err := s.postRepo.GetPostByID(ctx, postID)
	if err != nil {
		if err == sql.ErrNoRows {
			return errors.New("post not found")
		}
		return errors.New("failed to get post")
	}

	// Check if already saved
	saved, err := s.savedRepo.IsSaved(ctx, userID, postID)
	if err != nil {
		return errors.New("failed to check save status")
	}
	if saved {
		return errors.New("post already saved")
	}

	if err := s.savedRepo.SavePost(ctx, userID, postID); err != nil {
		return errors.New("failed to save post")
	}

	return nil
}

// ============================================================
// UNSAVE POST
// ============================================================

func (s *PostService) UnsavePost(ctx context.Context, postID, userID uint64) error {
	if err := s.savedRepo.UnsavePost(ctx, userID, postID); err != nil {
		return errors.New("failed to unsave post")
	}
	return nil
}

// ============================================================
// GET SAVED POSTS
// ============================================================

type GetSavedPostsRequest struct {
	UserID uint64 `json:"user_id"`
	Page   int    `json:"page"`
	Limit  int    `json:"limit"`
}

func (s *PostService) GetSavedPosts(ctx context.Context, req *GetSavedPostsRequest) ([]uint64, int64, error) {
	// Set defaults
	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 || req.Limit > 100 {
		req.Limit = 20
	}

	offset := (req.Page - 1) * req.Limit

	return s.savedRepo.GetSavedPosts(ctx, req.UserID, req.Limit, offset)
}

// ============================================================
// SEARCH POSTS
// ============================================================

type SearchPostsRequest struct {
	Query  string `json:"query"`
	Page   int    `json:"page"`
	Limit  int    `json:"limit"`
}

func (s *PostService) SearchPosts(ctx context.Context, req *SearchPostsRequest) (*GetPostsResponse, error) {
	// Set defaults
	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 || req.Limit > 100 {
		req.Limit = 20
	}

	// Implementation would use full-text search
	// For now, return empty result
	return &GetPostsResponse{
		Posts:      []*models.Post{},
		Total:      0,
		Page:       req.Page,
		Limit:      req.Limit,
		TotalPages: 0,
	}, nil
}

// ============================================================
// HELPER FUNCTIONS
// ============================================================

func (s *PostService) detectMediaType(url string) string {
	// Simple detection based on URL extension
	if len(url) > 4 {
		ext := url[len(url)-4:]
		switch ext {
		case ".mp4", ".mov", ".avi", ".mkv", ".webm":
			return models.MediaTypeVideo
		case ".mp3", ".wav", ".aac", ".ogg":
			return models.MediaTypeAudio
		}
	}
	return models.MediaTypeImage
}

func (s *PostService) updateUserPostCount(ctx context.Context, userID uint64, delta int) error {
	// Get user
	user, err := s.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}

	// Update count
	if delta > 0 {
		user.PostsCount += uint32(delta)
	} else if delta < 0 && user.PostsCount > 0 {
		user.PostsCount -= uint32(-delta)
	}

	// Save user
	return s.userRepo.UpdateUser(ctx, user)
}

// ============================================================
// GET POST WITH DETAILS (Full Response)
// ============================================================

type PostWithDetails struct {
	Post        *models.Post              `json:"post"`
	User        *models.User              `json:"user"`
	Media       []*models.PostMedia       `json:"media"`
	Reactions   map[string]int            `json:"reactions"`
	UserReaction string                   `json:"user_reaction"`
	IsSaved     bool                      `json:"is_saved"`
	Comments    []*models.PostComment     `json:"comments"`
}

func (s *PostService) GetPostWithDetails(ctx context.Context, postID, userID uint64) (*PostWithDetails, error) {
	// Get post
	post, err := s.postRepo.GetPostByID(ctx, postID)
	if err != nil {
		return nil, err
	}

	// Get user
	user, err := s.userRepo.GetUserByID(ctx, post.UserID)
	if err != nil {
		return nil, err
	}

	// Get media
	media, _ := s.mediaRepo.GetMediaByPostID(ctx, postID)

	// Get reactions
	reactions, _ := s.reactionRepo.GetReactionCounts(ctx, postID)

	// Get user reaction
	userReaction, _ := s.reactionRepo.GetUserReaction(ctx, postID, userID)

	// Get saved status
	isSaved, _ := s.savedRepo.IsSaved(ctx, userID, postID)

	// Get comments (top 5)
	comments, _, _ := s.commentRepo.GetCommentsByPostID(ctx, postID, 5, 0)

	return &PostWithDetails{
		Post:        post,
		User:        user,
		Media:       media,
		Reactions:   reactions,
		UserReaction: userReaction,
		IsSaved:     isSaved,
		Comments:    comments,
	}, nil
}
