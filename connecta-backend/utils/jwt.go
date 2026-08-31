package utils

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"connecta-backend/config"
)

// ============================================================
// JWT CLAIMS
// ============================================================

type Claims struct {
	UserID   uint64 `json:"user_id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role,omitempty"`
	jwt.RegisteredClaims
}

// ============================================================
// JWT MANAGER
// ============================================================

type JWTManager struct {
	secret        string
	accessExpiry  time.Duration
	refreshExpiry time.Duration
	issuer        string
	audience      string
}

var jwtManager *JWTManager

// ============================================================
// INIT JWT MANAGER
// ============================================================

func init() {
	cfg := config.Load()
	jwtManager = &JWTManager{
		secret:        cfg.JWT.Secret,
		accessExpiry:  cfg.JWT.AccessExpiry,
		refreshExpiry: cfg.JWT.RefreshExpiry,
		issuer:        cfg.JWT.Issuer,
		audience:      cfg.JWT.Audience,
	}
}

// ============================================================
// GENERATE TOKEN PAIR
// ============================================================

func GenerateTokenPair(userID uint64, username, email string) (string, string, error) {
	accessToken, err := GenerateAccessToken(userID, username, email)
	if err != nil {
		return "", "", err
	}

	refreshToken, err := GenerateRefreshToken(userID, username, email)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

// ============================================================
// GENERATE ACCESS TOKEN
// ============================================================

func GenerateAccessToken(userID uint64, username, email string) (string, error) {
	claims := &Claims{
		UserID:   userID,
		Username: username,
		Email:    email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(jwtManager.accessExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			ID:        uuid.New().String(),
			Issuer:    jwtManager.issuer,
			Audience:  []string{jwtManager.audience},
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(jwtManager.secret))
}

// ============================================================
// GENERATE REFRESH TOKEN
// ============================================================

func GenerateRefreshToken(userID uint64, username, email string) (string, error) {
	claims := &Claims{
		UserID:   userID,
		Username: username,
		Email:    email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(jwtManager.refreshExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			ID:        uuid.New().String(),
			Issuer:    jwtManager.issuer,
			Audience:  []string{jwtManager.audience},
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(jwtManager.secret))
}

// ============================================================
// GENERATE CUSTOM TOKEN
// ============================================================

func GenerateCustomToken(userID uint64, username, email string, expiry time.Duration) (string, error) {
	claims := &Claims{
		UserID:   userID,
		Username: username,
		Email:    email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        uuid.New().String(),
			Issuer:    jwtManager.issuer,
			Audience:  []string{jwtManager.audience},
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(jwtManager.secret))
}

// ============================================================
// VALIDATE TOKEN
// ============================================================

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("token has expired")
	ErrMalformedToken = errors.New("malformed token")
)

func ValidateToken(tokenString string) (*Claims, error) {
	if tokenString == "" {
		return nil, ErrInvalidToken
	}

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// Validate signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return []byte(jwtManager.secret), nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		if errors.Is(err, jwt.ErrTokenMalformed) {
			return nil, ErrMalformedToken
		}
		return nil, ErrInvalidToken
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, ErrInvalidToken
}

// ============================================================
// VALIDATE TOKEN WITH CUSTOM SECRET
// ============================================================

func ValidateTokenWithSecret(tokenString, secret string) (*Claims, error) {
	if tokenString == "" {
		return nil, ErrInvalidToken
	}

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return []byte(secret), nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		if errors.Is(err, jwt.ErrTokenMalformed) {
			return nil, ErrMalformedToken
		}
		return nil, ErrInvalidToken
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, ErrInvalidToken
}

// ============================================================
// REFRESH ACCESS TOKEN
// ============================================================

func RefreshAccessToken(refreshToken string) (string, error) {
	claims, err := ValidateToken(refreshToken)
	if err != nil {
		return "", err
	}

	return GenerateAccessToken(claims.UserID, claims.Username, claims.Email)
}

// ============================================================
// GET TOKEN EXPIRY
// ============================================================

func GetTokenExpiry(tokenString string) (time.Time, error) {
	claims, err := ValidateToken(tokenString)
	if err != nil {
		return time.Time{}, err
	}
	return claims.ExpiresAt.Time, nil
}

// ============================================================
// GET TOKEN ID
// ============================================================

func GetTokenID(tokenString string) (string, error) {
	claims, err := ValidateToken(tokenString)
	if err != nil {
		return "", err
	}
	return claims.ID, nil
}

// ============================================================
// GET USER INFO FROM TOKEN
// ============================================================

type TokenUserInfo struct {
	UserID   uint64 `json:"user_id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

func GetUserInfoFromToken(tokenString string) (*TokenUserInfo, error) {
	claims, err := ValidateToken(tokenString)
	if err != nil {
		return nil, err
	}

	return &TokenUserInfo{
		UserID:   claims.UserID,
		Username: claims.Username,
		Email:    claims.Email,
	}, nil
}

// ============================================================
// IS TOKEN EXPIRED
// ============================================================

func IsTokenExpired(tokenString string) bool {
	_, err := ValidateToken(tokenString)
	return err == ErrExpiredToken
}

// ============================================================
// IS TOKEN VALID
// ============================================================

func IsTokenValid(tokenString string) bool {
	_, err := ValidateToken(tokenString)
	return err == nil
}

// ============================================================
// GET TOKEN REMAINING TIME
// ============================================================

func GetTokenRemainingTime(tokenString string) (time.Duration, error) {
	expiry, err := GetTokenExpiry(tokenString)
	if err != nil {
		return 0, err
	}
	remaining := time.Until(expiry)
	if remaining < 0 {
		return 0, ErrExpiredToken
	}
	return remaining, nil
}

// ============================================================
// GENERATE VERIFICATION TOKEN
// ============================================================

func GenerateVerificationToken(email string) (string, error) {
	expiry := 24 * time.Hour // 24 hours
	claims := &jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ID:        uuid.New().String(),
		Subject:   email,
		Issuer:    jwtManager.issuer,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(jwtManager.secret))
}

// ============================================================
// GENERATE PASSWORD RESET TOKEN
// ============================================================

func GeneratePasswordResetToken(email string) (string, error) {
	expiry := 1 * time.Hour // 1 hour
	claims := &jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ID:        uuid.New().String(),
		Subject:   email,
		Issuer:    jwtManager.issuer,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(jwtManager.secret))
}

// ============================================================
// VALIDATE EMAIL VERIFICATION TOKEN
// ============================================================

func ValidateVerificationToken(tokenString string) (string, error) {
	claims, err := ValidateToken(tokenString)
	if err != nil {
		return "", err
	}
	return claims.Subject, nil
}

// ============================================================
// GET CONFIG
// ============================================================

func GetJWTConfig() map[string]interface{} {
	return map[string]interface{}{
		"secret":         jwtManager.secret,
		"access_expiry":  jwtManager.accessExpiry.String(),
		"refresh_expiry": jwtManager.refreshExpiry.String(),
		"issuer":         jwtManager.issuer,
		"audience":       jwtManager.audience,
	}
}

// ============================================================
// UPDATE JWT SECRET (for testing)
// ============================================================

func SetJWTSecret(secret string) {
	jwtManager.secret = secret
}
