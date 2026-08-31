package database

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"sync"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"connecta-backend/config"
)

// ============================================================
// GLOBAL VARIABLES & RESILIENT POOL
// ============================================================

var (
	DB          *sql.DB
	dbConn      *DBConnection
	dbMu        sync.RWMutex
	isDegraded  bool
	degradedMu  sync.RWMutex
)

// ============================================================
// DB CONNECTION STRUCT
// ============================================================

type DBConnection struct {
	Conn     *sql.DB
	Config   *config.DBConfig
	IsClosed bool
}

// ============================================================
// CONNECT TO MYSQL WITH OPTIMIZED POOLING
// ============================================================

func ConnectMySQL(cfg *config.Config) error {
	dbMu.Lock()
	defer dbMu.Unlock()

	// High-Performance DSN with connection timeouts & keepalives
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=true&loc=Local&timeout=5s&readTimeout=15s&writeTimeout=15s&interpolateParams=true&collation=utf8mb4_unicode_ci",
		cfg.DB.User,
		cfg.DB.Password,
		cfg.DB.Host,
		cfg.DB.Port,
		cfg.DB.Name,
	)

	var err error
	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	// ============================================================
	// OPTIMAL CONNECTION POOL SETTINGS (PREVENTS MYSQL CRASHES)
	// ============================================================
	maxOpen := cfg.DB.MaxOpenConns
	if maxOpen <= 0 || maxOpen > 150 {
		maxOpen = 50 // Safe default avoiding "Too many connections" errors on standard MySQL
	}
	maxIdle := cfg.DB.MaxIdleConns
	if maxIdle <= 0 || maxIdle > maxOpen {
		maxIdle = 25
	}

	DB.SetMaxOpenConns(maxOpen)
	DB.SetMaxIdleConns(maxIdle)
	DB.SetConnMaxLifetime(5 * time.Minute) // Discard connections before MySQL default wait_timeout
	DB.SetConnMaxIdleTime(3 * time.Minute) // Clean idle connections to save server RAM

	// Test connection with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := DB.PingContext(ctx); err != nil {
		log.Printf("⚠️ MySQL initial ping warning (server may still be starting): %v", err)
		setDegraded(true)
	} else {
		setDegraded(false)
		log.Printf("✅ MySQL connected successfully to %s:%s/%s", cfg.DB.Host, cfg.DB.Port, cfg.DB.Name)
		log.Printf("   Max Open Conns: %d | Max Idle: %d | Max Lifetime: 5m", maxOpen, maxIdle)
	}

	dbConn = &DBConnection{
		Conn:     DB,
		Config:   &cfg.DB,
		IsClosed: false,
	}

	// Start Background Health Watchdog
	go startMySQLWatchdog(cfg)

	return nil
}

// startMySQLWatchdog periodically verifies DB health and re-establishes dropped connections
func startMySQLWatchdog(cfg *config.Config) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		if DB == nil {
			continue
		}

		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		err := DB.PingContext(ctx)
		cancel()

		if err != nil {
			log.Printf("⚠️ MySQL Watchdog: Connection degraded or lost (%v). Attempting reconnect...", err)
			setDegraded(true)
			_ = Reconnect(cfg)
		} else {
			if isDegradedState() {
				log.Println("✅ MySQL Watchdog: Connection restored to healthy state")
				setDegraded(false)
			}
		}
	}
}

func setDegraded(val bool) {
	degradedMu.Lock()
	isDegraded = val
	degradedMu.Unlock()
}

func isDegradedState() bool {
	degradedMu.RLock()
	defer degradedMu.RUnlock()
	return isDegraded
}

// ============================================================
// CLOSE MYSQL CONNECTION
// ============================================================

func CloseMySQL() error {
	dbMu.Lock()
	defer dbMu.Unlock()

	if DB == nil {
		return nil
	}

	if dbConn != nil {
		dbConn.IsClosed = true
	}

	if err := DB.Close(); err != nil {
		return fmt.Errorf("failed to close database: %w", err)
	}

	log.Println("✅ MySQL connection pool closed cleanly")
	return nil
}

// ============================================================
// GET DATABASE CONNECTION
// ============================================================

func GetDB() *sql.DB {
	dbMu.RLock()
	defer dbMu.RUnlock()

	if DB == nil {
		log.Println("⚠️ Warning: DB called before initialization or in offline mode")
	}
	return DB
}

func GetDBConnection() *DBConnection {
	dbMu.RLock()
	defer dbMu.RUnlock()
	return dbConn
}

// ============================================================
// SAFE QUERY HELPERS WITH TIMEOUT GUARDS & SLOW QUERY LOGGING
// ============================================================

// SafeQueryRow executes a single row query with a strict timeout guard
func SafeQueryRow(ctx context.Context, timeout time.Duration, query string, args ...interface{}) (*sql.Row, context.CancelFunc) {
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	queryCtx, cancel := context.WithTimeout(ctx, timeout)

	start := time.Now()
	row := GetDB().QueryRowContext(queryCtx, query, args...)
	elapsed := time.Since(start)

	if elapsed > 100*time.Millisecond {
		log.Printf("⏱️ [SLOW QUERY DETECTED] (%v) Query: %s", elapsed, query)
	}

	return row, cancel
}

// QueryRowContext is a wrapper for sql.DB.QueryRowContext with slow query monitoring
func QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row {
	start := time.Now()
	row := GetDB().QueryRowContext(ctx, query, args...)
	elapsed := time.Since(start)
	if elapsed > 150*time.Millisecond {
		log.Printf("⏱️ [SLOW QUERY] (%v): %s", elapsed, query)
	}
	return row
}

// QueryContext is a wrapper for sql.DB.QueryContext
func QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	start := time.Now()
	rows, err := GetDB().QueryContext(ctx, query, args...)
	elapsed := time.Since(start)
	if elapsed > 150*time.Millisecond {
		log.Printf("⏱️ [SLOW QUERY] (%v): %s", elapsed, query)
	}
	return rows, err
}

// ExecContext is a wrapper for sql.DB.ExecContext
func ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	start := time.Now()
	res, err := GetDB().ExecContext(ctx, query, args...)
	elapsed := time.Since(start)
	if elapsed > 150*time.Millisecond {
		log.Printf("⏱️ [SLOW EXEC] (%v): %s", elapsed, query)
	}
	return res, err
}

// ============================================================
// TRANSACTION HELPERS WITH AUTOMATIC PANIC ROLLBACK
// ============================================================

func BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	return GetDB().BeginTx(ctx, opts)
}

func CommitTx(tx *sql.Tx) error {
	return tx.Commit()
}

func RollbackTx(tx *sql.Tx) error {
	return tx.Rollback()
}

func Transaction(ctx context.Context, fn func(tx *sql.Tx) error) error {
	tx, err := BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() {
		if p := recover(); p != nil {
			_ = RollbackTx(tx)
			panic(p)
		}
	}()

	if err := fn(tx); err != nil {
		_ = RollbackTx(tx)
		return err
	}

	return CommitTx(tx)
}

// ============================================================
// HEALTH CHECK & MONITORING
// ============================================================

type DBHealth struct {
	Connected    bool                   `json:"connected"`
	Host         string                 `json:"host"`
	Port         string                 `json:"port"`
	Database     string                 `json:"database"`
	OpenConns    int                    `json:"open_connections"`
	IdleConns    int                    `json:"idle_connections"`
	InUseConns   int                    `json:"in_use_connections"`
	MaxOpenConns int                    `json:"max_open_connections"`
	MaxIdleConns int                    `json:"max_idle_connections"`
	Latency      int64                  `json:"latency_ms"`
	Status       string                 `json:"status"` // 'HEALTHY' | 'DEGRADED'
	PoolStats    map[string]interface{} `json:"pool_stats"`
}

func HealthCheck() *DBHealth {
	health := &DBHealth{
		Connected: false,
		Status:    "DISCONNECTED",
	}

	if DB == nil {
		return health
	}

	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := DB.PingContext(ctx); err != nil {
		health.Status = "DEGRADED"
		return health
	}

	health.Connected = true
	health.Status = "HEALTHY"
	health.Latency = time.Since(start).Milliseconds()

	stats := DB.Stats()
	health.OpenConns = stats.OpenConnections
	health.IdleConns = stats.Idle
	health.InUseConns = stats.InUse

	if dbConn != nil && dbConn.Config != nil {
		health.Host = dbConn.Config.Host
		health.Port = dbConn.Config.Port
		health.Database = dbConn.Config.Name
		health.MaxOpenConns = dbConn.Config.MaxOpenConns
		health.MaxIdleConns = dbConn.Config.MaxIdleConns
	}

	health.PoolStats = map[string]interface{}{
		"wait_count":         stats.WaitCount,
		"wait_duration_ms":   stats.WaitDuration.Milliseconds(),
		"max_idle_closed":    stats.MaxIdleClosed,
		"max_lifetime_close": stats.MaxLifetimeClosed,
	}

	return health
}

func IsDBConnected() bool {
	if DB == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	return DB.PingContext(ctx) == nil
}

// ============================================================
// RECONNECT
// ============================================================

func Reconnect(cfg *config.Config) error {
	if DB != nil {
		_ = DB.Close()
	}
	return ConnectMySQL(cfg)
}
