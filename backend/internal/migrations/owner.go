package migrations

import (
	"context"
	"database/sql"
	"strings"
)

// Check effective grants, including inherited and PUBLIC privileges. Do not
// accept table-wide rights even when today's projection covers every column.
// Newly added columns must remain inaccessible by default.
func checkOwnerGrants(ctx context.Context, tx *sql.Tx, setup, projects, keys bool) error {
	if setup && projects || keys && !projects {
		return ErrLedger
	}
	var clean bool
	err := tx.QueryRowContext(ctx, `
SELECT NOT EXISTS (
 SELECT FROM pg_class c WHERE c.relnamespace='public'::regnamespace AND
 CASE WHEN c.relkind='S' THEN has_sequence_privilege(c.oid,'USAGE,SELECT,UPDATE')
      WHEN c.relkind IN ('r','p','v','m','f') THEN
        has_table_privilege(c.oid,'TRUNCATE,REFERENCES,TRIGGER,SELECT WITH GRANT OPTION,INSERT WITH GRANT OPTION,UPDATE WITH GRANT OPTION,DELETE WITH GRANT OPTION')
        OR has_table_privilege(c.oid,'SELECT') <> (c.relname='schema_migrations' OR ($1 AND c.relname IN ('project_security_settings','project_security_revisions','project_policies','project_policy_would_deny','db_collections','db_rules','db_project_index_maintenance','db_indexes','db_index_jobs')))
        OR has_table_privilege(c.oid,'DELETE') <> (($1 AND c.relname IN ('projects','permission_audit_log')) OR ($2 AND c.relname='api_keys'))
        OR has_table_privilege(c.oid,'INSERT') <> ($1 AND c.relname IN ('project_policy_would_deny','db_project_index_maintenance'))
        OR has_table_privilege(c.oid,'UPDATE') <> ($1 AND c.relname IN ('project_policy_would_deny','db_project_index_maintenance','db_indexes','db_index_jobs'))
        OR has_any_column_privilege(c.oid,'REFERENCES,SELECT WITH GRANT OPTION,INSERT WITH GRANT OPTION,UPDATE WITH GRANT OPTION')
        OR CASE WHEN current_setting('server_version_num')::int >= 170000
                THEN has_table_privilege(c.oid,'MAINTAIN') ELSE false END
      ELSE false END
)`, projects, keys).Scan(&clean)
	if err != nil || !clean {
		return ErrLedger
	}

	type column struct{ table, name string }
	type rights struct{ read, insert, update bool }
	want := make(map[column]rights)
	for table, names := range map[string]string{
		"admins":                       "id username email password_hash full_name phone country role status avatar_url email_verified last_login_at created_at updated_at session_version deactivated_at must_change_password",
		"projects":                     "id developer_id name slug description environment status logo_url color region timezone is_archived last_activity_at created_at updated_at",
		"admin_access_audit":           "action",
		"admin_developer_login_policy": "enabled singleton",
		"website_login_settings":       "id published",
		"website_login_assets":         "id url",
	} {
		for _, name := range strings.Fields(names) {
			want[column{table, name}] = rights{read: true}
		}
	}
	for _, name := range []string{"last_login_at", "updated_at", "session_version"} {
		want[column{"admins", name}] = rights{read: true, update: true}
	}
	full := map[string]rights{}
	if projects {
		for k, v := range want {
			if k.table == "projects" {
				v.insert = true
				want[k] = v
			}
		}
		for _, name := range strings.Fields("name description environment region timezone color logo_url status is_archived updated_at last_activity_at") {
			want[column{"projects", name}] = rights{true, true, true}
		}
		for _, table := range strings.Fields("permission_audit_log live_sessions storage_files storage_uploads storage_upload_intents") {
			want[column{table, "project_id"}] = rights{read: true}
		}
		for _, name := range []string{"id", "status"} {
			want[column{"live_sessions", name}] = rights{read: true}
		}
		want[column{"db_collection_project_fences", "project_id"}] = rights{read: true, insert: true}
		want[column{"db_collection_project_fences", "version"}] = rights{read: true, update: true}
		for _, table := range strings.Fields("project_security_settings project_security_revisions project_policies db_collections db_rules") {
			full[table] = rights{read: true}
		}
		for _, table := range strings.Fields("db_indexes db_index_jobs") {
			full[table] = rights{read: true, update: true}
		}
		for _, table := range strings.Fields("project_policy_would_deny db_project_index_maintenance") {
			full[table] = rights{true, true, true}
		}
	}
	if keys {
		for _, name := range strings.Fields("id project_id created_by created_at") {
			want[column{"api_keys", name}] = rights{read: true, insert: true}
		}
		for _, name := range strings.Fields("name description key_prefix key_hash permissions allowed_domains allowed_ips last_used_at expires_at is_active updated_at encrypted_secret trusted_server") {
			want[column{"api_keys", name}] = rights{true, true, true}
		}
	}
	if setup {
		for _, name := range []string{"id", "username", "email", "password_hash", "full_name", "phone", "role", "status"} {
			want[column{"admins", name}] = rights{read: true, insert: true}
		}
		for _, name := range []string{"actor_id", "target_id", "action"} {
			want[column{"admin_access_audit", name}] = rights{read: name == "action", insert: true}
		}
	}
	rows, err := tx.QueryContext(ctx, `
WITH accessible AS MATERIALIZED (
 SELECT oid,relname FROM pg_class WHERE relnamespace='public'::regnamespace
 AND relkind IN ('r','p','v','m','f') AND relname <> 'schema_migrations'
 AND has_any_column_privilege(oid,'SELECT,INSERT,UPDATE')
)
SELECT c.relname,a.attname,has_column_privilege(c.oid,a.attnum,'SELECT'),
       has_column_privilege(c.oid,a.attnum,'INSERT'),has_column_privilege(c.oid,a.attnum,'UPDATE')
 FROM accessible c JOIN pg_attribute a ON a.attrelid=c.oid
 WHERE a.attnum>0 AND NOT a.attisdropped AND has_column_privilege(c.oid,a.attnum,'SELECT,INSERT,UPDATE')`)
	if err != nil {
		return ErrLedger
	}
	defer rows.Close()
	seen := make(map[string]bool)
	for rows.Next() {
		var col column
		var got rights
		if rows.Scan(&col.table, &col.name, &got.read, &got.insert, &got.update) != nil {
			return ErrLedger
		}
		if expected, ok := full[col.table]; ok {
			if expected != got {
				return ErrLedger
			}
			seen[col.table] = true
			continue
		}
		if want[col] != got {
			return ErrLedger
		}
		delete(want, col)
	}
	if rows.Err() != nil || len(want) != 0 || len(seen) != len(full) {
		return ErrLedger
	}
	// A closed portal must have a usable account and a completed enrollment.
	// This role can read only the audit action. The release custodian must
	// separately verify the actor and target match the approved owner.
	if !setup {
		var ready bool
		if err := tx.QueryRowContext(ctx, `
SELECT EXISTS (SELECT FROM public.admins
               WHERE role='super_admin' AND status='active'
                 AND deactivated_at IS NULL AND NOT must_change_password)
   AND EXISTS (SELECT FROM public.admin_access_audit
               WHERE action='super_admin_bootstrapped')`).Scan(&ready); err != nil || !ready {
			return ErrLedger
		}
	}
	return nil
}
