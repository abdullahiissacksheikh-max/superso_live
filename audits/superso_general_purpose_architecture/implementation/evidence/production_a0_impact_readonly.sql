-- ARCH-03 (A0) read-only Production impact assessment.
-- Run by the owner on the VPS:  sudo -u postgres psql -d <superso database> -f production_a0_impact_readonly.sql
-- READ ONLY transaction; returns counts only (no document data, no user identifiers).
BEGIN TRANSACTION READ ONLY;
WITH ops AS (
  SELECT a.project_id, a.collection, a.operation,
         (a.actor_id IS NOT NULL) AS signed_in, count(*) AS n
  FROM db_audit_logs a
  WHERE a.actor_type = 'sdk' AND a.result = 'success' AND a.created_at > now() - interval '30 days'
  GROUP BY 1,2,3,4
), eff AS (
  SELECT o.*, COALESCE(c.rules, d.rules, '{"read":false,"write":false}'::jsonb) AS rules,
         COALESCE(c.is_deployed, d.is_deployed, false) AS deployed
  FROM ops o
  LEFT JOIN db_rules c ON c.project_id = o.project_id AND c.collection = o.collection
  LEFT JOIN db_rules d ON d.project_id = o.project_id AND d.collection IS NULL
), expr AS (
  SELECT *, CASE
      WHEN operation IN ('read')          THEN rules->'read'
      WHEN operation IN ('list','query')  THEN COALESCE(rules->'list', rules->'read')
      WHEN operation = 'create'           THEN COALESCE(rules->'create', rules->'write')
      WHEN operation IN ('update','restore') THEN COALESCE(rules->'update', rules->'write')
      WHEN operation = 'delete'           THEN COALESCE(rules->'delete', rules->'write')
      ELSE rules->'write' END AS e
  FROM eff
), verdict AS (
  SELECT *, CASE
      WHEN NOT deployed THEN 'would_deny'
      WHEN e = 'true'::jsonb OR e #>> '{}' IN ('public','true') THEN 'allowed'
      WHEN e #>> '{}' IN ('auth','authenticated') AND signed_in THEN 'allowed'
      ELSE 'would_deny' END AS after_fix
  FROM expr
)
SELECT left(project_id::text, 8) AS project, collection, operation, signed_in,
       e #>> '{}' AS rule_expression, after_fix, sum(n) AS requests_30d
FROM verdict
GROUP BY 1,2,3,4,5,6
ORDER BY after_fix DESC, requests_30d DESC;
SELECT after_fix, count(DISTINCT project_id) AS projects, sum(n) AS requests_30d FROM verdict GROUP BY 1;
ROLLBACK;
