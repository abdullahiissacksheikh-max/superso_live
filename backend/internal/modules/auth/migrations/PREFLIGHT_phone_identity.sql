-- READ ONLY. Run on a safe snapshot before migration 019. No contact values
-- are returned. Resolve canonical collisions manually; do not auto-merge.
WITH phones AS (
  SELECT project_id, phone,
         regexp_replace(phone, '[- .()]', '', 'g') AS compact
  FROM auth_users WHERE phone IS NOT NULL AND deleted_at IS NULL
), keys AS (
  SELECT project_id, phone,
         CASE WHEN left(phone, 1) = '+' AND compact ~ '^\+[1-9][0-9]{1,14}$'
           THEN compact ELSE phone END AS identity,
         (left(phone, 1) = '+' AND compact ~ '^\+[1-9][0-9]{1,14}$') AS international
  FROM phones
), collisions AS (
  SELECT project_id, count(*) AS n FROM keys
  GROUP BY project_id, identity HAVING count(*) > 1
)
SELECT project_id, 'canonical_collision' AS finding,
       count(*) AS groups_or_users, sum(n) AS affected_users
FROM collisions GROUP BY project_id
UNION ALL
SELECT project_id, 'ambiguous_legacy_number' AS finding,
       count(*) AS groups_or_users, count(*) AS affected_users
FROM keys WHERE NOT international GROUP BY project_id
ORDER BY project_id, finding;
