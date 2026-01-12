package database

import (
	"database/sql"
	"fmt"
	"os"

	"golang.org/x/crypto/bcrypt"
	"mini-bank-platform/internal/logger"
)

// SeedTestUsers seeds the database with test users
// Password can be customized via SEED_PASSWORD env var (default: "password123")
func SeedTestUsers(db *sql.DB) error {
	// Check if users already exist
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if err != nil {
		return fmt.Errorf("failed to check user count: %w", err)
	}
	if count > 0 {
		logger.Info("Users already seeded, skipping", nil)
		return nil
	}

	// Get password from env or use default
	password := os.Getenv("SEED_PASSWORD")
	if password == "" {
		password = "Password123!"
	}

	// Generate bcrypt hash
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}
	passwordHash := string(hashedPassword)

	// Define test users
	users := []struct {
		email   string
		name    string
		isAdmin bool
	}{
		{"alice@example.com", "Alice Johnson", false},
		{"bob@example.com", "Bob Smith", false},
		{"charlie@example.com", "Charlie Brown", false},
		{"admin@example.com", "Admin User", true},
	}

	// Start transaction
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback()

	// Insert users and create accounts
	for _, user := range users {
		var userID string
		err := tx.QueryRow(
			`INSERT INTO users (email, password_hash, name, is_admin)
			 VALUES ($1, $2, $3, $4)
			 ON CONFLICT (email) DO NOTHING
			 RETURNING id`,
			user.email, passwordHash, user.name, user.isAdmin,
		).Scan(&userID)

		if err != nil {
			if err == sql.ErrNoRows {
				// User already exists, skip
				continue
			}
			return fmt.Errorf("failed to insert user %s: %w", user.email, err)
		}

		// Create USD account with $1000
		_, err = tx.Exec(
			`INSERT INTO accounts (user_id, currency, balance)
			 VALUES ($1, 'USD', 1000.00)
			 ON CONFLICT (user_id, currency) DO NOTHING`,
			userID,
		)
		if err != nil {
			return fmt.Errorf("failed to create USD account for %s: %w", user.email, err)
		}

		// Create EUR account with 500
		_, err = tx.Exec(
			`INSERT INTO accounts (user_id, currency, balance)
			 VALUES ($1, 'EUR', 500.00)
			 ON CONFLICT (user_id, currency) DO NOTHING`,
			userID,
		)
		if err != nil {
			return fmt.Errorf("failed to create EUR account for %s: %w", user.email, err)
		}
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	logger.Info("Seeded test users with accounts", map[string]interface{}{
		"count": len(users),
	})
	return nil
}
