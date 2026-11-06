-- ── Realtime Module — Core Schema ─────────────────────────────────────────────
--
-- Active WebSocket connections and in-memory subscriptions are maintained by
-- the Hub process and are NOT persisted to this database. Only durable state
-- is stored here: per-project settings, daily usage aggregates, and audit logs.

-- ── rt_settings ───────────────────────────────────────────────────────────────
-- One row per project; created on first connect or dashboard visit.

CREATE TABLE IF NOT EXISTS rt_settings (
    id                          UUID        NOT NULL DEFAULT gen_random_uuid(),
    project_id                  UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    enabled                     BOOLEAN     NOT NULL DEFAULT TRUE,
    max_connections             INTEGER     NOT NULL DEFAULT 0,   -- 0 = unlimited
    max_channels                INTEGER     NOT NULL DEFAULT 0,
    max_subscribers_per_channel INTEGER     NOT NULL DEFAULT 0,
    heartbeat_interval_sec      INTEGER     NOT NULL DEFAULT 30,
    connection_timeout_sec      INTEGER     NOT NULL DEFAULT 300,
    presence_enabled            BOOLEAN     NOT NULL DEFAULT TRUE,
    broadcast_enabled           BOOLEAN     NOT NULL DEFAULT TRUE,
    offline_queue_enabled       BOOLEAN     NOT NULL DEFAULT FALSE,
    offline_queue_ttl_sec       INTEGER     NOT NULL DEFAULT 300,
    max_message_size_kb         INTEGER     NOT NULL DEFAULT 256,
    rate_limit_per_sec          INTEGER     NOT NULL DEFAULT 0,   -- 0 = unlimited
    reconnect_enabled           BOOLEAN     NOT NULL DEFAULT TRUE,
    reconnect_max_attempts      INTEGER     NOT NULL DEFAULT 10,
    reconnect_interval_sec      INTEGER     NOT NULL DEFAULT 1,
    audit_enabled               BOOLEAN     NOT NULL DEFAULT TRUE,
    created_at                  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at                  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (id),
    UNIQUE (project_id)
);

-- ── rt_usage_daily ────────────────────────────────────────────────────────────
-- Aggregated daily usage counters; incremented atomically via ON CONFLICT DO UPDATE.

CREATE TABLE IF NOT EXISTS rt_usage_daily (
    id                    UUID        NOT NULL DEFAULT gen_random_uuid(),
    project_id            UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    date                  DATE        NOT NULL DEFAULT CURRENT_DATE,
    total_connections     BIGINT      NOT NULL DEFAULT 0,
    peak_connections      INTEGER     NOT NULL DEFAULT 0,
    total_messages        BIGINT      NOT NULL DEFAULT 0,
    total_broadcasts      BIGINT      NOT NULL DEFAULT 0,
    total_subscriptions   BIGINT      NOT NULL DEFAULT 0,
    total_bandwidth_bytes BIGINT      NOT NULL DEFAULT 0,
    total_reconnects      BIGINT      NOT NULL DEFAULT 0,
    total_errors          BIGINT      NOT NULL DEFAULT 0,
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (id),
    UNIQUE (project_id, date)
);

-- ── rt_audit ──────────────────────────────────────────────────────────────────
-- Immutable audit trail; rows are never updated, only inserted.

CREATE TABLE IF NOT EXISTS rt_audit (
    id         UUID        NOT NULL DEFAULT gen_random_uuid(),
    project_id UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    event_type VARCHAR(100) NOT NULL,   -- connect|disconnect|subscribe|unsubscribe|broadcast|publish|auth_failed
    actor_id   VARCHAR(255),            -- user_id or api_key_id
    actor_type VARCHAR(50)  NOT NULL DEFAULT 'sdk',   -- sdk|dashboard|system
    channel    VARCHAR(512),
    ip_address VARCHAR(45),
    user_agent TEXT,
    result     VARCHAR(20)  NOT NULL DEFAULT 'success',  -- success|failure|denied
    message    TEXT,
    metadata   JSONB        NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    PRIMARY KEY (id)
);

-- ── Indexes ───────────────────────────────────────────────────────────────────

CREATE INDEX IF NOT EXISTS idx_rt_audit_project_created
    ON rt_audit (project_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_rt_audit_event_type
    ON rt_audit (project_id, event_type);

CREATE INDEX IF NOT EXISTS idx_rt_usage_project_date
    ON rt_usage_daily (project_id, date DESC);
