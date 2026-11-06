-- ── 005_verification_method.sql ───────────────────────────────────────────────
-- Adds per-project email verification configuration:
--   verification_method        — 'otp' (6-digit code) or 'link' (clickable URL)
--   verification_callback_url  — developer-configured URL the link points to
--                                (empty string means link mode is not available)
--
-- Also adds token_hash to auth_otps for link-based verification tokens.
-- Link tokens use SHA-256 (searchable) instead of bcrypt (not searchable).

ALTER TABLE auth_settings
    ADD COLUMN IF NOT EXISTS verification_method TEXT NOT NULL DEFAULT 'otp'
        CONSTRAINT auth_settings_verification_method_check
        CHECK (verification_method IN ('otp', 'link'));

ALTER TABLE auth_settings
    ADD COLUMN IF NOT EXISTS verification_callback_url TEXT NOT NULL DEFAULT '';

-- token_hash stores SHA-256(plaintext_token) for link-based verification tokens.
-- NULL for regular OTP records.
ALTER TABLE auth_otps
    ADD COLUMN IF NOT EXISTS token_hash TEXT;

-- Partial index: only index rows that actually have a token_hash.
CREATE INDEX IF NOT EXISTS idx_auth_otps_token_hash
    ON auth_otps (project_id, token_hash, purpose)
    WHERE token_hash IS NOT NULL;
