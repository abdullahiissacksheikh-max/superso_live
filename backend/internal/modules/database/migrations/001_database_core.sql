-- ════════════════════════════════════════════════════════════════════════════
-- Superso Database Module — Core Schema
-- ════════════════════════════════════════════════════════════════════════════
-- Architecture: Firestore-compatible document store on top of PostgreSQL JSONB.
-- Documents are scoped to a project. Collections are virtual path prefixes.
-- Every operation is audited. Usage is tracked per project per day.
-- ════════════════════════════════════════════════════════════════════════════

-- ── db_collections ───────────────────────────────────────────────────────────
-- Tracks known collection paths and metadata per project.
-- Subcollections use slash-separated paths: 'users', 'users/{uid}/posts'.
-- Template segments (literal `{id}` etc.) are NOT used here — actual paths are.
CREATE TABLE IF NOT EXISTS db_collections (
    id             UUID        NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id     UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    path           TEXT        NOT NULL,   -- collection path, e.g. 'users' or 'users/abc/posts'
    name           TEXT        NOT NULL,   -- human-readable name (last segment of path)
    parent_path    TEXT,                   -- parent collection path; NULL for top-level
    document_count BIGINT      NOT NULL DEFAULT 0,
    size_bytes     BIGINT      NOT NULL DEFAULT 0,
    is_deleted     BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT db_collections_project_path_unique UNIQUE (project_id, path)
);

CREATE INDEX IF NOT EXISTS idx_db_collections_project_id   ON db_collections (project_id);
CREATE INDEX IF NOT EXISTS idx_db_collections_parent       ON db_collections (project_id, parent_path) WHERE parent_path IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_db_collections_active       ON db_collections (project_id) WHERE is_deleted = FALSE;

-- ── db_documents ─────────────────────────────────────────────────────────────
-- Every document stored as JSONB. Path = collection + '/' + doc_id (unique per project).
-- System fields (created_at, updated_at, etc.) are columns; user fields are in `data`.
CREATE TABLE IF NOT EXISTS db_documents (
    id             UUID        NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id     UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    collection     TEXT        NOT NULL,   -- collection path, e.g. 'users'
    doc_id         TEXT        NOT NULL,   -- document ID within the collection
    path           TEXT        NOT NULL,   -- full path = collection + '/' + doc_id
    data           JSONB       NOT NULL DEFAULT '{}',
    version        BIGINT      NOT NULL DEFAULT 1,
    size_bytes     INT         NOT NULL DEFAULT 0,
    is_deleted     BOOLEAN     NOT NULL DEFAULT FALSE,
    deleted_at     TIMESTAMPTZ,
    created_by     TEXT,                   -- auth user ID (nullable for system/SDK)
    updated_by     TEXT,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT db_documents_project_path_unique UNIQUE (project_id, path)
);

-- Primary access patterns
CREATE INDEX IF NOT EXISTS idx_db_documents_project_collection ON db_documents (project_id, collection) WHERE is_deleted = FALSE;
CREATE INDEX IF NOT EXISTS idx_db_documents_path              ON db_documents (project_id, path);
CREATE INDEX IF NOT EXISTS idx_db_documents_data_gin          ON db_documents USING gin (data jsonb_path_ops);
CREATE INDEX IF NOT EXISTS idx_db_documents_created_at        ON db_documents (project_id, collection, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_db_documents_updated_at        ON db_documents (project_id, collection, updated_at DESC);

-- ── db_document_history ───────────────────────────────────────────────────────
-- Immutable revision log of every document mutation (create / update / delete).
-- Version numbers are monotonically increasing per document.
CREATE TABLE IF NOT EXISTS db_document_history (
    id             UUID        NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id     UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    document_id    UUID        NOT NULL REFERENCES db_documents(id) ON DELETE CASCADE,
    document_path  TEXT        NOT NULL,   -- denormalized for queries after document deletion
    version        BIGINT      NOT NULL,
    operation      TEXT        NOT NULL    CHECK (operation IN ('create', 'update', 'delete', 'restore')),
    data           JSONB       NOT NULL DEFAULT '{}',  -- data snapshot BEFORE the change
    changed_by     TEXT,
    changed_by_type TEXT       NOT NULL DEFAULT 'sdk' CHECK (changed_by_type IN ('sdk', 'rest', 'dashboard', 'system')),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_db_document_history_document   ON db_document_history (document_id, version DESC);
CREATE INDEX IF NOT EXISTS idx_db_document_history_project    ON db_document_history (project_id, document_path, created_at DESC);

-- ── db_indexes ───────────────────────────────────────────────────────────────
-- Index definitions managed by the developer through the dashboard or API.
-- 'status' reflects the async build state of the underlying PG index.
CREATE TABLE IF NOT EXISTS db_indexes (
    id             UUID        NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id     UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    collection     TEXT        NOT NULL,
    name           TEXT        NOT NULL,   -- developer-given name
    index_type     TEXT        NOT NULL    DEFAULT 'composite'
                               CHECK (index_type IN ('single_field','composite','unique','text','ttl')),
    fields         JSONB       NOT NULL,   -- [{field: 'name', order: 'asc', type: 'string'}]
    status         TEXT        NOT NULL    DEFAULT 'ready'
                               CHECK (status IN ('building','ready','disabled','error')),
    pg_index_name  TEXT,                   -- actual PostgreSQL index name if built
    query_count    BIGINT      NOT NULL DEFAULT 0,
    last_used_at   TIMESTAMPTZ,
    error_message  TEXT,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_db_indexes_project_collection ON db_indexes (project_id, collection);
CREATE INDEX IF NOT EXISTS idx_db_indexes_status            ON db_indexes (project_id, status);

-- ── db_rules ─────────────────────────────────────────────────────────────────
-- Security rules per project (optionally per collection).
-- collection IS NULL = project-level default (deny all by default).
-- Rules are versioned; only the latest deployed version is enforced.
CREATE TABLE IF NOT EXISTS db_rules (
    id             UUID        NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id     UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    collection     TEXT,                   -- NULL = project default
    rules          JSONB       NOT NULL DEFAULT '{"read":false,"write":false}',
    version        INT         NOT NULL DEFAULT 1,
    is_deployed    BOOLEAN     NOT NULL DEFAULT FALSE,
    deployed_at    TIMESTAMPTZ,
    deployed_by    TEXT,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT db_rules_project_collection_unique UNIQUE (project_id, collection)
);

CREATE INDEX IF NOT EXISTS idx_db_rules_project     ON db_rules (project_id);
CREATE INDEX IF NOT EXISTS idx_db_rules_deployed    ON db_rules (project_id, is_deployed) WHERE is_deployed = TRUE;

-- ── db_audit_logs ────────────────────────────────────────────────────────────
-- Immutable audit trail for every database operation (dashboard + SDK + REST).
-- Partitioned by month in production deployments (Neon supports this natively).
CREATE TABLE IF NOT EXISTS db_audit_logs (
    id             UUID        NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id     UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    collection     TEXT        NOT NULL,
    document_id    TEXT,
    operation      TEXT        NOT NULL
                   CHECK (operation IN ('create','read','update','delete','list','query','batch','restore')),
    actor_id       TEXT,                   -- auth_user public_id (nullable = anonymous/system)
    actor_type     TEXT        NOT NULL DEFAULT 'sdk'
                   CHECK (actor_type IN ('sdk','rest','dashboard','system')),
    sdk_name       TEXT,                   -- 'flutter' | 'react' | 'node' | etc.
    ip             TEXT,
    execution_ms   INT         NOT NULL DEFAULT 0,
    docs_affected  INT         NOT NULL DEFAULT 0,
    bytes_read     INT         NOT NULL DEFAULT 0,
    result         TEXT        NOT NULL DEFAULT 'success'
                   CHECK (result IN ('success','denied','error','not_found')),
    error_code     TEXT,
    error_message  TEXT,
    metadata       JSONB       NOT NULL DEFAULT '{}',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_db_audit_project           ON db_audit_logs (project_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_db_audit_collection        ON db_audit_logs (project_id, collection, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_db_audit_operation         ON db_audit_logs (project_id, operation, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_db_audit_actor             ON db_audit_logs (project_id, actor_id, created_at DESC) WHERE actor_id IS NOT NULL;

-- ── db_usage_daily ───────────────────────────────────────────────────────────
-- Aggregated daily usage per project. Updated atomically on each operation.
-- One row per project per day — upserted on every read/write/delete.
CREATE TABLE IF NOT EXISTS db_usage_daily (
    id              UUID    NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id      UUID    NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    date            DATE    NOT NULL,
    reads           BIGINT  NOT NULL DEFAULT 0,
    writes          BIGINT  NOT NULL DEFAULT 0,
    deletes         BIGINT  NOT NULL DEFAULT 0,
    queries         BIGINT  NOT NULL DEFAULT 0,
    bandwidth_bytes BIGINT  NOT NULL DEFAULT 0,
    storage_bytes   BIGINT  NOT NULL DEFAULT 0,
    requests        BIGINT  NOT NULL DEFAULT 0,
    errors          BIGINT  NOT NULL DEFAULT 0,
    total_ms        BIGINT  NOT NULL DEFAULT 0,   -- sum of all execution times
    sdk_requests    BIGINT  NOT NULL DEFAULT 0,
    rest_requests   BIGINT  NOT NULL DEFAULT 0,
    CONSTRAINT db_usage_daily_project_date_unique UNIQUE (project_id, date)
);

CREATE INDEX IF NOT EXISTS idx_db_usage_daily_project ON db_usage_daily (project_id, date DESC);

-- ── db_settings ──────────────────────────────────────────────────────────────
-- Per-project database configuration (ID generation, max doc size, etc.).
CREATE TABLE IF NOT EXISTS db_settings (
    id                      UUID        NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id              UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE UNIQUE,
    default_id_type         TEXT        NOT NULL DEFAULT 'uuid'
                            CHECK (default_id_type IN ('uuid','nanoid','slug','sequential','custom')),
    max_document_size_kb    INT         NOT NULL DEFAULT 1024,   -- 1 MB default
    max_collection_size     INT         NOT NULL DEFAULT 0,      -- 0 = unlimited
    audit_enabled           BOOLEAN     NOT NULL DEFAULT TRUE,
    history_enabled         BOOLEAN     NOT NULL DEFAULT TRUE,
    history_max_versions    INT         NOT NULL DEFAULT 50,
    realtime_enabled        BOOLEAN     NOT NULL DEFAULT FALSE,
    offline_enabled         BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
