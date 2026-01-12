-- Rollback ledger index optimizations
-- Restores original single-column indexes

-- Drop new composite indexes
DROP INDEX IF EXISTS idx_ledger_account_transaction;
DROP INDEX IF EXISTS idx_ledger_account_created_at;
DROP INDEX IF EXISTS idx_ledger_transaction_account;

-- Restore original single-column indexes
CREATE INDEX IF NOT EXISTS idx_ledger_transaction_id ON ledger(transaction_id);
CREATE INDEX IF NOT EXISTS idx_ledger_created_at ON ledger(created_at DESC);

-- Note: idx_ledger_account_id remains unchanged (never dropped)
