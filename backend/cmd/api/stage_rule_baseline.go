package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	dbmigrations "superso.io/core/internal/modules/database/migrations"
)

var stagePreflightTables = [...]string{"schema_migrations", "db_rules", "db_collections", "management_operations", "db_index_jobs", "db_indexes", "projects", "notification_queue", "notification_schedules", "live_sessions", "db_document_realtime_outbox"}

type stagePreflightFailureDiagnostic struct {
	Version  string `json:"version"`
	Step     string `json:"step"`
	Relation string `json:"relation"`
	SQLState string `json:"sqlstate"`
	Cause    string `json:"cause"`
	Query    string `json:"query"`
}
type stagePreflightStepError struct {
	message    string
	diagnostic stagePreflightFailureDiagnostic
}

func (e *stagePreflightStepError) Error() string { return e.message }

func safePreflightDiagnostic(value stagePreflightFailureDiagnostic) stagePreflightFailureDiagnostic {
	out := stagePreflightFailureDiagnostic{Version: "fixed_diagnostic_v2", Step: "unknown", Relation: "none", SQLState: "OTHER", Cause: "unavailable", Query: "none"}
	switch value.Step {
	case "connection", "connection_lease", "creation_schema", "preprobe", "snapshot_begin", "statement_limit", "lock_limit", "trusted_path", "lock_savepoint", "relation_lock", "lock_rollback", "lock_release", "table_metadata", "relation_safety", "oid_recheck", "ledger_read", "ledger_scan", "rule_objects", "baseline_inspection", "aggregate", "snapshot_commit":
		out.Step = value.Step
	}
	for _, name := range stagePreflightTables {
		if value.Relation == name {
			out.Relation = name
			break
		}
	}
	switch value.SQLState {
	case "42501", "55P03", "57014", "42P01", "42809", "42703", "42883", "3F000", "3D000", "28P01", "28000", "08000", "08001", "08003", "08004", "08006", "08007", "08P01", "UNAVAILABLE":
		out.SQLState = value.SQLState
	}
	switch value.Cause {
	case "deadline", "cancelled", "no_rows", "sqlstate", "other", "unavailable":
		out.Cause = value.Cause
	}
	// Reuse the canonical fixed query inventory; never serialize SQL or a
	// caller-supplied label as an operation identifier.
	for _, query := range stagePreflightQueries("public") {
		if value.Query == query.name {
			out.Query = query.name
			break
		}
	}
	return out
}

// Retain no raw cause, message, SQL, object identifiers or diagnostic fields.
func preflightStepFailure(message, step, relation string, cause error) error {
	if previous, ok := cause.(*stagePreflightStepError); ok {
		return previous
	}
	state := "UNAVAILABLE"
	kind := "unavailable"
	if cause != nil {
		kind = "other"
	}
	switch {
	case errors.Is(cause, context.DeadlineExceeded):
		kind = "deadline"
	case errors.Is(cause, context.Canceled):
		kind = "cancelled"
	case errors.Is(cause, sql.ErrNoRows):
		kind = "no_rows"
	}
	var protocol interface{ SQLState() string }
	if errors.As(cause, &protocol) {
		state = protocol.SQLState()
		if kind == "other" {
			kind = "sqlstate"
		}
	}
	diagnostic := safePreflightDiagnostic(stagePreflightFailureDiagnostic{Step: step, Relation: relation, SQLState: state, Cause: kind})
	return &stagePreflightStepError{message: message, diagnostic: diagnostic}
}

func preflightAggregateFailure(query, relation string, cause error) error {
	err := preflightStepFailure("stage preflight aggregate inventory failed", "aggregate", relation, cause)
	var failure *stagePreflightStepError
	if !errors.As(err, &failure) || failure == nil || failure.diagnostic.Step != "aggregate" {
		return err
	}
	diagnostic := failure.diagnostic
	diagnostic.Query = query
	return &stagePreflightStepError{message: failure.message, diagnostic: safePreflightDiagnostic(diagnostic)}
}

type stageRelationSafetyDiagnostic struct {
	Safe    bool     `json:"safe"`
	Reasons []string `json:"reasons"`
}

func relationSafetyDiagnostic(legacySafe, storageSafe, preobserved, locked, oidMatch bool, features []bool) stageRelationSafetyDiagnostic {
	out := stageRelationSafetyDiagnostic{Safe: legacySafe && storageSafe && preobserved && locked && oidMatch, Reasons: []string{}}
	for _, gate := range []struct {
		name string
		ok   bool
	}{{"preprobe_unsupported", preobserved}, {"lock_not_acquired", locked}, {"oid_mismatch", oidMatch}, {"storage_unsupported", storageSafe}} {
		if !gate.ok {
			out.Reasons = append(out.Reasons, gate.name)
		}
	}
	for i, feature := range preflightSafetyFeatures {
		if i < len(features) && !features[i] {
			out.Reasons = append(out.Reasons, feature.name)
		}
	}
	if !legacySafe && len(out.Reasons) == 0 {
		out.Reasons = append(out.Reasons, "guard_unsupported")
	}
	return out
}

func preflightQualified(schema, name string) string {
	quote := func(value string) string { return `"` + strings.ReplaceAll(value, `"`, `""`) + `"` }
	return quote(schema) + "." + quote(name)
}

func revalidatePreflightOID(ctx context.Context, tx *sql.Tx, schema, name string, expected int64) error {
	var oid int64
	if err := tx.QueryRowContext(ctx, `SELECT pg_catalog.to_regclass($1)::pg_catalog.oid::pg_catalog.int8`, preflightQualified(schema, name)).Scan(&oid); err != nil {
		return err
	}
	if oid != expected || oid <= 0 {
		return sql.ErrNoRows
	}
	return nil
}

// Preprobe is metadata only, before RR begins; it never supplies report/count
// facts. It skips known views/nonordinary objects so LOCK does not deliberately
// recurse through them. Known unsupported storage is also skipped before LOCK.
// Concurrent replacement after this probe is not atomically excluded.
func preprobePreflightRelations(ctx context.Context, conn *sql.Conn, schema string) (map[string]int64, error) {
	ordinary := map[string]int64{}
	// Every expected name has one row, including absent relations. Both names
	// and qualified identifiers are bound text, never interpolated SQL. This
	// query runs before trusted search_path, so resolution is catalog-qualified.
	values := make([]string, 0, len(stagePreflightTables))
	args := make([]any, 0, 2*len(stagePreflightTables))
	for i, name := range stagePreflightTables {
		values = append(values, fmt.Sprintf("($%d::pg_catalog.text,$%d::pg_catalog.text)", 2*i+1, 2*i+2))
		args = append(args, name, preflightQualified(schema, name))
	}
	rows, err := conn.QueryContext(ctx, `/* preflight_relation_preprobe_batch */
WITH requested(name,qualified) AS (VALUES `+strings.Join(values, ",")+`)
SELECT requested.name,COALESCE(c.relkind::pg_catalog.text,''),COALESCE(c.oid::pg_catalog.int8,0),COALESCE(c.relpersistence::pg_catalog.text,''),COALESCE(a.amname,''),COALESCE(p.pronamespace OPERATOR(pg_catalog.=) 'pg_catalog'::pg_catalog.regnamespace,false),COALESCE(p.proname,'')
FROM requested LEFT JOIN pg_catalog.pg_class c ON c.oid OPERATOR(pg_catalog.=) pg_catalog.to_regclass(requested.qualified)
LEFT JOIN pg_catalog.pg_am a ON a.oid OPERATOR(pg_catalog.=) c.relam
LEFT JOIN pg_catalog.pg_proc p ON p.oid OPERATOR(pg_catalog.=) a.amhandler`, args...)
	if err != nil {
		return nil, preflightStepFailure("stage preflight schema inventory failed", "preprobe", "none", err)
	}
	defer rows.Close()
	expected := make(map[string]bool, len(stagePreflightTables))
	for _, name := range stagePreflightTables {
		expected[name] = true
	}
	seen := make(map[string]bool, len(stagePreflightTables))
	for rows.Next() {
		var name, kind, persistence, method, handler string
		var oid int64
		var builtin bool
		if err := rows.Scan(&name, &kind, &oid, &persistence, &method, &builtin, &handler); err != nil {
			return nil, preflightStepFailure("stage preflight schema inventory failed", "preprobe", "none", err)
		}
		if !expected[name] || seen[name] {
			return nil, preflightStepFailure("stage preflight schema inventory failed", "preprobe", "none", sql.ErrNoRows)
		}
		seen[name] = true
		if kind == "r" && oid > 0 && preflightTableStorageSafe(persistence, method, builtin, handler) {
			ordinary[name] = oid
		}
	}
	if err := rows.Err(); err != nil {
		return nil, preflightStepFailure("stage preflight schema inventory failed", "preprobe", "none", err)
	}
	if len(seen) != len(expected) {
		return nil, preflightStepFailure("stage preflight schema inventory failed", "preprobe", "none", sql.ErrNoRows)
	}
	return ordinary, nil
}

func lockPreflightRelations(ctx context.Context, tx *sql.Tx, schema string, ordinary map[string]int64) (map[string]bool, error) {
	locked := map[string]bool{}
	for _, name := range stagePreflightTables {
		if ordinary[name] <= 0 {
			continue
		}
		// One simple-query Exec per relation on success. On failure PostgreSQL
		// stops the batch at the failed statement; recover only the two known
		// object-change states using this relation's still-active savepoint.
		_, err := tx.ExecContext(ctx, `SAVEPOINT preflight_relation_lock; LOCK TABLE ONLY `+preflightQualified(schema, name)+` IN ACCESS SHARE MODE; RELEASE SAVEPOINT preflight_relation_lock`)
		if err == nil {
			locked[name] = true
			continue
		}
		if _, rollbackErr := tx.ExecContext(ctx, `ROLLBACK TO SAVEPOINT preflight_relation_lock`); rollbackErr != nil {
			return nil, preflightStepFailure("stage preflight schema inventory failed", "lock_rollback", name, rollbackErr)
		}
		var state interface{ SQLState() string }
		if !errors.As(err, &state) || (state.SQLState() != "42P01" && state.SQLState() != "42809") {
			return nil, preflightStepFailure("stage preflight schema inventory failed", "relation_lock", name, err)
		}
		if _, err = tx.ExecContext(ctx, `RELEASE SAVEPOINT preflight_relation_lock`); err != nil {
			return nil, preflightStepFailure("stage preflight schema inventory failed", "lock_release", name, err)
		}
	}
	return locked, nil
}

// This is an exact known-canonical rule baseline, not historical database_005
// identification, ledger adoption, full database equivalence, or migration GO.
type stageRuleBaseline struct {
	ConstraintCatalogMajor int                             `json:"constraint_catalog_major,omitempty"`
	ConstraintDifferences  *stageRuleConstraintDifferences `json:"constraint_differences,omitempty"`
	Version                string                          `json:"version"`
	SourceHash             string                          `json:"source_sha256"`
	Status                 string                          `json:"status"`
	Components             map[string]string               `json:"components"`
	Nonpositive            stagePreflightCount             `json:"nonpositive_versions"`
}

func ruleBaselineSourceHash() string {
	h := sha256.New()
	for _, m := range dbmigrations.All {
		if m.Name == "database_001" || m.Name == "database_002" || m.Name == "database_003" || m.Name == "database_004" {
			h.Write([]byte(m.Name + "\x00" + m.SQL + "\n"))
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Only catalogs are queried before this guard. Never inspect a function body or
// execute a default. Unexpected relation features suppress ALL affected counts.
const preflightRelationSafetySQL = `/* preflight_relation_safety */
SELECT c.relkind='r' AND n.nspname=$2
 AND NOT c.relrowsecurity AND NOT c.relforcerowsecurity AND NOT c.relispartition
 AND c.reloptions IS NULL
 AND NOT EXISTS(SELECT 1 FROM pg_catalog.pg_inherits x WHERE x.inhrelid=c.oid OR x.inhparent=c.oid)
 AND NOT EXISTS(SELECT 1 FROM pg_catalog.pg_policy x WHERE x.polrelid=c.oid)
 AND NOT EXISTS(SELECT 1 FROM pg_catalog.pg_rewrite x WHERE x.ev_class=c.oid)
 AND NOT EXISTS(SELECT 1 FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_type t ON t.oid=a.atttypid
   WHERE a.attrelid=c.oid AND a.attnum>0 AND NOT a.attisdropped AND t.typnamespace<>'pg_catalog'::pg_catalog.regnamespace` + preflightProjectColumnAllowance + `)
 AND NOT EXISTS(SELECT 1 FROM pg_catalog.pg_attribute a WHERE a.attrelid=c.oid AND a.attnum>0 AND NOT a.attisdropped AND a.attgenerated NOT IN ('','s'))
 AND NOT EXISTS(SELECT 1 FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_collation co ON co.oid=a.attcollation
   WHERE a.attrelid=c.oid AND a.attnum>0 AND NOT a.attisdropped AND co.collnamespace<>'pg_catalog'::pg_catalog.regnamespace)
 AND NOT EXISTS(SELECT 1 FROM pg_catalog.pg_trigger t
   LEFT JOIN pg_catalog.pg_proc f ON f.oid=t.tgfoid
   LEFT JOIN pg_catalog.pg_constraint k ON k.oid=t.tgconstraint
   WHERE t.tgrelid=c.oid AND NOT COALESCE((t.tgisinternal AND t.tgenabled='O' AND k.contype='f'
     AND f.pronamespace='pg_catalog'::pg_catalog.regnamespace AND f.proname IN
     ('RI_FKey_check_ins','RI_FKey_check_upd','RI_FKey_cascade_del','RI_FKey_cascade_upd','RI_FKey_noaction_del','RI_FKey_noaction_upd','RI_FKey_restrict_del','RI_FKey_restrict_upd','RI_FKey_setnull_del','RI_FKey_setnull_upd','RI_FKey_setdefault_del','RI_FKey_setdefault_upd')),false))
 AND NOT EXISTS(SELECT 1 FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class ix ON ix.oid=i.indexrelid
   JOIN pg_catalog.pg_am am ON am.oid=ix.relam JOIN pg_catalog.pg_proc f ON f.oid=am.amhandler
   WHERE i.indrelid=c.oid AND f.pronamespace<>'pg_catalog'::pg_catalog.regnamespace)
 AND NOT EXISTS(SELECT 1 FROM pg_catalog.pg_index i JOIN pg_catalog.pg_depend d ON d.classid='pg_catalog.pg_class'::pg_catalog.regclass AND d.objid=i.indexrelid
   LEFT JOIN pg_catalog.pg_proc f ON d.refclassid='pg_catalog.pg_proc'::pg_catalog.regclass AND f.oid=d.refobjid
   LEFT JOIN pg_catalog.pg_type ty ON d.refclassid='pg_catalog.pg_type'::pg_catalog.regclass AND ty.oid=d.refobjid
   LEFT JOIN pg_catalog.pg_operator op ON d.refclassid='pg_catalog.pg_operator'::pg_catalog.regclass AND op.oid=d.refobjid
   LEFT JOIN pg_catalog.pg_opclass oc ON d.refclassid='pg_catalog.pg_opclass'::pg_catalog.regclass AND oc.oid=d.refobjid
   LEFT JOIN pg_catalog.pg_collation co ON d.refclassid='pg_catalog.pg_collation'::pg_catalog.regclass AND co.oid=d.refobjid
   WHERE i.indrelid=c.oid AND (f.pronamespace<>'pg_catalog'::pg_catalog.regnamespace OR (ty.typnamespace<>'pg_catalog'::pg_catalog.regnamespace` + preflightProjectIndexTypeAllowance + `)
     OR op.oprnamespace<>'pg_catalog'::pg_catalog.regnamespace OR oc.opcnamespace<>'pg_catalog'::pg_catalog.regnamespace OR co.collnamespace<>'pg_catalog'::pg_catalog.regnamespace))
,c.relpersistence::pg_catalog.text,COALESCE(table_am.amname,''),COALESCE(table_handler.pronamespace='pg_catalog'::pg_catalog.regnamespace,false),COALESCE(table_handler.proname,'')
/* fixed_safety_diagnostic_projection */
FROM pg_catalog.pg_class c JOIN pg_catalog.pg_namespace n ON n.oid=c.relnamespace
LEFT JOIN pg_catalog.pg_am table_am ON table_am.oid=c.relam
LEFT JOIN pg_catalog.pg_proc table_handler ON table_handler.oid=table_am.amhandler
WHERE c.oid=pg_catalog.to_regclass($1)`

var preflightSafetyFeatures = [...]struct{ name, sql string }{
	{name: "relation_identity_unsupported", sql: `c.relkind='r' AND n.nspname=$2`},
	{name: "relation_flags_unsupported", sql: `NOT c.relrowsecurity AND NOT c.relforcerowsecurity AND NOT c.relispartition`},
	{name: "relation_options_unsupported", sql: `c.reloptions IS NULL`},
	{name: "inheritance_present", sql: `NOT EXISTS(SELECT 1 FROM pg_catalog.pg_inherits x WHERE x.inhrelid=c.oid OR x.inhparent=c.oid)`},
	{name: "policies_present", sql: `NOT EXISTS(SELECT 1 FROM pg_catalog.pg_policy x WHERE x.polrelid=c.oid)`},
	{name: "rewrite_present", sql: `NOT EXISTS(SELECT 1 FROM pg_catalog.pg_rewrite x WHERE x.ev_class=c.oid)`},
	{name: "column_type_nonbuiltin", sql: `NOT EXISTS(SELECT 1 FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_type t ON t.oid=a.atttypid
   WHERE a.attrelid=c.oid AND a.attnum>0 AND NOT a.attisdropped AND t.typnamespace<>'pg_catalog'::pg_catalog.regnamespace` + preflightProjectColumnAllowance + `)`},
	{name: "generated_unsupported", sql: `NOT EXISTS(SELECT 1 FROM pg_catalog.pg_attribute a WHERE a.attrelid=c.oid AND a.attnum>0 AND NOT a.attisdropped AND a.attgenerated NOT IN ('','s'))`},
	{name: "collation_nonbuiltin", sql: `NOT EXISTS(SELECT 1 FROM pg_catalog.pg_attribute a JOIN pg_catalog.pg_collation co ON co.oid=a.attcollation
   WHERE a.attrelid=c.oid AND a.attnum>0 AND NOT a.attisdropped AND co.collnamespace<>'pg_catalog'::pg_catalog.regnamespace)`},
	{name: "trigger_unsupported", sql: `NOT EXISTS(SELECT 1 FROM pg_catalog.pg_trigger t
   LEFT JOIN pg_catalog.pg_proc f ON f.oid=t.tgfoid
   LEFT JOIN pg_catalog.pg_constraint k ON k.oid=t.tgconstraint
   WHERE t.tgrelid=c.oid AND NOT COALESCE((t.tgisinternal AND t.tgenabled='O' AND k.contype='f'
     AND f.pronamespace='pg_catalog'::pg_catalog.regnamespace AND f.proname IN
     ('RI_FKey_check_ins','RI_FKey_check_upd','RI_FKey_cascade_del','RI_FKey_cascade_upd','RI_FKey_noaction_del','RI_FKey_noaction_upd','RI_FKey_restrict_del','RI_FKey_restrict_upd','RI_FKey_setnull_del','RI_FKey_setnull_upd','RI_FKey_setdefault_del','RI_FKey_setdefault_upd')),false))`},
	{name: "index_handler_nonbuiltin", sql: `NOT EXISTS(SELECT 1 FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class ix ON ix.oid=i.indexrelid
   JOIN pg_catalog.pg_am am ON am.oid=ix.relam JOIN pg_catalog.pg_proc f ON f.oid=am.amhandler
   WHERE i.indrelid=c.oid AND f.pronamespace<>'pg_catalog'::pg_catalog.regnamespace)`},
	{name: "index_dependency_nonbuiltin", sql: `NOT EXISTS(SELECT 1 FROM pg_catalog.pg_index i JOIN pg_catalog.pg_depend d ON d.classid='pg_catalog.pg_class'::pg_catalog.regclass AND d.objid=i.indexrelid
   LEFT JOIN pg_catalog.pg_proc f ON d.refclassid='pg_catalog.pg_proc'::pg_catalog.regclass AND f.oid=d.refobjid
   LEFT JOIN pg_catalog.pg_type ty ON d.refclassid='pg_catalog.pg_type'::pg_catalog.regclass AND ty.oid=d.refobjid
   LEFT JOIN pg_catalog.pg_operator op ON d.refclassid='pg_catalog.pg_operator'::pg_catalog.regclass AND op.oid=d.refobjid
   LEFT JOIN pg_catalog.pg_opclass oc ON d.refclassid='pg_catalog.pg_opclass'::pg_catalog.regclass AND oc.oid=d.refobjid
   LEFT JOIN pg_catalog.pg_collation co ON d.refclassid='pg_catalog.pg_collation'::pg_catalog.regclass AND co.oid=d.refobjid
   WHERE i.indrelid=c.oid AND (f.pronamespace<>'pg_catalog'::pg_catalog.regnamespace OR (ty.typnamespace<>'pg_catalog'::pg_catalog.regnamespace` + preflightProjectIndexTypeAllowance + `)
     OR op.oprnamespace<>'pg_catalog'::pg_catalog.regnamespace OR oc.opcnamespace<>'pg_catalog'::pg_catalog.regnamespace OR co.collnamespace<>'pg_catalog'::pg_catalog.regnamespace))`},
}

func preflightRelationInspectionSQL() string {
	projection := ""
	for _, feature := range preflightSafetyFeatures {
		projection += ",COALESCE((" + feature.sql + "),false)"
	}
	return strings.Replace(preflightRelationSafetySQL, "/* fixed_safety_diagnostic_projection */", projection, 1)
}

func preflightTableStorageSafe(persistence, method string, builtin bool, handler string) bool {
	return persistence == "p" && method == "heap" && builtin && handler == "heap_tableam_handler"
}

func readPreflightRelationSafety(ctx context.Context, tx *sql.Tx, name, schema string) (bool, bool, []bool, error) {
	var safe bool
	var persistence, method, handler string
	var builtin bool
	features := make([]bool, len(preflightSafetyFeatures))
	destinations := []any{&safe, &persistence, &method, &builtin, &handler}
	for i := range features {
		destinations = append(destinations, &features[i])
	}
	var projectOID int64
	var enumOIDs [4]int64
	if name == "projects" {
		var err error
		projectOID, enumOIDs, err = readPreflightProjectEnums(ctx, tx, schema)
		if err != nil {
			return false, false, features, err
		}
	}
	err := tx.QueryRowContext(ctx, preflightRelationInspectionSQL(), preflightQualified(schema, name), schema, enumOIDs[0], enumOIDs[1], enumOIDs[2], enumOIDs[3], projectOID).Scan(destinations...)
	if err == sql.ErrNoRows {
		return false, false, features, nil
	}
	return safe, preflightTableStorageSafe(persistence, method, builtin, handler), features, err
}

type ruleBaselineColumn struct {
	Name, Type, Default, Identity, Generated, Collation string
	Position, Typmod                                    int
	NotNull                                             bool
}

func canonicalRuleColumns() []ruleBaselineColumn {
	return []ruleBaselineColumn{
		{Name: "id", Type: "uuid", Default: "gen_random_uuid()", Position: 1, Typmod: -1, NotNull: true},
		{Name: "project_id", Type: "uuid", Position: 2, Typmod: -1, NotNull: true},
		{Name: "collection", Type: "text", Collation: "default", Position: 3, Typmod: -1},
		{Name: "rules", Type: "jsonb", Default: `'{"read": false, "write": false}'::jsonb`, Position: 4, Typmod: -1, NotNull: true},
		{Name: "version", Type: "int4", Default: "1", Position: 5, Typmod: -1, NotNull: true},
		{Name: "is_deployed", Type: "bool", Default: "false", Position: 6, Typmod: -1, NotNull: true},
		{Name: "deployed_at", Type: "timestamptz", Position: 7, Typmod: -1},
		{Name: "deployed_by", Type: "text", Collation: "default", Position: 8, Typmod: -1},
		{Name: "created_at", Type: "timestamptz", Default: "now()", Position: 9, Typmod: -1, NotNull: true},
		{Name: "updated_at", Type: "timestamptz", Default: "now()", Position: 10, Typmod: -1, NotNull: true},
	}
}

func canonicalRuleDefault(name, value string) bool {
	if name == "id" {
		return value == "gen_random_uuid()" || value == "pg_catalog.gen_random_uuid()"
	}
	if name == "created_at" || name == "updated_at" {
		return value == "now()" || value == "pg_catalog.now()"
	}
	if name == "rules" {
		if !strings.HasPrefix(value, "'") || !strings.HasSuffix(value, "'::jsonb") {
			return false
		}
		var decoded map[string]json.RawMessage
		if json.Unmarshal([]byte(value[1:len(value)-len("'::jsonb")]), &decoded) != nil {
			return false
		}
		return len(decoded) == 2 && string(decoded["read"]) == "false" && string(decoded["write"]) == "false"
	}
	for _, expected := range canonicalRuleColumns() {
		if expected.Name == name {
			return value == expected.Default
		}
	}
	return false
}

func ruleColumnsMatch(columns []ruleBaselineColumn) bool {
	expected := canonicalRuleColumns()
	if len(columns) != len(expected) {
		return false
	}
	for i, actual := range columns {
		want := expected[i]
		if !canonicalRuleDefault(want.Name, actual.Default) {
			return false
		}
		actual.Default = want.Default
		if actual != want {
			return false
		}
	}
	return true
}

type ruleBaselineConstraint struct {
	Name, Kind, Keys, Reference, ReferenceKeys, Delete, Update, Match string
	Validated, Deferrable, Deferred                                   bool
}

func canonicalRuleConstraints() []ruleBaselineConstraint {
	return []ruleBaselineConstraint{
		{Name: "db_rules_pkey", Kind: "p", Keys: "id", Validated: true},
		{Name: "db_rules_project_collection_unique", Kind: "u", Keys: "project_id,collection", Validated: true},
		{Name: "db_rules_project_id_fkey", Kind: "f", Keys: "project_id", Reference: "projects", ReferenceKeys: "id", Delete: "c", Update: "a", Match: "s", Validated: true},
	}
}
func ruleConstraintsMatch(actual []ruleBaselineConstraint) bool {
	want := canonicalRuleConstraints()
	if len(actual) != len(want) {
		return false
	}
	sort.Slice(actual, func(i, j int) bool { return actual[i].Name < actual[j].Name })
	for i := range want {
		if actual[i] != want[i] {
			return false
		}
	}
	return true
}

// Feature/major gating is explicit: newer, partial or unexpected catalog shapes
// remain unsupported until separately qualified. Never reference v18-only
// fields in SQL parsed by a legacy engine.
func ruleConstraintCatalogSupported(major, features int) bool {
	return (major >= 15 && major <= 17 && features == 0) || (major == 18 && features == 2)
}

type ruleBaselineCatalogConstraint struct {
	ruleBaselineConstraint
	Enforced, Period, Local, NoInherit                                        bool
	Inherited, KeyCount                                                       int
	ParentFree, DomainFree, Ordinary, KeyShape, AttributesSafe, AuxiliarySafe bool
}

const ruleConstraintCoreSelectSQL = `SELECT c.conname,c.contype::pg_catalog.text,COALESCE((SELECT string_agg(a.attname,',' ORDER BY k.n) FROM unnest(c.conkey) WITH ORDINALITY k(num,n) JOIN pg_catalog.pg_attribute a ON a.attrelid=c.conrelid AND a.attnum=k.num),''),CASE WHEN c.confrelid=pg_catalog.to_regclass($2) THEN 'projects' WHEN c.confrelid=0 THEN '' ELSE 'other_relation' END,COALESCE((SELECT string_agg(a.attname,',' ORDER BY k.n) FROM unnest(c.confkey) WITH ORDINALITY k(num,n) JOIN pg_catalog.pg_attribute a ON a.attrelid=c.confrelid AND a.attnum=k.num),''),CASE WHEN c.contype='f' THEN c.confdeltype::pg_catalog.text ELSE '' END,CASE WHEN c.contype='f' THEN c.confupdtype::pg_catalog.text ELSE '' END,CASE WHEN c.contype='f' THEN c.confmatchtype::pg_catalog.text ELSE '' END,c.convalidated,c.condeferrable,c.condeferred`
const ruleConstraintFromSQL = ` FROM pg_catalog.pg_constraint c LEFT JOIN pg_catalog.pg_class ref ON ref.oid=c.confrelid WHERE c.conrelid=pg_catalog.to_regclass($1) ORDER BY c.conname`
const ruleConstraintMetadataSQL = `c.conislocal,c.connoinherit,c.coninhcount,COALESCE(pg_catalog.cardinality(c.conkey),0),
 c.conparentid=0,c.contypid=0,
 EXISTS(SELECT 1 FROM pg_catalog.pg_class own WHERE own.oid=c.conrelid AND own.relnamespace=c.connamespace AND own.relkind='r' AND NOT own.relispartition),
 COALESCE(pg_catalog.array_ndims(c.conkey)=1 AND pg_catalog.array_lower(c.conkey,1)=1,false),
 NOT EXISTS(SELECT 1 FROM pg_catalog.unnest(c.conkey) k(num) LEFT JOIN pg_catalog.pg_attribute a ON a.attrelid=c.conrelid AND a.attnum=k.num
  WHERE a.attnum IS NULL OR a.attnum<=0 OR a.attisdropped OR NOT a.attislocal OR a.attinhcount<>0 OR (c.contype='n' AND NOT a.attnotnull)),
 COALESCE(c.conbin IS NULL AND c.conexclop IS NULL AND c.confdelsetcols IS NULL AND
 CASE WHEN c.contype='f' THEN c.conindid>0 AND pg_catalog.array_ndims(c.confkey)=1 AND pg_catalog.array_lower(c.confkey,1)=1 AND pg_catalog.cardinality(c.confkey)=1
  AND c.conpfeqop=ARRAY['pg_catalog.=(pg_catalog.uuid,pg_catalog.uuid)'::pg_catalog.regoperator]::pg_catalog.oid[]
  AND c.conppeqop=ARRAY['pg_catalog.=(pg_catalog.uuid,pg_catalog.uuid)'::pg_catalog.regoperator]::pg_catalog.oid[]
  AND c.conffeqop=ARRAY['pg_catalog.=(pg_catalog.uuid,pg_catalog.uuid)'::pg_catalog.regoperator]::pg_catalog.oid[]
  AND NOT EXISTS(SELECT 1 FROM pg_catalog.unnest(c.confkey) k(num) LEFT JOIN pg_catalog.pg_attribute a ON a.attrelid=c.confrelid AND a.attnum=k.num
   WHERE a.attnum IS NULL OR a.attnum<=0 OR a.attisdropped OR NOT a.attislocal OR a.attinhcount<>0)
 ELSE c.confrelid=0 AND c.confkey IS NULL AND c.conpfeqop IS NULL AND c.conppeqop IS NULL AND c.conffeqop IS NULL
  AND c.confdeltype=' ' AND c.confupdtype=' ' AND c.confmatchtype=' '
  AND ((c.contype='n' AND c.conindid=0) OR (c.contype IN ('p','u') AND c.conindid>0)) END,false)`

func ruleConstraintCatalogSQL(major int) string {
	flags := "true,false"
	if major == 18 {
		flags = "c.conenforced,c.conperiod"
	} else if major < 15 || major > 17 {
		return ""
	}
	return ruleConstraintCoreSelectSQL + "," + flags + "," + ruleConstraintMetadataSQL + ruleConstraintFromSQL
}

func qualifyRuleConstraintCatalog(major int, actual []ruleBaselineCatalogConstraint) (bool, stageRuleConstraintDifferences) {
	core := []ruleBaselineConstraint{}
	issues := map[string][]string{}
	seenNotNull := map[string]bool{}
	notNullCounts := map[string]int{}
	for _, row := range actual {
		if row.Kind == "n" {
			notNullCounts[row.Keys]++
		}
	}
	knownNotNull := map[string]bool{}
	for _, col := range canonicalRuleColumns() {
		if col.NotNull {
			knownNotNull[col.Name] = true
		}
	}
	labels := map[string]string{"db_rules_pkey": "primary_key", "db_rules_project_collection_unique": "project_collection_unique", "db_rules_project_id_fkey": "project_foreign_key"}
	for _, row := range actual {
		label := labels[row.Name]
		if major == 18 && row.Kind == "n" && knownNotNull[row.Keys] {
			label = "not_null_" + row.Keys
		}
		wantKeyCount := 1
		if row.Kind == "u" {
			wantKeyCount = 2
		}
		errors := []string{}
		for _, field := range []struct {
			name string
			ok   bool
		}{
			{"enforced", row.Enforced}, {"period", !row.Period},
			{"locality", row.Local && row.Inherited == 0 && row.ParentFree && row.DomainFree},
			{"ordinary_relation", row.Ordinary}, {"inheritability", row.NoInherit == (row.Kind != "n")},
			{"key_shape", row.KeyShape && row.AttributesSafe && row.KeyCount == wantKeyCount},
			{"auxiliary", row.AuxiliarySafe},
		} {
			if !field.ok {
				errors = append(errors, field.name)
			}
		}
		if major == 18 && row.Kind == "n" && knownNotNull[row.Keys] {
			want := ruleBaselineConstraint{Name: row.Name, Kind: "n", Keys: row.Keys, Validated: true}
			if row.ruleBaselineConstraint != want {
				errors = append(errors, "definition")
			}
			if notNullCounts[row.Keys] > 1 {
				errors = append(errors, "duplicate")
			}
			if len(errors) == 0 {
				seenNotNull[row.Keys] = true
				continue
			}
		}
		core = append(core, row.ruleBaselineConstraint)
		if label != "" && len(errors) > 0 {
			issues[label] = append(issues[label], errors...)
		}
	}
	differences := ruleConstraintDifferences(core)
	if len(issues) > 0 {
		differences.Semantics = map[string][]string{}
		for label, fields := range issues {
			sort.Strings(fields)
			for i, field := range fields {
				if i == 0 || fields[i-1] != field {
					differences.Semantics[label] = append(differences.Semantics[label], field)
				}
			}
		}
	}
	if major == 18 {
		for _, col := range canonicalRuleColumns() {
			if col.NotNull && !seenNotNull[col.Name] {
				differences.NotNullMissing = append(differences.NotNullMissing, "not_null_"+col.Name)
			}
		}
	}
	return ruleConstraintsMatch(core) && len(issues) == 0 && len(differences.NotNullMissing) == 0 && major >= 15 && major <= 18, differences
}

// Closed metadata projection only. It cannot participate in baseline matching;
// names and observed definitions are never included in its output.
type stageRuleConstraintDifferences struct {
	NotNullMissing      []string            `json:"not_null_missing,omitempty"`
	Semantics           map[string][]string `json:"semantics,omitempty"`
	Missing             []string            `json:"missing"`
	Mismatches          map[string][]string `json:"mismatches"`
	ExtraKinds          map[string]int      `json:"extra_kinds"`
	ExtraKindsTruncated bool                `json:"extra_kinds_truncated"`
}

func ruleConstraintDifferences(actual []ruleBaselineConstraint) stageRuleConstraintDifferences {
	out := stageRuleConstraintDifferences{Missing: []string{}, Mismatches: map[string][]string{}, ExtraKinds: map[string]int{}}
	// Sort a copy for stable duplicate handling without changing fetched rows.
	actual = append([]ruleBaselineConstraint(nil), actual...)
	sort.Slice(actual, func(i, j int) bool {
		a, b := actual[i], actual[j]
		for _, pair := range [][2]string{{a.Name, b.Name}, {a.Kind, b.Kind}, {a.Keys, b.Keys}, {a.Reference, b.Reference}, {a.ReferenceKeys, b.ReferenceKeys}, {a.Delete, b.Delete}, {a.Update, b.Update}, {a.Match, b.Match}} {
			if pair[0] != pair[1] {
				return pair[0] < pair[1]
			}
		}
		for _, pair := range [][2]bool{{a.Validated, b.Validated}, {a.Deferrable, b.Deferrable}, {a.Deferred, b.Deferred}} {
			if pair[0] != pair[1] {
				return !pair[0]
			}
		}
		return false
	})
	want := canonicalRuleConstraints()
	labels := [...]string{"primary_key", "project_collection_unique", "project_foreign_key"}
	seen := make([]bool, len(want))
	for _, v := range actual {
		index := -1
		for i, expected := range want {
			if v.Name == expected.Name && !seen[i] {
				index = i
				break
			}
		}
		if index < 0 {
			kind := "other"
			switch v.Kind {
			case "p":
				kind = "primary_key"
			case "u":
				kind = "unique"
			case "f":
				kind = "foreign_key"
			case "c":
				kind = "check"
			case "x":
				kind = "exclusion"
			case "n":
				kind = "not_null"
			}
			if out.ExtraKinds[kind] < 100 {
				out.ExtraKinds[kind]++
			} else {
				out.ExtraKindsTruncated = true
			}
			continue
		}
		seen[index] = true
		expected := want[index]
		for _, field := range []struct {
			label     string
			different bool
		}{
			{"kind", v.Kind != expected.Kind},
			{"keys", v.Keys != expected.Keys},
			{"reference", v.Reference != expected.Reference},
			{"reference_keys", v.ReferenceKeys != expected.ReferenceKeys},
			{"delete", v.Delete != expected.Delete},
			{"update", v.Update != expected.Update},
			{"match", v.Match != expected.Match},
			{"validated", v.Validated != expected.Validated},
			{"deferrable", v.Deferrable != expected.Deferrable},
			{"deferred", v.Deferred != expected.Deferred},
		} {
			if field.different {
				out.Mismatches[labels[index]] = append(out.Mismatches[labels[index]], field.label)
			}
		}
	}
	for i, present := range seen {
		if !present {
			out.Missing = append(out.Missing, labels[i])
		}
	}
	return out
}

type ruleBaselineIndex struct {
	Name, Keys, Classes, Collations, Options, Predicate   string
	Unique, Primary, Valid, Ready, Live, NullsNotDistinct bool
	KeysCount, AllCount                                   int
}

func canonicalRuleIndexes() []ruleBaselineIndex {
	return []ruleBaselineIndex{
		{Name: "db_rules_pkey", Keys: "1", Classes: "pg_catalog.uuid_ops", Collations: "-", Options: "0", Unique: true, Primary: true, Valid: true, Ready: true, Live: true, KeysCount: 1, AllCount: 1},
		{Name: "db_rules_project_collection_unique", Keys: "2 3", Classes: "pg_catalog.uuid_ops,pg_catalog.text_ops", Collations: "-,pg_catalog.default", Options: "0 0", Unique: true, Valid: true, Ready: true, Live: true, KeysCount: 2, AllCount: 2},
		{Name: "idx_db_rules_deployed", Keys: "2 6", Classes: "pg_catalog.uuid_ops,pg_catalog.bool_ops", Collations: "-,-", Options: "0 0", Predicate: "(is_deployed = true)", Valid: true, Ready: true, Live: true, KeysCount: 2, AllCount: 2},
		{Name: "idx_db_rules_project", Keys: "2", Classes: "pg_catalog.uuid_ops", Collations: "-", Options: "0", Valid: true, Ready: true, Live: true, KeysCount: 1, AllCount: 1},
	}
}
func ruleIndexesMatch(actual []ruleBaselineIndex) bool {
	want := canonicalRuleIndexes()
	if len(actual) != len(want) {
		return false
	}
	sort.Slice(actual, func(i, j int) bool { return actual[i].Name < actual[j].Name })
	for i := range want {
		if actual[i] != want[i] {
			return false
		}
	}
	return true
}

func inspectRuleBaseline(ctx context.Context, tx *sql.Tx, tables map[string]preflightTable, recorded, referenceKey bool, schema string) (stageRuleBaseline, error) {
	out := stageRuleBaseline{Version: "canonical_rules_001_004_v1", SourceHash: ruleBaselineSourceHash(), Status: "unsupported_schema", Components: map[string]string{}, Nonpositive: stagePreflightCount{Status: "unsupported_schema"}}
	for _, key := range []string{"relation_safety", "columns", "defaults_safe", "constraints", "indexes"} {
		out.Components[key] = "unsupported_schema"
	}
	if recorded {
		out.Status = "not_applicable"
		out.Nonpositive.Status = "not_applicable"
		for key := range out.Components {
			out.Components[key] = "not_applicable"
		}
		return out, nil
	}
	if !tables["db_rules"].present || !tables["projects"].present {
		out.Status = "missing_table"
		return out, nil
	}
	if !tables["db_rules"].safe || !tables["projects"].safe {
		return out, nil
	}
	if !referenceKey || !preflightColumnsMatch(tables["projects"], map[string]string{"id": "uuid"}) {
		return out, nil
	}
	out.Components["relation_safety"] = "matched"
	// PG15+ exposes NULLS NOT DISTINCT as catalog metadata. Older versions are
	// explicit unsupported, never an inferred equivalence or runtime minimum change.
	var modern bool
	var major, features int
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pg_catalog.pg_attribute WHERE attrelid='pg_catalog.pg_index'::pg_catalog.regclass AND attname='indnullsnotdistinct' AND NOT attisdropped),pg_catalog.current_setting('server_version_num')::pg_catalog.int4 OPERATOR(pg_catalog./) 10000,(SELECT count(*) FROM pg_catalog.pg_attribute WHERE attrelid='pg_catalog.pg_constraint'::pg_catalog.regclass AND attname IN ('conenforced','conperiod') AND atttypid='pg_catalog.bool'::pg_catalog.regtype AND NOT attisdropped)`).Scan(&modern, &major, &features); err != nil {
		return out, err
	}
	if major >= 15 && major <= 99 {
		out.ConstraintCatalogMajor = major
	}
	if !modern || !ruleConstraintCatalogSupported(major, features) {
		return out, nil
	}
	var defaultsSafe bool
	if err := tx.QueryRowContext(ctx, `SELECT NOT EXISTS(SELECT 1 FROM pg_catalog.pg_attrdef a JOIN pg_catalog.pg_depend d ON d.classid='pg_catalog.pg_attrdef'::pg_catalog.regclass AND d.objid=a.oid LEFT JOIN pg_catalog.pg_proc p ON d.refclassid='pg_catalog.pg_proc'::pg_catalog.regclass AND p.oid=d.refobjid LEFT JOIN pg_catalog.pg_type t ON d.refclassid='pg_catalog.pg_type'::pg_catalog.regclass AND t.oid=d.refobjid LEFT JOIN pg_catalog.pg_operator o ON d.refclassid='pg_catalog.pg_operator'::pg_catalog.regclass AND o.oid=d.refobjid LEFT JOIN pg_catalog.pg_collation c ON d.refclassid='pg_catalog.pg_collation'::pg_catalog.regclass AND c.oid=d.refobjid WHERE a.adrelid=pg_catalog.to_regclass($1) AND (p.pronamespace<>'pg_catalog'::pg_catalog.regnamespace OR t.typnamespace<>'pg_catalog'::pg_catalog.regnamespace OR o.oprnamespace<>'pg_catalog'::pg_catalog.regnamespace OR c.collnamespace<>'pg_catalog'::pg_catalog.regnamespace))`, preflightQualified(schema, "db_rules")).Scan(&defaultsSafe); err != nil {
		return out, err
	}
	if !defaultsSafe {
		return out, nil
	}
	out.Components["defaults_safe"] = "matched"
	columns := []ruleBaselineColumn{}
	rows, err := tx.QueryContext(ctx, `SELECT a.attname,COALESCE(t.typname,''),a.atttypmod,a.attnum,a.attnotnull,a.attidentity::pg_catalog.text,a.attgenerated::pg_catalog.text,COALESCE(co.collname,''),COALESCE(pg_catalog.pg_get_expr(d.adbin,d.adrelid),'') FROM pg_catalog.pg_attribute a LEFT JOIN pg_catalog.pg_type t ON t.oid=a.atttypid LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid=a.attrelid AND d.adnum=a.attnum LEFT JOIN pg_catalog.pg_collation co ON co.oid=a.attcollation WHERE a.attrelid=pg_catalog.to_regclass($1) AND a.attnum>0 ORDER BY a.attnum`, preflightQualified(schema, "db_rules"))
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var v ruleBaselineColumn
		if err = rows.Scan(&v.Name, &v.Type, &v.Typmod, &v.Position, &v.NotNull, &v.Identity, &v.Generated, &v.Collation, &v.Default); err != nil {
			rows.Close()
			return out, err
		}
		columns = append(columns, v)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return out, err
	}
	out.Components["columns"] = baselineMatchStatus(ruleColumnsMatch(columns))
	constraints := []ruleBaselineCatalogConstraint{}
	rows, err = tx.QueryContext(ctx, ruleConstraintCatalogSQL(major), preflightQualified(schema, "db_rules"), preflightQualified(schema, "projects"))
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var v ruleBaselineCatalogConstraint
		if err = rows.Scan(&v.Name, &v.Kind, &v.Keys, &v.Reference, &v.ReferenceKeys, &v.Delete, &v.Update, &v.Match, &v.Validated, &v.Deferrable, &v.Deferred, &v.Enforced, &v.Period, &v.Local, &v.NoInherit, &v.Inherited, &v.KeyCount, &v.ParentFree, &v.DomainFree, &v.Ordinary, &v.KeyShape, &v.AttributesSafe, &v.AuxiliarySafe); err != nil {
			rows.Close()
			return out, err
		}
		constraints = append(constraints, v)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return out, err
	}
	matched, differences := qualifyRuleConstraintCatalog(major, constraints)
	out.Components["constraints"] = baselineMatchStatus(matched)
	if out.Components["constraints"] == "drift" {
		out.ConstraintDifferences = &differences
	}
	indexes := []ruleBaselineIndex{}
	rows, err = tx.QueryContext(ctx, `SELECT c.relname,i.indkey::pg_catalog.text,(SELECT string_agg(n.nspname||'.'||o.opcname,',' ORDER BY k.n) FROM unnest(i.indclass::pg_catalog.oid[]) WITH ORDINALITY k(id,n) JOIN pg_catalog.pg_opclass o ON o.oid=k.id JOIN pg_catalog.pg_namespace n ON n.oid=o.opcnamespace),(SELECT string_agg(CASE WHEN k.id=0 THEN '-' ELSE n.nspname||'.'||co.collname END,',' ORDER BY k.n) FROM unnest(i.indcollation::pg_catalog.oid[]) WITH ORDINALITY k(id,n) LEFT JOIN pg_catalog.pg_collation co ON co.oid=k.id LEFT JOIN pg_catalog.pg_namespace n ON n.oid=co.collnamespace),i.indoption::pg_catalog.text,COALESCE(pg_catalog.pg_get_expr(i.indpred,i.indrelid),''),i.indisunique,i.indisprimary,i.indisvalid,i.indisready,i.indislive,i.indnullsnotdistinct,i.indnkeyatts,i.indnatts FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid=i.indexrelid JOIN pg_catalog.pg_am am ON am.oid=c.relam WHERE i.indrelid=pg_catalog.to_regclass($1) AND am.amname='btree' AND i.indexprs IS NULL AND c.reloptions IS NULL ORDER BY c.relname`, preflightQualified(schema, "db_rules"))
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var v ruleBaselineIndex
		if err = rows.Scan(&v.Name, &v.Keys, &v.Classes, &v.Collations, &v.Options, &v.Predicate, &v.Unique, &v.Primary, &v.Valid, &v.Ready, &v.Live, &v.NullsNotDistinct, &v.KeysCount, &v.AllCount); err != nil {
			rows.Close()
			return out, err
		}
		indexes = append(indexes, v)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return out, err
	}
	var indexCount int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM pg_catalog.pg_index WHERE indrelid=pg_catalog.to_regclass($1)`, preflightQualified(schema, "db_rules")).Scan(&indexCount); err != nil {
		return out, err
	}
	out.Components["indexes"] = baselineMatchStatus(indexCount == 4 && ruleIndexesMatch(indexes))
	for _, status := range out.Components {
		if status != "matched" {
			out.Status = "drift"
			return out, nil
		}
	}
	out.Status = "matched"
	var count int64
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM ONLY `+preflightQualified(schema, "db_rules")+` WHERE version<=0`).Scan(&count); err != nil {
		return out, err
	}
	out.Nonpositive = stagePreflightCount{Status: "available", Count: &count}
	return out, nil
}
func baselineMatchStatus(match bool) string {
	if match {
		return "matched"
	}
	return "drift"
}
