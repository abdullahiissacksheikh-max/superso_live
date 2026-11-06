-- Migration : project_001_create_projects_table
-- Module    : project
-- Idempotent: yes — every statement uses IF NOT EXISTS or exception-safe DO blocks.
-- ─────────────────────────────────────────────────────────────────────────────

-- ENUM types: create only if they don't already exist.
DO $$
BEGIN
    CREATE TYPE project_environment AS ENUM ('development', 'production');
EXCEPTION WHEN duplicate_object THEN
    NULL;
END $$;

DO $$
BEGIN
    CREATE TYPE project_status AS ENUM ('active', 'suspended', 'archived');
EXCEPTION WHEN duplicate_object THEN
    NULL;
END $$;

DO $$
BEGIN
    CREATE TYPE project_color AS ENUM ('blue', 'purple', 'green', 'orange', 'red', 'pink', 'gray');
EXCEPTION WHEN duplicate_object THEN
    NULL;
END $$;

DO $$
BEGIN
    CREATE TYPE project_region AS ENUM ('us', 'europe', 'asia', 'africa');
EXCEPTION WHEN duplicate_object THEN
    NULL;
END $$;

-- Main table.
CREATE TABLE IF NOT EXISTS projects (
    id               UUID                 PRIMARY KEY DEFAULT uuid_generate_v4(),
    developer_id     UUID                 NOT NULL REFERENCES admins(id) ON DELETE CASCADE,
    name             VARCHAR(100)         NOT NULL,
    slug             VARCHAR(100)         NOT NULL,
    description      TEXT                 NOT NULL DEFAULT '',
    environment      project_environment  NOT NULL DEFAULT 'development',
    status           project_status       NOT NULL DEFAULT 'active',
    logo_url         TEXT,
    color            project_color        NOT NULL DEFAULT 'blue',
    region           project_region       NOT NULL DEFAULT 'us',
    timezone         VARCHAR(100)         NOT NULL DEFAULT 'UTC',
    is_archived      BOOLEAN              NOT NULL DEFAULT FALSE,
    last_activity_at TIMESTAMPTZ,
    created_at       TIMESTAMPTZ          NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ          NOT NULL DEFAULT NOW(),

    -- Slug is unique per developer — two different developers may share a slug.
    CONSTRAINT projects_developer_slug_key UNIQUE (developer_id, slug)
);

-- Indexes.
CREATE INDEX IF NOT EXISTS idx_projects_developer_id     ON projects (developer_id);
CREATE INDEX IF NOT EXISTS idx_projects_status           ON projects (status);
CREATE INDEX IF NOT EXISTS idx_projects_is_archived      ON projects (is_archived);
CREATE INDEX IF NOT EXISTS idx_projects_created_at       ON projects (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_projects_last_activity_at ON projects (last_activity_at DESC NULLS LAST);
