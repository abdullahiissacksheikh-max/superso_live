-- Storage Engine: Enterprise Storage Platform v1
-- Migration: 001_storage_schema

-- ── Buckets ──────────────────────────────────────────────────────────────────
-- A bucket is a named namespace for files within a project.
CREATE TABLE IF NOT EXISTS storage_buckets (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name            TEXT        NOT NULL,
    description     TEXT,
    visibility      TEXT        NOT NULL DEFAULT 'private'    CHECK (visibility IN ('public', 'private')),
    max_file_size   BIGINT      NOT NULL DEFAULT 104857600,   -- bytes; default 100 MB
    allowed_types   TEXT[]      NOT NULL DEFAULT '{}',         -- empty = allow all
    quota_bytes     BIGINT      NOT NULL DEFAULT 10737418240,  -- 10 GB default quota
    used_bytes      BIGINT      NOT NULL DEFAULT 0,
    file_count      BIGINT      NOT NULL DEFAULT 0,
    retention_days  INT,                                       -- null = keep forever
    provider        TEXT        NOT NULL DEFAULT 'cloudinary'  CHECK (provider IN ('cloudinary', 's3', 'local')),
    is_active       BOOLEAN     NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (project_id, name)
);

CREATE INDEX IF NOT EXISTS idx_storage_buckets_project_id ON storage_buckets(project_id);

-- ── Files ─────────────────────────────────────────────────────────────────────
-- Canonical record for every uploaded file.
CREATE TABLE IF NOT EXISTS storage_files (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    bucket_id       UUID        NOT NULL REFERENCES storage_buckets(id) ON DELETE CASCADE,
    name            TEXT        NOT NULL,             -- original filename
    path            TEXT        NOT NULL,             -- logical path inside bucket
    mime_type       TEXT        NOT NULL,
    size_bytes      BIGINT      NOT NULL,
    checksum        TEXT        NOT NULL,             -- SHA-256 hex
    provider        TEXT        NOT NULL DEFAULT 'cloudinary',
    provider_id     TEXT        NOT NULL,             -- e.g. Cloudinary public_id
    provider_url    TEXT        NOT NULL,             -- canonical provider URL
    cdn_url         TEXT,                             -- CDN delivery URL
    thumbnail_url   TEXT,                             -- image/video thumbnail
    width           INT,
    height          INT,
    duration_secs   NUMERIC(10,3),                   -- audio/video duration
    format          TEXT,
    tags            TEXT[]      NOT NULL DEFAULT '{}',
    metadata        JSONB       NOT NULL DEFAULT '{}',
    uploaded_by     UUID        REFERENCES admins(id) ON DELETE SET NULL,
    sdk_user_id     TEXT,                             -- external user id (SDK uploads)
    is_public       BOOLEAN     NOT NULL DEFAULT FALSE,
    is_deleted      BOOLEAN     NOT NULL DEFAULT FALSE,
    deleted_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_storage_files_project_id  ON storage_files(project_id);
CREATE INDEX IF NOT EXISTS idx_storage_files_bucket_id   ON storage_files(bucket_id);
CREATE INDEX IF NOT EXISTS idx_storage_files_provider_id ON storage_files(provider_id);
CREATE INDEX IF NOT EXISTS idx_storage_files_is_deleted  ON storage_files(is_deleted) WHERE is_deleted = FALSE;
CREATE INDEX IF NOT EXISTS idx_storage_files_mime_type   ON storage_files(mime_type);
CREATE INDEX IF NOT EXISTS idx_storage_files_created_at  ON storage_files(created_at DESC);

-- ── Chunked / Resumable Uploads ───────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS storage_uploads (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    bucket_id       UUID        NOT NULL REFERENCES storage_buckets(id) ON DELETE CASCADE,
    file_name       TEXT        NOT NULL,
    mime_type       TEXT        NOT NULL,
    total_size      BIGINT      NOT NULL,
    chunk_size      BIGINT      NOT NULL DEFAULT 5242880,  -- 5 MB default
    total_chunks    INT         NOT NULL,
    uploaded_chunks INT         NOT NULL DEFAULT 0,
    received_bytes  BIGINT      NOT NULL DEFAULT 0,
    status          TEXT        NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','in_progress','complete','failed','expired')),
    provider        TEXT        NOT NULL DEFAULT 'cloudinary',
    upload_id       TEXT,                             -- provider upload session id
    file_id         UUID        REFERENCES storage_files(id) ON DELETE SET NULL,
    path            TEXT        NOT NULL DEFAULT '/',
    tags            TEXT[]      NOT NULL DEFAULT '{}',
    metadata        JSONB       NOT NULL DEFAULT '{}',
    sdk_user_id     TEXT,
    error_message   TEXT,
    expires_at      TIMESTAMPTZ NOT NULL DEFAULT (NOW() + INTERVAL '24 hours'),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_storage_uploads_project_id ON storage_uploads(project_id);
CREATE INDEX IF NOT EXISTS idx_storage_uploads_bucket_id  ON storage_uploads(bucket_id);
CREATE INDEX IF NOT EXISTS idx_storage_uploads_status     ON storage_uploads(status);

-- ── Provider Configurations ───────────────────────────────────────────────────
-- Per-project, per-provider encrypted configuration.
CREATE TABLE IF NOT EXISTS storage_provider_configs (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    provider        TEXT        NOT NULL CHECK (provider IN ('cloudinary', 's3', 'local')),
    is_enabled      BOOLEAN     NOT NULL DEFAULT FALSE,
    is_default      BOOLEAN     NOT NULL DEFAULT FALSE,
    config          JSONB       NOT NULL DEFAULT '{}',  -- encrypted fields stored here
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (project_id, provider)
);

CREATE INDEX IF NOT EXISTS idx_storage_provider_configs_project ON storage_provider_configs(project_id);

-- ── Access Tokens (signed/temporary URLs) ────────────────────────────────────
CREATE TABLE IF NOT EXISTS storage_access_tokens (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    file_id         UUID        NOT NULL REFERENCES storage_files(id) ON DELETE CASCADE,
    token           TEXT        NOT NULL UNIQUE,
    max_downloads   INT,                              -- null = unlimited
    download_count  INT         NOT NULL DEFAULT 0,
    ip_whitelist    TEXT[]      NOT NULL DEFAULT '{}',
    expires_at      TIMESTAMPTZ NOT NULL,
    created_by      UUID        REFERENCES admins(id) ON DELETE SET NULL,
    sdk_user_id     TEXT,
    is_revoked      BOOLEAN     NOT NULL DEFAULT FALSE,
    last_used_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_storage_access_tokens_project_id ON storage_access_tokens(project_id);
CREATE INDEX IF NOT EXISTS idx_storage_access_tokens_file_id    ON storage_access_tokens(file_id);
CREATE INDEX IF NOT EXISTS idx_storage_access_tokens_token      ON storage_access_tokens(token);

-- ── Usage Counters (daily rollup) ─────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS storage_usage (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    date            DATE        NOT NULL,
    uploads_count   BIGINT      NOT NULL DEFAULT 0,
    deletes_count   BIGINT      NOT NULL DEFAULT 0,
    bytes_uploaded  BIGINT      NOT NULL DEFAULT 0,
    bytes_deleted   BIGINT      NOT NULL DEFAULT 0,
    bandwidth_bytes BIGINT      NOT NULL DEFAULT 0,
    transformations BIGINT      NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (project_id, date)
);

CREATE INDEX IF NOT EXISTS idx_storage_usage_project_date ON storage_usage(project_id, date DESC);

-- ── Activity / Audit Logs ─────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS storage_activity_logs (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    bucket_id       UUID        REFERENCES storage_buckets(id) ON DELETE SET NULL,
    file_id         UUID        REFERENCES storage_files(id) ON DELETE SET NULL,
    actor_type      TEXT        NOT NULL CHECK (actor_type IN ('admin', 'sdk_user', 'system')),
    actor_id        TEXT,                             -- UUID or external user id
    action          TEXT        NOT NULL,             -- upload, delete, download, move, etc.
    resource_type   TEXT        NOT NULL DEFAULT 'file',
    resource_id     TEXT,
    old_state       JSONB,
    new_state       JSONB,
    ip_address      TEXT,
    user_agent      TEXT,
    status          TEXT        NOT NULL DEFAULT 'success' CHECK (status IN ('success','failure')),
    error_message   TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_storage_activity_logs_project_id ON storage_activity_logs(project_id);
CREATE INDEX IF NOT EXISTS idx_storage_activity_logs_file_id    ON storage_activity_logs(file_id);
CREATE INDEX IF NOT EXISTS idx_storage_activity_logs_created_at ON storage_activity_logs(created_at DESC);

-- ── Webhooks ──────────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS storage_webhooks (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name            TEXT        NOT NULL,
    url             TEXT        NOT NULL,
    secret          TEXT        NOT NULL,             -- HMAC signing secret
    events          TEXT[]      NOT NULL DEFAULT '{}', -- e.g. ['file.uploaded', 'file.deleted']
    is_active       BOOLEAN     NOT NULL DEFAULT TRUE,
    failure_count   INT         NOT NULL DEFAULT 0,
    last_fired_at   TIMESTAMPTZ,
    last_status     TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_storage_webhooks_project_id ON storage_webhooks(project_id);
