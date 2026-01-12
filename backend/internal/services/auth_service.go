package services

import (
	"database/sql"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jmoiron/sqlx"
	"golang.org/x/crypto/bcrypt"
	"mini-bank-platform/internal/logger"
	"mini-bank-platform/internal/models"
	"mini-bank-platform/internal/utils"
)

type AuthService struct {
	db        *sqlx.DB
	jwtSecret string
}

func NewAuthService(db *sqlx.DB, jwtSecret string) *AuthService {
	return &AuthService{db: db, jwtSecret: jwtSecret}
}

func (s *AuthService) Register(req models.RegisterRequest) (*models.AuthResponse, error) {
	// Sanitize input
	req.Sanitize()

	// Validate email format
	if !utils.ValidateEmail(req.Email) {
		return nil, errors.New("invalid email format")
	}

	// Validate password strength
	if err := utils.ValidatePassword(req.Password); err != nil {
		return nil, err
	}

	// Check if user exists
	var exists bool
	err := s.db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)", req.Email).Scan(&exists)
	if err != nil {
		logger.Error("Failed to check user existence", map[string]interface{}{"error": err.Error()})
		return nil, errors.New("registration failed")
	}
	if exists {
		return nil, errors.New("email already registered")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		logger.Error("Failed to hash password", map[string]interface{}{"error": err.Error()})
		return nil, errors.New("registration failed")
	}

	// Start transaction
	tx, err := s.db.Begin()
	if err != nil {
		logger.Error("Failed to begin transaction", map[string]interface{}{"error": err.Error()})
		return nil, errors.New("registration failed")
	}
	defer tx.Rollback()

	// Create user
	var user models.User
	err = tx.QueryRow(
		`INSERT INTO users (email, password_hash, name, is_admin) VALUES ($1, $2, $3, false)
		 RETURNING id, email, name, is_admin, created_at, updated_at`,
		req.Email, string(hashedPassword), req.Name,
	).Scan(&user.ID, &user.Email, &user.Name, &user.IsAdmin, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		logger.Error("Failed to create user", map[string]interface{}{"error": err.Error()})
		return nil, errors.New("registration failed")
	}

	// Create USD account with $1000
	_, err = tx.Exec(
		`INSERT INTO accounts (user_id, currency, balance) VALUES ($1, 'USD', 1000.00)`,
		user.ID,
	)
	if err != nil {
		logger.Error("Failed to create USD account", map[string]interface{}{"error": err.Error()})
		return nil, errors.New("registration failed")
	}

	// Create EUR account with 500
	_, err = tx.Exec(
		`INSERT INTO accounts (user_id, currency, balance) VALUES ($1, 'EUR', 500.00)`,
		user.ID,
	)
	if err != nil {
		logger.Error("Failed to create EUR account", map[string]interface{}{"error": err.Error()})
		return nil, errors.New("registration failed")
	}

	if err = tx.Commit(); err != nil {
		logger.Error("Failed to commit transaction", map[string]interface{}{"error": err.Error()})
		return nil, errors.New("registration failed")
	}

	// Generate token
	token, err := s.generateToken(user.ID, user.IsAdmin)
	if err != nil {
		logger.Error("Failed to generate token", map[string]interface{}{"error": err.Error()})
		return nil, errors.New("registration failed")
	}

	logger.Info("User registered", map[string]interface{}{
		"user_id": user.ID,
		"email":   user.Email,
	})

	return &models.AuthResponse{Token: token, User: user}, nil
}

func (s *AuthService) Login(req models.LoginRequest) (*models.AuthResponse, error) {
	// Sanitize input
	req.Sanitize()

	var user models.User
	err := s.db.QueryRow(
		`SELECT id, email, password_hash, name, is_admin, created_at, updated_at FROM users WHERE email = $1`,
		req.Email,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.IsAdmin, &user.CreatedAt, &user.UpdatedAt)
	if err == sql.ErrNoRows {
		// Use constant-time comparison to prevent timing attacks
		bcrypt.CompareHashAndPassword([]byte("$2a$10$dummy.hash.for.timing.attack.prevention"), []byte(req.Password))
		return nil, errors.New("invalid credentials")
	}
	if err != nil {
		logger.Error("Failed to query user", map[string]interface{}{"error": err.Error()})
		return nil, errors.New("login failed")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	token, err := s.generateToken(user.ID, user.IsAdmin)
	if err != nil {
		logger.Error("Failed to generate token", map[string]interface{}{"error": err.Error()})
		return nil, errors.New("login failed")
	}

	logger.Info("User logged in", map[string]interface{}{
		"user_id": user.ID,
		"email":   user.Email,
	})

	return &models.AuthResponse{Token: token, User: user}, nil
}

func (s *AuthService) GetUser(userID string) (*models.User, error) {
	var user models.User
	err := s.db.QueryRow(
		`SELECT id, email, name, is_admin, created_at, updated_at FROM users WHERE id = $1`,
		userID,
	).Scan(&user.ID, &user.Email, &user.Name, &user.IsAdmin, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *AuthService) IsAdmin(userID string) (bool, error) {
	var isAdmin bool
	err := s.db.QueryRow(`SELECT is_admin FROM users WHERE id = $1`, userID).Scan(&isAdmin)
	if err != nil {
		return false, err
	}
	return isAdmin, nil
}

func (s *AuthService) generateToken(userID string, isAdmin bool) (string, error) {
	claims := jwt.MapClaims{
		"user_id":  userID,
		"is_admin": isAdmin,
		"exp":      time.Now().Add(24 * time.Hour).Unix(),
		"iat":      time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}
