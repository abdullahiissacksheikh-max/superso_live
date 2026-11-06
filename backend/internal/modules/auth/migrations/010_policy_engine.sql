-- ── Migration 010: Policy Engine Tables ──────────────────────────────────────
-- Adds: auth_otp_policy, auth_notification_policy, auth_webhooks, auth_webhook_deliveries
-- Also extends auth_otps with ip + fingerprint for rate-limiting.

ALTER TABLE auth_otps ADD COLUMN IF NOT EXISTS ip          TEXT DEFAULT NULL;
ALTER TABLE auth_otps ADD COLUMN IF NOT EXISTS fingerprint TEXT DEFAULT NULL;

-- ── OTP Policy ────────────────────────────────────────────────────────────────
-- One row per project; created on first access. Controls OTP generation
-- behaviour and all rate-limiting / abuse-protection parameters.

CREATE TABLE IF NOT EXISTS auth_otp_policy (
    id                            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id                    UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,

    -- OTP generation
    otp_length                    INTEGER     NOT NULL DEFAULT 6 CHECK (otp_length BETWEEN 4 AND 8),
    otp_format                    TEXT        NOT NULL DEFAULT 'numeric'
                                              CHECK (otp_format IN ('numeric', 'alphanumeric', 'alpha')),
    otp_expiry_minutes            INTEGER     NOT NULL DEFAULT 10,

    -- Verification attempt limits
    max_verification_attempts     INTEGER     NOT NULL DEFAULT 5,
    lock_duration_minutes         INTEGER     NOT NULL DEFAULT 30,
    permanent_lock_threshold      INTEGER     NOT NULL DEFAULT 3, -- # of locks before permanent

    -- Resend / send-rate controls
    min_resend_interval_seconds   INTEGER     NOT NULL DEFAULT 60,
    max_per_minute                INTEGER     NOT NULL DEFAULT 3,
    max_per_hour                  INTEGER     NOT NULL DEFAULT 10,
    max_per_day                   INTEGER     NOT NULL DEFAULT 20,

    -- Per-target rate limits
    max_per_ip_per_hour           INTEGER     NOT NULL DEFAULT 10,
    max_per_email_per_hour        INTEGER     NOT NULL DEFAULT 5,
    max_per_phone_per_hour        INTEGER     NOT NULL DEFAULT 5,
    max_per_device_per_hour       INTEGER     NOT NULL DEFAULT 10,

    -- User-facing messages (returned in API responses)
    rate_limit_message            TEXT        NOT NULL DEFAULT 'Too many requests. Please try again later.',
    cooldown_message              TEXT        NOT NULL DEFAULT 'Please wait before requesting a new code.',
    lock_message                  TEXT        NOT NULL DEFAULT 'Too many failed attempts. Please try again later.',

    created_at                    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at                    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT auth_otp_policy_project_id_key UNIQUE (project_id)
);

-- ── Notification Policy ────────────────────────────────────────────────────────
-- One row per (project, event_type). The backend reads this table to decide
-- which channels to send on for each auth event — SDK never needs to opt-in.

CREATE TABLE IF NOT EXISTS auth_notification_policy (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id   UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    event_type   TEXT        NOT NULL,   -- e.g. 'user.login', 'user.new_device'
    send_email   BOOLEAN     NOT NULL DEFAULT FALSE,
    send_sms     BOOLEAN     NOT NULL DEFAULT FALSE,
    send_push    BOOLEAN     NOT NULL DEFAULT FALSE,
    send_webhook BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT auth_notification_policy_uq UNIQUE (project_id, event_type)
);

-- ── Webhooks ──────────────────────────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS auth_webhooks (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id  UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    url         TEXT        NOT NULL,
    secret      TEXT        NOT NULL DEFAULT '', -- HMAC-SHA256 signing secret (AES-encrypted at rest)
    events      TEXT[]      NOT NULL DEFAULT '{}',
    enabled     BOOLEAN     NOT NULL DEFAULT TRUE,
    description TEXT        NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS auth_webhook_deliveries (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    webhook_id      UUID        NOT NULL REFERENCES auth_webhooks(id) ON DELETE CASCADE,
    event_type      TEXT        NOT NULL,
    payload         JSONB       NOT NULL DEFAULT '{}',
    status          TEXT        NOT NULL DEFAULT 'pending'
                                CHECK (status IN ('pending', 'delivered', 'failed')),
    response_status INTEGER,
    response_body   TEXT,
    attempt_count   INTEGER     NOT NULL DEFAULT 0,
    delivered_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS auth_webhook_deliveries_webhook_id_idx ON auth_webhook_deliveries (webhook_id);
CREATE INDEX IF NOT EXISTS auth_webhook_deliveries_event_type_idx ON auth_webhook_deliveries (event_type);
CREATE INDEX IF NOT EXISTS auth_notification_policy_project_id_idx ON auth_notification_policy (project_id);
CREATE INDEX IF NOT EXISTS auth_webhooks_project_id_idx ON auth_webhooks (project_id);
