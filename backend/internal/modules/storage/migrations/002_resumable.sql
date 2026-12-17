-- Older sessions had no part transport or owner binding. Leave their history
-- intact but never allow a legacy row to claim another session's reservation.
ALTER TABLE storage_buckets ADD COLUMN reserved_bytes bigint NOT NULL DEFAULT 0 CHECK (reserved_bytes >= 0);
ALTER TABLE storage_uploads ADD COLUMN resumable boolean NOT NULL DEFAULT false;
CREATE TABLE storage_upload_parts (
    session_id uuid NOT NULL REFERENCES storage_uploads(id) ON DELETE CASCADE,
    part_index integer NOT NULL CHECK (part_index >= 0),
    payload bytea NOT NULL CHECK (octet_length(payload) BETWEEN 1 AND 2097152),
    PRIMARY KEY(session_id,part_index)
);
CREATE INDEX storage_pending_expiry ON storage_uploads(expires_at)
    WHERE status IN ('pending','in_progress');
