-- Drop indexes
DROP INDEX IF EXISTS idx_transactions_from_account_idempotency;
DROP INDEX IF EXISTS idx_transactions_idempotency_key;

-- Remove idempotency_key column
ALTER TABLE transactions DROP COLUMN IF EXISTS idempotency_key;
