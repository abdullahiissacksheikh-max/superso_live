-- ── db_saved_queries ─────────────────────────────────────────────────────────
-- Developer-named, reusable query definitions for the dashboard's Query
-- Engine screen. Admin-dashboard-only — there is no SDK/external-app surface
-- for this table (see model.SavedQuery's doc comment).
CREATE TABLE IF NOT EXISTS db_saved_queries (
    id             UUID        NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id     UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name           TEXT        NOT NULL,
    collection     TEXT        NOT NULL,
    query          JSONB       NOT NULL DEFAULT '{}',  -- {where, order_by, limit, select, distinct} — see model.SavedQueryBody
    is_favorite    BOOLEAN     NOT NULL DEFAULT FALSE,
    created_by     TEXT,                    -- admin_id (auth_user public_id) of the developer who saved it; NULL = unknown/legacy
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT db_saved_queries_project_name_unique UNIQUE (project_id, name)
);

CREATE INDEX IF NOT EXISTS idx_db_saved_queries_project  ON db_saved_queries (project_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_db_saved_queries_favorite ON db_saved_queries (project_id, is_favorite) WHERE is_favorite = TRUE;
