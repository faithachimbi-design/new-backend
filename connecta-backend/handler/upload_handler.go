package handler

import (
	"encoding/base64"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
    "strconv"

	"github.com/gin-gonic/gin"
	"connecta-backend/database"
	"connecta-backend/utils"
)

const (
	MaxImageSize = 5 * 1024 * 1024   // 5MB
	MaxVideoSize = 50 * 1024 * 1024  // 50MB
	MaxFileSize  = 10 * 1024 * 1024  // 10MB
)

// ImgBB configuration
const (
	imgbbAPIKey    = "318a4a374f6db14d81a9f98c2f95b0b5"
	imgbbUploadURL = "https://api.imgbb.com/1/upload"
)

var AllowedImageTypes = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true,
	".gif": true, ".webp": true, ".svg": true,
}
var AllowedVideoTypes = map[string]bool{
	".mp4": true, ".mov": true, ".avi": true, ".mkv": true, ".webm": true,
}
var AllowedFileTypes = map[string]bool{
	".pdf": true, ".doc": true, ".docx": true,
	".txt": true, ".zip": true, ".rar": true,
}

// ImgBB response structure
type ImgBBResponse struct {
	Success bool                   `json:"success"`
	Data    map[string]interface{} `json:"data"`
	Status  int                    `json:"status"`
	Error   struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// uploadToImgBB uploads a file to ImgBB and returns the URL
func uploadToImgBB(file multipart.File, filename string, expiration int) (string, string, error) {
	// Read file content
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		return "", "", fmt.Errorf("failed to read file: %w", err)
	}

	// IMPORTANT: Encode to base64 (ImgBB requires base64 encoding)
	base64Image := base64.StdEncoding.EncodeToString(fileBytes)
	
	// Prepare multipart form
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	
	// Add API key
	writer.WriteField("key", imgbbAPIKey)
	
	// Add expiration if provided
	if expiration > 0 {
		writer.WriteField("expiration", fmt.Sprintf("%d", expiration))
	}
	
	// Add the image as base64
	writer.WriteField("image", base64Image)
	writer.WriteField("name", filename)
	
	if err := writer.Close(); err != nil {
		return "", "", fmt.Errorf("failed to close writer: %w", err)
	}
	
	// Send to ImgBB
	req, err := http.NewRequest("POST", imgbbUploadURL, body)
	if err != nil {
		return "", "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("failed to upload: %w", err)
	}
	defer resp.Body.Close()
	
	// Parse response
	var result ImgBBResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", "", fmt.Errorf("failed to parse response: %w", err)
	}
	
	if !result.Success {
		return "", "", fmt.Errorf("ImgBB upload failed: %s", result.Error.Message)
	}
	
	// Extract URL from map
	url, _ := result.Data["url"].(string)
	deleteURL, _ := result.Data["delete_url"].(string)
	return url, deleteURL, nil
}

// UploadImage uploads image to ImgBB
func UploadImage(c *gin.Context) {
	file, header, err := c.Request.FormFile("image")
	if err != nil {
		utils.BadRequest(c, "No image file provided")
		return
	}
	defer file.Close()

	if header.Size > MaxImageSize {
		utils.BadRequest(c, fmt.Sprintf("Image too large. Max size: %dMB", MaxImageSize/(1024*1024)))
		return
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !AllowedImageTypes[ext] {
		utils.BadRequest(c, "Invalid image format. Allowed: jpg, jpeg, png, gif, webp, svg")
		return
	}

	// Upload to ImgBB
	url, deleteURL, err := uploadToImgBB(file, header.Filename, 0)
	if err != nil {
		utils.InternalServerError(c, "Failed to upload image: "+err.Error())
		return
	}

	// You might want to store the deleteURL in your database for future reference
	// to allow users to delete their images

	utils.SuccessResponse(c, gin.H{
		"filename":   header.Filename,
		"url":        url,
		"delete_url": deleteURL,
		"size":       header.Size,
		"source":     "imgbb",
	})
}

// UploadVideo uploads video to ImgBB (note: ImgBB only supports images)
// For videos, you might want to keep local storage or use a dedicated video service
func UploadVideo(c *gin.Context) {
	file, header, err := c.Request.FormFile("video")
	if err != nil {
		utils.BadRequest(c, "No video file provided")
		return
	}
	defer file.Close()

	if header.Size > MaxVideoSize {
		utils.BadRequest(c, fmt.Sprintf("Video too large. Max size: %dMB", MaxVideoSize/(1024*1024)))
		return
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !AllowedVideoTypes[ext] {
		utils.BadRequest(c, "Invalid video format. Allowed: mp4, mov, avi, mkv, webm")
		return
	}

	// For now, keep local storage for videos
	// ImgBB is for images only
	filename := fmt.Sprintf("%d_%d%s", time.Now().UnixNano(), time.Now().Unix(), ext)
	filepath := "uploads/videos/" + filename

	if err := saveFile(file, filepath); err != nil {
		utils.InternalServerError(c, "Failed to save video: "+err.Error())
		return
	}

	utils.SuccessResponse(c, gin.H{
		"filename": filename,
		"url":      "/uploads/videos/" + filename,
		"full_url": "http://164.68.118.192:8080/uploads/videos/" + filename,
		"size":     header.Size,
	})
}

// UploadFile uploads file to ImgBB (limited to images only)
// For other files, keep local storage
func UploadFile(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		utils.BadRequest(c, "No file provided")
		return
	}
	defer file.Close()

	if header.Size > MaxFileSize {
		utils.BadRequest(c, fmt.Sprintf("File too large. Max size: %dMB", MaxFileSize/(1024*1024)))
		return
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !AllowedFileTypes[ext] {
		utils.BadRequest(c, "Invalid file format. Allowed: pdf, doc, docx, txt, zip, rar")
		return
	}

	// Keep local storage for documents
	filename := fmt.Sprintf("%d_%d%s", time.Now().UnixNano(), time.Now().Unix(), ext)
	filepath := "uploads/files/" + filename

	if err := saveFile(file, filepath); err != nil {
		utils.InternalServerError(c, "Failed to save file: "+err.Error())
		return
	}

	utils.SuccessResponse(c, gin.H{
		"filename": filename,
		"url":      "/uploads/files/" + filename,
		"full_url": "http://164.68.118.192:8080/uploads/files/" + filename,
		"size":     header.Size,
	})
}

// UploadAvatar uploads avatar to ImgBB and updates user
func UploadAvatar(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Unauthorized")
		return
	}

	file, header, err := c.Request.FormFile("avatar")
	if err != nil {
		utils.BadRequest(c, "No avatar file provided")
		return
	}
	defer file.Close()

	if header.Size > MaxImageSize {
		utils.BadRequest(c, fmt.Sprintf("Avatar too large. Max size: %dMB", MaxImageSize/(1024*1024)))
		return
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !AllowedImageTypes[ext] {
		utils.BadRequest(c, "Invalid image format. Allowed: jpg, jpeg, png, gif, webp")
		return
	}

	// Upload to ImgBB
	avatarURL, deleteURL, err := uploadToImgBB(file, fmt.Sprintf("avatar_%d", userID), 0)
	if err != nil {
		utils.InternalServerError(c, "Failed to upload avatar: "+err.Error())
		return
	}

	// Update user in database
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	updateQuery := "UPDATE users SET avatar_url = ?, updated_at = ? WHERE id = ?"
	_, err = database.ExecContext(ctx, updateQuery, avatarURL, time.Now(), userID)
	if err != nil {
		// Log error but continue
	}

	utils.SuccessResponse(c, gin.H{
		"filename":    header.Filename,
		"avatar_url":  avatarURL,
		"delete_url":  deleteURL,
		"size":        header.Size,
		"source":      "imgbb",
	})
}

// ImgBB-specific upload with expiration
func UploadImageWithExpiration(c *gin.Context) {
	file, header, err := c.Request.FormFile("image")
	if err != nil {
		utils.BadRequest(c, "No image file provided")
		return
	}
	defer file.Close()

	if header.Size > MaxImageSize {
		utils.BadRequest(c, fmt.Sprintf("Image too large. Max size: %dMB", MaxImageSize/(1024*1024)))
		return
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !AllowedImageTypes[ext] {
		utils.BadRequest(c, "Invalid image format. Allowed: jpg, jpeg, png, gif, webp, svg")
		return
	}

	// Get expiration from request (in seconds)
	expiration := 86400 // Default 24 hours
	if expStr := c.Query("expiration"); expStr != "" {
		if exp, err := strconv.Atoi(expStr); err == nil && exp >= 60 && exp <= 15552000 {
			expiration = exp
		}
	}

	// Upload to ImgBB with expiration
	url, deleteURL, err := uploadToImgBB(file, header.Filename, expiration)
	if err != nil {
		utils.InternalServerError(c, "Failed to upload image: "+err.Error())
		return
	}

	utils.SuccessResponse(c, gin.H{
		"filename":    header.Filename,
		"url":         url,
		"delete_url":  deleteURL,
		"size":        header.Size,
		"expiration":  expiration,
		"expires_in":  fmt.Sprintf("%d seconds", expiration),
		"source":      "imgbb",
	})
}

// saveFile is kept for video and document uploads
func saveFile(file multipart.File, filepath string) error {
	dir := filepath[:strings.LastIndex(filepath, "/")]
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	dst, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer dst.Close()

	_, err = io.Copy(dst, file)
	return err
}
// UploadPostImageImgBB - Upload post images to ImgBB
func UploadPostImageImgBB(c *gin.Context) {
	file, header, err := c.Request.FormFile("image")
	if err != nil {
		utils.BadRequest(c, "No image file provided")
		return
	}
	defer file.Close()

	if header.Size > MaxImageSize {
		utils.BadRequest(c, fmt.Sprintf("Image too large. Max size: %dMB", MaxImageSize/(1024*1024)))
		return
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !AllowedImageTypes[ext] {
		utils.BadRequest(c, "Invalid image format. Allowed: jpg, jpeg, png, gif, webp, svg")
		return
	}

	// Upload to ImgBB
	url, deleteURL, err := uploadToImgBB(file, header.Filename, 0)
	if err != nil {
		utils.InternalServerError(c, "Failed to upload image to ImgBB: "+err.Error())
		return
	}

	utils.SuccessResponse(c, gin.H{
		"filename":   header.Filename,
		"url":        url,
		"delete_url": deleteURL,
		"size":       header.Size,
		"source":     "imgbb",
	})
}

// UploadToCatbox uploads any file to catbox.moe (free, up to 200MB)

// UploadFileCatbox - Upload any file to Catbox (free, 200MB limit)

// UploadAnyFile - Universal upload handler for all file types

// Helper function to get MIME type

// UploadImageLocal - local storage for images (fallback)
func UploadImageLocal(c *gin.Context) {
	file, header, err := c.Request.FormFile("image")
	if err != nil {
		utils.BadRequest(c, "No image file provided")
		return
	}
	defer file.Close()

	if header.Size > MaxImageSize {
		utils.BadRequest(c, fmt.Sprintf("Image too large. Max size: %dMB", MaxImageSize/(1024*1024)))
		return
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !AllowedImageTypes[ext] {
		utils.BadRequest(c, "Invalid image format")
		return
	}

	// Save locally
	filename := fmt.Sprintf("%d_%d%s", time.Now().UnixNano(), time.Now().Unix(), ext)
	filepath := "uploads/images/" + filename

	if err := saveFile(file, filepath); err != nil {
		utils.InternalServerError(c, "Failed to save image: "+err.Error())
		return
	}

	utils.SuccessResponse(c, gin.H{
		"filename": filename,
		"url":      "/uploads/images/" + filename,
		"size":     header.Size,
		"source":   "local",
	})
}

// UploadAvatarLocal - local storage for avatar (fallback)
func UploadAvatarLocal(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Unauthorized")
		return
	}

	file, header, err := c.Request.FormFile("avatar")
	if err != nil {
		utils.BadRequest(c, "No avatar file provided")
		return
	}
	defer file.Close()

	if header.Size > MaxImageSize {
		utils.BadRequest(c, "Avatar too large")
		return
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !AllowedImageTypes[ext] {
		utils.BadRequest(c, "Invalid image format")
		return
	}

	// Save locally
	filename := fmt.Sprintf("avatar_%d_%d%s", userID, time.Now().Unix(), ext)
	filepath := "uploads/avatars/" + filename

	if err := saveFile(file, filepath); err != nil {
		utils.InternalServerError(c, "Failed to save avatar: "+err.Error())
		return
	}

	avatarURL := "/uploads/avatars/" + filename
	
	// Update user
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	updateQuery := "UPDATE users SET avatar_url = ?, updated_at = ? WHERE id = ?"
	_, err = database.ExecContext(ctx, updateQuery, avatarURL, time.Now(), userID)
	if err != nil {
		// Log error but continue
	}

	utils.SuccessResponse(c, gin.H{
		"filename":   filename,
		"avatar_url": avatarURL,
		"size":       header.Size,
		"source":     "local",
	})
}
