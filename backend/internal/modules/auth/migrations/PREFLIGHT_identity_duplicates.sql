-- READ ONLY. Run against a database snapshot before considering a unique
-- email/phone migration. This returns counts by project, not contact values.
-- Existing login lookups use case-insensitive email and exact phone matching.
WITH duplicate_email AS (
  SELECT project_id, lower(email) AS identity, count(*) AS n
  FROM auth_users WHERE deleted_at IS NULL AND email IS NOT NULL
  GROUP BY project_id, lower(email) HAVING count(*) > 1
), duplicate_phone AS (
  SELECT project_id, phone AS identity, count(*) AS n
  FROM auth_users WHERE deleted_at IS NULL AND phone IS NOT NULL
  GROUP BY project_id, phone HAVING count(*) > 1
)
SELECT project_id, 'email' AS identity_type,
       count(*) AS duplicate_groups, sum(n) AS affected_users
FROM duplicate_email GROUP BY project_id
UNION ALL
SELECT project_id, 'phone' AS identity_type,
       count(*) AS duplicate_groups, sum(n) AS affected_users
FROM duplicate_phone GROUP BY project_id
ORDER BY project_id, identity_type;
