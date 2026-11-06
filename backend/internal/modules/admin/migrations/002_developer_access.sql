ALTER TYPE admin_role ADD VALUE IF NOT EXISTS 'developer';
ALTER TABLE admins ADD COLUMN IF NOT EXISTS session_version BIGINT NOT NULL DEFAULT 0;
ALTER TABLE admins ADD COLUMN IF NOT EXISTS deactivated_at TIMESTAMPTZ;
CREATE TABLE IF NOT EXISTS admin_access_audit (
 id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
 actor_id UUID NOT NULL REFERENCES admins(id),
 target_id UUID NOT NULL REFERENCES admins(id),
 action VARCHAR(60) NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS admin_access_audit_target ON admin_access_audit(target_id, created_at DESC);

ALTER TABLE admins ADD COLUMN IF NOT EXISTS must_change_password BOOLEAN NOT NULL DEFAULT FALSE;
