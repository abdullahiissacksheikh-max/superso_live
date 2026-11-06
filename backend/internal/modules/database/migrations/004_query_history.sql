-- ── db_query_history ─────────────────────────────────────────────────────────
-- Automatically-recorded log of queries executed from the admin dashboard's
-- Query Engine screen. Admin-dashboard-only — see model.QueryHistoryEntry's
-- doc comment for why SDK/external-app query traffic is never recorded here
-- (that's what db_audit_logs' "query" operation rows are for instead).
CREATE TABLE IF NOT EXISTS db_query_history (
    id             UUID        NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id     UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    collection     TEXT        NOT NULL,
    query          JSONB       NOT NULL DEFAULT '{}',  -- {where, order_by, limit, select, distinct} — see model.SavedQueryBody
    result_count   INT         NOT NULL DEFAULT 0,
    execution_ms   INT         NOT NULL DEFAULT 0,
    executed_by    TEXT,                    -- admin_id (auth_user public_id); NULL = unknown
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_db_query_history_project ON db_query_history (project_id, created_at DESC);
