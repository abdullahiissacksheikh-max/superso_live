package observer

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

var ErrNotReadOnly = errors.New("observer database role is not provably read-only")

// ReadColumns is the explicit table.column SELECT allowlist. A verifier that
// needs a new column must add it here; SELECT on ANY other column of ANY
// public relation (including via a table-level grant) is refused. Never list
// secret columns: api_keys.key_hash / encrypted_secret, admins.password_hash,
// configuration or secret payloads.
var ReadColumns = map[string][]string{
	"functions_workers":      {"id", "pool", "certificate_fingerprint", "state", "revoked_at", "capabilities"},
	"functions_runtimes":     {"id", "runtime_key", "language", "toolchain_version", "image_digest", "adapter_digest", "os", "arch", "protocol", "status", "capabilities", "family"},
	"projects":               {"id", "developer_id", "status", "is_archived"},
	"functions_functions":    {"id", "project_id", "environment", "enabled", "state", "generation", "policy_epoch", "active_deployment_id"},
	"functions_deployments":  {"id", "project_id", "environment", "function_id", "version_id", "configuration_id", "state", "cancel_requested_at", "readiness_profile", "readiness_profile_digest"},
	"functions_versions":     {"id", "project_id", "environment", "function_id", "build_id", "runtime_id", "object_id", "manifest", "signed_manifest", "manifest_signature", "manifest_key_id"},
	"functions_builds":       {"id", "project_id", "environment", "function_id", "source_id", "runtime_id", "state", "cancel_requested_at", "deadline_at"},
	"functions_jobs":         {"id", "project_id", "environment", "kind", "function_id", "build_id", "deployment_id", "state", "deadline_at"},
	"functions_sources":      {"id", "project_id", "environment", "function_id", "object_id", "state"},
	"functions_reservations": {"build_id", "project_id", "environment", "kind", "budget", "settled_at", "expires_at"},
	"functions_objects":      {"id", "project_id", "environment", "kind", "state", "signing_key_id", "sha256", "manifest_sha256", "storage_charge_state", "size_bytes"},
	"api_keys":               {"id", "project_id", "is_active", "expires_at"},
}

// StagingConfigurationColumns: POLICY role only (readiness-admit/finish
// snapshot, activate, invocation/execution deploymentFor): identifiers,
// states, hashes and configuration, never secret values, ciphertext, nonces or
// wrapped keys. Staging by Master's decision (24 Dec); production by OD-14
// (FUNC-PROD-06, PENDING owner approval). Never the physical role.
var StagingConfigurationColumns = map[string][]string{
	"functions_configurations":  {"id", "project_id", "environment", "function_id", "content_hash", "limits", "environment_variables", "invocation_policy", "retry_policy"},
	"functions_secret_refs":     {"configuration_id", "project_id", "environment", "secret_id", "version_id", "name"},
	"functions_secrets":         {"id", "revoked", "deleted_at"},
	"functions_secret_versions": {"id", "revoked", "purged_at"},
	"functions_grants":          {"project_id", "environment", "configuration_id", "service", "actions", "resources", "mode", "limits"},
}

// physicalOnly / policyOnly split ReadColumns by the verifiers each role runs
// (C2): physical = peer, execution cohort, readiness-job, build job;
// policy = execution/readiness assignment, readiness-admit/finish.
var physicalOnly = map[string][]string{
	"functions_jobs":         nil, // whole entry
	"functions_reservations": nil,
}

// policyLease are the POLICY role's columns for capture/secrets (lease
// currency, job/execution identity and actor). Never lease_token_hash,
// claim_reply_sealed or claim_reply_key_id.
var policyLease = map[string][]string{
	"functions_jobs":       {"id", "project_id", "environment", "kind", "function_id", "build_id", "deployment_id", "execution_id", "state", "lease_id", "generation", "attempt_id", "deadline_at", "lease_expires_at"},
	"functions_job_leases": {"id", "job_id", "project_id", "environment", "kind", "state", "generation", "execution_attempt_id", "lease_expires_at"},
	"functions_executions": {"id", "deployment_id", "actor_type", "actor_key_id", "subject_id", "state", "cancel_requested_at"},
}

// physicalLease are the PHYSICAL role's columns for purpose "recover"
// (build/readiness lease currency and expiry, OpenLease). Never
// lease_token_hash, claim_reply_sealed or claim_reply_key_id.
var physicalLease = map[string][]string{
	"functions_jobs":       {"lease_id", "worker_id", "generation"},
	"functions_job_leases": {"id", "job_id", "worker_id", "project_id", "environment", "kind", "state", "generation", "lease_expires_at"},
}
var policyOnly = map[string][]string{
	"functions_objects":  {"signing_key_id", "manifest_sha256", "size_bytes"},
	"functions_versions": {"manifest", "signed_manifest", "manifest_signature", "manifest_key_id"},
}

// AllowedColumns is exactly what one observer role may read in one stage.
func AllowedColumns(stage, role string) map[string][]string {
	out := map[string][]string{}
	if role != "physical" && role != "policy" {
		return out
	}
	for t, cols := range ReadColumns {
		if _, only := physicalOnly[t]; only && role != "physical" {
			continue
		}
		for _, c := range cols {
			skip := false
			if role != "policy" {
				for _, pc := range policyOnly[t] {
					skip = skip || pc == c
				}
			}
			if !skip {
				out[t] = append(out[t], c)
			}
		}
	}
	if role == "policy" {
		for t, c := range policyLease {
			out[t] = append(out[t], c...)
		}
	}
	if role == "physical" {
		for t, c := range physicalLease {
			out[t] = append(out[t], c...)
		}
	}
	if role == "policy" && (stage == "development" || stage == "staging" || stage == "production") {
		for t, c := range StagingConfigurationColumns {
			out[t] = append(out[t], c...)
		}
	}
	return out
}

func readColumns(stage, role string) string {
	var out []string
	for t, cols := range AllowedColumns(stage, role) {
		for _, c := range cols {
			out = append(out, t+"."+c)
		}
	}
	return "{" + strings.Join(out, ",") + "}"
}

// CheckReadOnlyRole refuses any role that could change state (M3): superuser,
// replication or BYPASSRLS; membership in any role; CREATE on the database
// or the public schema; ownership of any public relation; or INSERT, UPDATE,
// DELETE, TRUNCATE (table or column level) or sequence UPDATE/USAGE on ANY
// public relation; SELECT on any column outside ReadColumns; and it
// requires default_transaction_read_only=on (an extra layer only: the session
// could switch it off, which is why the privilege checks are the real proof)
// and a role-level statement_timeout of 1–5 s.
func CheckReadOnlyRole(ctx context.Context, db *sql.DB, stage, role string) error {
	if stage != "development" && stage != "staging" && stage != "production" || role != "physical" && role != "policy" {
		return ErrNotReadOnly
	}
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
 AND NOT EXISTS(SELECT 1 FROM pg_class c JOIN pg_attribute a ON a.attrelid=c.oid AND a.attnum>0 AND NOT a.attisdropped
   WHERE c.relnamespace='public'::regnamespace AND c.relkind IN ('r','p','v','m','f')
   AND has_column_privilege(current_user,c.oid,a.attnum,'SELECT')
   AND NOT ((c.relname||'.'||a.attname) = ANY($1::text[])))
 AND NOT EXISTS(SELECT 1 FROM pg_class c WHERE c.relnamespace='public'::regnamespace AND c.relkind='S'
   AND has_sequence_privilege(current_user,c.oid,'SELECT')),
 current_setting('statement_timeout')
FROM pg_roles r WHERE r.rolname=current_user`, readColumns(stage, role)).Scan(&ok, &timeout)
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

var roleName = regexp.MustCompile(`^[a-z][a-z0-9_]{2,62}$`)

// RoleScript generates the observer role's complete setup and rollback FROM
// ReadColumns, so the SQL and CheckReadOnlyRole cannot drift (G1).
// It MUST run as postgres over local peer authentication (a non-superuser
// schema owner cannot REVOKE on postgres-owned extension views in public, nor
// ALTER ROLE ... SET). The psql wrapper (PSQLScript) runs it as ONE
// transaction with ON_ERROR_STOP, so no partial grant can remain.
// The role gets CONNECT on its own stage database and USAGE on schema public
// only; the live databases grant no CONNECT to PUBLIC, so it cannot connect to
// the other stage's database. The password is set only as a SCRAM-SHA-256
// verifier computed outside the database (PSQLScript, SCRAMVerifier).
func RoleScript(role, database, stage, observerRole string) (setup, rollback []string, err error) {
	if stage != "development" && stage != "staging" && stage != "production" || observerRole != "physical" && observerRole != "policy" {
		return nil, nil, errors.New("stage")
	}
	if !roleName.MatchString(role) || !roleName.MatchString(database) {
		return nil, nil, errors.New("name")
	}
	setup = []string{
		`CREATE ROLE ` + role + ` LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION NOBYPASSRLS`,
		`GRANT CONNECT ON DATABASE ` + database + ` TO ` + role,
		`GRANT USAGE ON SCHEMA public TO ` + role,
		`REVOKE ALL ON ALL TABLES IN SCHEMA public FROM ` + role,
		`REVOKE ALL ON ALL SEQUENCES IN SCHEMA public FROM ` + role,
		`REVOKE CREATE ON SCHEMA public FROM ` + role,
	}
	allowed := AllowedColumns(stage, observerRole)
	tables := make([]string, 0, len(allowed))
	for t := range allowed {
		tables = append(tables, t)
	}
	sort.Strings(tables)
	for _, t := range tables {
		setup = append(setup, `GRANT SELECT(`+strings.Join(allowed[t], ",")+`) ON public.`+t+` TO `+role)
	}
	setup = append(setup, `ALTER ROLE `+role+` SET statement_timeout='5s'`, `ALTER ROLE `+role+` SET default_transaction_read_only=on`)
	rollback = []string{
		`REVOKE ALL ON ALL TABLES IN SCHEMA public FROM ` + role,
		`REVOKE ALL ON ALL SEQUENCES IN SCHEMA public FROM ` + role,
		`REVOKE USAGE ON SCHEMA public FROM ` + role,
		`REVOKE CONNECT ON DATABASE ` + database + ` FROM ` + role,
		`DROP ROLE ` + role,
	}
	return setup, rollback, nil
}

// PSQLScript wraps statements as ONE ON_ERROR_STOP transaction for
//
//	sudo -u postgres psql -d DATABASE -f - < SCRIPT
//
// (stdin, never argv). verifier, when set, is a SCRAM-SHA-256 verifier from
// SCRAMVerifier; the plaintext password never appears in the script, on any
// command line, or in the server log (G2).
func PSQLScript(stmts []string, role, verifier string) (string, error) {
	if verifier != "" && !scramFormat(verifier) {
		return "", errors.New("verifier")
	}
	var b strings.Builder
	b.WriteString("\\set ON_ERROR_STOP on\nBEGIN;\n")
	for _, s := range stmts {
		b.WriteString(s + ";\n")
		if verifier != "" && strings.HasPrefix(s, "CREATE ROLE ") {
			b.WriteString("ALTER ROLE " + role + " PASSWORD '" + verifier + "';\n")
		}
	}
	b.WriteString("COMMIT;\n")
	return b.String(), nil
}
