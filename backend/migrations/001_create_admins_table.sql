-- Migration: 001_create_admins_table
-- Direction: UP
-- Description: Creates the admins table with all required fields, indexes, and constraints.

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'admin_role') THEN
        CREATE TYPE admin_role AS ENUM ('super_admin', 'admin');
    END IF;
END$$;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'admin_status') THEN
        CREATE TYPE admin_status AS ENUM ('active', 'inactive', 'banned');
    END IF;
END$$;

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

    CONSTRAINT admins_email_key     UNIQUE (email),
    CONSTRAINT admins_username_key  UNIQUE (username)
);

CREATE INDEX IF NOT EXISTS idx_admins_email    ON admins (email);
CREATE INDEX IF NOT EXISTS idx_admins_username ON admins (username);
CREATE INDEX IF NOT EXISTS idx_admins_status   ON admins (status);
CREATE INDEX IF NOT EXISTS idx_admins_role     ON admins (role);
