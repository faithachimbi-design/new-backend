package config

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// ============================================================
// CONFIG STRUCTURES
// ============================================================

type Config struct {
	App      AppConfig
	DB       DBConfig
	Redis    RedisConfig
	JWT      JWTConfig
	WS       WSConfig
	Rate     RateConfig
	CORS     CORSConfig
	Upload   UploadConfig
	Mail     MailConfig
	SMS      SMSConfig
	Mpesa    MpesaConfig
	Storage  StorageConfig
	Cache    CacheConfig
	Queue    QueueConfig
	Log      LogConfig
	Security SecurityConfig
	Features FeaturesConfig
}

type AppConfig struct {
	Name     string
	Env      string
	Port     string
	Debug    bool
	URL      string
	Timezone string
}

type DBConfig struct {
	Host         string
	Port         string
	User         string
	Password     string
	Name         string
	MaxOpenConns int
	MaxIdleConns int
	MaxLifetime  int
}

type RedisConfig struct {
	Host         string
	Port         string
	Password     string
	DB           int
	PoolSize     int
	MinIdleConns int
	DialTimeout  time.Duration
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

type JWTConfig struct {
	Secret        string
	AccessExpiry  time.Duration
	RefreshExpiry time.Duration
	Issuer        string
	Audience      string
}

type WSConfig struct {
	MaxConn        int
	PingInterval   time.Duration
	PongTimeout    time.Duration
	ReadBufferSize int
	WriteBufferSize int
	AllowOrigins   []string
}

type RateConfig struct {
	Enabled  bool
	Requests int
	Window   time.Duration
}

type CORSConfig struct {
	AllowOrigins   []string
	AllowMethods   []string
	AllowHeaders   []string
	ExposeHeaders  []string
	MaxAge         int
}

type UploadConfig struct {
	MaxSize         int64
	AllowedTypes    []string
	Path            string
	TempPath        string
}

type MailConfig struct {
	Host       string
	Port       int
	Username   string
	Password   string
	From       string
	FromName   string
	Encryption string
}

type SMSConfig struct {
	Enabled   bool
	Provider  string
	APIKey    string
	Username  string
	SenderID  string
}

type MpesaConfig struct {
	Enabled        bool
	ConsumerKey    string
	ConsumerSecret string
	Passkey        string
	Shortcode      string
	Environment    string
}

type StorageConfig struct {
	Driver       string
	PublicURL    string
	Bucket       string
	Region       string
	Key          string
	Secret       string
}

type CacheConfig struct {
	Driver      string
	Prefix      string
	DefaultTTL  time.Duration
	PageTTL     time.Duration
	PostTTL     time.Duration
	UserTTL     time.Duration
}

type QueueConfig struct {
	Driver       string
	DefaultTimeout int
	MaxAttempts  int
	RetryDelay   int
}

type LogConfig struct {
	Channel    string
	Level      string
	MaxSize    int
	MaxBackups int
	MaxAge     int
	Compress   bool
}

type SecurityConfig struct {
	BcryptRounds    int
	SessionDriver   string
	SessionLifetime int
	SessionName     string
	SessionSecure   bool
	SessionHTTPOnly bool
	SessionSameSite string
}

type FeaturesConfig struct {
	PostsEnabled       bool
	MessengerEnabled   bool
	StoriesEnabled     bool
	MarketplaceEnabled bool
	VerificationEnabled bool
	LiveStreaming      bool
	PollsEnabled       bool
	GroupsEnabled      bool
	PagesEnabled       bool
}

// ============================================================
// LOAD CONFIGURATION
// ============================================================

func Load() *Config {
	// Load .env file
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
	}

	// Try to load environment specific .env file
	if env == "production" {
		godotenv.Load(".env.production")
	} else if env == "testing" {
		godotenv.Load(".env.testing")
	} else {
		godotenv.Load(".env.development")
	}

	// Load main .env (overrides environment specific)
	godotenv.Load()

	return &Config{
		App: loadAppConfig(),
		DB:  loadDBConfig(),
		Redis: loadRedisConfig(),
		JWT: loadJWTConfig(),
		WS: loadWSConfig(),
		Rate: loadRateConfig(),
		CORS: loadCORSConfig(),
		Upload: loadUploadConfig(),
		Mail: loadMailConfig(),
		SMS: loadSMSConfig(),
		Mpesa: loadMpesaConfig(),
		Storage: loadStorageConfig(),
		Cache: loadCacheConfig(),
		Queue: loadQueueConfig(),
		Log: loadLogConfig(),
		Security: loadSecurityConfig(),
		Features: loadFeaturesConfig(),
	}
}

// ============================================================
// INDIVIDUAL CONFIG LOADERS
// ============================================================

func loadAppConfig() AppConfig {
	return AppConfig{
		Name:     getEnv("APP_NAME", "Connecta"),
		Env:      getEnv("APP_ENV", "development"),
		Port:     getEnv("APP_PORT", "8080"),
		Debug:    getEnvAsBool("APP_DEBUG", true),
		URL:      getEnv("APP_URL", "http://localhost:8080"),
		Timezone: getEnv("APP_TIMEZONE", "Africa/Nairobi"),
	}
}

func loadDBConfig() DBConfig {
	return DBConfig{
		Host:         getEnv("DB_HOST", "localhost"),
		Port:         getEnv("DB_PORT", "3306"),
		User:         getEnv("DB_USER", "root"),
		Password:     getEnv("DB_PASSWORD", ""),
		Name:         getEnv("DB_NAME", "connecta"),
		MaxOpenConns: getEnvAsInt("DB_MAX_OPEN_CONNS", 100),
		MaxIdleConns: getEnvAsInt("DB_MAX_IDLE_CONNS", 10),
		MaxLifetime:  getEnvAsInt("DB_CONN_MAX_LIFETIME", 3600),
	}
}

func loadRedisConfig() RedisConfig {
	return RedisConfig{
		Host:         getEnv("REDIS_HOST", "localhost"),
		Port:         getEnv("REDIS_PORT", "6379"),
		Password:     getEnv("REDIS_PASSWORD", ""),
		DB:           getEnvAsInt("REDIS_DB", 0),
		PoolSize:     getEnvAsInt("REDIS_POOL_SIZE", 100),
		MinIdleConns: getEnvAsInt("REDIS_MIN_IDLE_CONNS", 10),
		DialTimeout:  getEnvAsDuration("REDIS_DIAL_TIMEOUT", 5*time.Second),
		ReadTimeout:  getEnvAsDuration("REDIS_READ_TIMEOUT", 3*time.Second),
		WriteTimeout: getEnvAsDuration("REDIS_WRITE_TIMEOUT", 3*time.Second),
	}
}

func loadJWTConfig() JWTConfig {
	return JWTConfig{
		Secret:        getEnv("JWT_SECRET", "super-secret-key-change-in-production"),
		AccessExpiry:  getEnvAsDuration("JWT_ACCESS_EXPIRY", 24*time.Hour),
		RefreshExpiry: getEnvAsDuration("JWT_REFRESH_EXPIRY", 168*time.Hour),
		Issuer:        getEnv("JWT_ISSUER", "connecta"),
		Audience:      getEnv("JWT_AUDIENCE", "connecta-users"),
	}
}

func loadWSConfig() WSConfig {
	return WSConfig{
		MaxConn:        getEnvAsInt("WS_MAX_CONN", 10000),
		PingInterval:   getEnvAsDuration("WS_PING_INTERVAL", 30*time.Second),
		PongTimeout:    getEnvAsDuration("WS_PONG_TIMEOUT", 60*time.Second),
		ReadBufferSize: getEnvAsInt("WS_READ_BUFFER_SIZE", 1024),
		WriteBufferSize: getEnvAsInt("WS_WRITE_BUFFER_SIZE", 1024),
		AllowOrigins:   strings.Split(getEnv("WS_ALLOW_ORIGINS", "*"), ","),
	}
}

func loadRateConfig() RateConfig {
	return RateConfig{
		Enabled:  getEnvAsBool("RATE_LIMIT_ENABLED", true),
		Requests: getEnvAsInt("RATE_LIMIT_REQUESTS", 100),
		Window:   getEnvAsDuration("RATE_LIMIT_WINDOW", 1*time.Minute),
	}
}

func loadCORSConfig() CORSConfig {
	return CORSConfig{
		AllowOrigins:  strings.Split(getEnv("CORS_ALLOW_ORIGINS", "*"), ","),
		AllowMethods:  strings.Split(getEnv("CORS_ALLOW_METHODS", "GET,POST,PUT,PATCH,DELETE,OPTIONS"), ","),
		AllowHeaders:  strings.Split(getEnv("CORS_ALLOW_HEADERS", "Origin,Content-Type,Accept,Authorization,X-Requested-With"), ","),
		ExposeHeaders: strings.Split(getEnv("CORS_EXPOSE_HEADERS", "Content-Length,Content-Type"), ","),
		MaxAge:        getEnvAsInt("CORS_MAX_AGE", 86400),
	}
}

func loadUploadConfig() UploadConfig {
	return UploadConfig{
		MaxSize:      getEnvAsInt64("UPLOAD_MAX_SIZE", 10485760),
		AllowedTypes: strings.Split(getEnv("UPLOAD_ALLOWED_EXTENSIONS", ".jpg,.jpeg,.png,.gif,.webp,.mp4,.mov,.avi,.mkv,.pdf,.doc,.docx"), ","),
		Path:         getEnv("UPLOAD_PATH", "./uploads"),
		TempPath:     getEnv("UPLOAD_TEMP_PATH", "./tmp"),
	}
}

func loadMailConfig() MailConfig {
	return MailConfig{
		Host:       getEnv("MAIL_HOST", "smtp.gmail.com"),
		Port:       getEnvAsInt("MAIL_PORT", 587),
		Username:   getEnv("MAIL_USERNAME", ""),
		Password:   getEnv("MAIL_PASSWORD", ""),
		From:       getEnv("MAIL_FROM_ADDRESS", "noreply@connecta.com"),
		FromName:   getEnv("MAIL_FROM_NAME", "Connecta"),
		Encryption: getEnv("MAIL_ENCRYPTION", "tls"),
	}
}

func loadSMSConfig() SMSConfig {
	return SMSConfig{
		Enabled:   getEnvAsBool("SMS_ENABLED", false),
		Provider:  getEnv("SMS_PROVIDER", "africastalking"),
		APIKey:    getEnv("SMS_API_KEY", ""),
		Username:  getEnv("SMS_USERNAME", ""),
		SenderID:  getEnv("SMS_SENDER_ID", "Connecta"),
	}
}

func loadMpesaConfig() MpesaConfig {
	return MpesaConfig{
		Enabled:        getEnvAsBool("MPESA_ENABLED", false),
		ConsumerKey:    getEnv("MPESA_CONSUMER_KEY", ""),
		ConsumerSecret: getEnv("MPESA_CONSUMER_SECRET", ""),
		Passkey:        getEnv("MPESA_PASSKEY", ""),
		Shortcode:      getEnv("MPESA_SHORTCODE", "174379"),
		Environment:    getEnv("MPESA_ENVIRONMENT", "sandbox"),
	}
}

func loadStorageConfig() StorageConfig {
	return StorageConfig{
		Driver:    getEnv("STORAGE_DRIVER", "local"),
		PublicURL: getEnv("STORAGE_PUBLIC_URL", "http://localhost:8080/storage"),
		Bucket:    getEnv("STORAGE_CLOUD_BUCKET", ""),
		Region:    getEnv("STORAGE_CLOUD_REGION", "us-east-1"),
		Key:       getEnv("STORAGE_CLOUD_KEY", ""),
		Secret:    getEnv("STORAGE_CLOUD_SECRET", ""),
	}
}

func loadCacheConfig() CacheConfig {
	return CacheConfig{
		Driver:     getEnv("CACHE_DRIVER", "redis"),
		Prefix:     getEnv("CACHE_PREFIX", "connecta_"),
		DefaultTTL: getEnvAsDuration("CACHE_DEFAULT_TTL", 3600*time.Second),
		PageTTL:    getEnvAsDuration("CACHE_PAGE_TTL", 300*time.Second),
		PostTTL:    getEnvAsDuration("CACHE_POST_TTL", 600*time.Second),
		UserTTL:    getEnvAsDuration("CACHE_USER_TTL", 1800*time.Second),
	}
}

func loadQueueConfig() QueueConfig {
	return QueueConfig{
		Driver:         getEnv("QUEUE_DRIVER", "redis"),
		DefaultTimeout: getEnvAsInt("QUEUE_DEFAULT_TIMEOUT", 60),
		MaxAttempts:    getEnvAsInt("QUEUE_MAX_ATTEMPTS", 3),
		RetryDelay:     getEnvAsInt("QUEUE_RETRY_DELAY", 5),
	}
}

func loadLogConfig() LogConfig {
	return LogConfig{
		Channel:    getEnv("LOG_CHANNEL", "stack"),
		Level:      getEnv("LOG_LEVEL", "debug"),
		MaxSize:    getEnvAsInt("LOG_MAX_SIZE", 100),
		MaxBackups: getEnvAsInt("LOG_MAX_BACKUPS", 7),
		MaxAge:     getEnvAsInt("LOG_MAX_AGE", 30),
		Compress:   getEnvAsBool("LOG_COMPRESS", true),
	}
}

func loadSecurityConfig() SecurityConfig {
	return SecurityConfig{
		BcryptRounds:    getEnvAsInt("BCRYPT_ROUNDS", 12),
		SessionDriver:   getEnv("SESSION_DRIVER", "redis"),
		SessionLifetime: getEnvAsInt("SESSION_LIFETIME", 120),
		SessionName:     getEnv("SESSION_COOKIE_NAME", "connecta_session"),
		SessionSecure:   getEnvAsBool("SESSION_SECURE", false),
		SessionHTTPOnly: getEnvAsBool("SESSION_HTTP_ONLY", true),
		SessionSameSite: getEnv("SESSION_SAME_SITE", "lax"),
	}
}

func loadFeaturesConfig() FeaturesConfig {
	return FeaturesConfig{
		PostsEnabled:        getEnvAsBool("FEATURE_POSTS_ENABLED", true),
		MessengerEnabled:    getEnvAsBool("FEATURE_MESSENGER_ENABLED", true),
		StoriesEnabled:      getEnvAsBool("FEATURE_STORIES_ENABLED", true),
		MarketplaceEnabled:  getEnvAsBool("FEATURE_MARKETPLACE_ENABLED", true),
		VerificationEnabled: getEnvAsBool("FEATURE_VERIFICATION_ENABLED", true),
		LiveStreaming:       getEnvAsBool("FEATURE_LIVE_STREAMING_ENABLED", false),
		PollsEnabled:        getEnvAsBool("FEATURE_POLLS_ENABLED", true),
		GroupsEnabled:       getEnvAsBool("FEATURE_GROUPS_ENABLED", true),
		PagesEnabled:        getEnvAsBool("FEATURE_PAGES_ENABLED", true),
	}
}

// ============================================================
// HELPER FUNCTIONS
// ============================================================

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func getEnvAsInt(key string, defaultVal int) int {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return defaultVal
}

func getEnvAsInt64(key string, defaultVal int64) int64 {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.ParseInt(val, 10, 64); err == nil {
			return i
		}
	}
	return defaultVal
}

func getEnvAsBool(key string, defaultVal bool) bool {
	if val := os.Getenv(key); val != "" {
		if b, err := strconv.ParseBool(val); err == nil {
			return b
		}
	}
	return defaultVal
}

func getEnvAsDuration(key string, defaultVal time.Duration) time.Duration {
	if val := os.Getenv(key); val != "" {
		if d, err := time.ParseDuration(val); err == nil {
			return d
		}
	}
	return defaultVal
}
