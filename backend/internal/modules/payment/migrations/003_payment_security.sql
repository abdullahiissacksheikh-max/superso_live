-- ARCH-07 (workstream B): payment ownership, linkage and idempotency.
-- Additive only: the previous binary ignores these columns and never writes
-- idempotency_key, so it cannot collide with the unique index (rollback-safe).
ALTER TABLE payment_transactions ADD COLUMN IF NOT EXISTS user_id TEXT;
ALTER TABLE payment_transactions ADD COLUMN IF NOT EXISTS actor TEXT NOT NULL DEFAULT '';
ALTER TABLE payment_transactions ADD COLUMN IF NOT EXISTS parent_transaction_id UUID
    REFERENCES payment_transactions(id) ON DELETE SET NULL;
ALTER TABLE payment_transactions ADD COLUMN IF NOT EXISTS idempotency_key TEXT;
ALTER TABLE payment_transactions ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

-- New, nullable column: no existing value can conflict.
CREATE UNIQUE INDEX IF NOT EXISTS idx_payment_transactions_idempotency
    ON payment_transactions(project_id, idempotency_key)
    WHERE idempotency_key IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_payment_transactions_parent
    ON payment_transactions(parent_transaction_id)
    WHERE parent_transaction_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_payment_transactions_user
    ON payment_transactions(project_id, user_id)
    WHERE user_id IS NOT NULL;

-- HPP callback host allowlist per gateway (empty = no custom callbacks allowed
-- once enforcement is on; see payment_service.go validateCallbackURL).
ALTER TABLE payment_gateways ADD COLUMN IF NOT EXISTS callback_hosts TEXT[] NOT NULL DEFAULT '{}';
