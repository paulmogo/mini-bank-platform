package services

import (
	"database/sql"
	"errors"
	"fmt"
	"math"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"mini-bank-platform/internal/models"
)

const ExchangeRateUSDToEUR = 0.92

type TransactionService struct {
	db *sqlx.DB
}

func NewTransactionService(db *sqlx.DB) *TransactionService {
	return &TransactionService{db: db}
}

func (s *TransactionService) Transfer(fromUserID string, req models.TransferRequest) (*models.Transaction, error) {
	// Check for existing transaction with this idempotency key
	var existingTx models.Transaction
	var existingFromAccountID, existingToAccountID sql.NullString
	var existingExchangeRate sql.NullFloat64
	var existingIdempotencyKey sql.NullString

	err := s.db.QueryRow(`
		SELECT t.id, t.type, t.status, t.from_account_id, t.to_account_id, t.amount,
		       t.currency, t.exchange_rate, t.description, t.idempotency_key, t.created_at
		FROM transactions t
		INNER JOIN accounts a ON t.from_account_id = a.id
		WHERE t.idempotency_key = $1 AND a.user_id = $2
	`, req.IdempotencyKey, fromUserID).Scan(
		&existingTx.ID, &existingTx.Type, &existingTx.Status,
		&existingFromAccountID, &existingToAccountID, &existingTx.Amount,
		&existingTx.Currency, &existingExchangeRate, &existingTx.Description,
		&existingIdempotencyKey, &existingTx.CreatedAt,
	)

	if err == nil {
		// Transaction with this idempotency key already exists, return it
		if existingFromAccountID.Valid {
			existingTx.FromAccountID = &existingFromAccountID.String
		}
		if existingToAccountID.Valid {
			existingTx.ToAccountID = &existingToAccountID.String
		}
		if existingExchangeRate.Valid {
			existingTx.ExchangeRate = &existingExchangeRate.Float64
		}
		if existingIdempotencyKey.Valid {
			existingTx.IdempotencyKey = &existingIdempotencyKey.String
		}
		return &existingTx, nil
	}

	if err != sql.ErrNoRows {
		// Database error (not just missing row)
		return nil, fmt.Errorf("error checking idempotency key: %w", err)
	}

	// Start transaction with SERIALIZABLE isolation level for maximum safety
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Set isolation level to SERIALIZABLE
	_, err = tx.Exec("SET TRANSACTION ISOLATION LEVEL SERIALIZABLE")
	if err != nil {
		return nil, fmt.Errorf("failed to set isolation level: %w", err)
	}

	// Get recipient user
	var toUserID string
	err = tx.QueryRow("SELECT id FROM users WHERE email = $1", req.ToUserEmail).Scan(&toUserID)
	if err == sql.ErrNoRows {
		return nil, errors.New("recipient not found")
	}
	if err != nil {
		return nil, err
	}

	if fromUserID == toUserID {
		return nil, errors.New("cannot transfer to yourself")
	}

	// Lock and get sender's account
	var fromAccount models.Account
	err = tx.QueryRow(
		`SELECT id, balance FROM accounts WHERE user_id = $1 AND currency = $2 FOR UPDATE`,
		fromUserID, req.Currency,
	).Scan(&fromAccount.ID, &fromAccount.Balance)
	if err != nil {
		return nil, fmt.Errorf("sender account not found: %w", err)
	}

	// Check sufficient funds
	if fromAccount.Balance < req.Amount {
		return nil, errors.New("insufficient funds")
	}

	// Lock and get recipient's account
	var toAccount models.Account
	err = tx.QueryRow(
		`SELECT id, balance FROM accounts WHERE user_id = $1 AND currency = $2 FOR UPDATE`,
		toUserID, req.Currency,
	).Scan(&toAccount.ID, &toAccount.Balance)
	if err != nil {
		return nil, fmt.Errorf("recipient account not found: %w", err)
	}

	// Round amount to 2 decimal places
	amount := roundToTwoDecimals(req.Amount)

	// Calculate new balances
	newFromBalance := roundToTwoDecimals(fromAccount.Balance - amount)
	newToBalance := roundToTwoDecimals(toAccount.Balance + amount)

	// Create transaction record with idempotency key
	var transaction models.Transaction
	var idempotencyKeyPtr sql.NullString
	err = tx.QueryRow(
		`INSERT INTO transactions (type, status, from_account_id, to_account_id, amount, currency, description, idempotency_key)
		 VALUES ('transfer', 'completed', $1, $2, $3, $4, $5, $6)
		 RETURNING id, type, status, from_account_id, to_account_id, amount, currency, description, idempotency_key, created_at`,
		fromAccount.ID, toAccount.ID, amount, req.Currency,
		fmt.Sprintf("Transfer to %s", req.ToUserEmail), req.IdempotencyKey,
	).Scan(&transaction.ID, &transaction.Type, &transaction.Status, &transaction.FromAccountID,
		&transaction.ToAccountID, &transaction.Amount, &transaction.Currency, &transaction.Description,
		&idempotencyKeyPtr, &transaction.CreatedAt)
	if err != nil {
		// Check for unique constraint violation (duplicate idempotency key)
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
			return nil, errors.New("duplicate transaction request detected")
		}
		return nil, err
	}
	if idempotencyKeyPtr.Valid {
		transaction.IdempotencyKey = &idempotencyKeyPtr.String
	}

	// Create ledger entries (double-entry)
	// Debit sender (negative)
	_, err = tx.Exec(
		`INSERT INTO ledger (transaction_id, account_id, amount, balance_after, description)
		 VALUES ($1, $2, $3, $4, $5)`,
		transaction.ID, fromAccount.ID, -amount, newFromBalance, "Transfer out",
	)
	if err != nil {
		return nil, err
	}

	// Credit recipient (positive)
	_, err = tx.Exec(
		`INSERT INTO ledger (transaction_id, account_id, amount, balance_after, description)
		 VALUES ($1, $2, $3, $4, $5)`,
		transaction.ID, toAccount.ID, amount, newToBalance, "Transfer in",
	)
	if err != nil {
		return nil, err
	}

	// Update account balances
	_, err = tx.Exec(`UPDATE accounts SET balance = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`,
		newFromBalance, fromAccount.ID)
	if err != nil {
		return nil, err
	}

	_, err = tx.Exec(`UPDATE accounts SET balance = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`,
		newToBalance, toAccount.ID)
	if err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return &transaction, nil
}

func (s *TransactionService) Exchange(userID string, req models.ExchangeRequest) (*models.Transaction, error) {
	if req.FromCurrency == req.ToCurrency {
		return nil, errors.New("source and target currency must be different")
	}

	// Check for existing transaction with this idempotency key
	var existingTx models.Transaction
	var existingFromAccountID, existingToAccountID sql.NullString
	var existingExchangeRate sql.NullFloat64
	var existingIdempotencyKey sql.NullString

	err := s.db.QueryRow(`
		SELECT t.id, t.type, t.status, t.from_account_id, t.to_account_id, t.amount,
		       t.currency, t.exchange_rate, t.description, t.idempotency_key, t.created_at
		FROM transactions t
		INNER JOIN accounts a ON t.from_account_id = a.id
		WHERE t.idempotency_key = $1 AND a.user_id = $2
	`, req.IdempotencyKey, userID).Scan(
		&existingTx.ID, &existingTx.Type, &existingTx.Status,
		&existingFromAccountID, &existingToAccountID, &existingTx.Amount,
		&existingTx.Currency, &existingExchangeRate, &existingTx.Description,
		&existingIdempotencyKey, &existingTx.CreatedAt,
	)

	if err == nil {
		// Transaction with this idempotency key already exists, return it
		if existingFromAccountID.Valid {
			existingTx.FromAccountID = &existingFromAccountID.String
		}
		if existingToAccountID.Valid {
			existingTx.ToAccountID = &existingToAccountID.String
		}
		if existingExchangeRate.Valid {
			existingTx.ExchangeRate = &existingExchangeRate.Float64
		}
		if existingIdempotencyKey.Valid {
			existingTx.IdempotencyKey = &existingIdempotencyKey.String
		}
		return &existingTx, nil
	}

	if err != sql.ErrNoRows {
		// Database error (not just missing row)
		return nil, fmt.Errorf("error checking idempotency key: %w", err)
	}

	// Start transaction with SERIALIZABLE isolation level
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Set isolation level to SERIALIZABLE
	_, err = tx.Exec("SET TRANSACTION ISOLATION LEVEL SERIALIZABLE")
	if err != nil {
		return nil, fmt.Errorf("failed to set isolation level: %w", err)
	}

	// Lock and get source account
	var fromAccount models.Account
	err = tx.QueryRow(
		`SELECT id, balance FROM accounts WHERE user_id = $1 AND currency = $2 FOR UPDATE`,
		userID, req.FromCurrency,
	).Scan(&fromAccount.ID, &fromAccount.Balance)
	if err != nil {
		return nil, fmt.Errorf("source account not found: %w", err)
	}

	// Check sufficient funds
	if fromAccount.Balance < req.Amount {
		return nil, errors.New("insufficient funds")
	}

	// Lock and get target account
	var toAccount models.Account
	err = tx.QueryRow(
		`SELECT id, balance FROM accounts WHERE user_id = $1 AND currency = $2 FOR UPDATE`,
		userID, req.ToCurrency,
	).Scan(&toAccount.ID, &toAccount.Balance)
	if err != nil {
		return nil, fmt.Errorf("target account not found: %w", err)
	}

	// Calculate exchange
	amount := roundToTwoDecimals(req.Amount)
	var exchangeRate float64
	var convertedAmount float64

	if req.FromCurrency == "USD" && req.ToCurrency == "EUR" {
		exchangeRate = ExchangeRateUSDToEUR
		convertedAmount = roundToTwoDecimals(amount * exchangeRate)
	} else {
		// EUR to USD
		exchangeRate = 1 / ExchangeRateUSDToEUR
		convertedAmount = roundToTwoDecimals(amount * exchangeRate)
	}

	// Calculate new balances
	newFromBalance := roundToTwoDecimals(fromAccount.Balance - amount)
	newToBalance := roundToTwoDecimals(toAccount.Balance + convertedAmount)

	// Create transaction record with idempotency key
	var transaction models.Transaction
	var idempotencyKeyPtr sql.NullString
	err = tx.QueryRow(
		`INSERT INTO transactions (type, status, from_account_id, to_account_id, amount, currency, exchange_rate, description, idempotency_key)
		 VALUES ('exchange', 'completed', $1, $2, $3, $4, $5, $6, $7)
		 RETURNING id, type, status, from_account_id, to_account_id, amount, currency, exchange_rate, description, idempotency_key, created_at`,
		fromAccount.ID, toAccount.ID, amount, req.FromCurrency, exchangeRate,
		fmt.Sprintf("Exchange %s to %s", req.FromCurrency, req.ToCurrency), req.IdempotencyKey,
	).Scan(&transaction.ID, &transaction.Type, &transaction.Status, &transaction.FromAccountID,
		&transaction.ToAccountID, &transaction.Amount, &transaction.Currency, &transaction.ExchangeRate,
		&transaction.Description, &idempotencyKeyPtr, &transaction.CreatedAt)
	if err != nil {
		// Check for unique constraint violation (duplicate idempotency key)
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
			return nil, errors.New("duplicate transaction request detected")
		}
		return nil, err
	}
	if idempotencyKeyPtr.Valid {
		transaction.IdempotencyKey = &idempotencyKeyPtr.String
	}

	// Create ledger entries (double-entry)
	// Debit source currency account
	_, err = tx.Exec(
		`INSERT INTO ledger (transaction_id, account_id, amount, balance_after, description)
		 VALUES ($1, $2, $3, $4, $5)`,
		transaction.ID, fromAccount.ID, -amount, newFromBalance,
		fmt.Sprintf("Exchange out to %s", req.ToCurrency),
	)
	if err != nil {
		return nil, err
	}

	// Credit target currency account
	_, err = tx.Exec(
		`INSERT INTO ledger (transaction_id, account_id, amount, balance_after, description)
		 VALUES ($1, $2, $3, $4, $5)`,
		transaction.ID, toAccount.ID, convertedAmount, newToBalance,
		fmt.Sprintf("Exchange in from %s", req.FromCurrency),
	)
	if err != nil {
		return nil, err
	}

	// Update account balances
	_, err = tx.Exec(`UPDATE accounts SET balance = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`,
		newFromBalance, fromAccount.ID)
	if err != nil {
		return nil, err
	}

	_, err = tx.Exec(`UPDATE accounts SET balance = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`,
		newToBalance, toAccount.ID)
	if err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return &transaction, nil
}

func (s *TransactionService) GetTransactions(userID string, txType string, page, limit int) (*models.TransactionListResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	// Get user's account IDs
	accountRows, err := s.db.Query(`SELECT id FROM accounts WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer accountRows.Close()

	var accountIDs []string
	for accountRows.Next() {
		var id string
		if err := accountRows.Scan(&id); err != nil {
			return nil, err
		}
		accountIDs = append(accountIDs, id)
	}

	if len(accountIDs) == 0 {
		return &models.TransactionListResponse{
			Transactions: []models.TransactionDetail{},
			Total:        0,
			Page:         page,
			Limit:        limit,
		}, nil
	}

	// Build query
	baseQuery := `
		SELECT t.id, t.type, t.status, t.amount, t.currency, t.exchange_rate, t.description, t.created_at,
			   t.from_account_id, t.to_account_id,
			   COALESCE(u_from.name, '') as from_name,
			   COALESCE(u_to.name, '') as to_name
		FROM transactions t
		LEFT JOIN accounts a_from ON t.from_account_id = a_from.id
		LEFT JOIN users u_from ON a_from.user_id = u_from.id
		LEFT JOIN accounts a_to ON t.to_account_id = a_to.id
		LEFT JOIN users u_to ON a_to.user_id = u_to.id
		WHERE (t.from_account_id = ANY($1) OR t.to_account_id = ANY($1))
	`

	countQuery := `
		SELECT COUNT(*)
		FROM transactions t
		WHERE (t.from_account_id = ANY($1) OR t.to_account_id = ANY($1))
	`

	args := []interface{}{pq.Array(accountIDs)}
	if txType != "" {
		baseQuery += ` AND t.type = $2`
		countQuery += ` AND t.type = $2`
		args = append(args, txType)
	}

	// Get total count
	var total int
	if txType != "" {
		err = s.db.QueryRow(countQuery, pq.Array(accountIDs), txType).Scan(&total)
	} else {
		err = s.db.QueryRow(countQuery, pq.Array(accountIDs)).Scan(&total)
	}
	if err != nil {
		return nil, err
	}

	// Get transactions
	baseQuery += ` ORDER BY t.created_at DESC LIMIT $` + fmt.Sprintf("%d", len(args)+1) + ` OFFSET $` + fmt.Sprintf("%d", len(args)+2)
	args = append(args, limit, offset)

	rows, err := s.db.Query(baseQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []models.TransactionDetail
	for rows.Next() {
		var td models.TransactionDetail
		var fromAccountID, toAccountID sql.NullString
		var fromName, toName string
		var exchangeRate sql.NullFloat64

		err := rows.Scan(&td.ID, &td.Type, &td.Status, &td.Amount, &td.Currency, &exchangeRate,
			&td.Description, &td.CreatedAt, &fromAccountID, &toAccountID, &fromName, &toName)
		if err != nil {
			return nil, err
		}

		if exchangeRate.Valid {
			td.ExchangeRate = &exchangeRate.Float64
		}

		// Determine direction and counterparty
		isFromUser := false
		for _, aid := range accountIDs {
			if fromAccountID.Valid && fromAccountID.String == aid {
				isFromUser = true
				break
			}
		}

		if td.Type == "exchange" {
			td.Direction = "exchange"
			td.Counterparty = ""
		} else if isFromUser {
			td.Direction = "out"
			td.Counterparty = toName
		} else {
			td.Direction = "in"
			td.Counterparty = fromName
		}

		transactions = append(transactions, td)
	}

	if transactions == nil {
		transactions = []models.TransactionDetail{}
	}

	return &models.TransactionListResponse{
		Transactions: transactions,
		Total:        total,
		Page:         page,
		Limit:        limit,
	}, nil
}

func (s *TransactionService) GetTransactionReceipt(userID, txID string) (*models.TransactionReceipt, error) {
	// Get user's account IDs first
	accountRows, err := s.db.Query(`SELECT id FROM accounts WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer accountRows.Close()

	var accountIDs []string
	for accountRows.Next() {
		var id string
		if err := accountRows.Scan(&id); err != nil {
			return nil, err
		}
		accountIDs = append(accountIDs, id)
	}

	if len(accountIDs) == 0 {
		return nil, errors.New("no accounts found")
	}

	// Get transaction with verification that it belongs to user
	var receipt models.TransactionReceipt
	var fromAccountID, toAccountID sql.NullString
	var exchangeRate sql.NullFloat64
	var fromName, toName string

	err = s.db.QueryRow(`
		SELECT t.id, t.type, t.status, t.amount, t.currency, t.exchange_rate, t.description, t.created_at,
			   t.from_account_id, t.to_account_id,
			   COALESCE(u_from.name, '') as from_name,
			   COALESCE(u_to.name, '') as to_name
		FROM transactions t
		LEFT JOIN accounts a_from ON t.from_account_id = a_from.id
		LEFT JOIN users u_from ON a_from.user_id = u_from.id
		LEFT JOIN accounts a_to ON t.to_account_id = a_to.id
		LEFT JOIN users u_to ON a_to.user_id = u_to.id
		WHERE t.id = $1 AND (t.from_account_id = ANY($2) OR t.to_account_id = ANY($2))
	`, txID, pq.Array(accountIDs)).Scan(
		&receipt.ID, &receipt.Type, &receipt.Status, &receipt.Amount, &receipt.Currency,
		&exchangeRate, &receipt.Description, &receipt.CreatedAt,
		&fromAccountID, &toAccountID, &fromName, &toName,
	)

	if err == sql.ErrNoRows {
		return nil, errors.New("transaction not found")
	}
	if err != nil {
		return nil, err
	}

	if fromAccountID.Valid {
		receipt.FromAccountID = &fromAccountID.String
	}
	if toAccountID.Valid {
		receipt.ToAccountID = &toAccountID.String
	}
	if exchangeRate.Valid {
		receipt.ExchangeRate = &exchangeRate.Float64
		convertedAmount := roundToTwoDecimals(receipt.Amount * exchangeRate.Float64)
		receipt.ConvertedAmount = &convertedAmount
		if receipt.Currency == "USD" {
			targetCurrency := "EUR"
			receipt.TargetCurrency = &targetCurrency
		} else {
			targetCurrency := "USD"
			receipt.TargetCurrency = &targetCurrency
		}
	}

	// Determine counterparty
	isFromUser := false
	for _, aid := range accountIDs {
		if fromAccountID.Valid && fromAccountID.String == aid {
			isFromUser = true
			break
		}
	}

	if receipt.Type == "exchange" {
		receipt.Counterparty = ""
	} else if isFromUser {
		receipt.Counterparty = toName
	} else {
		receipt.Counterparty = fromName
	}

	// Get balance information from ledger
	var balanceBefore, balanceAfter float64
	userAccountID := ""
	for _, aid := range accountIDs {
		if (fromAccountID.Valid && fromAccountID.String == aid) ||
			(toAccountID.Valid && toAccountID.String == aid) {
			userAccountID = aid
			break
		}
	}

	if userAccountID != "" {
		err = s.db.QueryRow(`
			SELECT balance_after FROM ledger
			WHERE transaction_id = $1 AND account_id = $2
		`, txID, userAccountID).Scan(&balanceAfter)
		if err == nil {
			// Get the ledger entry amount to calculate balance before
			var ledgerAmount float64
			s.db.QueryRow(`
				SELECT amount FROM ledger
				WHERE transaction_id = $1 AND account_id = $2
			`, txID, userAccountID).Scan(&ledgerAmount)
			balanceBefore = roundToTwoDecimals(balanceAfter - ledgerAmount)
		}
	}

	receipt.BalanceBefore = balanceBefore
	receipt.BalanceAfter = balanceAfter
	receipt.ReferenceNumber = fmt.Sprintf("TXN-%s", receipt.ID[:8])

	return &receipt, nil
}

func roundToTwoDecimals(val float64) float64 {
	return math.Round(val*100) / 100
}
