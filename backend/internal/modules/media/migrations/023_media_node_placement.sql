-- F08 Distributed placement: node inventory and room-affine placement leases.
-- Current deployment uses a single embedded node; this schema enables future
-- multi-node extraction without changing public API contracts.

CREATE TABLE IF NOT EXISTS media_nodes (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id  UUID        REFERENCES projects(id) ON DELETE CASCADE,
    -- NULL project_id = platform-wide node (shared infrastructure)
    external_id TEXT        NOT NULL UNIQUE,  -- stable identifier for the process/pod
    region      TEXT        NOT NULL DEFAULT 'embedded',
    state       TEXT        NOT NULL DEFAULT 'active'
                CHECK (state IN ('active', 'draining', 'offline')),
    capacity    INT         NOT NULL DEFAULT 100,  -- max simultaneous rooms
    rooms_active INT        NOT NULL DEFAULT 0,
    last_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS media_nodes_state ON media_nodes (state) WHERE state = 'active';
CREATE INDEX IF NOT EXISTS media_nodes_region ON media_nodes (region, state);

-- live_placements: room-to-node assignment with epoch fencing.
-- epoch increments when a room is reassigned; clients include the epoch
-- in their signaling ticket so stale connections are fenced.
CREATE TABLE IF NOT EXISTS live_placements (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id  UUID        NOT NULL REFERENCES live_sessions(id) ON DELETE CASCADE,
    node_id     UUID        NOT NULL REFERENCES media_nodes(id) ON DELETE RESTRICT,
    epoch       BIGINT      NOT NULL DEFAULT 1,
    state       TEXT        NOT NULL DEFAULT 'active'
                CHECK (state IN ('active', 'draining', 'ended')),
    lease_expires_at TIMESTAMPTZ,  -- NULL = no expiry (embedded mode)
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ended_at    TIMESTAMPTZ,
    UNIQUE (session_id, epoch)
);

CREATE INDEX IF NOT EXISTS live_placements_session ON live_placements (session_id) WHERE state = 'active';
CREATE INDEX IF NOT EXISTS live_placements_node ON live_placements (node_id) WHERE state = 'active';

-- Backfill: insert the embedded node record so existing sessions resolve
-- to a valid node without needing a migration of live_sessions rows.
INSERT INTO media_nodes (external_id, region, state, capacity)
VALUES ('embedded-0', 'embedded', 'active', 100000)
ON CONFLICT (external_id) DO NOTHING;
