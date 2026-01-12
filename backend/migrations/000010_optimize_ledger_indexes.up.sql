-- Optimize ledger table indexes for better query performance
-- This migration adds composite indexes to improve receipt queries and time-range filtering

-- Drop redundant single-column indexes that will be replaced by composites
DROP INDEX IF EXISTS idx_ledger_transaction_id;
DROP INDEX IF EXISTS idx_ledger_created_at;

-- HIGH PRIORITY: Composite index for transaction receipt queries
-- This is the most frequently accessed pattern: WHERE transaction_id = X AND account_id = Y
CREATE INDEX idx_ledger_transaction_account
ON ledger(transaction_id, account_id);

-- MEDIUM PRIORITY: Composite index for time-range queries on accounts
-- Supports future features like account statements, balance history
-- Pattern: WHERE account_id = X AND created_at BETWEEN Y AND Z
CREATE INDEX idx_ledger_account_created_at
ON ledger(account_id, created_at DESC);

-- OPTIONAL: Reverse composite for account-first lookups
-- Useful for queries that start with account_id and need transaction details
CREATE INDEX idx_ledger_account_transaction
ON ledger(account_id, transaction_id);

-- Note: We keep idx_ledger_account_id (created in migration 000004)
-- because it's still needed for reconciliation aggregations (GROUP BY account_id)

-- Add comments for documentation
COMMENT ON INDEX idx_ledger_transaction_account IS 'Optimizes receipt queries filtering by transaction_id and account_id';
COMMENT ON INDEX idx_ledger_account_created_at IS 'Supports time-range queries for account statements and balance history';
COMMENT ON INDEX idx_ledger_account_transaction IS 'Optimizes account-first transaction lookups';
