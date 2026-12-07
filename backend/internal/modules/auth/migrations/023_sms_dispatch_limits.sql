-- SMS dispatch limits and credit management (ENG-033). Additive only. No limit
-- row is created automatically, so existing projects keep their behaviour.
CREATE TABLE IF NOT EXISTS auth_sms_dispatch_limits (
    project_id UUID PRIMARY KEY REFERENCES projects(id) ON DELETE CASCADE,
    hour_cap BIGINT CHECK (hour_cap IS NULL OR hour_cap > 0),
    day_cap BIGINT CHECK (day_cap IS NULL OR day_cap > 0),
    month_cap BIGINT CHECK (month_cap IS NULL OR month_cap > 0),
    hard_stop BOOLEAN NOT NULL DEFAULT FALSE,
    allowed_prefixes JSONB NOT NULL DEFAULT '[]',
    updated_by UUID,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
-- One row per SMS dispatch decision: budget counter and usage metric source.
-- It deliberately has no destination or message column.
CREATE TABLE IF NOT EXISTS auth_sms_dispatch_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    provider TEXT NOT NULL,
    source TEXT NOT NULL,
    outcome TEXT NOT NULL CHECK (outcome IN ('reserved','accepted','failed','uncertain','blocked')),
    reason TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX IF NOT EXISTS idx_auth_sms_dispatch_events_project
    ON auth_sms_dispatch_events(project_id, created_at);
-- NULL means the account was provisioned outside the dashboard; such accounts
-- are never readable or writable through the project management API. No FK:
-- accounting must outlive the project.
ALTER TABLE auth_sms_credit_accounts ADD COLUMN IF NOT EXISTS owner_project_id UUID;
CREATE INDEX IF NOT EXISTS idx_auth_sms_credit_accounts_owner
    ON auth_sms_credit_accounts(owner_project_id) WHERE owner_project_id IS NOT NULL;
CREATE TABLE IF NOT EXISTS auth_sms_audit (
    id BIGSERIAL PRIMARY KEY,
    project_id UUID NOT NULL,
    actor_id UUID NOT NULL,
    action TEXT NOT NULL,
    account_id UUID,
    detail JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_auth_sms_audit_project
    ON auth_sms_audit(project_id, created_at DESC);
