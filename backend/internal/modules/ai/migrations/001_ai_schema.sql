-- AI Module: Enterprise AI Gateway Schema
-- 001_ai_schema.sql

-- ── AI Providers ───────────────────────────────────────────────────────────────
-- Stores one provider config per project per provider name.
-- API keys are stored encrypted (AES-256-GCM via pkg/crypto).
CREATE TABLE IF NOT EXISTS ai_providers (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id         UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    provider_name      TEXT NOT NULL,           -- openai, anthropic, gemini, xai, deepseek, openrouter, ollama, custom
    enabled            BOOLEAN NOT NULL DEFAULT true,
    api_key_encrypted  TEXT NOT NULL DEFAULT '',-- encrypted; empty = not set
    base_url           TEXT NOT NULL DEFAULT '',-- override endpoint; empty = provider default
    org_id             TEXT NOT NULL DEFAULT '',-- OpenAI org ID (optional)
    project_field      TEXT NOT NULL DEFAULT '',-- OpenAI project ID (optional)
    default_model      TEXT NOT NULL DEFAULT '',-- e.g. gpt-4o, claude-sonnet-4-6
    temperature        DOUBLE PRECISION NOT NULL DEFAULT 0.7,
    max_tokens         INTEGER NOT NULL DEFAULT 1024,
    timeout_seconds    INTEGER NOT NULL DEFAULT 30,
    retry_count        INTEGER NOT NULL DEFAULT 2,
    streaming_enabled  BOOLEAN NOT NULL DEFAULT false,
    health_status      TEXT NOT NULL DEFAULT 'unknown' CHECK (health_status IN ('healthy','unhealthy','unknown')),
    last_success       TIMESTAMPTZ,
    last_failure       TIMESTAMPTZ,
    last_latency_ms    INTEGER NOT NULL DEFAULT 0,
    provider_version   TEXT NOT NULL DEFAULT '',
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (project_id, provider_name)
);

CREATE INDEX IF NOT EXISTS idx_ai_providers_project ON ai_providers(project_id);

-- ── AI Usage Limits ────────────────────────────────────────────────────────────
-- One row per project; created on first save.
CREATE TABLE IF NOT EXISTS ai_usage_limits (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id            UUID NOT NULL UNIQUE REFERENCES projects(id) ON DELETE CASCADE,
    daily_token_limit     BIGINT NOT NULL DEFAULT 0,   -- 0 = unlimited
    weekly_token_limit    BIGINT NOT NULL DEFAULT 0,
    monthly_token_limit   BIGINT NOT NULL DEFAULT 0,
    request_limit         BIGINT NOT NULL DEFAULT 0,   -- max requests per day; 0 = unlimited
    streaming_limit       BIGINT NOT NULL DEFAULT 0,   -- max streaming requests per day
    image_limit           BIGINT NOT NULL DEFAULT 0,
    audio_limit           BIGINT NOT NULL DEFAULT 0,
    embedding_limit       BIGINT NOT NULL DEFAULT 0,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ── AI Usage Logs ──────────────────────────────────────────────────────────────
-- Immutable append-only record of every AI gateway request.
CREATE TABLE IF NOT EXISTS ai_usage_logs (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id    UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    provider      TEXT NOT NULL,
    model         TEXT NOT NULL,
    tokens_in     INTEGER NOT NULL DEFAULT 0,
    tokens_out    INTEGER NOT NULL DEFAULT 0,
    total_tokens  INTEGER NOT NULL DEFAULT 0,
    cost_usd      DOUBLE PRECISION NOT NULL DEFAULT 0,
    latency_ms    INTEGER NOT NULL DEFAULT 0,
    success       BOOLEAN NOT NULL DEFAULT true,
    error_message TEXT NOT NULL DEFAULT '',
    user_id       TEXT NOT NULL DEFAULT '',
    ip_address    TEXT NOT NULL DEFAULT '',
    app_version   TEXT NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_ai_usage_logs_project     ON ai_usage_logs(project_id);
CREATE INDEX IF NOT EXISTS idx_ai_usage_logs_project_ts  ON ai_usage_logs(project_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_ai_usage_logs_provider    ON ai_usage_logs(project_id, provider);
