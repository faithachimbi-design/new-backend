package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
	"connecta-backend/models"
	"connecta-backend/repository"
	"connecta-backend/utils"
)

// ============================================================
// AUTH SERVICE
// ============================================================

type AuthService struct {
	userRepo      *repository.UserRepository
	profileRepo   *repository.UserProfileRepository
	privacyRepo   *repository.UserPrivacyRepository
}

func NewAuthService() *AuthService {
	return &AuthService{
		userRepo:    repository.NewUserRepository(),
		profileRepo: repository.NewUserProfileRepository(),
		privacyRepo: repository.NewUserPrivacyRepository(),
	}
}

// ============================================================
// REGISTER USER
// ============================================================

type RegisterRequest struct {
	Username string `json:"username"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

type RegisterResponse struct {
	User         *models.UserResponse `json:"user"`
	AccessToken  string               `json:"access_token"`
	RefreshToken string               `json:"refresh_token"`
	TokenType    string               `json:"token_type"`
	ExpiresIn    int64                `json:"expires_in"`
}

func (s *AuthService) Register(ctx context.Context, req *RegisterRequest) (*RegisterResponse, error) {
	// Validate request
	if req.Username == "" || len(req.Username) < 3 {
		return nil, errors.New("username must be at least 3 characters")
	}
	if req.Name == "" || len(req.Name) < 2 {
		return nil, errors.New("name must be at least 2 characters")
	}
	if req.Email == "" {
		return nil, errors.New("email is required")
	}
	if req.Password == "" || len(req.Password) < 6 {
		return nil, errors.New("password must be at least 6 characters")
	}

	// Check if user exists
	exists, err := s.userRepo.UserExists(ctx, req.Email, req.Username)
	if err != nil {
		return nil, errors.New("failed to check user existence")
	}
	if exists {
		return nil, errors.New("user with this email or username already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	// Create user
	user := &models.User{
		Username:     req.Username,
		Name:         req.Name,
		Email:        req.Email,
		Phone:        &req.Phone,
		PasswordHash: string(hashedPassword),
		AccountType:  "REGULAR",
		Status:       "ACTIVE",
	}

	userID, err := s.userRepo.CreateUser(ctx, user)
	if err != nil {
		return nil, errors.New("failed to create user")
	}
	user.ID = userID

	// Create user profile
	profile := &models.UserProfile{
		UserID: userID,
	}
	if err := s.profileRepo.CreateProfile(ctx, profile); err != nil {
		// Log error but don't fail
	}

	// Create user privacy settings
	privacy := &models.UserPrivacy{
		UserID:                userID,
		ProfileVisibility:     "PUBLIC",
		MessagePermission:     "EVERYONE",
		FriendRequestPermission: "EVERYONE",
		ShowEmail:             false,
		ShowPhone:             false,
		ShowLastSeen:          true,
	}
	if err := s.privacyRepo.CreatePrivacy(ctx, privacy); err != nil {
		// Log error but don't fail
	}

	// Generate tokens
	accessToken, refreshToken, err := utils.GenerateTokenPair(
		userID,
		user.Username,
		user.Email,
	)
	if err != nil {
		return nil, errors.New("failed to generate tokens")
	}

	return &RegisterResponse{
		User:         user.ToResponse(),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    86400, // 24 hours
	}, nil
}

// ============================================================
// LOGIN USER
// ============================================================

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	User         *models.UserResponse `json:"user"`
	AccessToken  string               `json:"access_token"`
	RefreshToken string               `json:"refresh_token"`
	TokenType    string               `json:"token_type"`
	ExpiresIn    int64                `json:"expires_in"`
}

func (s *AuthService) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	// Validate request
	if req.Email == "" {
		return nil, errors.New("email is required")
	}
	if req.Password == "" {
		return nil, errors.New("password is required")
	}

	// Get user by email
	user, err := s.userRepo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("invalid email or password")
		}
		return nil, errors.New("failed to get user")
	}

	// Check if user is active
	if user.Status == "DEACTIVATED" {
		return nil, errors.New("account deactivated. Please contact support")
	}
	if user.Status == "BANNED" {
		return nil, errors.New("account banned. Please contact support")
	}
	if user.Status == "SUSPENDED" {
		return nil, errors.New("account suspended. Please contact support")
	}

	// Verify password
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	// Update last seen
	if err := s.userRepo.UpdateLastSeen(ctx, user.ID); err != nil {
		// Log error but continue
	}

	// Get user profile
	profile, _ := s.profileRepo.GetProfileByUserID(ctx, user.ID)

	// Generate tokens
	accessToken, refreshToken, err := utils.GenerateTokenPair(
		user.ID,
		user.Username,
		user.Email,
	)
	if err != nil {
		return nil, errors.New("failed to generate tokens")
	}

	return &LoginResponse{
		User:         user.ToResponseWithProfile(profile),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    86400,
	}, nil
}

// ============================================================
// REFRESH TOKEN
// ============================================================

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type RefreshTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
}

func (s *AuthService) RefreshToken(ctx context.Context, req *RefreshTokenRequest) (*RefreshTokenResponse, error) {
	if req.RefreshToken == "" {
		return nil, errors.New("refresh token is required")
	}

	// Validate refresh token
	claims, err := utils.ValidateToken(req.RefreshToken)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}

	// Generate new access token
	accessToken, err := utils.GenerateAccessToken(claims.UserID, claims.Username, claims.Email)
	if err != nil {
		return nil, errors.New("failed to generate access token")
	}

	return &RefreshTokenResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   86400,
	}, nil
}

// ============================================================
// LOGOUT USER
// ============================================================

func (s *AuthService) Logout(ctx context.Context, userID uint64, token string) error {
	if token == "" {
		return errors.New("token is required")
	}

	// Update last seen
	if err := s.userRepo.UpdateLastSeen(ctx, userID); err != nil {
		// Log error but continue
	}

	return nil
}

// ============================================================
// VALIDATE USER
// ============================================================

func (s *AuthService) ValidateUser(ctx context.Context, userID uint64) (*models.User, error) {
	return s.userRepo.GetUserByID(ctx, userID)
}

// ============================================================
// CHANGE PASSWORD
// ============================================================

type ChangePasswordRequest struct {
	UserID          uint64 `json:"user_id"`
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func (s *AuthService) ChangePassword(ctx context.Context, req *ChangePasswordRequest) error {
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
	if err := s.userRepo.UpdatePassword(ctx, req.UserID, string(hashedPassword)); err != nil {
		return errors.New("failed to update password")
	}

	return nil
}

// ============================================================
// VERIFY EMAIL
// ============================================================

func (s *AuthService) VerifyEmail(ctx context.Context, userID uint64) error {
	// Implementation would update user's email verification status
	// This would typically involve a verification token sent via email
	return nil
}

// ============================================================
// REQUEST PASSWORD RESET
// ============================================================

func (s *AuthService) RequestPasswordReset(ctx context.Context, email string) error {
	// Implementation would generate a reset token and send via email
	return nil
}

// ============================================================
// RESET PASSWORD
// ============================================================

func (s *AuthService) ResetPassword(ctx context.Context, token, newPassword string) error {
	// Implementation would validate reset token and update password
	return nil
}

// ============================================================
// CHECK AUTH STATUS
// ============================================================

type AuthStatus struct {
	IsAuthenticated bool   `json:"is_authenticated"`
	UserID          uint64 `json:"user_id,omitempty"`
	Username        string `json:"username,omitempty"`
	Email           string `json:"email,omitempty"`
}

func (s *AuthService) CheckAuthStatus(ctx context.Context, token string) (*AuthStatus, error) {
	if token == "" {
		return &AuthStatus{IsAuthenticated: false}, nil
	}

	claims, err := utils.ValidateToken(token)
	if err != nil {
		return &AuthStatus{IsAuthenticated: false}, nil
	}

	return &AuthStatus{
		IsAuthenticated: true,
		UserID:          claims.UserID,
		Username:        claims.Username,
		Email:           claims.Email,
	}, nil
}
