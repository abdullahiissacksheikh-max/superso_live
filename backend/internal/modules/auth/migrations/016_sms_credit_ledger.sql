-- Additive, dormant prepaid ledger. No package, tariff or provider account is
-- created automatically. A missing approved tariff/package fails closed.
CREATE TABLE IF NOT EXISTS auth_sms_credit_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider TEXT NOT NULL CHECK (provider = 'hormuud'),
    account_ref TEXT NOT NULL UNIQUE,
    currency CHAR(3) NOT NULL DEFAULT 'USD',
    hour_cap BIGINT CHECK (hour_cap IS NULL OR hour_cap > 0),
    day_cap BIGINT CHECK (day_cap IS NULL OR day_cap > 0),
    month_cap BIGINT CHECK (month_cap IS NULL OR month_cap > 0),
    hard_stop BOOLEAN NOT NULL DEFAULT TRUE,
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE TABLE IF NOT EXISTS auth_sms_credit_project_limits (
    account_id UUID NOT NULL REFERENCES auth_sms_credit_accounts(id) ON DELETE CASCADE,
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    hour_cap BIGINT CHECK (hour_cap IS NULL OR hour_cap > 0),
    day_cap BIGINT CHECK (day_cap IS NULL OR day_cap > 0),
    month_cap BIGINT CHECK (month_cap IS NULL OR month_cap > 0),
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY(account_id, project_id)
);
CREATE TABLE IF NOT EXISTS auth_sms_credit_packages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id UUID NOT NULL REFERENCES auth_sms_credit_accounts(id) ON DELETE RESTRICT,
    purchased_credits BIGINT NOT NULL CHECK (purchased_credits > 0),
    purchase_minor_units BIGINT NOT NULL CHECK (purchase_minor_units >= 0),
    currency CHAR(3) NOT NULL,
    purchased_at TIMESTAMPTZ NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    source_note TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (expires_at > purchased_at)
);
CREATE INDEX IF NOT EXISTS idx_auth_sms_credit_packages_active
    ON auth_sms_credit_packages(account_id, expires_at, purchased_at);
CREATE TABLE IF NOT EXISTS auth_sms_credit_tariffs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id UUID NOT NULL REFERENCES auth_sms_credit_accounts(id) ON DELETE CASCADE,
    destination_prefix TEXT NOT NULL CHECK (destination_prefix ~ '^\+[1-9][0-9]{0,14}$'),
    network_tag TEXT NOT NULL DEFAULT '',
    tariff_version TEXT NOT NULL,
    credits_per_segment BIGINT NOT NULL CHECK (credits_per_segment > 0),
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(account_id, destination_prefix, network_tag, tariff_version)
);
CREATE TABLE IF NOT EXISTS auth_sms_credit_reservations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id UUID NOT NULL REFERENCES auth_sms_credit_accounts(id) ON DELETE RESTRICT,
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE RESTRICT,
    package_id UUID NOT NULL REFERENCES auth_sms_credit_packages(id) ON DELETE RESTRICT,
    request_id TEXT NOT NULL CHECK (length(request_id) BETWEEN 8 AND 128),
    destination_digest BYTEA NOT NULL CHECK (octet_length(destination_digest) = 32),
    tariff_version TEXT NOT NULL,
    segments INTEGER NOT NULL CHECK (segments BETWEEN 1 AND 10),
    credits BIGINT NOT NULL CHECK (credits > 0),
    state TEXT NOT NULL DEFAULT 'reserved' CHECK (state IN ('reserved','confirmed','uncertain','released')),
    provider_ref TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(account_id, request_id)
);
CREATE INDEX IF NOT EXISTS idx_auth_sms_credit_reservations_caps
    ON auth_sms_credit_reservations(account_id, project_id, created_at)
    INCLUDE(credits, state);
CREATE INDEX IF NOT EXISTS idx_auth_sms_credit_reservations_package
    ON auth_sms_credit_reservations(package_id, state) INCLUDE(credits);
CREATE TABLE IF NOT EXISTS auth_sms_credit_events (
    id BIGSERIAL PRIMARY KEY,
    account_id UUID NOT NULL REFERENCES auth_sms_credit_accounts(id) ON DELETE RESTRICT,
    reservation_id UUID REFERENCES auth_sms_credit_reservations(id) ON DELETE RESTRICT,
    actor_id UUID,
    event_type TEXT NOT NULL,
    credits BIGINT NOT NULL DEFAULT 0,
    detail JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_auth_sms_credit_events_account
    ON auth_sms_credit_events(account_id, created_at DESC);
CREATE TABLE IF NOT EXISTS auth_sms_credit_reconciliations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id UUID NOT NULL REFERENCES auth_sms_credit_accounts(id) ON DELETE RESTRICT,
    actor_id UUID,
    provider_confirmed_balance BIGINT NOT NULL CHECK (provider_confirmed_balance >= 0),
    observed_at TIMESTAMPTZ NOT NULL,
    source_note TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_auth_sms_credit_reconciliations_account
    ON auth_sms_credit_reconciliations(account_id, observed_at DESC);
