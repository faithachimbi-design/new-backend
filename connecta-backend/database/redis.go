package database

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"connecta-backend/config"

	"github.com/redis/go-redis/v9"
)

// ============================================================
// GLOBAL VARIABLES & HYBRID CACHE (REDIS + LOCAL MEMORY FALLBACK)
// ============================================================

var (
	Redis         *redis.Client
	redisConn     *RedisConnection
	redisMu       sync.RWMutex
	localCache    = make(map[string]localCacheEntry)
	localCacheMu  sync.RWMutex
)

type localCacheEntry struct {
	value     string
	expiresAt time.Time
}

// ============================================================
// REDIS CONNECTION STRUCT
// ============================================================

type RedisConnection struct {
	Client   *redis.Client
	Config   *config.RedisConfig
	IsClosed bool
}

// ============================================================
// CONNECT TO REDIS WITH HIGH PERFORMANCE & POOLING
// ============================================================

func ConnectRedis(cfg *config.Config) error {
	redisMu.Lock()
	defer redisMu.Unlock()

	poolSize := cfg.Redis.PoolSize
	if poolSize <= 0 {
		poolSize = 100
	}
	minIdle := cfg.Redis.MinIdleConns
	if minIdle <= 0 {
		minIdle = 20
	}

	Redis = redis.NewClient(&redis.Options{
		Addr:         cfg.Redis.Host + ":" + cfg.Redis.Port,
		Password:     cfg.Redis.Password,
		DB:           cfg.Redis.DB,
		PoolSize:     poolSize,
		MinIdleConns: minIdle,
		DialTimeout:  2 * time.Second,
		ReadTimeout:  1 * time.Second,
		WriteTimeout: 1 * time.Second,
		PoolTimeout:  3 * time.Second,
		MaxRetries:   3,
		MinRetryBackoff: 8 * time.Millisecond,
		MaxRetryBackoff: 512 * time.Millisecond,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := Redis.Ping(ctx).Err(); err != nil {
		log.Printf("⚠️ Redis server notice at %s:%s: %v (Using in-memory high-speed cache fallback)", cfg.Redis.Host, cfg.Redis.Port, err)
	} else {
		log.Printf("✅ Redis connected successfully to %s:%s (DB: %d, PoolSize: %d)", cfg.Redis.Host, cfg.Redis.Port, cfg.Redis.DB, poolSize)
	}

	redisConn = &RedisConnection{
		Client:   Redis,
		Config:   &cfg.Redis,
		IsClosed: false,
	}

	// Start local cache cleanup worker
	go startLocalCacheCleaner()

	return nil
}

// startLocalCacheCleaner periodically evicts expired memory keys
func startLocalCacheCleaner() {
	ticker := time.NewTicker(2 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		now := time.Now()
		localCacheMu.Lock()
		for k, entry := range localCache {
			if !entry.expiresAt.IsZero() && now.After(entry.expiresAt) {
				delete(localCache, k)
			}
		}
		localCacheMu.Unlock()
	}
}

// ============================================================
// CLOSE REDIS CONNECTION
// ============================================================

func CloseRedis() error {
	redisMu.Lock()
	defer redisMu.Unlock()

	if Redis == nil {
		return nil
	}

	if redisConn != nil {
		redisConn.IsClosed = true
	}

	if err := Redis.Close(); err != nil {
		return fmt.Errorf("failed to close Redis connection: %w", err)
	}

	log.Println("✅ Redis connection closed cleanly")
	return nil
}

func GetRedis() *redis.Client {
	redisMu.RLock()
	defer redisMu.RUnlock()
	return Redis
}

func IsRedisConnected() bool {
	if Redis == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	return Redis.Ping(ctx).Err() == nil
}

// ============================================================
// RESILIENT CACHE OPERATIONS (REDIS + IN-MEMORY FALLBACK)
// ============================================================

// CacheSet stores key with expiration
func CacheSet(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	strVal := fmt.Sprintf("%v", value)
	if data, ok := value.([]byte); ok {
		strVal = string(data)
	}

	// Try Redis first
	if Redis != nil && IsRedisConnected() {
		return Redis.Set(ctx, key, value, expiration).Err()
	}

	// Fallback to in-memory store
	localCacheMu.Lock()
	var exp time.Time
	if expiration > 0 {
		exp = time.Now().Add(expiration)
	}
	localCache[key] = localCacheEntry{
		value:     strVal,
		expiresAt: exp,
	}
	localCacheMu.Unlock()
	return nil
}

// CacheGet retrieves string value
func CacheGet(ctx context.Context, key string) (string, error) {
	if Redis != nil && IsRedisConnected() {
		val, err := Redis.Get(ctx, key).Result()
		if err == nil {
			return val, nil
		}
		if !errors.Is(err, redis.Nil) {
			// Redis error, fallback to memory
		} else {
			return "", err
		}
	}

	// Check local memory
	localCacheMu.RLock()
	entry, found := localCache[key]
	localCacheMu.RUnlock()

	if found {
		if entry.expiresAt.IsZero() || time.Now().Before(entry.expiresAt) {
			return entry.value, nil
		}
		// Expired
		localCacheMu.Lock()
		delete(localCache, key)
		localCacheMu.Unlock()
	}

	return "", redis.Nil
}

// CacheSetJSON serializes struct into JSON and caches
func CacheSetJSON(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return CacheSet(ctx, key, data, expiration)
}

// CacheGetJSON retrieves and unmarshals JSON into dest pointer
func CacheGetJSON(ctx context.Context, key string, dest interface{}) error {
	val, err := CacheGet(ctx, key)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil
		}
		return err
	}
	if val == "" {
		return nil
	}
	return json.Unmarshal([]byte(val), dest)
}

// CacheDelete removes a key
func CacheDelete(ctx context.Context, key string) error {
	if Redis != nil && IsRedisConnected() {
		_ = Redis.Del(ctx, key).Err()
	}
	localCacheMu.Lock()
	delete(localCache, key)
	localCacheMu.Unlock()
	return nil
}

// CacheExists checks if a key exists
func CacheExists(ctx context.Context, key string) (bool, error) {
	if Redis != nil && IsRedisConnected() {
		n, err := Redis.Exists(ctx, key).Result()
		if err == nil {
			return n > 0, nil
		}
	}

	localCacheMu.RLock()
	entry, found := localCache[key]
	localCacheMu.RUnlock()

	if found {
		if entry.expiresAt.IsZero() || time.Now().Before(entry.expiresAt) {
			return true, nil
		}
	}
	return false, nil
}

// ============================================================
// HIGH-PERFORMANCE REDIS DISTRIBUTED RATE LIMITER
// ============================================================

// CheckRateLimitRedis verifies request count within time window using Redis INCR
func CheckRateLimitRedis(ctx context.Context, key string, limit int, window time.Duration) (bool, int, error) {
	if Redis == nil || !IsRedisConnected() {
		// Fallback handled by memory rate limiter
		return true, limit - 1, nil
	}

	pipe := Redis.Pipeline()
	incr := pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, window)
	_, err := pipe.Exec(ctx)

	if err != nil {
		return true, limit - 1, err
	}

	count := int(incr.Val())
	allowed := count <= limit
	remaining := limit - count
	if remaining < 0 {
		remaining = 0
	}

	return allowed, remaining, nil
}

// ============================================================
// HEALTH CHECK
// ============================================================

type RedisHealth struct {
	Connected bool                   `json:"connected"`
	Host      string                 `json:"host"`
	Port      string                 `json:"port"`
	DB        int                    `json:"database"`
	Latency   int64                  `json:"latency_ms"`
	Mode      string                 `json:"mode"` // 'REDIS_LIVE' | 'IN_MEMORY_FALLBACK'
	PoolStats map[string]interface{} `json:"pool_stats"`
}

func RedisHealthCheck() *RedisHealth {
	health := &RedisHealth{
		Connected: false,
		Mode:      "IN_MEMORY_FALLBACK",
	}

	if Redis == nil {
		return health
	}

	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := Redis.Ping(ctx).Err(); err == nil {
		health.Connected = true
		health.Mode = "REDIS_LIVE"
		health.Latency = time.Since(start).Milliseconds()

		if redisConn != nil && redisConn.Config != nil {
			health.Host = redisConn.Config.Host
			health.Port = redisConn.Config.Port
			health.DB = redisConn.Config.DB
		}

		stats := Redis.PoolStats()
		health.PoolStats = map[string]interface{}{
			"hits":        stats.Hits,
			"misses":      stats.Misses,
			"total_conns": stats.TotalConns,
			"idle_conns":  stats.IdleConns,
		}
	}

	return health
}
