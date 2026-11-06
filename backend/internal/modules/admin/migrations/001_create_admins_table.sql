-- Migration : admin_001_create_admins_table
-- Module    : admin
-- Idempotent: yes — safe to inspect against any state of the database.
--             Every statement uses IF NOT EXISTS or exception-safe DO blocks.
-- ─────────────────────────────────────────────────────────────────────────────

-- uuid-ossp provides uuid_generate_v4(); the EXTENSION is idempotent.
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ENUM types: create only if they don't already exist.
-- The DO/EXCEPTION block is the idiomatic PostgreSQL approach.
DO $$
BEGIN
    CREATE TYPE admin_role AS ENUM ('super_admin', 'admin');
EXCEPTION WHEN duplicate_object THEN
    NULL; -- already exists, skip silently
END $$;

DO $$
BEGIN
    CREATE TYPE admin_status AS ENUM ('active', 'inactive', 'banned');
EXCEPTION WHEN duplicate_object THEN
    NULL;
END $$;

-- Main table — CREATE TABLE IF NOT EXISTS guarantees idempotency.
CREATE TABLE IF NOT EXISTS admins (
    id              UUID            PRIMARY KEY DEFAULT uuid_generate_v4(),
    username        VARCHAR(30)     NOT NULL,
    email           VARCHAR(255)    NOT NULL,
    password_hash   TEXT            NOT NULL,
    full_name       VARCHAR(100)    NOT NULL,
    phone           VARCHAR(20)     NOT NULL DEFAULT '',
    country         VARCHAR(100)    NOT NULL DEFAULT '',
    role            admin_role      NOT NULL DEFAULT 'admin',
    status          admin_status    NOT NULL DEFAULT 'active',
    avatar_url      TEXT,
    email_verified  BOOLEAN         NOT NULL DEFAULT FALSE,
    last_login_at   TIMESTAMPTZ,
    created_at      TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ     NOT NULL DEFAULT NOW(),

    CONSTRAINT admins_email_key    UNIQUE (email),
    CONSTRAINT admins_username_key UNIQUE (username)
);

-- Indexes — CREATE INDEX IF NOT EXISTS is idempotent in PostgreSQL 9.5+.
CREATE INDEX IF NOT EXISTS idx_admins_email    ON admins (email);
CREATE INDEX IF NOT EXISTS idx_admins_username ON admins (username);
CREATE INDEX IF NOT EXISTS idx_admins_status   ON admins (status);
CREATE INDEX IF NOT EXISTS idx_admins_role     ON admins (role);
