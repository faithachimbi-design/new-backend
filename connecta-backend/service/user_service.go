package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
	"connecta-backend/models"
	"connecta-backend/repository"
)

// ============================================================
// USER SERVICE
// ============================================================

type UserService struct {
	userRepo    *repository.UserRepository
	profileRepo *repository.UserProfileRepository
	privacyRepo *repository.UserPrivacyRepository
	followRepo  *repository.FollowRepository
	friendRepo  *repository.FriendshipRepository
}

func NewUserService() *UserService {
	return &UserService{
		userRepo:    repository.NewUserRepository(),
		profileRepo: repository.NewUserProfileRepository(),
		privacyRepo: repository.NewUserPrivacyRepository(),
		followRepo:  repository.NewFollowRepository(),
		friendRepo:  repository.NewFriendshipRepository(),
	}
}

// ============================================================
// GET USER
// ============================================================

func (s *UserService) GetUser(ctx context.Context, userID uint64) (*models.User, error) {
	return s.userRepo.GetUserByID(ctx, userID)
}

// ============================================================
// GET USER WITH PROFILE
// ============================================================

func (s *UserService) GetUserWithProfile(ctx context.Context, userID uint64) (*models.User, *models.UserProfile, error) {
	user, err := s.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, nil, err
	}

	profile, err := s.profileRepo.GetProfileByUserID(ctx, userID)
	if err != nil && err != sql.ErrNoRows {
		return nil, nil, err
	}

	return user, profile, nil
}

// ============================================================
// UPDATE USER
// ============================================================

type UpdateUserRequest struct {
	UserID    uint64  `json:"user_id"`
	Name      *string `json:"name"`
	Phone     *string `json:"phone"`
	AvatarURL *string `json:"avatar_url"`
	CoverURL  *string `json:"cover_url"`
}

func (s *UserService) UpdateUser(ctx context.Context, req *UpdateUserRequest) error {
	user, err := s.userRepo.GetUserByID(ctx, req.UserID)
	if err != nil {
		return errors.New("user not found")
	}

	if req.Name != nil {
		user.Name = *req.Name
	}
	if req.Phone != nil {
		user.Phone = req.Phone
	}
	if req.AvatarURL != nil {
		user.AvatarURL = req.AvatarURL
	}
	if req.CoverURL != nil {
		user.CoverURL = req.CoverURL
	}

	return s.userRepo.UpdateUser(ctx, user)
}

// ============================================================
// UPDATE USER PROFILE
// ============================================================

type UpdateProfileRequest struct {
	UserID    uint64  `json:"user_id"`
	Bio       *string `json:"bio"`
	Education *string `json:"education"`
	Work      *string `json:"work"`
	Location  *string `json:"location"`
	Website   *string `json:"website"`
	Interests *string `json:"interests"`
}

func (s *UserService) UpdateProfile(ctx context.Context, req *UpdateProfileRequest) error {
	// Check if user exists
	_, err := s.userRepo.GetUserByID(ctx, req.UserID)
	if err != nil {
		return errors.New("user not found")
	}

	// Get existing profile or create new
	profile, err := s.profileRepo.GetProfileByUserID(ctx, req.UserID)
	if err != nil && err != sql.ErrNoRows {
		return err
	}

	if profile == nil {
		// Create new profile
		profile = &models.UserProfile{
			UserID: req.UserID,
		}
	}

	if req.Bio != nil {
		profile.Bio = req.Bio
	}
	if req.Education != nil {
		profile.Education = req.Education
	}
	if req.Work != nil {
		profile.Work = req.Work
	}
	if req.Location != nil {
		profile.Location = req.Location
	}
	if req.Website != nil {
		profile.Website = req.Website
	}
	if req.Interests != nil {
		profile.Interests = req.Interests
	}

	if err == sql.ErrNoRows {
		return s.profileRepo.CreateProfile(ctx, profile)
	}
	return s.profileRepo.UpdateProfile(ctx, profile)
}

// ============================================================
// UPDATE PRIVACY
// ============================================================

type UpdatePrivacyRequest struct {
	UserID                uint64  `json:"user_id"`
	ProfileVisibility     *string `json:"profile_visibility"`
	MessagePermission     *string `json:"message_permission"`
	FriendRequestPermission *string `json:"friend_request_permission"`
	ShowEmail             *bool   `json:"show_email"`
	ShowPhone             *bool   `json:"show_phone"`
	ShowLastSeen          *bool   `json:"show_last_seen"`
}

func (s *UserService) UpdatePrivacy(ctx context.Context, req *UpdatePrivacyRequest) error {
	// Check if user exists
	_, err := s.userRepo.GetUserByID(ctx, req.UserID)
	if err != nil {
		return errors.New("user not found")
	}

	// Get existing privacy or create new
	privacy, err := s.privacyRepo.GetPrivacyByUserID(ctx, req.UserID)
	if err != nil && err != sql.ErrNoRows {
		return err
	}

	if privacy == nil {
		privacy = &models.UserPrivacy{
			UserID:                req.UserID,
			ProfileVisibility:     "PUBLIC",
			MessagePermission:     "EVERYONE",
			FriendRequestPermission: "EVERYONE",
			ShowEmail:             false,
			ShowPhone:             false,
			ShowLastSeen:          true,
		}
	}

	if req.ProfileVisibility != nil {
		privacy.ProfileVisibility = *req.ProfileVisibility
	}
	if req.MessagePermission != nil {
		privacy.MessagePermission = *req.MessagePermission
	}
	if req.FriendRequestPermission != nil {
		privacy.FriendRequestPermission = *req.FriendRequestPermission
	}
	if req.ShowEmail != nil {
		privacy.ShowEmail = *req.ShowEmail
	}
	if req.ShowPhone != nil {
		privacy.ShowPhone = *req.ShowPhone
	}
	if req.ShowLastSeen != nil {
		privacy.ShowLastSeen = *req.ShowLastSeen
	}

	if err == sql.ErrNoRows {
		return s.privacyRepo.CreatePrivacy(ctx, privacy)
	}
	return s.privacyRepo.UpdatePrivacy(ctx, privacy)
}

// ============================================================
// CHANGE PASSWORD
// ============================================================

type ChangePasswordRequest struct {
	UserID          uint64 `json:"user_id"`
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func (s *UserService) ChangePassword(ctx context.Context, req *ChangePasswordRequest) error {
	if req.CurrentPassword == "" {
		return errors.New("current password is required")
	}
	if req.NewPassword == "" || len(req.NewPassword) < 6 {
		return errors.New("new password must be at least 6 characters")
	}

	// Get user
	user, err := s.userRepo.GetUserByID(ctx, req.UserID)
	if err != nil {
		return errors.New("user not found")
	}

	// Verify current password
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.CurrentPassword))
	if err != nil {
		return errors.New("current password is incorrect")
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("failed to hash password")
	}

	// Update password
	return s.userRepo.UpdatePassword(ctx, req.UserID, string(hashedPassword))
}

// ============================================================
// FOLLOW USER
// ============================================================

func (s *UserService) FollowUser(ctx context.Context, followerID, followingID uint64) error {
	if followerID == followingID {
		return errors.New("you cannot follow yourself")
	}

	// Check if user exists
	_, err := s.userRepo.GetUserByID(ctx, followingID)
	if err != nil {
		if err == sql.ErrNoRows {
			return errors.New("user not found")
		}
		return errors.New("failed to get user")
	}

	// Check if already following
	following, err := s.followRepo.IsFollowing(ctx, followerID, followingID)
	if err != nil {
		return errors.New("failed to check follow status")
	}
	if following {
		return errors.New("already following this user")
	}

	return s.followRepo.FollowUser(ctx, followerID, followingID)
}

// ============================================================
// UNFOLLOW USER
// ============================================================

func (s *UserService) UnfollowUser(ctx context.Context, followerID, followingID uint64) error {
	if followerID == followingID {
		return errors.New("you cannot unfollow yourself")
	}

	return s.followRepo.UnfollowUser(ctx, followerID, followingID)
}

// ============================================================
// GET FOLLOWERS
// ============================================================

type GetFollowersRequest struct {
	UserID uint64 `json:"user_id"`
	Page   int    `json:"page"`
	Limit  int    `json:"limit"`
}

type GetFollowersResponse struct {
	Users      []*models.User `json:"users"`
	Total      int64          `json:"total"`
	Page       int            `json:"page"`
	Limit      int            `json:"limit"`
	TotalPages int64          `json:"total_pages"`
}

func (s *UserService) GetFollowers(ctx context.Context, req *GetFollowersRequest) (*GetFollowersResponse, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 || req.Limit > 100 {
		req.Limit = 20
	}

	offset := (req.Page - 1) * req.Limit

	userIDs, total, err := s.followRepo.GetFollowers(ctx, req.UserID, req.Limit, offset)
	if err != nil {
		return nil, errors.New("failed to get followers")
	}

	var users []*models.User
	for _, id := range userIDs {
		user, err := s.userRepo.GetUserByID(ctx, id)
		if err == nil {
			users = append(users, user)
		}
	}

	totalPages := (total + int64(req.Limit) - 1) / int64(req.Limit)

	return &GetFollowersResponse{
		Users:      users,
		Total:      total,
		Page:       req.Page,
		Limit:      req.Limit,
		TotalPages: totalPages,
	}, nil
}

// ============================================================
// GET FOLLOWING
// ============================================================

type GetFollowingRequest struct {
	UserID uint64 `json:"user_id"`
	Page   int    `json:"page"`
	Limit  int    `json:"limit"`
}

type GetFollowingResponse struct {
	Users      []*models.User `json:"users"`
	Total      int64          `json:"total"`
	Page       int            `json:"page"`
	Limit      int            `json:"limit"`
	TotalPages int64          `json:"total_pages"`
}

func (s *UserService) GetFollowing(ctx context.Context, req *GetFollowingRequest) (*GetFollowingResponse, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 || req.Limit > 100 {
		req.Limit = 20
	}

	offset := (req.Page - 1) * req.Limit

	userIDs, total, err := s.followRepo.GetFollowing(ctx, req.UserID, req.Limit, offset)
	if err != nil {
		return nil, errors.New("failed to get following")
	}

	var users []*models.User
	for _, id := range userIDs {
		user, err := s.userRepo.GetUserByID(ctx, id)
		if err == nil {
			users = append(users, user)
		}
	}

	totalPages := (total + int64(req.Limit) - 1) / int64(req.Limit)

	return &GetFollowingResponse{
		Users:      users,
		Total:      total,
		Page:       req.Page,
		Limit:      req.Limit,
		TotalPages: totalPages,
	}, nil
}

// ============================================================
// SEARCH USERS
// ============================================================

type SearchUsersRequest struct {
	Query string `json:"query"`
	Page  int    `json:"page"`
	Limit int    `json:"limit"`
}

type SearchUsersResponse struct {
	Users      []*models.User `json:"users"`
	Total      int64          `json:"total"`
	Page       int            `json:"page"`
	Limit      int            `json:"limit"`
	TotalPages int64          `json:"total_pages"`
}

func (s *UserService) SearchUsers(ctx context.Context, req *SearchUsersRequest) (*SearchUsersResponse, error) {
	if req.Query == "" {
		return &SearchUsersResponse{
			Users:      []*models.User{},
			Total:      0,
			Page:       req.Page,
			Limit:      req.Limit,
			TotalPages: 0,
		}, nil
	}

	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 || req.Limit > 100 {
		req.Limit = 20
	}

	offset := (req.Page - 1) * req.Limit

	users, total, err := s.userRepo.SearchUsers(ctx, req.Query, req.Limit, offset)
	if err != nil {
		return nil, errors.New("failed to search users")
	}

	totalPages := (total + int64(req.Limit) - 1) / int64(req.Limit)

	return &SearchUsersResponse{
		Users:      users,
		Total:      total,
		Page:       req.Page,
		Limit:      req.Limit,
		TotalPages: totalPages,
	}, nil
}

// ============================================================
// GET FRIENDS
// ============================================================

type GetFriendsRequest struct {
	UserID uint64 `json:"user_id"`
	Page   int    `json:"page"`
	Limit  int    `json:"limit"`
}

type GetFriendsResponse struct {
	Users      []*models.User `json:"users"`
	Total      int64          `json:"total"`
	Page       int            `json:"page"`
	Limit      int            `json:"limit"`
	TotalPages int64          `json:"total_pages"`
}

func (s *UserService) GetFriends(ctx context.Context, req *GetFriendsRequest) (*GetFriendsResponse, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 || req.Limit > 100 {
		req.Limit = 20
	}

	offset := (req.Page - 1) * req.Limit

	userIDs, total, err := s.friendRepo.GetFriends(ctx, req.UserID, req.Limit, offset)
	if err != nil {
		return nil, errors.New("failed to get friends")
	}

	var users []*models.User
	for _, id := range userIDs {
		user, err := s.userRepo.GetUserByID(ctx, id)
		if err == nil {
			users = append(users, user)
		}
	}

	totalPages := (total + int64(req.Limit) - 1) / int64(req.Limit)

	return &GetFriendsResponse{
		Users:      users,
		Total:      total,
		Page:       req.Page,
		Limit:      req.Limit,
		TotalPages: totalPages,
	}, nil
}

// ============================================================
// SEND FRIEND REQUEST
// ============================================================

func (s *UserService) SendFriendRequest(ctx context.Context, requesterID, addresseeID uint64) error {
	if requesterID == addresseeID {
		return errors.New("you cannot send a friend request to yourself")
	}

	// Check if users exist
	_, err := s.userRepo.GetUserByID(ctx, addresseeID)
	if err != nil {
		return errors.New("user not found")
	}

	// Check if already friends
	// Implementation would require checking existing friendship

	return s.friendRepo.SendFriendRequest(ctx, requesterID, addresseeID)
}

// ============================================================
// ACCEPT FRIEND REQUEST
// ============================================================

func (s *UserService) AcceptFriendRequest(ctx context.Context, requesterID, addresseeID uint64) error {
	return s.friendRepo.AcceptFriendRequest(ctx, requesterID, addresseeID)
}

// ============================================================
// DECLINE FRIEND REQUEST
// ============================================================

func (s *UserService) DeclineFriendRequest(ctx context.Context, requesterID, addresseeID uint64) error {
	return s.friendRepo.DeclineFriendRequest(ctx, requesterID, addresseeID)
}

// ============================================================
// BLOCK USER
// ============================================================

func (s *UserService) BlockUser(ctx context.Context, blockerID, blockedID uint64) error {
	if blockerID == blockedID {
		return errors.New("you cannot block yourself")
	}

	return s.friendRepo.BlockUser(ctx, blockerID, blockedID)
}

// ============================================================
// UNBLOCK USER
// ============================================================

func (s *UserService) UnblockUser(ctx context.Context, blockerID, blockedID uint64) error {
	return s.friendRepo.UnblockUser(ctx, blockerID, blockedID)
}

// ============================================================
// IS BLOCKED
// ============================================================

func (s *UserService) IsBlocked(ctx context.Context, blockerID, blockedID uint64) (bool, error) {
	return s.friendRepo.IsBlocked(ctx, blockerID, blockedID)
}

// ============================================================
// IS FOLLOWING
// ============================================================

func (s *UserService) IsFollowing(ctx context.Context, followerID, followingID uint64) (bool, error) {
	return s.followRepo.IsFollowing(ctx, followerID, followingID)
}

// ============================================================
// GET USER STATS
// ============================================================

type UserStats struct {
	PostsCount     uint32 `json:"posts_count"`
	FollowersCount uint32 `json:"followers_count"`
	FollowingCount uint32 `json:"following_count"`
	FriendsCount   uint32 `json:"friends_count"`
}

func (s *UserService) GetUserStats(ctx context.Context, userID uint64) (*UserStats, error) {
	user, err := s.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &UserStats{
		PostsCount:     user.PostsCount,
		FollowersCount: user.FollowersCount,
		FollowingCount: user.FollowingCount,
		FriendsCount:   user.FriendsCount,
	}, nil
}

// ============================================================
// DEACTIVATE USER
// ============================================================

func (s *UserService) DeactivateUser(ctx context.Context, userID uint64) error {
	return s.userRepo.DeleteUser(ctx, userID)
}

// ============================================================
// GET FOLLOW COUNTS
// ============================================================

func (s *UserService) GetFollowCounts(ctx context.Context, userID uint64) (followers, following int64, err error) {
	return s.followRepo.GetFollowCounts(ctx, userID)
}
