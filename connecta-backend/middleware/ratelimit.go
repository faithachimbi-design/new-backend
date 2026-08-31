package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"connecta-backend/config"
	"connecta-backend/database"

	"github.com/gin-gonic/gin"
)

// ============================================================
// IN-MEMORY FALLBACK RATE LIMITER
// ============================================================

type MemoryLimiter struct {
	requests map[string][]time.Time
	mu       sync.Mutex
}

var memLimiter = &MemoryLimiter{
	requests: make(map[string][]time.Time),
}

// ============================================================
// DISTRIBUTED RATE LIMITER (REDIS + LOCAL FAILOVER)
// ============================================================

func RateLimiter() gin.HandlerFunc {
	return func(c *gin.Context) {
		cfg := config.Load()
		if !cfg.Rate.Enabled {
			c.Next()
			return
		}

		ip := c.ClientIP()
		if ip == "" {
			ip = c.GetHeader("X-Forwarded-For")
			if ip == "" {
				ip = "unknown"
			}
		}

		limit := cfg.Rate.Requests
		if limit <= 0 {
			limit = 100
		}
		window := cfg.Rate.Window
		if window <= 0 {
			window = time.Minute
		}

		redisKey := fmt.Sprintf("ratelimit:%s", ip)
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		allowed, remaining, err := database.CheckRateLimitRedis(ctx, redisKey, limit, window)
		cancel()

		// Fallback to local mutex limiter if Redis is offline
		if err != nil || !database.IsRedisConnected() {
			memLimiter.mu.Lock()
			now := time.Now()
			reqs := memLimiter.requests[ip]

			var valid []time.Time
			for _, t := range reqs {
				if now.Sub(t) < window {
					valid = append(valid, t)
				}
			}

			if len(valid) >= limit {
				memLimiter.mu.Unlock()
				c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
					"success":     false,
					"error":       "Too many requests. Rate limit exceeded. Please slow down.",
					"retry_after": int(window.Seconds()),
				})
				return
			}

			valid = append(valid, now)
			memLimiter.requests[ip] = valid
			remaining = limit - len(valid)
			memLimiter.mu.Unlock()
			allowed = true
		}

		if !allowed {
			c.Header("Retry-After", strconv.Itoa(int(window.Seconds())))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"success":     false,
				"error":       "Too many requests. Rate limit exceeded. Please slow down.",
				"retry_after": int(window.Seconds()),
			})
			return
		}

		c.Header("X-RateLimit-Limit", strconv.Itoa(limit))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))
		c.Header("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(window).Unix(), 10))

		c.Next()
	}
}

// StrictAuthRateLimiter limits brute force on login/registration (e.g. 10 requests per minute)
func StrictAuthRateLimiter() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		if ip == "" {
			ip = "unknown"
		}

		limit := 10
		window := 1 * time.Minute

		redisKey := fmt.Sprintf("ratelimit:auth:%s", ip)
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		allowed, remaining, err := database.CheckRateLimitRedis(ctx, redisKey, limit, window)
		cancel()

		if err != nil || !database.IsRedisConnected() {
			memLimiter.mu.Lock()
			now := time.Now()
			key := "auth:" + ip
			reqs := memLimiter.requests[key]

			var valid []time.Time
			for _, t := range reqs {
				if now.Sub(t) < window {
					valid = append(valid, t)
				}
			}

			if len(valid) >= limit {
				memLimiter.mu.Unlock()
				c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
					"success":     false,
					"error":       "Too many authentication attempts. Please wait 1 minute before trying again.",
					"retry_after": 60,
				})
				return
			}

			valid = append(valid, now)
			memLimiter.requests[key] = valid
			remaining = limit - len(valid)
			memLimiter.mu.Unlock()
			allowed = true
		}

		if !allowed {
			c.Header("Retry-After", "60")
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"success":     false,
				"error":       "Too many authentication attempts. Please wait 1 minute before trying again.",
				"retry_after": 60,
			})
			return
		}

		c.Header("X-RateLimit-Limit", strconv.Itoa(limit))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))

		c.Next()
	}
}

// PerRouteRateLimiter provides custom endpoint throttling
func PerRouteRateLimiter(limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		if ip == "" {
			ip = "unknown"
		}

		key := fmt.Sprintf("%s:%s", ip, c.FullPath())
		redisKey := fmt.Sprintf("ratelimit:route:%s", key)

		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		allowed, remaining, err := database.CheckRateLimitRedis(ctx, redisKey, limit, window)
		cancel()

		if err != nil || !database.IsRedisConnected() {
			memLimiter.mu.Lock()
			now := time.Now()
			reqs := memLimiter.requests[key]

			var valid []time.Time
			for _, t := range reqs {
				if now.Sub(t) < window {
					valid = append(valid, t)
				}
			}

			if len(valid) >= limit {
				memLimiter.mu.Unlock()
				c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
					"success":     false,
					"error":       "Endpoint rate limit reached. Please wait before retrying.",
					"retry_after": int(window.Seconds()),
				})
				return
			}

			valid = append(valid, now)
			memLimiter.requests[key] = valid
			remaining = limit - len(valid)
			memLimiter.mu.Unlock()
			allowed = true
		}

		if !allowed {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"success":     false,
				"error":       "Endpoint rate limit reached. Please wait before retrying.",
				"retry_after": int(window.Seconds()),
			})
			return
		}

		c.Header("X-RateLimit-Limit", strconv.Itoa(limit))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))
		c.Next()
	}
}
