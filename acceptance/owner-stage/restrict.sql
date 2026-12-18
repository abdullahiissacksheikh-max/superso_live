-- Disposable owner-access enrollment fixture only. Never run against shared data.
BEGIN;
REVOKE ALL ON ALL TABLES IN SCHEMA public FROM superso_stage_local;
REVOKE ALL ON ALL SEQUENCES IN SCHEMA public FROM superso_stage_local;
GRANT SELECT ON schema_migrations TO superso_stage_local;
GRANT SELECT(id, username, email, password_hash, full_name, phone, country, role, status,
             avatar_url, email_verified, last_login_at, created_at, updated_at, session_version,
             deactivated_at, must_change_password),
      UPDATE(last_login_at, updated_at, session_version)
      ON admins TO superso_stage_local;
GRANT SELECT(id, developer_id, name, slug, description, environment, status, logo_url, color,
             region, timezone, is_archived, last_activity_at, created_at, updated_at)
      ON projects TO superso_stage_local;
GRANT SELECT(action) ON admin_access_audit TO superso_stage_local;
GRANT SELECT(enabled,singleton) ON admin_developer_login_policy TO superso_stage_local;
GRANT SELECT(id,published) ON website_login_settings TO superso_stage_local;
GRANT SELECT(id,url) ON website_login_assets TO superso_stage_local;
-- Only while the owner setup digest is configured.
GRANT INSERT(id,username,email,password_hash,full_name,phone,role,status) ON admins TO superso_stage_local;
GRANT INSERT(actor_id,target_id,action) ON admin_access_audit TO superso_stage_local;
COMMIT;
