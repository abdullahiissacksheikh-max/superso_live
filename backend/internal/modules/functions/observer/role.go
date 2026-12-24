package observer

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrNotReadOnly = errors.New("observer database role is not provably read-only")

// ReadTables is the explicit SELECT allowlist (R5). A verifier that needs a
// new table must add it here; any other readable public relation is refused.
var ReadTables = []string{"functions_runtimes", "functions_workers", "projects"}

// CheckReadOnlyRole refuses any role that could change state (M3): superuser,
// replication or BYPASSRLS; membership in any role; CREATE on the database
// or the public schema; ownership of any public relation; or INSERT, UPDATE,
// DELETE, TRUNCATE (table or column level) or sequence UPDATE/USAGE on ANY
// public relation; SELECT on any public relation outside ReadTables; and it
// requires default_transaction_read_only=on (an extra layer only: the session
// could switch it off, which is why the privilege checks are the real proof)
// and a role-level statement_timeout of 1–5 s.
func CheckReadOnlyRole(ctx context.Context, db *sql.DB) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var ok bool
	var timeout string
	e := db.QueryRowContext(ctx, `SELECT
 NOT r.rolsuper AND NOT r.rolreplication AND NOT r.rolbypassrls AND NOT r.rolcreaterole AND NOT r.rolcreatedb
 AND NOT EXISTS(SELECT 1 FROM pg_auth_members m WHERE m.member=r.oid)
 AND NOT has_database_privilege(current_user,current_database(),'CREATE')
 AND NOT has_schema_privilege(current_user,'public','CREATE')
 AND NOT EXISTS(SELECT 1 FROM pg_class c WHERE c.relnamespace='public'::regnamespace AND c.relowner=r.oid)
 AND NOT EXISTS(SELECT 1 FROM pg_class c WHERE c.relnamespace='public'::regnamespace AND c.relkind IN ('r','p','v','m','f')
   AND (has_table_privilege(current_user,c.oid,'INSERT') OR has_table_privilege(current_user,c.oid,'UPDATE')
     OR has_table_privilege(current_user,c.oid,'DELETE') OR has_table_privilege(current_user,c.oid,'TRUNCATE')
     OR has_any_column_privilege(current_user,c.oid,'INSERT') OR has_any_column_privilege(current_user,c.oid,'UPDATE')))
 AND NOT EXISTS(SELECT 1 FROM pg_class c WHERE c.relnamespace='public'::regnamespace AND c.relkind='S'
   AND (has_sequence_privilege(current_user,c.oid,'UPDATE') OR has_sequence_privilege(current_user,c.oid,'USAGE')))
 AND current_setting('default_transaction_read_only')='on'
 AND NOT EXISTS(SELECT 1 FROM pg_class c WHERE c.relnamespace='public'::regnamespace AND c.relkind IN ('r','p','v','m','f','S')
   AND NOT (c.relname = ANY($1::text[]))
   AND CASE WHEN c.relkind='S' THEN has_sequence_privilege(current_user,c.oid,'SELECT')
     ELSE has_table_privilege(current_user,c.oid,'SELECT') OR has_any_column_privilege(current_user,c.oid,'SELECT') END),
 current_setting('statement_timeout')
FROM pg_roles r WHERE r.rolname=current_user`, "{"+strings.Join(ReadTables, ",")+"}").Scan(&ok, &timeout)
	if e != nil {
		return fmt.Errorf("%w: %v", ErrNotReadOnly, e)
	}
	if !ok {
		return ErrNotReadOnly
	}
	d, e := time.ParseDuration(pgDuration(timeout))
	if e != nil || d < time.Second || d > 5*time.Second {
		return ErrNotReadOnly
	}
	return nil
}

// pgDuration converts PostgreSQL's "5s"/"5000ms"/"5000" display to Go syntax.
func pgDuration(s string) string {
	if s == "" || s == "0" {
		return "0s"
	}
	last := s[len(s)-1]
	if last >= '0' && last <= '9' {
		return s + "ms"
	}
	if len(s) > 3 && s[len(s)-3:] == "min" {
		return s[:len(s)-3] + "m"
	}
	return s
}
