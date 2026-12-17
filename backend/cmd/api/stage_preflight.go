package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"superso.io/core/internal/database"
	"superso.io/core/internal/migrations"
)

type stagePreflightCount struct {
	Status string `json:"status"`
	Count  *int64 `json:"count"`
}

// Presence metadata is not migration-definition equivalence, ledger alias proof,
// or authority to run a pending migration.
type stageRuleRevisionReadiness struct {
	MigrationName       string          `json:"migration_name"`
	LedgerRecorded      bool            `json:"ledger_recorded"`
	PrerequisitesStatus string          `json:"prerequisites_status"`
	Prerequisites       map[string]bool `json:"prerequisites"`
	Objects             map[string]bool `json:"objects"`
	Status              string          `json:"status"`
}
type stagePreflightReport struct {
	RelationSafety               map[string]stageRelationSafetyDiagnostic `json:"relation_safety_diagnostics"`
	RuleBaseline                 stageRuleBaseline                        `json:"legacy_rule_baseline"`
	RuleRevisionMigration        stageRuleRevisionReadiness               `json:"rule_revision_migration"`
	Stage                        string                                   `json:"stage"`
	LedgerPresent                bool                                     `json:"ledger_present"`
	LedgerCompatible             bool                                     `json:"ledger_compatible"`
	AppliedNames                 []string                                 `json:"applied_names"`
	PendingNames                 []string                                 `json:"pending_names"`
	UnexpectedLedgerNames        []string                                 `json:"unexpected_ledger_names"`
	OmittedUnexpectedLedgerNames int                                      `json:"omitted_unexpected_ledger_names"`
	RequiredTables               map[string]bool                          `json:"required_tables"`
	Counts                       map[string]stagePreflightCount           `json:"counts"`
}

type preflightTable struct {
	present, supported bool
	safe               bool
	columns            map[string]string
	oid                int64
}
type preflightCountQuery struct {
	name, sql string
	required  map[string]map[string]string
}

var preflightMigrationName = regexp.MustCompile(`^[a-z][a-z0-9]*_[0-9]{3}(_[a-z][a-z0-9_]*)?$`)

// runStagePreflight inventories one consistent, bounded, read-only snapshot.
// It does not migrate, repair, start workers, or establish release readiness.
// SQL diagnostics and data rows must never become externally visible errors.
func runStagePreflight(ctx context.Context, db *database.DB, stage string, canonical []migrations.Migration) (stagePreflightReport, error) {
	if stage != "development" && stage != "staging" {
		return stagePreflightReport{}, errors.New("stage preflight requires development or staging")
	}
	names := make(map[string]bool, len(canonical))
	for _, m := range canonical {
		if !preflightMigrationName.MatchString(m.Name) || names[m.Name] {
			return stagePreflightReport{}, errors.New("stage preflight canonical migration catalog is invalid")
		}
		names[m.Name] = true
	}
	if db == nil || db.DB == nil {
		return stagePreflightReport{}, errors.New("stage preflight database unavailable")
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	conn, err := db.Conn(ctx)
	if err != nil {
		return stagePreflightReport{}, preflightStepFailure("stage preflight snapshot unavailable", "connection_lease", "none", err)
	}
	defer conn.Close()
	var creationSchema sql.NullString
	if err = conn.QueryRowContext(ctx, `SELECT pg_catalog.current_schema()`).Scan(&creationSchema); err != nil || !creationSchema.Valid || creationSchema.String == "" || strings.HasPrefix(creationSchema.String, "pg_") || creationSchema.String == "information_schema" {
		return stagePreflightReport{}, preflightStepFailure("stage preflight schema inventory failed", "creation_schema", "none", err)
	}
	schema := creationSchema.String
	ordinary, err := preprobePreflightRelations(ctx, conn, schema)
	if err != nil {
		return stagePreflightReport{}, preflightStepFailure("stage preflight schema inventory failed", "preprobe", "none", err)
	}
	tx, err := conn.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return stagePreflightReport{}, preflightStepFailure("stage preflight snapshot unavailable", "snapshot_begin", "none", err)
	}
	defer tx.Rollback()
	for limitIndex, setting := range []string{`SET LOCAL statement_timeout='5s'`, `SET LOCAL lock_timeout='1s'`} {
		if _, err = tx.ExecContext(ctx, setting); err != nil {
			step := "statement_limit"
			if limitIndex == 1 {
				step = "lock_limit"
			}
			return stagePreflightReport{}, preflightStepFailure("stage preflight limits unavailable", step, "none", err)
		}
	}
	quotedSchema := preflightQualified(schema, "")
	quotedSchema = strings.TrimSuffix(quotedSchema, `.""`)
	if _, err = tx.ExecContext(ctx, `SET LOCAL search_path = pg_catalog, `+quotedSchema+`, pg_temp`); err != nil {
		return stagePreflightReport{}, preflightStepFailure("stage preflight limits unavailable", "trusted_path", "none", err)
	}
	locked, err := lockPreflightRelations(ctx, tx, schema, ordinary)
	if err != nil {
		return stagePreflightReport{}, preflightStepFailure("stage preflight schema inventory failed", "relation_lock", "none", err)
	}
	report := stagePreflightReport{Stage: stage, AppliedNames: []string{}, PendingNames: []string{}, UnexpectedLedgerNames: []string{}, RequiredTables: map[string]bool{}, Counts: map[string]stagePreflightCount{}, RelationSafety: map[string]stageRelationSafetyDiagnostic{}}
	tables, err := readPreflightTables(ctx, tx, schema)
	if err != nil {
		return stagePreflightReport{}, preflightStepFailure("stage preflight schema inventory failed", "table_metadata", "none", err)
	}
	for _, name := range stagePreflightTables {
		table := tables[name]
		if table.present {
			safe, storage, features, e := readPreflightRelationSafety(ctx, tx, name, schema)
			if e != nil {
				return stagePreflightReport{}, preflightStepFailure("stage preflight schema inventory failed", "relation_safety", name, e)
			}
			// Diagnostic projections cannot decide eligibility: preserve the
			// original composite/storage/lock/OID gates exactly.
			table.safe = safe && storage && locked[name] && table.oid == ordinary[name]
			report.RelationSafety[name] = relationSafetyDiagnostic(safe, storage, ordinary[name] > 0, locked[name], table.oid == ordinary[name], features)
			tables[name] = table
		} else {
			report.RelationSafety[name] = stageRelationSafetyDiagnostic{Safe: false, Reasons: []string{"missing_table"}}
		}
		report.RequiredTables[name] = table.present
	}
	ledger := tables["schema_migrations"]
	report.LedgerPresent = ledger.present
	report.LedgerCompatible = ledger.safe && preflightColumnsMatch(ledger, map[string]string{"name": "string"})
	applied := map[string]bool{}
	if report.LedgerCompatible {
		if err = revalidatePreflightOID(ctx, tx, schema, "schema_migrations", ledger.oid); err != nil {
			return stagePreflightReport{}, preflightStepFailure("stage preflight schema inventory failed", "oid_recheck", "schema_migrations", err)
		}
		// #nosec G202 -- only package constants, placeholders or quoted identifiers are concatenated; values are bound
		rows, e := tx.QueryContext(ctx, `SELECT name FROM ONLY `+preflightQualified(schema, "schema_migrations")+` ORDER BY name`)
		if e != nil {
			return stagePreflightReport{}, preflightStepFailure("stage preflight ledger inventory failed", "ledger_read", "schema_migrations", e)
		}
		for rows.Next() {
			var name sql.NullString
			if e = rows.Scan(&name); e != nil {
				rows.Close()
				return stagePreflightReport{}, preflightStepFailure("stage preflight ledger inventory failed", "ledger_read", "schema_migrations", e)
			}
			if name.Valid && names[name.String] {
				applied[name.String] = true
			} else if name.Valid && preflightMigrationName.MatchString(name.String) {
				report.UnexpectedLedgerNames = append(report.UnexpectedLedgerNames, name.String)
			} else {
				report.OmittedUnexpectedLedgerNames++
			}
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			return stagePreflightReport{}, preflightStepFailure("stage preflight ledger inventory failed", "ledger_read", "schema_migrations", e)
		}
	}
	for _, m := range canonical {
		if applied[m.Name] {
			report.AppliedNames = append(report.AppliedNames, m.Name)
		} else {
			report.PendingNames = append(report.PendingNames, m.Name)
		}
	}
	report.RuleRevisionMigration, err = inspectRuleRevisionReadiness(ctx, tx, tables, applied["database_005_rule_revisions"], schema)
	if err != nil {
		return stagePreflightReport{}, preflightStepFailure("stage preflight rule schema inventory failed", "rule_objects", "none", err)
	}
	for _, name := range []string{"db_rules", "projects"} {
		if tables[name].safe {
			if err = revalidatePreflightOID(ctx, tx, schema, name, tables[name].oid); err != nil {
				return stagePreflightReport{}, preflightStepFailure("stage preflight schema inventory failed", "oid_recheck", name, err)
			}
		}
	}
	report.RuleBaseline, err = inspectRuleBaseline(ctx, tx, tables, applied["database_005_rule_revisions"], report.RuleRevisionMigration.Prerequisites["projects_id_reference_key"], schema)
	if err != nil {
		return stagePreflightReport{}, preflightStepFailure("stage preflight rule schema inventory failed", "baseline_inspection", "db_rules", err)
	}
	for _, query := range stagePreflightQueries(schema) {
		status := "available"
		for name, columns := range query.required {
			table := tables[name]
			if !table.present {
				status = "missing_table"
				break
			}
			if !table.safe || !preflightColumnsMatch(table, columns) {
				status = "unsupported_schema"
			}
		}
		count := stagePreflightCount{Status: status}
		if status == "available" {
			for name := range query.required {
				if err = revalidatePreflightOID(ctx, tx, schema, name, tables[name].oid); err != nil {
					return stagePreflightReport{}, preflightStepFailure("stage preflight schema inventory failed", "oid_recheck", name, err)
				}
			}
			var value int64
			if err = tx.QueryRowContext(ctx, query.sql).Scan(&value); err != nil {
				relation := "none"
				if len(query.required) == 1 {
					for name := range query.required {
						relation = name
					}
				}
				return stagePreflightReport{}, preflightAggregateFailure(query.name, relation, err)
			}
			count.Count = &value
		}
		report.Counts[query.name] = count
	}
	sort.Strings(report.UnexpectedLedgerNames)
	if err = tx.Commit(); err != nil {
		return stagePreflightReport{}, preflightStepFailure("stage preflight snapshot completion failed", "snapshot_commit", "none", err)
	}
	return report, nil
}

// Read only the fixed catalog metadata after all relation locks. Missing
// relations produce one all-NULL sentinel; present zero-column relations also
// produce one row, but retain their kind/OID and original supported semantics.
func readPreflightTables(ctx context.Context, tx *sql.Tx, schema string) (map[string]preflightTable, error) {
	values := make([]string, 0, len(stagePreflightTables))
	args := make([]any, 0, 2*len(stagePreflightTables))
	tables := make(map[string]preflightTable, len(stagePreflightTables))
	for i, name := range stagePreflightTables {
		values = append(values, fmt.Sprintf("($%d::pg_catalog.text,$%d::pg_catalog.text)", 2*i+1, 2*i+2))
		args = append(args, name, preflightQualified(schema, name))
		tables[name] = preflightTable{columns: map[string]string{}}
	}
	rows, err := tx.QueryContext(ctx, `/* preflight_table_metadata_batch */
WITH requested(name,qualified) AS (VALUES `+strings.Join(values, ",")+`)
SELECT requested.name,c.relkind::pg_catalog.text,a.attname,t.typname,c.oid::pg_catalog.int8
FROM requested LEFT JOIN pg_catalog.pg_class c ON c.oid OPERATOR(pg_catalog.=) pg_catalog.to_regclass(requested.qualified)
LEFT JOIN pg_catalog.pg_attribute a ON a.attrelid OPERATOR(pg_catalog.=) c.oid AND a.attnum OPERATOR(pg_catalog.>) 0 AND NOT a.attisdropped
LEFT JOIN pg_catalog.pg_type t ON t.oid OPERATOR(pg_catalog.=) a.atttypid`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	seen := make(map[string]bool, len(stagePreflightTables))
	kinds := make(map[string]string, len(stagePreflightTables))
	for rows.Next() {
		var name string
		var kind, column, typ sql.NullString
		var oid sql.NullInt64
		if err := rows.Scan(&name, &kind, &column, &typ, &oid); err != nil {
			return nil, err
		}
		table, expected := tables[name]
		if !expected || kind.Valid != oid.Valid || column.Valid != typ.Valid {
			return nil, sql.ErrNoRows
		}
		if !kind.Valid {
			if seen[name] || column.Valid {
				return nil, sql.ErrNoRows
			}
			seen[name] = true
			continue
		}
		if kind.String == "" || oid.Int64 <= 0 || (seen[name] && (!table.present || table.oid != oid.Int64 || kinds[name] != kind.String || len(table.columns) == 0)) {
			return nil, sql.ErrNoRows
		}
		if !column.Valid {
			if seen[name] {
				return nil, sql.ErrNoRows
			}
		} else {
			if _, duplicate := table.columns[column.String]; duplicate || column.String == "" || typ.String == "" {
				return nil, sql.ErrNoRows
			}
			table.columns[column.String] = typ.String
		}
		table.present = true
		table.supported = kind.String == "r" || kind.String == "p"
		table.oid = oid.Int64
		tables[name] = table
		kinds[name] = kind.String
		seen[name] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(seen) != len(tables) {
		return nil, sql.ErrNoRows
	}
	return tables, nil
}
func preflightColumnsMatch(table preflightTable, columns map[string]string) bool {
	if !table.present || !table.supported {
		return false
	}
	for name, want := range columns {
		actual := table.columns[name]
		switch want {
		case "string":
			if actual != "text" && actual != "varchar" {
				return false
			}
		case "integer":
			if actual != "int4" && actual != "int8" {
				return false
			}
		default:
			if actual != want {
				return false
			}
		}
	}
	return true
}
func stagePreflightQueries(schema string) []preflightCountQuery {
	rules := preflightQualified(schema, "db_rules")
	collections := preflightQualified(schema, "db_collections")
	ruleColumns := map[string]string{"project_id": "uuid", "collection": "string"}
	// Same concrete path grammar/limits as the canonical collection validator;
	// templates/invalid paths are inventoried separately without returning paths.
	const concrete = `r.collection ~ '^[A-Za-z0-9_-]{1,128}(/[A-Za-z0-9_-]{1,128}/[A-Za-z0-9_-]{1,128})*$' AND length(r.collection)<=512`
	return []preflightCountQuery{
		{"duplicate_default_rule_groups", `SELECT count(*) FROM (SELECT project_id FROM ONLY ` + rules + ` WHERE collection IS NULL GROUP BY project_id HAVING count(*)>1) d`, map[string]map[string]string{"db_rules": ruleColumns}},
		{"duplicate_normalized_rule_groups", `SELECT count(*) FROM (SELECT project_id,coalesce(collection,'') FROM ONLY ` + rules + ` GROUP BY 1,2 HAVING count(*)>1) d`, map[string]map[string]string{"db_rules": ruleColumns}},
		{"empty_rule_scopes", `SELECT count(*) FROM ONLY ` + rules + ` WHERE collection=''`, map[string]map[string]string{"db_rules": ruleColumns}},
		{"nonconcrete_rule_scopes", `SELECT count(*) FROM ONLY ` + rules + ` r WHERE r.collection IS NOT NULL AND NOT (` + concrete + `)`, map[string]map[string]string{"db_rules": ruleColumns}},
		{"orphan_concrete_rule_scopes", `SELECT count(*) FROM ONLY ` + rules + ` r WHERE ` + concrete + ` AND NOT EXISTS(SELECT 1 FROM ONLY ` + collections + ` c WHERE c.project_id=r.project_id AND c.path=r.collection)`, map[string]map[string]string{"db_rules": ruleColumns, "db_collections": {"project_id": "uuid", "path": "string"}}},
		{"management_active_operations", `SELECT count(*) FROM ONLY ` + preflightQualified(schema, "management_operations") + ` WHERE state IN ('queued','running','cancel_requested','recovery_required')`, map[string]map[string]string{"management_operations": {"state": "string"}}},
		{"index_active_jobs", `SELECT count(*) FROM ONLY ` + preflightQualified(schema, "db_index_jobs") + ` WHERE state IN ('queued','building','prepared','activated','recovery_required')`, map[string]map[string]string{"db_index_jobs": {"state": "string"}}},
		{"active_verified_ttl_indexes", `SELECT count(*) FROM ONLY ` + preflightQualified(schema, "db_indexes") + ` i JOIN ONLY ` + preflightQualified(schema, "projects") + ` p ON p.id=i.project_id WHERE p.status='active' AND i.state='ready' AND i.physical_verified AND i.index_type='ttl' AND i.ttl->>'state'='active'`, map[string]map[string]string{"db_indexes": {"project_id": "uuid", "state": "string", "physical_verified": "bool", "index_type": "string", "ttl": "jsonb"}, "projects": {"id": "uuid", "status": "string"}}},
		{"notification_due_queue", `SELECT count(*) FROM ONLY ` + preflightQualified(schema, "notification_queue") + ` WHERE status='pending' AND next_attempt_at<=NOW() AND attempts<max_attempts`, map[string]map[string]string{"notification_queue": {"status": "string", "next_attempt_at": "timestamptz", "attempts": "integer", "max_attempts": "integer"}}},
		{"notification_due_schedules", `SELECT count(*) FROM ONLY ` + preflightQualified(schema, "notification_schedules") + ` WHERE status='active' AND next_run_at<=NOW()`, map[string]map[string]string{"notification_schedules": {"status": "string", "next_run_at": "timestamptz"}}},
		{"media_active_sessions", `SELECT count(*) FROM ONLY ` + preflightQualified(schema, "live_sessions") + ` WHERE status IN ('scheduled','live','waiting')`, map[string]map[string]string{"live_sessions": {"status": "string"}}},
		{"realtime_pending_outbox", `SELECT count(*) FROM ONLY ` + preflightQualified(schema, "db_document_realtime_outbox") + ` WHERE delivered_at IS NULL`, map[string]map[string]string{"db_document_realtime_outbox": {"delivered_at": "timestamptz"}}},
	}
}

// inspectRuleRevisionReadiness checks only fixed object-presence metadata for
// migration005. It never maps database_005 to another ledger entry or inspects
// schema definitions/function bodies. Baseline row validity remains unproven.
func inspectRuleRevisionReadiness(ctx context.Context, tx *sql.Tx, tables map[string]preflightTable, recorded bool, schema string) (stageRuleRevisionReadiness, error) {
	out := stageRuleRevisionReadiness{MigrationName: "database_005_rule_revisions", LedgerRecorded: recorded, Prerequisites: map[string]bool{}, Objects: map[string]bool{}}
	rules, projects := tables["db_rules"], tables["projects"]
	out.Prerequisites["db_rules_columns"] = preflightColumnsMatch(rules, map[string]string{"id": "uuid", "project_id": "uuid", "collection": "string", "rules": "jsonb", "version": "int4", "is_deployed": "bool", "updated_at": "timestamptz"})
	out.Prerequisites["projects_id_column"] = preflightColumnsMatch(projects, map[string]string{"id": "uuid"})
	// These migrations add FK references to projects(id). Only fixed metadata is
	// observed; no project row, database identity or arbitrary constraint returned.
	var keyPresent bool
	err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pg_catalog.pg_constraint c JOIN pg_catalog.pg_attribute a ON a.attrelid=c.conrelid AND a.attname='id' AND NOT a.attisdropped WHERE c.conrelid=pg_catalog.to_regclass($1) AND c.contype IN ('p','u') AND c.convalidated AND NOT c.condeferrable AND c.conkey=ARRAY[a.attnum])`, preflightQualified(schema, "projects")).Scan(&keyPresent)
	if err != nil {
		return out, err
	}
	out.Prerequisites["projects_id_reference_key"] = keyPresent
	out.PrerequisitesStatus = "available"
	if !rules.present || !projects.present {
		out.PrerequisitesStatus = "missing_table"
	} else {
		for _, present := range out.Prerequisites {
			if !present {
				out.PrerequisitesStatus = "unsupported_schema"
			}
		}
	}
	for _, name := range []string{"scope_key", "head_revision", "live_rules", "live_revision", "is_deleted"} {
		_, present := rules.columns[name]
		out.Objects["column:db_rules."+name] = present
	}
	for _, name := range []string{"db_rule_revisions", "db_rule_events", "db_rule_events_scope_history", "db_rule_revisions_pkey", "db_rule_events_pkey"} {
		var present bool
		err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pg_catalog.pg_class c JOIN pg_catalog.pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname=$2 AND c.relname=$1)`, name, schema).Scan(&present)
		if err != nil {
			return out, err
		}
		out.Objects["relation:"+name] = present
	}
	// UNIQUE also creates a named index in the resolved db_rules namespace.
	// A same-name relation on another table there is a collision, independently
	// of whether the correctly scoped constraint itself exists.
	var uniqueIndexNamePresent bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pg_catalog.pg_class c WHERE c.relnamespace=(SELECT relnamespace FROM pg_catalog.pg_class WHERE oid=pg_catalog.to_regclass($1)) AND c.relname='db_rules_normalized_scope_unique')`, preflightQualified(schema, "db_rules")).Scan(&uniqueIndexNamePresent)
	if err != nil {
		return out, err
	}
	out.Objects["relation:db_rules_normalized_scope_unique"] = uniqueIndexNamePresent
	for _, name := range []string{"db_rules_normalized_scope_unique", "db_rules_nonempty_collection"} {
		var present bool
		err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pg_catalog.pg_constraint WHERE conrelid=pg_catalog.to_regclass($2) AND conname=$1)`, name, preflightQualified(schema, "db_rules")).Scan(&present)
		if err != nil {
			return out, err
		}
		out.Objects["constraint:db_rules."+name] = present
	}
	var functionPresent bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pg_catalog.pg_proc p JOIN pg_catalog.pg_namespace n ON n.oid=p.pronamespace WHERE n.nspname=$1 AND p.proname='db_rule_history_immutable' AND p.pronargs=0)`, schema).Scan(&functionPresent)
	if err != nil {
		return out, err
	}
	out.Objects["function:db_rule_history_immutable()"] = functionPresent
	for table, name := range map[string]string{"db_rule_revisions": "db_rule_revisions_immutable", "db_rule_events": "db_rule_events_immutable"} {
		var present bool
		err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pg_catalog.pg_trigger t JOIN pg_catalog.pg_class c ON c.oid=t.tgrelid JOIN pg_catalog.pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname=$3 AND c.relname=$1 AND t.tgname=$2 AND NOT t.tgisinternal)`, table, name, schema).Scan(&present)
		if err != nil {
			return out, err
		}
		out.Objects["trigger:"+table+"."+name] = present
	}
	anyPresent, allPresent := false, true
	for _, present := range out.Objects {
		anyPresent = anyPresent || present
		allPresent = allPresent && present
	}
	switch {
	case recorded && allPresent:
		out.Status = "recorded_objects_present_unverified"
	case recorded:
		out.Status = "recorded_objects_missing"
	case anyPresent:
		out.Status = "name_collision_detected"
	case out.PrerequisitesStatus == "missing_table":
		out.Status = "prerequisites_missing"
	case out.PrerequisitesStatus != "available":
		out.Status = "prerequisites_unsupported"
	default:
		out.Status = "no_name_collisions_detected"
	}
	return out, nil
}
