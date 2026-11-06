-- ════════════════════════════════════════════════════════════════════════════
-- Superso Database Module — Migration 002
-- ════════════════════════════════════════════════════════════════════════════
-- Adds write_bytes to db_audit_logs. The audit service already computed a
-- bytesWritten value for every create/update/restore (the document's
-- SizeBytes at write time) but discarded it — only bytes_read was ever
-- persisted. This column lets that value be stored, matching the
-- "write_bytes: Bytes written to storage" field documented in
-- docs/database.md §16 Audit Logs.
-- ════════════════════════════════════════════════════════════════════════════

ALTER TABLE db_audit_logs ADD COLUMN IF NOT EXISTS write_bytes INT NOT NULL DEFAULT 0;
