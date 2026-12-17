-- F12-SIP: SIP/PSTN call legs.
CREATE TABLE IF NOT EXISTS live_sip_legs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id      UUID NOT NULL REFERENCES live_sessions(id) ON DELETE CASCADE,
    project_id      UUID NOT NULL,
    direction       TEXT NOT NULL,  -- inbound | outbound
    phone_number    TEXT NOT NULL,  -- E.164 format
    display_name    TEXT,
    state           TEXT NOT NULL DEFAULT 'dialing',  -- dialing | ringing | connected | held | ended | failed
    carrier_ref     TEXT,           -- SIP trunk call ID (set by carrier webhook)
    carrier_provider TEXT NOT NULL DEFAULT 'internal', -- internal | twilio | vonage
    metadata        JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS live_sip_legs_session ON live_sip_legs(session_id);
CREATE INDEX IF NOT EXISTS live_sip_legs_carrier_ref ON live_sip_legs(carrier_ref) WHERE carrier_ref IS NOT NULL;
