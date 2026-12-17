package migrations

import (
	"context"
	"database/sql"
	"strings"
)

// Check effective grants, including inherited and PUBLIC privileges. Do not
// accept table-wide rights even when today's projection covers every column.
// Newly added columns must remain inaccessible by default.
func checkOwnerGrants(ctx context.Context, tx *sql.Tx, setup bool) error {
	var clean bool
	err := tx.QueryRowContext(ctx, `
SELECT NOT EXISTS (
 SELECT FROM pg_class c WHERE c.relnamespace='public'::regnamespace AND
 CASE WHEN c.relkind='S' THEN has_sequence_privilege(c.oid,'USAGE,SELECT,UPDATE')
      WHEN c.relkind IN ('r','p','v','m','f') THEN
        has_table_privilege(c.oid,'INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER,SELECT WITH GRANT OPTION')
        OR (c.relname <> 'schema_migrations' AND has_table_privilege(c.oid,'SELECT'))
        OR has_any_column_privilege(c.oid,'REFERENCES,SELECT WITH GRANT OPTION,INSERT WITH GRANT OPTION,UPDATE WITH GRANT OPTION')
        OR CASE WHEN current_setting('server_version_num')::int >= 170000
                THEN has_table_privilege(c.oid,'MAINTAIN') ELSE false END
      ELSE false END
)`).Scan(&clean)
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
	for rows.Next() {
		var col column
		var got rights
		if rows.Scan(&col.table, &col.name, &got.read, &got.insert, &got.update) != nil || want[col] != got {
			return ErrLedger
		}
		delete(want, col)
	}
	if rows.Err() != nil || len(want) != 0 {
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
