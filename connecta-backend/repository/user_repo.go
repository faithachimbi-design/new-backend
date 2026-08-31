package repository

import (
	"context"
	"database/sql"
	"time"

	"connecta-backend/database"
	"connecta-backend/models"
)

// ============================================================
// USER REPOSITORY
// ============================================================

type UserRepository struct{}

func NewUserRepository() *UserRepository {
	return &UserRepository{}
}

// CreateUser creates a new user
func (r *UserRepository) CreateUser(ctx context.Context, user *models.User) (uint64, error) {
	query := `
		INSERT INTO users (
			username, name, email, phone, password_hash,
			account_type, status, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	result, err := database.ExecContext(ctx, query,
		user.Username,
		user.Name,
		user.Email,
		user.Phone,
		user.PasswordHash,
		user.AccountType,
		user.Status,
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

// GetUserByID gets a user by ID
func (r *UserRepository) GetUserByID(ctx context.Context, id uint64) (*models.User, error) {
	query := `
		SELECT 
			id, username, name, email, phone, password_hash,
			account_type, status, avatar_url, cover_url,
			is_email_verified, is_phone_verified, is_identity_verified,
			verification_status, verified_at, verification_expires_at,
			last_seen_at, posts_count, followers_count, following_count, friends_count,
			created_at, updated_at
		FROM users
		WHERE id = ?
	`

	var user models.User
	err := database.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.Username,
		&user.Name,
		&user.Email,
		&user.Phone,
		&user.PasswordHash,
		&user.AccountType,
		&user.Status,
		&user.AvatarURL,
		&user.CoverURL,
		&user.IsEmailVerified,
		&user.IsPhoneVerified,
		&user.IsIdentityVerified,
		&user.VerificationStatus,
		&user.VerifiedAt,
		&user.VerificationExpiresAt,
		&user.LastSeenAt,
		&user.PostsCount,
		&user.FollowersCount,
		&user.FollowingCount,
		&user.FriendsCount,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// GetUserByEmail gets a user by email
func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `
		SELECT 
			id, username, name, email, phone, password_hash,
			account_type, status, avatar_url, cover_url,
			is_email_verified, is_phone_verified, is_identity_verified,
			verification_status, verified_at, verification_expires_at,
			last_seen_at, posts_count, followers_count, following_count, friends_count,
			created_at, updated_at
		FROM users
		WHERE email = ?
	`

	var user models.User
	err := database.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.Username,
		&user.Name,
		&user.Email,
		&user.Phone,
		&user.PasswordHash,
		&user.AccountType,
		&user.Status,
		&user.AvatarURL,
		&user.CoverURL,
		&user.IsEmailVerified,
		&user.IsPhoneVerified,
		&user.IsIdentityVerified,
		&user.VerificationStatus,
		&user.VerifiedAt,
		&user.VerificationExpiresAt,
		&user.LastSeenAt,
		&user.PostsCount,
		&user.FollowersCount,
		&user.FollowingCount,
		&user.FriendsCount,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// GetUserByUsername gets a user by username
func (r *UserRepository) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	query := `
		SELECT 
			id, username, name, email, phone, password_hash,
			account_type, status, avatar_url, cover_url,
			is_email_verified, is_phone_verified, is_identity_verified,
			verification_status, verified_at, verification_expires_at,
			last_seen_at, posts_count, followers_count, following_count, friends_count,
			created_at, updated_at
		FROM users
		WHERE username = ?
	`

	var user models.User
	err := database.QueryRowContext(ctx, query, username).Scan(
		&user.ID,
		&user.Username,
		&user.Name,
		&user.Email,
		&user.Phone,
		&user.PasswordHash,
		&user.AccountType,
		&user.Status,
		&user.AvatarURL,
		&user.CoverURL,
		&user.IsEmailVerified,
		&user.IsPhoneVerified,
		&user.IsIdentityVerified,
		&user.VerificationStatus,
		&user.VerifiedAt,
		&user.VerificationExpiresAt,
		&user.LastSeenAt,
		&user.PostsCount,
		&user.FollowersCount,
		&user.FollowingCount,
		&user.FriendsCount,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// UpdateUser updates a user
func (r *UserRepository) UpdateUser(ctx context.Context, user *models.User) error {
	query := `
		UPDATE users 
		SET name = ?, phone = ?, avatar_url = ?, cover_url = ?, 
			updated_at = ?
		WHERE id = ?
	`
	_, err := database.ExecContext(ctx, query,
		user.Name,
		user.Phone,
		user.AvatarURL,
		user.CoverURL,
		time.Now(),
		user.ID,
	)
	return err
}

// UpdatePassword updates a user's password
func (r *UserRepository) UpdatePassword(ctx context.Context, userID uint64, hashedPassword string) error {
	query := "UPDATE users SET password_hash = ?, updated_at = ? WHERE id = ?"
	_, err := database.ExecContext(ctx, query, hashedPassword, time.Now(), userID)
	return err
}

// UpdateLastSeen updates a user's last seen time
func (r *UserRepository) UpdateLastSeen(ctx context.Context, userID uint64) error {
	query := "UPDATE users SET last_seen_at = ? WHERE id = ?"
	_, err := database.ExecContext(ctx, query, time.Now(), userID)
	return err
}

// DeleteUser soft deletes a user
func (r *UserRepository) DeleteUser(ctx context.Context, userID uint64) error {
	query := "UPDATE users SET status = 'DEACTIVATED', updated_at = ? WHERE id = ?"
	_, err := database.ExecContext(ctx, query, time.Now(), userID)
	return err
}

// SearchUsers searches for users by username or name
func (r *UserRepository) SearchUsers(ctx context.Context, query string, limit, offset int) ([]*models.User, int64, error) {
	searchPattern := "%" + query + "%"

	// Search query
	searchQuery := `
		SELECT 
			id, username, name, email, phone, password_hash,
			account_type, status, avatar_url, cover_url,
			is_email_verified, is_phone_verified, is_identity_verified,
			verification_status, verified_at, verification_expires_at,
			last_seen_at, posts_count, followers_count, following_count, friends_count,
			created_at, updated_at
		FROM users
		WHERE status = 'ACTIVE'
		AND (username LIKE ? OR name LIKE ? OR email LIKE ?)
		ORDER BY 
			CASE 
				WHEN username LIKE ? THEN 1
				WHEN name LIKE ? THEN 2
				ELSE 3
			END,
			followers_count DESC
		LIMIT ? OFFSET ?
	`

	rows, err := database.QueryContext(ctx, searchQuery,
		searchPattern, searchPattern, searchPattern,
		query+"%", query+"%",
		limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(
			&user.ID,
			&user.Username,
			&user.Name,
			&user.Email,
			&user.Phone,
			&user.PasswordHash,
			&user.AccountType,
			&user.Status,
			&user.AvatarURL,
			&user.CoverURL,
			&user.IsEmailVerified,
			&user.IsPhoneVerified,
			&user.IsIdentityVerified,
			&user.VerificationStatus,
			&user.VerifiedAt,
			&user.VerificationExpiresAt,
			&user.LastSeenAt,
			&user.PostsCount,
			&user.FollowersCount,
			&user.FollowingCount,
			&user.FriendsCount,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, &user)
	}

	// Get total count
	var total int64
	countQuery := `
		SELECT COUNT(*) FROM users
		WHERE status = 'ACTIVE'
		AND (username LIKE ? OR name LIKE ? OR email LIKE ?)
	`
	err = database.QueryRowContext(ctx, countQuery,
		searchPattern, searchPattern, searchPattern,
	).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// UserExists checks if a user exists by email or username
func (r *UserRepository) UserExists(ctx context.Context, email, username string) (bool, error) {
	query := "SELECT EXISTS(SELECT 1 FROM users WHERE email = ? OR username = ?)"
	var exists bool
	err := database.QueryRowContext(ctx, query, email, username).Scan(&exists)
	return exists, err
}

// ============================================================
// USER PROFILE REPOSITORY
// ============================================================

type UserProfileRepository struct{}

func NewUserProfileRepository() *UserProfileRepository {
	return &UserProfileRepository{}
}

// CreateProfile creates a user profile
func (r *UserProfileRepository) CreateProfile(ctx context.Context, profile *models.UserProfile) error {
	query := `
		INSERT INTO user_profiles (
			user_id, bio, education, work, location, website, interests,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := database.ExecContext(ctx, query,
		profile.UserID,
		profile.Bio,
		profile.Education,
		profile.Work,
		profile.Location,
		profile.Website,
		profile.Interests,
		time.Now(),
		time.Now(),
	)
	return err
}

// GetProfileByUserID gets a user profile by user ID
func (r *UserProfileRepository) GetProfileByUserID(ctx context.Context, userID uint64) (*models.UserProfile, error) {
	query := `
		SELECT user_id, bio, education, work, location, website, interests,
			created_at, updated_at
		FROM user_profiles
		WHERE user_id = ?
	`

	var profile models.UserProfile
	err := database.QueryRowContext(ctx, query, userID).Scan(
		&profile.UserID,
		&profile.Bio,
		&profile.Education,
		&profile.Work,
		&profile.Location,
		&profile.Website,
		&profile.Interests,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &profile, nil
}

// UpdateProfile updates a user profile
func (r *UserProfileRepository) UpdateProfile(ctx context.Context, profile *models.UserProfile) error {
	query := `
		UPDATE user_profiles 
		SET bio = ?, education = ?, work = ?, location = ?, website = ?, interests = ?,
			updated_at = ?
		WHERE user_id = ?
	`

	_, err := database.ExecContext(ctx, query,
		profile.Bio,
		profile.Education,
		profile.Work,
		profile.Location,
		profile.Website,
		profile.Interests,
		time.Now(),
		profile.UserID,
	)
	return err
}

// ============================================================
// USER PRIVACY REPOSITORY
// ============================================================

type UserPrivacyRepository struct{}

func NewUserPrivacyRepository() *UserPrivacyRepository {
	return &UserPrivacyRepository{}
}

// CreatePrivacy creates user privacy settings
func (r *UserPrivacyRepository) CreatePrivacy(ctx context.Context, privacy *models.UserPrivacy) error {
	query := `
		INSERT INTO user_privacy (
			user_id, profile_visibility, message_permission,
			friend_request_permission, show_email, show_phone, show_last_seen
		) VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	_, err := database.ExecContext(ctx, query,
		privacy.UserID,
		privacy.ProfileVisibility,
		privacy.MessagePermission,
		privacy.FriendRequestPermission,
		privacy.ShowEmail,
		privacy.ShowPhone,
		privacy.ShowLastSeen,
	)
	return err
}

// GetPrivacyByUserID gets user privacy settings by user ID
func (r *UserPrivacyRepository) GetPrivacyByUserID(ctx context.Context, userID uint64) (*models.UserPrivacy, error) {
	query := `
		SELECT 
			user_id, profile_visibility, message_permission,
			friend_request_permission, show_email, show_phone, show_last_seen
		FROM user_privacy
		WHERE user_id = ?
	`

	var privacy models.UserPrivacy
	err := database.QueryRowContext(ctx, query, userID).Scan(
		&privacy.UserID,
		&privacy.ProfileVisibility,
		&privacy.MessagePermission,
		&privacy.FriendRequestPermission,
		&privacy.ShowEmail,
		&privacy.ShowPhone,
		&privacy.ShowLastSeen,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &privacy, nil
}

// UpdatePrivacy updates user privacy settings
func (r *UserPrivacyRepository) UpdatePrivacy(ctx context.Context, privacy *models.UserPrivacy) error {
	query := `
		UPDATE user_privacy 
		SET profile_visibility = ?, message_permission = ?,
			friend_request_permission = ?, show_email = ?, show_phone = ?, show_last_seen = ?
		WHERE user_id = ?
	`

	_, err := database.ExecContext(ctx, query,
		privacy.ProfileVisibility,
		privacy.MessagePermission,
		privacy.FriendRequestPermission,
		privacy.ShowEmail,
		privacy.ShowPhone,
		privacy.ShowLastSeen,
		privacy.UserID,
	)
	return err
}

// ============================================================
// FOLLOW REPOSITORY
// ============================================================

type FollowRepository struct{}

func NewFollowRepository() *FollowRepository {
	return &FollowRepository{}
}

// FollowUser creates a follow relationship
func (r *FollowRepository) FollowUser(ctx context.Context, followerID, followingID uint64) error {
	query := "INSERT INTO follows (follower_id, following_id, created_at) VALUES (?, ?, ?)"
	_, err := database.ExecContext(ctx, query, followerID, followingID, time.Now())
	if err != nil {
		return err
	}

	// Update counts
	updateQuery := "UPDATE users SET followers_count = followers_count + 1 WHERE id = ?"
	database.ExecContext(ctx, updateQuery, followingID)

	updateQuery = "UPDATE users SET following_count = following_count + 1 WHERE id = ?"
	database.ExecContext(ctx, updateQuery, followerID)

	return nil
}

// UnfollowUser removes a follow relationship
func (r *FollowRepository) UnfollowUser(ctx context.Context, followerID, followingID uint64) error {
	query := "DELETE FROM follows WHERE follower_id = ? AND following_id = ?"
	result, err := database.ExecContext(ctx, query, followerID, followingID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected > 0 {
		// Update counts
		updateQuery := "UPDATE users SET followers_count = followers_count - 1 WHERE id = ? AND followers_count > 0"
		database.ExecContext(ctx, updateQuery, followingID)

		updateQuery = "UPDATE users SET following_count = following_count - 1 WHERE id = ? AND following_count > 0"
		database.ExecContext(ctx, updateQuery, followerID)
	}

	return nil
}

// IsFollowing checks if a user is following another user
func (r *FollowRepository) IsFollowing(ctx context.Context, followerID, followingID uint64) (bool, error) {
	query := "SELECT EXISTS(SELECT 1 FROM follows WHERE follower_id = ? AND following_id = ?)"
	var exists bool
	err := database.QueryRowContext(ctx, query, followerID, followingID).Scan(&exists)
	return exists, err
}

// GetFollowers gets all followers of a user
func (r *FollowRepository) GetFollowers(ctx context.Context, userID uint64, limit, offset int) ([]uint64, int64, error) {
	query := `
		SELECT follower_id
		FROM follows
		WHERE following_id = ?
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := database.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var userIDs []uint64
	for rows.Next() {
		var id uint64
		err := rows.Scan(&id)
		if err != nil {
			return nil, 0, err
		}
		userIDs = append(userIDs, id)
	}

	// Get total count
	var total int64
	countQuery := "SELECT COUNT(*) FROM follows WHERE following_id = ?"
	err = database.QueryRowContext(ctx, countQuery, userID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	return userIDs, total, nil
}

// GetFollowing gets all users a user is following
func (r *FollowRepository) GetFollowing(ctx context.Context, userID uint64, limit, offset int) ([]uint64, int64, error) {
	query := `
		SELECT following_id
		FROM follows
		WHERE follower_id = ?
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := database.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var userIDs []uint64
	for rows.Next() {
		var id uint64
		err := rows.Scan(&id)
		if err != nil {
			return nil, 0, err
		}
		userIDs = append(userIDs, id)
	}

	// Get total count
	var total int64
	countQuery := "SELECT COUNT(*) FROM follows WHERE follower_id = ?"
	err = database.QueryRowContext(ctx, countQuery, userID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	return userIDs, total, nil
}

// GetFollowCounts gets follower and following counts for a user
func (r *FollowRepository) GetFollowCounts(ctx context.Context, userID uint64) (followers, following int64, err error) {
	query := "SELECT followers_count, following_count FROM users WHERE id = ?"
	err = database.QueryRowContext(ctx, query, userID).Scan(&followers, &following)
	return
}

// ============================================================
// FRIENDSHIP REPOSITORY
// ============================================================

type FriendshipRepository struct{}

func NewFriendshipRepository() *FriendshipRepository {
	return &FriendshipRepository{}
}

// SendFriendRequest sends a friend request
func (r *FriendshipRepository) SendFriendRequest(ctx context.Context, requesterID, addresseeID uint64) error {
	query := `
		INSERT INTO friendships (requester_id, addressee_id, status, created_at, updated_at)
		VALUES (?, ?, 'PENDING', ?, ?)
	`
	_, err := database.ExecContext(ctx, query, requesterID, addresseeID, time.Now(), time.Now())
	return err
}

// AcceptFriendRequest accepts a friend request
func (r *FriendshipRepository) AcceptFriendRequest(ctx context.Context, requesterID, addresseeID uint64) error {
	query := `
		UPDATE friendships 
		SET status = 'ACCEPTED', updated_at = ?
		WHERE requester_id = ? AND addressee_id = ?
	`
	_, err := database.ExecContext(ctx, query, time.Now(), requesterID, addresseeID)
	if err != nil {
		return err
	}

	// Update friends count
	updateQuery := "UPDATE users SET friends_count = friends_count + 1 WHERE id IN (?, ?)"
	_, err = database.ExecContext(ctx, updateQuery, requesterID, addresseeID)
	return err
}

// DeclineFriendRequest declines a friend request
func (r *FriendshipRepository) DeclineFriendRequest(ctx context.Context, requesterID, addresseeID uint64) error {
	query := `
		UPDATE friendships 
		SET status = 'DECLINED', updated_at = ?
		WHERE requester_id = ? AND addressee_id = ?
	`
	_, err := database.ExecContext(ctx, query, time.Now(), requesterID, addresseeID)
	return err
}

// BlockUser blocks a user
func (r *FriendshipRepository) BlockUser(ctx context.Context, blockerID, blockedID uint64) error {
	query := `
		INSERT INTO blocks (blocker_id, blocked_id, created_at) 
		VALUES (?, ?, ?)
	`
	_, err := database.ExecContext(ctx, query, blockerID, blockedID, time.Now())
	if err != nil {
		return err
	}

	// Remove friendship if exists
	deleteQuery := `
		DELETE FROM friendships 
		WHERE (requester_id = ? AND addressee_id = ?) 
		   OR (requester_id = ? AND addressee_id = ?)
	`
	_, err = database.ExecContext(ctx, deleteQuery, blockerID, blockedID, blockedID, blockerID)
	return err
}

// UnblockUser unblocks a user
func (r *FriendshipRepository) UnblockUser(ctx context.Context, blockerID, blockedID uint64) error {
	query := "DELETE FROM blocks WHERE blocker_id = ? AND blocked_id = ?"
	_, err := database.ExecContext(ctx, query, blockerID, blockedID)
	return err
}

// IsBlocked checks if a user is blocked
func (r *FriendshipRepository) IsBlocked(ctx context.Context, blockerID, blockedID uint64) (bool, error) {
	query := "SELECT EXISTS(SELECT 1 FROM blocks WHERE blocker_id = ? AND blocked_id = ?)"
	var exists bool
	err := database.QueryRowContext(ctx, query, blockerID, blockedID).Scan(&exists)
	return exists, err
}

// GetFriends gets all friends of a user
func (r *FriendshipRepository) GetFriends(ctx context.Context, userID uint64, limit, offset int) ([]uint64, int64, error) {
	query := `
		SELECT 
			CASE 
				WHEN requester_id = ? THEN addressee_id
				ELSE requester_id
			END as friend_id
		FROM friendships
		WHERE (requester_id = ? OR addressee_id = ?) AND status = 'ACCEPTED'
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := database.QueryContext(ctx, query, userID, userID, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var userIDs []uint64
	for rows.Next() {
		var id uint64
		err := rows.Scan(&id)
		if err != nil {
			return nil, 0, err
		}
		userIDs = append(userIDs, id)
	}

	// Get total count
	var total int64
	countQuery := `
		SELECT COUNT(*)
		FROM friendships
		WHERE (requester_id = ? OR addressee_id = ?) AND status = 'ACCEPTED'
	`
	err = database.QueryRowContext(ctx, countQuery, userID, userID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	return userIDs, total, nil
}

// GetFriendRequests gets pending friend requests for a user
func (r *FriendshipRepository) GetFriendRequests(ctx context.Context, userID uint64, limit, offset int) ([]uint64, int64, error) {
	query := `
		SELECT requester_id
		FROM friendships
		WHERE addressee_id = ? AND status = 'PENDING'
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := database.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var userIDs []uint64
	for rows.Next() {
		var id uint64
		err := rows.Scan(&id)
		if err != nil {
			return nil, 0, err
		}
		userIDs = append(userIDs, id)
	}

	// Get total count
	var total int64
	countQuery := "SELECT COUNT(*) FROM friendships WHERE addressee_id = ? AND status = 'PENDING'"
	err = database.QueryRowContext(ctx, countQuery, userID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	return userIDs, total, nil
}
