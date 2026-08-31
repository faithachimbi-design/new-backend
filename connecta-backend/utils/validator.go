package utils

import (
	"regexp"
	"strings"
	"unicode"
)

func IsValidEmail(email string) bool {
	if email == "" {
		return false
	}
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

func IsValidUsername(username string) bool {
	if username == "" {
		return false
	}
	if len(username) < 3 || len(username) > 50 {
		return false
	}
	usernameRegex := regexp.MustCompile(`^[a-zA-Z0-9_.]+$`)
	return usernameRegex.MatchString(username)
}

func IsValidPhone(phone string) bool {
	if phone == "" {
		return true
	}
	cleaned := strings.ReplaceAll(phone, " ", "")
	cleaned = strings.ReplaceAll(cleaned, "-", "")
	cleaned = strings.ReplaceAll(cleaned, "(", "")
	cleaned = strings.ReplaceAll(cleaned, ")", "")
	cleaned = strings.ReplaceAll(cleaned, "+", "")
	if !regexp.MustCompile(`^[0-9]+$`).MatchString(cleaned) {
		return false
	}
	length := len(cleaned)
	return length >= 7 && length <= 15
}

func IsValidPassword(password string) bool {
	if password == "" {
		return false
	}
	if len(password) < 6 {
		return false
	}
	hasLetter := false
	hasNumber := false
	for _, char := range password {
		if unicode.IsLetter(char) {
			hasLetter = true
		}
		if unicode.IsNumber(char) {
			hasNumber = true
		}
	}
	return hasLetter && hasNumber
}

func IsValidURL(url string) bool {
	if url == "" {
		return true
	}
	urlRegex := regexp.MustCompile(`^(http|https)://[a-zA-Z0-9\-\.]+\.[a-zA-Z]{2,}(/\S*)?$`)
	return urlRegex.MatchString(url)
}

func SanitizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func SanitizeUsername(username string) string {
	username = strings.TrimSpace(username)
	usernameRegex := regexp.MustCompile(`[^a-zA-Z0-9_.]`)
	return usernameRegex.ReplaceAllString(username, "")
}
