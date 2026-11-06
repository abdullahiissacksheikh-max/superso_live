-- Run with psql -X -qAt -v ON_ERROR_STOP=1 and a private libpq service.
-- Keep manifests private. Compare after the write freeze with the API stopped.
BEGIN ISOLATION LEVEL REPEATABLE READ READ ONLY;
SET LOCAL statement_timeout = '5min';
SET LOCAL search_path = pg_catalog;
SET LOCAL row_security = off;
SET LOCAL TimeZone = 'UTC';
SET LOCAL DateStyle = 'ISO, YMD';
SET LOCAL IntervalStyle = 'iso_8601';
SET LOCAL extra_float_digits = 3;
SET LOCAL bytea_output = 'hex';

-- Scan physical application tables exactly once, including leaf partitions.
-- Hash each row before sorting to keep output independent of physical order
-- and to preserve duplicates without exporting raw row values.
SELECT format(
  'SELECT json_build_array(%L, %L, %L, count(*), encode(sha256(convert_to(coalesce(string_agg(row_digest, '''' ORDER BY row_digest COLLATE "C"), ''''), ''UTF8'')), ''hex'')) FROM (SELECT encode(sha256(convert_to(row_value::text, ''UTF8'')), ''hex'') AS row_digest FROM ONLY %I.%I AS row_value) AS digests;',
  'table', n.nspname, c.relname, n.nspname, c.relname)
FROM pg_class AS c
JOIN pg_namespace AS n ON n.oid = c.relnamespace
WHERE c.relkind = 'r' AND n.nspname !~ '^pg_' AND n.nspname <> 'information_schema'
ORDER BY n.nspname COLLATE "C", c.relname COLLATE "C"
\gexec

-- Sequence state is not MVCC-protected. Quiesce writers on both sides.
SELECT format(
  'SELECT json_build_array(%L, %L, %L, last_value, is_called) FROM %I.%I;',
  'sequence', n.nspname, c.relname, n.nspname, c.relname)
FROM pg_class AS c
JOIN pg_namespace AS n ON n.oid = c.relnamespace
WHERE c.relkind = 'S' AND n.nspname !~ '^pg_' AND n.nspname <> 'information_schema'
ORDER BY n.nspname COLLATE "C", c.relname COLLATE "C"
\gexec
COMMIT;
