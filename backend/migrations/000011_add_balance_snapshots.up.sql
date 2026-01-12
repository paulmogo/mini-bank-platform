-- Optional: Add balance snapshots table for fast reconciliation
-- This table stores periodic snapshots of ledger totals per account
-- Enables O(accounts) reconciliation instead of O(ledger entries)

CREATE TABLE IF NOT EXISTS account_balance_snapshots (
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    snapshot_date DATE NOT NULL,
    ledger_total DECIMAL(15, 4) NOT NULL,
    entry_count BIGINT NOT NULL DEFAULT 0,
    last_ledger_id UUID,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (account_id, snapshot_date)
);

-- Index for date-based lookups
CREATE INDEX idx_snapshots_date ON account_balance_snapshots(snapshot_date DESC);

-- Index for recent snapshots per account
CREATE INDEX idx_snapshots_account_date ON account_balance_snapshots(account_id, snapshot_date DESC);

-- Add comments
COMMENT ON TABLE account_balance_snapshots IS 'Periodic snapshots of ledger totals for fast reconciliation';
COMMENT ON COLUMN account_balance_snapshots.ledger_total IS 'Sum of all ledger amounts for this account up to snapshot_date';
COMMENT ON COLUMN account_balance_snapshots.entry_count IS 'Count of ledger entries included in this snapshot';
COMMENT ON COLUMN account_balance_snapshots.last_ledger_id IS 'Last ledger entry ID included in this snapshot';

-- Create initial snapshot for existing data
INSERT INTO account_balance_snapshots (account_id, snapshot_date, ledger_total, entry_count)
SELECT
    account_id,
    CURRENT_DATE,
    COALESCE(SUM(amount), 0) as ledger_total,
    COUNT(*) as entry_count
FROM ledger
GROUP BY account_id
ON CONFLICT (account_id, snapshot_date) DO NOTHING;
