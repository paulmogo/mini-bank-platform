package services

import (
	"github.com/jmoiron/sqlx"
	"mini-bank-platform/internal/database"
	"mini-bank-platform/internal/models"
)

type AccountService struct {
	db *sqlx.DB
}

func NewAccountService(db *sqlx.DB) *AccountService {
	return &AccountService{db: db}
}

func (s *AccountService) GetUserAccounts(userID string) ([]models.Account, error) {
	var accounts []models.Account
	err := database.SelectMany(s.db, &accounts,
		`SELECT id, user_id, currency, balance, created_at, updated_at
		 FROM accounts WHERE user_id = $1 ORDER BY currency`,
		userID,
	)
	if err != nil {
		return nil, err
	}

	return accounts, nil
}

func (s *AccountService) GetAccountBalance(accountID, userID string) (*models.Account, error) {
	var acc models.Account
	err := database.SelectOne(s.db, &acc,
		`SELECT id, user_id, currency, balance, created_at, updated_at
		 FROM accounts WHERE id = $1 AND user_id = $2`,
		accountID, userID,
	)
	if err != nil {
		return nil, err
	}
	return &acc, nil
}

func (s *AccountService) GetAccountByUserAndCurrency(userID, currency string) (*models.Account, error) {
	var acc models.Account
	err := database.SelectOne(s.db, &acc,
		`SELECT id, user_id, currency, balance, created_at, updated_at
		 FROM accounts WHERE user_id = $1 AND currency = $2`,
		userID, currency,
	)
	if err != nil {
		return nil, err
	}
	return &acc, nil
}

func (s *AccountService) ReconcileBalances() ([]map[string]interface{}, error) {
	// Try fast reconciliation using snapshots first (if table exists)
	rows, err := s.db.Query(`
		SELECT
			a.id,
			a.currency,
			a.balance as stored_balance,
			COALESCE(abs.ledger_total, 0) as ledger_balance,
			a.balance - COALESCE(abs.ledger_total, 0) as difference
		FROM accounts a
		LEFT JOIN account_balance_snapshots abs
			ON a.id = abs.account_id
			AND abs.snapshot_date = CURRENT_DATE
		WHERE a.balance != COALESCE(abs.ledger_total, 0)
	`)

	// If snapshots table doesn't exist, fall back to full ledger scan
	if err != nil {
		rows, err = s.db.Query(`
			SELECT
				a.id,
				a.currency,
				a.balance as stored_balance,
				COALESCE(SUM(l.amount), 0) as ledger_balance,
				a.balance - COALESCE(SUM(l.amount), 0) as difference
			FROM accounts a
			LEFT JOIN ledger l ON l.account_id = a.id
			GROUP BY a.id, a.currency, a.balance
			HAVING a.balance != COALESCE(SUM(l.amount), 0)
		`)
		if err != nil {
			return nil, err
		}
	}
	defer rows.Close()

	var discrepancies []map[string]interface{}
	for rows.Next() {
		var id, currency string
		var storedBalance, ledgerBalance, difference float64
		if err := rows.Scan(&id, &currency, &storedBalance, &ledgerBalance, &difference); err != nil {
			return nil, err
		}
		discrepancies = append(discrepancies, map[string]interface{}{
			"account_id":     id,
			"currency":       currency,
			"stored_balance": storedBalance,
			"ledger_balance": ledgerBalance,
			"difference":     difference,
		})
	}

	return discrepancies, rows.Err()
}

// UpdateBalanceSnapshots updates the daily balance snapshots for all accounts
// This should be run via a scheduled job (cron/scheduler) once per day
func (s *AccountService) UpdateBalanceSnapshots() error {
	_, err := s.db.Exec(`
		INSERT INTO account_balance_snapshots (account_id, snapshot_date, ledger_total, entry_count)
		SELECT
			l.account_id,
			CURRENT_DATE,
			SUM(l.amount),
			COUNT(*)
		FROM ledger l
		GROUP BY l.account_id
		ON CONFLICT (account_id, snapshot_date)
		DO UPDATE SET
			ledger_total = EXCLUDED.ledger_total,
			entry_count = EXCLUDED.entry_count,
			updated_at = CURRENT_TIMESTAMP
	`)
	return err
}
