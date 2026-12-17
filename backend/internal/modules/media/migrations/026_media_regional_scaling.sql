-- migration 026: regional scaling (F11).
-- Stores regional node groups, admission policies and regional link records.
-- Regional admission is enforced before allocating a placement: a session's
-- preferred region is matched against available nodes; policy controls
-- cross-region fallback and one-hop relay authorisation.

CREATE TABLE IF NOT EXISTS media_regions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name            TEXT NOT NULL,                        -- e.g. "us-east-1"
    display_name    TEXT,
    admission_mode  TEXT NOT NULL DEFAULT 'preferred',    -- preferred | required | disabled
    relay_enabled   BOOLEAN NOT NULL DEFAULT FALSE,       -- bounded one-hop relay allowed
    max_relay_hops  INT NOT NULL DEFAULT 1,
    metadata        JSONB,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (project_id, name)
);

-- Link nodes to regions.
ALTER TABLE media_nodes
    ADD COLUMN IF NOT EXISTS region_id UUID REFERENCES media_regions(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS region_name TEXT;

-- Track placement region history.
ALTER TABLE live_placements
    ADD COLUMN IF NOT EXISTS region_id UUID REFERENCES media_regions(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS region_name TEXT;

CREATE INDEX IF NOT EXISTS idx_media_regions_project
    ON media_regions (project_id);

CREATE INDEX IF NOT EXISTS idx_media_nodes_region
    ON media_nodes (region_id) WHERE region_id IS NOT NULL;
