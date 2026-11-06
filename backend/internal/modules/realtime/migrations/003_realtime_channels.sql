-- Dashboard-created channels (developer convenience).
-- SDK/WebSocket channels continue to be created automatically in-memory by the Hub.
-- This table stores channels created via the dashboard so they persist and appear
-- in the channel list even before any SDK client subscribes.
CREATE TABLE IF NOT EXISTS rt_channels (
    id          UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id  UUID         NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name        VARCHAR(255) NOT NULL,
    description TEXT         NOT NULL DEFAULT '',
    visibility  VARCHAR(16)  NOT NULL DEFAULT 'public',    -- public | private
    persistence VARCHAR(16)  NOT NULL DEFAULT 'temporary', -- temporary | persistent
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE(project_id, name)
);

CREATE INDEX IF NOT EXISTS idx_rt_channels_project_id ON rt_channels(project_id);
