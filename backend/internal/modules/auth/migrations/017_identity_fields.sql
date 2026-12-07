-- Additive identity attributes. Role is an owner-managed display label, not
-- an authorization grant; platform and SDK access continue to use JWT/key
-- policy. Existing users keep stable IDs and a neutral role.
ALTER TABLE auth_users ADD COLUMN IF NOT EXISTS role TEXT NOT NULL DEFAULT 'user';
ALTER TABLE auth_users ADD COLUMN IF NOT EXISTS metadata JSONB NOT NULL DEFAULT '{}'::jsonb;

CREATE TABLE IF NOT EXISTS auth_identity_fields (
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    field_key TEXT NOT NULL,
    field_type TEXT NOT NULL CHECK (field_type IN ('string','number','boolean')),
    required BOOLEAN NOT NULL DEFAULT FALSE,
    default_value JSONB,
    visible_to_user BOOLEAN NOT NULL DEFAULT TRUE,
    writable_by_user BOOLEAN NOT NULL DEFAULT TRUE,
    max_length INTEGER NOT NULL DEFAULT 256 CHECK (max_length BETWEEN 1 AND 2048),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (project_id, field_key),
    CHECK (field_key ~ '^[a-z][a-z0-9_]{0,39}$')
);

CREATE TABLE IF NOT EXISTS auth_user_role_audit (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES auth_users(id) ON DELETE CASCADE,
    actor_admin_id UUID NOT NULL REFERENCES admins(id),
    old_role TEXT NOT NULL,
    new_role TEXT NOT NULL,
    changed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS auth_user_role_audit_user_time
    ON auth_user_role_audit (project_id, user_id, changed_at DESC);

-- Fail before either index is created if historical duplicates exist. The
-- migration runner wraps this file in a transaction, so a failure leaves
-- every prior user and schema record unchanged for owner review.
DO $$ BEGIN
    IF EXISTS (SELECT 1 FROM auth_users WHERE email IS NOT NULL AND deleted_at IS NULL
               GROUP BY project_id, lower(email) HAVING count(*) > 1) THEN
        RAISE EXCEPTION 'duplicate active project/email identities; run PREFLIGHT_identity_duplicates.sql and resolve manually';
    END IF;
    IF EXISTS (SELECT 1 FROM auth_users WHERE phone IS NOT NULL AND deleted_at IS NULL
               GROUP BY project_id, phone HAVING count(*) > 1) THEN
        RAISE EXCEPTION 'duplicate active project/phone identities; run PREFLIGHT_identity_duplicates.sql and resolve manually';
    END IF;
END $$;

CREATE UNIQUE INDEX IF NOT EXISTS auth_users_project_email_unique_active
    ON auth_users (project_id, lower(email)) WHERE email IS NOT NULL AND deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS auth_users_project_phone_unique_active
    ON auth_users (project_id, phone) WHERE phone IS NOT NULL AND deleted_at IS NULL;
