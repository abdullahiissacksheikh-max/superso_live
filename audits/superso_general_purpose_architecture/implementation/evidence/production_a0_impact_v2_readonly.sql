-- ARCH-03 (A0) read-only impact assessment v2. Counts only; READ ONLY transaction.
-- Note: db_audit_logs records the signed-in user only for create/update/delete
-- (document_service.go); reads and queries never record it, so for those the
-- caller identity is unknown and is inferred from the same collection's writes.
\pset pager off
BEGIN TRANSACTION READ ONLY;

\echo '== 1. Summary per project (test_traffic = collection names starting zz_)'
WITH v AS (
WITH ops AS (
  SELECT a.project_id, a.collection, a.operation,
         CASE WHEN a.operation IN ('create','update','delete','restore') THEN (CASE WHEN a.actor_id IS NOT NULL THEN 'signed_in' ELSE 'key_only' END) ELSE 'unknown' END AS caller,
         (a.collection LIKE 'zz\_%') AS test_traffic,
         count(*) AS n, max(a.created_at) AS last_seen
  FROM db_audit_logs a
  WHERE a.actor_type = 'sdk' AND a.result = 'success' AND a.created_at > now() - interval '30 days'
  GROUP BY 1,2,3,4,5
)
SELECT o.*, COALESCE(c.rules, d.rules) AS rules, COALESCE(c.is_deployed, d.is_deployed, false) AS deployed
FROM ops o
LEFT JOIN db_rules c ON c.project_id = o.project_id AND c.collection = o.collection
LEFT JOIN db_rules d ON d.project_id = o.project_id AND d.collection IS NULL
)
SELECT left(project_id::text,8) AS project, test_traffic, caller, count(DISTINCT collection) AS collections, sum(n) AS requests_30d, max(last_seen)::date AS last_seen
FROM v GROUP BY 1,2,3 ORDER BY 1,2,3;

\echo '== 2. Non-test collections: rule expressions in force (read / write)'
WITH v AS (
WITH ops AS (
  SELECT a.project_id, a.collection, a.operation,
         CASE WHEN a.operation IN ('create','update','delete','restore') THEN (CASE WHEN a.actor_id IS NOT NULL THEN 'signed_in' ELSE 'key_only' END) ELSE 'unknown' END AS caller,
         (a.collection LIKE 'zz\_%') AS test_traffic,
         count(*) AS n, max(a.created_at) AS last_seen
  FROM db_audit_logs a
  WHERE a.actor_type = 'sdk' AND a.result = 'success' AND a.created_at > now() - interval '30 days'
  GROUP BY 1,2,3,4,5
)
SELECT o.*, COALESCE(c.rules, d.rules) AS rules, COALESCE(c.is_deployed, d.is_deployed, false) AS deployed
FROM ops o
LEFT JOIN db_rules c ON c.project_id = o.project_id AND c.collection = o.collection
LEFT JOIN db_rules d ON d.project_id = o.project_id AND d.collection IS NULL
)
SELECT left(project_id::text,8) AS project, collection, rules->>'read' AS read_rule, COALESCE(rules->>'list', rules->>'read') AS list_rule, rules->>'write' AS write_rule, deployed,
       sum(n) FILTER (WHERE caller='key_only') AS key_only_writes, sum(n) FILTER (WHERE caller='signed_in') AS signed_in_writes,
       sum(n) FILTER (WHERE caller='unknown') AS reads_queries, max(last_seen)::date AS last_seen
FROM v WHERE NOT test_traffic GROUP BY 1,2,3,4,5,6 ORDER BY 1, reads_queries DESC NULLS LAST;

\echo '== 3. Writes that WOULD BE DENIED (key-only writes on non-public, non-test collections)'
WITH v AS (
WITH ops AS (
  SELECT a.project_id, a.collection, a.operation,
         CASE WHEN a.operation IN ('create','update','delete','restore') THEN (CASE WHEN a.actor_id IS NOT NULL THEN 'signed_in' ELSE 'key_only' END) ELSE 'unknown' END AS caller,
         (a.collection LIKE 'zz\_%') AS test_traffic,
         count(*) AS n, max(a.created_at) AS last_seen
  FROM db_audit_logs a
  WHERE a.actor_type = 'sdk' AND a.result = 'success' AND a.created_at > now() - interval '30 days'
  GROUP BY 1,2,3,4,5
)
SELECT o.*, COALESCE(c.rules, d.rules) AS rules, COALESCE(c.is_deployed, d.is_deployed, false) AS deployed
FROM ops o
LEFT JOIN db_rules c ON c.project_id = o.project_id AND c.collection = o.collection
LEFT JOIN db_rules d ON d.project_id = o.project_id AND d.collection IS NULL
)
SELECT left(project_id::text,8) AS project, collection, operation, sum(n) AS requests_30d, max(last_seen)::date AS last_seen
FROM v WHERE caller='key_only' AND NOT test_traffic
  AND NOT (COALESCE(rules->(CASE operation WHEN 'create' THEN 'create' WHEN 'delete' THEN 'delete' ELSE 'update' END), rules->'write') #>> '{}' IN ('public','true'))
GROUP BY 1,2,3 ORDER BY 4 DESC;

\echo '== 4. Projects using signed-in writes anywhere (they send user tokens)'
WITH v AS (
WITH ops AS (
  SELECT a.project_id, a.collection, a.operation,
         CASE WHEN a.operation IN ('create','update','delete','restore') THEN (CASE WHEN a.actor_id IS NOT NULL THEN 'signed_in' ELSE 'key_only' END) ELSE 'unknown' END AS caller,
         (a.collection LIKE 'zz\_%') AS test_traffic,
         count(*) AS n, max(a.created_at) AS last_seen
  FROM db_audit_logs a
  WHERE a.actor_type = 'sdk' AND a.result = 'success' AND a.created_at > now() - interval '30 days'
  GROUP BY 1,2,3,4,5
)
SELECT o.*, COALESCE(c.rules, d.rules) AS rules, COALESCE(c.is_deployed, d.is_deployed, false) AS deployed
FROM ops o
LEFT JOIN db_rules c ON c.project_id = o.project_id AND c.collection = o.collection
LEFT JOIN db_rules d ON d.project_id = o.project_id AND d.collection IS NULL
)
SELECT left(project_id::text,8) AS project, sum(n) AS signed_in_writes FROM v WHERE caller='signed_in' GROUP BY 1;
ROLLBACK;
