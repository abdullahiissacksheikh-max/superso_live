-- ── Payment Gateways: merchant-configured default currency ───────────────────
-- Migration 002: adds a per-gateway default currency to merchant configuration.
--
-- Empty string ('') means "not explicitly configured" — the service layer
-- resolves the effective currency at request time as:
--   1. SDK-supplied `currency` on the request, if present
--   2. This column, if the merchant has set one
--   3. "USD" — the global backend default
--
-- This column is deliberately NOT defaulted to 'USD' at the DB level (unlike
-- payment_transactions.currency, which records the *resolved* currency after
-- the fact). Defaulting it to 'USD' here would make "merchant explicitly
-- chose USD" indistinguishable from "merchant never configured a currency",
-- which is exactly the ambiguity the resolution order above needs to avoid.
ALTER TABLE payment_gateways
    ADD COLUMN IF NOT EXISTS currency VARCHAR(8) NOT NULL DEFAULT '';
