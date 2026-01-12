package models

import (
	"html"
	"strings"
	"time"
)

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Name         string    `json:"name"`
	IsAdmin      bool      `json:"is_admin,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Account struct {
	ID        string    `json:"id" db:"id"`
	UserID    string    `json:"user_id" db:"user_id"`
	Currency  string    `json:"currency" db:"currency"`
	Balance   float64   `json:"balance" db:"balance"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type Transaction struct {
	ID             string    `json:"id"`
	Type           string    `json:"type"`
	Status         string    `json:"status"`
	FromAccountID  *string   `json:"from_account_id,omitempty"`
	ToAccountID    *string   `json:"to_account_id,omitempty"`
	Amount         float64   `json:"amount"`
	Currency       string    `json:"currency"`
	ExchangeRate   *float64  `json:"exchange_rate,omitempty"`
	Description    string    `json:"description,omitempty"`
	IdempotencyKey *string   `json:"idempotency_key,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

type LedgerEntry struct {
	ID            string    `json:"id"`
	TransactionID string    `json:"transaction_id"`
	AccountID     string    `json:"account_id"`
	Amount        float64   `json:"amount"`
	BalanceAfter  float64   `json:"balance_after"`
	Description   string    `json:"description,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

// Request/Response types
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// Sanitize cleans user input
func (r *LoginRequest) Sanitize() {
	r.Email = strings.TrimSpace(strings.ToLower(r.Email))
}

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=12,max=128"`
	Name     string `json:"name" binding:"required,min=2,max=100"`
}

// Sanitize cleans user input to prevent XSS
func (r *RegisterRequest) Sanitize() {
	r.Email = strings.TrimSpace(strings.ToLower(r.Email))
	r.Name = html.EscapeString(strings.TrimSpace(r.Name))
}

type TransferRequest struct {
	ToUserEmail    string `json:"to_user_email" binding:"required,email"`
	Currency       string `json:"currency" binding:"required,oneof=USD EUR"`
	Amount         float64 `json:"amount" binding:"required,gt=0,lte=1000000"`
	IdempotencyKey string `json:"idempotency_key" binding:"required,min=16,max=255"`
}

// Sanitize cleans user input
func (r *TransferRequest) Sanitize() {
	r.ToUserEmail = strings.TrimSpace(strings.ToLower(r.ToUserEmail))
	r.IdempotencyKey = strings.TrimSpace(r.IdempotencyKey)
}

type ExchangeRequest struct {
	FromCurrency   string  `json:"from_currency" binding:"required,oneof=USD EUR"`
	ToCurrency     string  `json:"to_currency" binding:"required,oneof=USD EUR"`
	Amount         float64 `json:"amount" binding:"required,gt=0,lte=1000000"`
	IdempotencyKey string  `json:"idempotency_key" binding:"required,min=16,max=255"`
}

// Sanitize cleans user input
func (r *ExchangeRequest) Sanitize() {
	r.IdempotencyKey = strings.TrimSpace(r.IdempotencyKey)
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type TransactionListResponse struct {
	Transactions []TransactionDetail `json:"transactions"`
	Total        int                 `json:"total"`
	Page         int                 `json:"page"`
	Limit        int                 `json:"limit"`
}

type TransactionDetail struct {
	ID           string    `json:"id"`
	Type         string    `json:"type"`
	Status       string    `json:"status"`
	Amount       float64   `json:"amount"`
	Currency     string    `json:"currency"`
	ExchangeRate *float64  `json:"exchange_rate,omitempty"`
	Description  string    `json:"description"`
	Counterparty string    `json:"counterparty,omitempty"`
	Direction    string    `json:"direction"`
	CreatedAt    time.Time `json:"created_at"`
}

// TransactionReceipt represents a detailed receipt for a completed transaction
type TransactionReceipt struct {
	ID              string    `json:"id"`
	Type            string    `json:"type"`
	Status          string    `json:"status"`
	Amount          float64   `json:"amount"`
	Currency        string    `json:"currency"`
	ExchangeRate    *float64  `json:"exchange_rate,omitempty"`
	ConvertedAmount *float64  `json:"converted_amount,omitempty"`
	TargetCurrency  *string   `json:"target_currency,omitempty"`
	FromAccountID   *string   `json:"from_account_id,omitempty"`
	ToAccountID     *string   `json:"to_account_id,omitempty"`
	Counterparty    string    `json:"counterparty,omitempty"`
	Description     string    `json:"description"`
	BalanceBefore   float64   `json:"balance_before"`
	BalanceAfter    float64   `json:"balance_after"`
	CreatedAt       time.Time `json:"created_at"`
	ReferenceNumber string    `json:"reference_number"`
}
