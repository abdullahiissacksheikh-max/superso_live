-- Feature 04 — API Key Management
-- Depends on: admins (admin_001) and projects (project_001)

CREATE TABLE IF NOT EXISTS api_keys (
    id              UUID         PRIMARY KEY DEFAULT uuid_generate_v4(),
    project_id      UUID         NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name            VARCHAR(100) NOT NULL,
    description     TEXT         NOT NULL DEFAULT '',
    created_by      UUID         NOT NULL REFERENCES admins(id) ON DELETE RESTRICT,
    key_prefix      VARCHAR(20)  NOT NULL,
    key_hash        TEXT         NOT NULL,
    permissions     JSONB        NOT NULL DEFAULT '[]',
    allowed_domains JSONB        NOT NULL DEFAULT '[]',
    allowed_ips     JSONB        NOT NULL DEFAULT '[]',
    last_used_at    TIMESTAMPTZ,
    expires_at      TIMESTAMPTZ,
    is_active       BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

    CONSTRAINT api_keys_key_hash_unique UNIQUE (key_hash)
);

CREATE INDEX IF NOT EXISTS idx_api_keys_project_id  ON api_keys (project_id);
CREATE INDEX IF NOT EXISTS idx_api_keys_key_hash     ON api_keys (key_hash);
CREATE INDEX IF NOT EXISTS idx_api_keys_is_active    ON api_keys (is_active);
CREATE INDEX IF NOT EXISTS idx_api_keys_created_at   ON api_keys (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_api_keys_expires_at   ON api_keys (expires_at);
