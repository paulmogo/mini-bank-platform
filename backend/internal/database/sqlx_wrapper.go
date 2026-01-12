package database

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"mini-bank-platform/internal/config"
	"mini-bank-platform/internal/logger"
)

// ConnectX establishes a connection using sqlx with enhanced features
func ConnectX(cfg *config.Config) (*sqlx.DB, error) {
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode,
	)

	db, err := sqlx.Connect("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(cfg.DBMaxOpenConns)
	db.SetMaxIdleConns(cfg.DBMaxIdleConns)
	db.SetConnMaxLifetime(time.Duration(cfg.DBConnMaxLifetime) * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	logger.Infow("Connected to database with sqlx",
		"host", cfg.DBHost,
		"port", cfg.DBPort,
		"database", cfg.DBName,
		"ssl_mode", cfg.DBSSLMode,
		"max_open_conns", cfg.DBMaxOpenConns,
		"max_idle_conns", cfg.DBMaxIdleConns,
	)

	return db, nil
}

// TransactionFunc is a function type for database transactions
type TransactionFunc func(*sqlx.Tx) error

// WithTransaction executes a function within a database transaction
// Automatically handles rollback on error and commit on success
func WithTransaction(db *sqlx.DB, fn TransactionFunc) error {
	tx, err := db.Beginx()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p) // re-throw panic after rollback
		}
	}()

	if err := fn(tx); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return fmt.Errorf("transaction error: %w, rollback error: %v", err, rbErr)
		}
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// GetDB converts sqlx.DB back to sql.DB for compatibility with existing code
func GetDB(dbx *sqlx.DB) *sql.DB {
	return dbx.DB
}

// Named query helpers for common operations

// SelectOne executes a query and scans a single row into dest
func SelectOne(db *sqlx.DB, dest interface{}, query string, args ...interface{}) error {
	return db.Get(dest, query, args...)
}

// SelectMany executes a query and scans multiple rows into dest
func SelectMany(db *sqlx.DB, dest interface{}, query string, args ...interface{}) error {
	return db.Select(dest, query, args...)
}

// NamedExec executes a named query (using :name placeholders)
func NamedExec(db *sqlx.DB, query string, arg interface{}) (sql.Result, error) {
	return db.NamedExec(query, arg)
}

// NamedQuery executes a named query and returns rows
func NamedQuery(db *sqlx.DB, query string, arg interface{}) (*sqlx.Rows, error) {
	return db.NamedQuery(query, arg)
}

// BatchInsert performs batch insert using named queries
// Example: BatchInsert(db, "INSERT INTO table (col1, col2) VALUES (:col1, :col2)", records)
func BatchInsert(db *sqlx.DB, query string, records []interface{}) error {
	return WithTransaction(db, func(tx *sqlx.Tx) error {
		stmt, err := tx.PrepareNamed(query)
		if err != nil {
			return fmt.Errorf("failed to prepare statement: %w", err)
		}
		defer stmt.Close()

		for _, record := range records {
			if _, err := stmt.Exec(record); err != nil {
				return fmt.Errorf("failed to execute batch insert: %w", err)
			}
		}
		return nil
	})
}

// QueryStats returns database statistics
type DBStats struct {
	MaxOpenConnections int           `json:"max_open_connections"`
	OpenConnections    int           `json:"open_connections"`
	InUse              int           `json:"in_use"`
	Idle               int           `json:"idle"`
	WaitCount          int64         `json:"wait_count"`
	WaitDuration       time.Duration `json:"wait_duration"`
	MaxIdleClosed      int64         `json:"max_idle_closed"`
	MaxLifetimeClosed  int64         `json:"max_lifetime_closed"`
}

// GetStats returns database connection pool statistics
func GetStats(db *sqlx.DB) DBStats {
	stats := db.Stats()
	return DBStats{
		MaxOpenConnections: stats.MaxOpenConnections,
		OpenConnections:    stats.OpenConnections,
		InUse:              stats.InUse,
		Idle:               stats.Idle,
		WaitCount:          stats.WaitCount,
		WaitDuration:       stats.WaitDuration,
		MaxIdleClosed:      stats.MaxIdleClosed,
		MaxLifetimeClosed:  stats.MaxLifetimeClosed,
	}
}
