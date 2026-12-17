-- Disposable migration fixture only. Never apply to a shared database.
BEGIN;
REVOKE ALL ON ALL TABLES IN SCHEMA public FROM superso_stage_local;
REVOKE ALL ON ALL SEQUENCES IN SCHEMA public FROM superso_stage_local;
GRANT SELECT ON schema_migrations TO superso_stage_local;
GRANT SELECT, UPDATE ON admins, projects, api_keys, db_documents TO superso_stage_local;
GRANT INSERT(id,username,email,password_hash,full_name,phone,role,status) ON admins TO superso_stage_local;
GRANT SELECT(action) ON admin_access_audit TO superso_stage_local;
GRANT SELECT(enabled,singleton) ON admin_developer_login_policy TO superso_stage_local;
GRANT SELECT(id,published) ON website_login_settings TO superso_stage_local;
COMMIT;
