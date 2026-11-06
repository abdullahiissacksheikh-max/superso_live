-- notification variable resolver — Priority 2 performance index
--
-- The notification template variable resolver queries db_documents.data (JSONB)
-- for exact field key matches across all project collections (Priority 2 in the
-- resolution pipeline, between Template Variable Default and Base Context).
--
-- The query pattern is:
--   WHERE project_id = $1
--     AND is_deleted = FALSE
--     AND (data ->> $key) IS NOT NULL
--
-- The existing idx_db_documents_data_gin uses jsonb_path_ops which only supports
-- @>, @?, @@ operators. Key-existence queries (? operator / ->> IS NOT NULL) need
-- the default jsonb_ops operator class.
--
-- This index supports both patterns:
--   data ? 'key'           (key existence, jsonb_ops)
--   data ->> 'key'         (value extraction, works with jsonb_ops index)

CREATE INDEX IF NOT EXISTS idx_db_documents_data_jsonb_ops
    ON db_documents USING gin (data);
