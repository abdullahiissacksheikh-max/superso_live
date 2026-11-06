-- ── Payment Gateways Enterprise Schema ────────────────────────────────────────
-- Migration 001: Core payment tables for WaafiPay Enterprise Gateway.
-- All tables are scoped to project_id, exactly like Authentication, Storage,
-- and Notifications. Credentials are stored encrypted — never plaintext.

-- ── payment_gateways ─────────────────────────────────────────────────────────
-- One gateway configuration per project per gateway type (e.g. waafipay).
-- Merchants configure once; all SDK requests use these stored credentials.
CREATE TABLE IF NOT EXISTS payment_gateways (
    id                  UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id          UUID         NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    gateway             VARCHAR(32)  NOT NULL DEFAULT 'waafipay'
                            CHECK (gateway IN ('waafipay')),
    status              VARCHAR(16)  NOT NULL DEFAULT 'inactive'
                            CHECK (status IN ('active', 'inactive')),
    environment         VARCHAR(16)  NOT NULL DEFAULT 'sandbox'
                            CHECK (environment IN ('sandbox', 'production')),
    -- WaafiPay direct API credentials (used for purchase, reversal, preauth, etc.)
    merchant_uid        VARCHAR(128) NOT NULL DEFAULT '',
    api_user_id         VARCHAR(128) NOT NULL DEFAULT '',
    api_key_encrypted   TEXT         NOT NULL DEFAULT '',
    api_url             VARCHAR(512) NOT NULL DEFAULT '',
    -- WaafiPay HPP credentials (used for hosted payment page, refunds, webhooks, lookups)
    store_id            VARCHAR(128) NOT NULL DEFAULT '',
    hpp_key_encrypted   TEXT         NOT NULL DEFAULT '',
    -- Connection health — updated after each health check
    health_status       VARCHAR(16)  NOT NULL DEFAULT 'unknown'
                            CHECK (health_status IN ('healthy', 'unhealthy', 'unknown')),
    last_health_check   TIMESTAMPTZ,
    health_message      TEXT         NOT NULL DEFAULT '',
    created_at          TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    -- Only one configuration per gateway type per project
    UNIQUE(project_id, gateway)
);

CREATE INDEX IF NOT EXISTS idx_payment_gateways_project
    ON payment_gateways(project_id);

-- ── payment_transactions ─────────────────────────────────────────────────────
-- Immutable record of every payment API operation and its outcome.
-- Written on every purchase, reversal, refund, preauth, commit, cancel, etc.
CREATE TABLE IF NOT EXISTS payment_transactions (
    id              UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID         NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    gateway_id      UUID         REFERENCES payment_gateways(id) ON DELETE SET NULL,
    gateway         VARCHAR(32)  NOT NULL DEFAULT 'waafipay',
    operation       VARCHAR(32)  NOT NULL
                        CHECK (operation IN (
                            'purchase', 'reversal', 'refund',
                            'preauthorize', 'commit', 'cancel',
                            'hpp_purchase', 'hpp_refund', 'transaction_lookup'
                        )),
    -- Identifiers from both sides of the transaction
    reference_id    VARCHAR(128)  NOT NULL DEFAULT '',  -- merchant's reference
    transaction_id  VARCHAR(128)  NOT NULL DEFAULT '',  -- WaafiPay's transaction ID
    order_id        VARCHAR(128)  NOT NULL DEFAULT '',  -- WaafiPay's HPP order ID
    -- Transaction details
    amount          NUMERIC(14,2),
    currency        VARCHAR(8)    NOT NULL DEFAULT 'USD',
    phone           VARCHAR(32)   NOT NULL DEFAULT '',
    description     TEXT          NOT NULL DEFAULT '',
    -- Outcome
    status          VARCHAR(32)   NOT NULL DEFAULT 'pending'
                        CHECK (status IN (
                            'pending', 'approved', 'declined', 'failed',
                            'cancelled', 'expired', 'timeout', 'unknown'
                        )),
    error_code      VARCHAR(64)   NOT NULL DEFAULT '',
    error_message   TEXT          NOT NULL DEFAULT '',
    raw_response    JSONB         NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_payment_transactions_project
    ON payment_transactions(project_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_payment_transactions_reference
    ON payment_transactions(project_id, reference_id)
    WHERE reference_id != '';
CREATE INDEX IF NOT EXISTS idx_payment_transactions_txid
    ON payment_transactions(project_id, transaction_id)
    WHERE transaction_id != '';

-- ── payment_webhook_registrations ────────────────────────────────────────────
-- Webhooks registered with WaafiPay HPP to receive real-time payment events.
-- The HMAC secret returned by WaafiPay is stored encrypted.
CREATE TABLE IF NOT EXISTS payment_webhook_registrations (
    id                  UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id          UUID         NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    gateway_id          UUID         REFERENCES payment_gateways(id) ON DELETE CASCADE,
    gateway             VARCHAR(32)  NOT NULL DEFAULT 'waafipay',
    waafi_webhook_id    VARCHAR(128) NOT NULL DEFAULT '',  -- WaafiPay's assigned webhook ID
    url                 VARCHAR(512) NOT NULL,
    event_type          VARCHAR(32)  NOT NULL DEFAULT 'all'
                            CHECK (event_type IN ('all', 'refund')),
    description         TEXT         NOT NULL DEFAULT '',
    secret_encrypted    TEXT         NOT NULL DEFAULT '',  -- HMAC secret, AES-256-GCM encrypted
    is_active           BOOLEAN      NOT NULL DEFAULT true,
    created_at          TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_payment_webhook_regs_project
    ON payment_webhook_registrations(project_id);

-- ── payment_webhook_logs ─────────────────────────────────────────────────────
-- Audit trail for every incoming webhook event from WaafiPay.
-- Enables replay protection (event_id deduplication) and debugging.
CREATE TABLE IF NOT EXISTS payment_webhook_logs (
    id              UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID         NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    gateway         VARCHAR(32)  NOT NULL DEFAULT 'waafipay',
    event_type      VARCHAR(64)  NOT NULL DEFAULT '',  -- authorization | refund | webhook.test
    event_id        VARCHAR(128) NOT NULL DEFAULT '',  -- from X-Webhook-Event-Id header
    payload         JSONB        NOT NULL DEFAULT '{}',
    signature_valid BOOLEAN,                            -- NULL = test event (no signature)
    processed       BOOLEAN      NOT NULL DEFAULT false,
    error           TEXT         NOT NULL DEFAULT '',
    received_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_payment_webhook_logs_project
    ON payment_webhook_logs(project_id, received_at DESC);
CREATE UNIQUE INDEX IF NOT EXISTS idx_payment_webhook_logs_event_id
    ON payment_webhook_logs(project_id, event_id)
    WHERE event_id != '';

-- ── payment_logs ─────────────────────────────────────────────────────────────
-- Audit trail for every outbound payment API request (purchase, refund, etc.).
-- Request data is sanitized — credentials are never logged.
CREATE TABLE IF NOT EXISTS payment_logs (
    id            UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id    UUID         NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    gateway       VARCHAR(32)  NOT NULL DEFAULT 'waafipay',
    operation     VARCHAR(64)  NOT NULL,
    status        VARCHAR(16)  NOT NULL CHECK (status IN ('success', 'error')),
    request_data  JSONB        NOT NULL DEFAULT '{}',   -- sanitized: no API keys
    response_data JSONB        NOT NULL DEFAULT '{}',
    duration_ms   INTEGER      NOT NULL DEFAULT 0,
    error         TEXT         NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_payment_logs_project
    ON payment_logs(project_id, created_at DESC);
