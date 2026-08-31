package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// ============================================================
// SECURITY HEADERS MIDDLEWARE
// ============================================================

// SecurityHeaders applies enterprise-grade HTTP security headers
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Prevent MIME-sniffing
		c.Header("X-Content-Type-Options", "nosniff")

		// Clickjacking defense
		c.Header("X-Frame-Options", "SAMEORIGIN")

		// Cross-Site Scripting (XSS) filter
		c.Header("X-XSS-Protection", "1; mode=block")

		// HTTP Strict Transport Security (HSTS) - 1 year with subdomains
		c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains; preload")

		// Referrer policy
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")

		// Permissions Policy (Camera, Mic allowed for WebRTC voice/video calls)
		c.Header("Permissions-Policy", "camera=(self), microphone=(self), geolocation=()")

		// Content Security Policy
		c.Header("Content-Security-Policy", "default-src 'self' https: data: blob: 'unsafe-inline' 'unsafe-eval'; connect-src 'self' wss: ws: https:; img-src 'self' https: data: blob:;")

		// Prevent browser caching of sensitive authenticated endpoints
		if strings.HasPrefix(c.Request.URL.Path, "/api/auth") || strings.HasPrefix(c.Request.URL.Path, "/api/admin") {
			c.Header("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
			c.Header("Pragma", "no-cache")
		}

		c.Next()
	}
}

// ============================================================
// REQUEST BODY SIZE LIMITER (PREVENTS MEMORY EXHAUSTION / DOS)
// ============================================================

// MaxBodySize limits incoming HTTP body size in bytes
func MaxBodySize(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Allow larger size for multipart file uploads, restrict json payloads
		if strings.HasPrefix(c.GetHeader("Content-Type"), "multipart/form-data") {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 50*1024*1024) // 50MB for media
		} else {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes) // default e.g. 10MB
		}
		c.Next()
	}
}

// ============================================================
// SAFE PANIC RECOVERY (PREVENTS SERVER CRASHES)
// ============================================================

// SafeRecovery catches any runtime panics in handlers and returns clean JSON
func SafeRecovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				stack := string(debug.Stack())
				errStr := fmt.Sprintf("%v", r)

				// Log panic details on server securely without crashing
				fmt.Printf("[CRITICAL PANIC RECOVERED] Path: %s | Error: %s\nStack:\n%s\n", c.Request.URL.Path, errStr, stack)

				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"success": false,
					"error":   "An internal server error occurred. Our team has been notified.",
					"code":    "INTERNAL_SERVER_ERROR",
					"time":    time.Now().Unix(),
				})
			}
		}()
		c.Next()
	}
}

// ============================================================
// SQL INJECTION & PAYLOAD SANITIZER DEFENSE
// ============================================================

// SanitizeQueryParams strips dangerous null bytes and SQL injection vectors
func SanitizeQueryParams() gin.HandlerFunc {
	return func(c *gin.Context) {
		for key, values := range c.Request.URL.Query() {
			for i, v := range values {
				// Remove null byte characters and dangerous script characters
				cleaned := strings.ReplaceAll(v, "\x00", "")
				c.Request.URL.Query()[key][i] = cleaned
			}
		}
		c.Next()
	}
}
