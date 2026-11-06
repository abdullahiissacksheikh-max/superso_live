-- ── auth_otps ─────────────────────────────────────────────────────────────────
-- One-time password codes for email / phone verification, login, and password reset.
-- Only the bcrypt hash of the code is stored — the plaintext is sent to the user and
-- never persisted.
CREATE TABLE IF NOT EXISTS auth_otps (
    id         UUID        NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id UUID        NOT NULL REFERENCES projects(id)    ON DELETE CASCADE,
    user_id    UUID                 REFERENCES auth_users(id)  ON DELETE CASCADE,
    target     TEXT        NOT NULL, -- email address or phone number
    channel    TEXT        NOT NULL CHECK (channel IN ('email', 'sms')),
    code_hash  TEXT        NOT NULL, -- bcrypt hash of the plaintext OTP
    purpose    TEXT        NOT NULL CHECK (purpose IN (
                                'verify_email', 'verify_phone',
                                'email_login',  'phone_login',
                                'reset_password',
                                'change_email',  'change_phone'
                           )),
    attempts   INT         NOT NULL DEFAULT 0,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at    TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Efficient lookup: project + target + purpose, only unused codes
CREATE INDEX IF NOT EXISTS idx_auth_otps_lookup
    ON auth_otps (project_id, target, purpose)
    WHERE used_at IS NULL;

-- Periodic cleanup of expired codes
CREATE INDEX IF NOT EXISTS idx_auth_otps_expires ON auth_otps (expires_at);
