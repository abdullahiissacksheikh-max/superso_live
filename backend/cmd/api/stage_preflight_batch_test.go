package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"strings"
	"testing"
	"time"
)

func batchPreprobeRows() [][]driver.Value {
	rows := make([][]driver.Value, 0, len(stagePreflightTables))
	for i, name := range stagePreflightTables {
		rows = append(rows, []driver.Value{name, "r", int64(100 + i), "p", "heap", true, "heap_tableam_handler"})
	}
	return rows
}

func TestPreflightBatchPreprobeRejectsIncompleteOrAmbiguousResults(t *testing.T) {
	for name, mutate := range map[string]func([][]driver.Value) [][]driver.Value{
		"missing result row":   func(r [][]driver.Value) [][]driver.Value { return r[:len(r)-1] },
		"duplicate result row": func(r [][]driver.Value) [][]driver.Value { r[len(r)-1] = r[0]; return r },
		"unknown result row":   func(r [][]driver.Value) [][]driver.Value { r[0][0] = "SENSITIVE_CANARY"; return r },
		"null field":           func(r [][]driver.Value) [][]driver.Value { r[0][2] = nil; return r },
	} {
		t.Run(name, func(t *testing.T) {
			state := &ruleBaselineDriverState{batchRows: mutate(batchPreprobeRows())}
			db := fakeRuleBaselineDB(t, state)
			conn, err := db.Conn(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			got, err := preprobePreflightRelations(context.Background(), conn, "pure")
			if err == nil || got != nil || state.readonly || len(state.executed) != 0 || strings.Contains(err.Error(), "SENSITIVE_CANARY") {
				t.Fatal("invalid batch did not fail closed before transaction")
			}
		})
	}
}

func TestPreflightBatchPartialResultsNeverEscape(t *testing.T) {
	for name, state := range map[string]*ruleBaselineDriverState{
		"iteration error": {batchRows: batchPreprobeRows(), batchRowsError: errors.New("SENSITIVE_CANARY")},
		"close error":     {batchRows: batchPreprobeRows(), batchCloseError: errors.New("SENSITIVE_CANARY")},
	} {
		t.Run(name, func(t *testing.T) {
			db := fakeRuleBaselineDB(t, state)
			conn, err := db.Conn(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			got, err := preprobePreflightRelations(context.Background(), conn, "pure")
			if err == nil || got != nil || strings.Contains(err.Error(), "SENSITIVE_CANARY") {
				t.Fatal("failed iteration or close exposed partial preprobe results")
			}
		})
	}
}

func TestPreflightBatchPreprobeStorageAndAbsentRelations(t *testing.T) {
	for name, mutate := range map[string]func([]driver.Value){
		"absent relation":    func(r []driver.Value) { copy(r[1:], []driver.Value{"", int64(0), "", "", false, ""}) },
		"view":               func(r []driver.Value) { r[1] = "v" },
		"zero oid":           func(r []driver.Value) { r[2] = int64(0) },
		"temporary":          func(r []driver.Value) { r[3] = "t" },
		"unlogged":           func(r []driver.Value) { r[3] = "u" },
		"custom method":      func(r []driver.Value) { r[4] = "private_heap" },
		"nonbuiltin handler": func(r []driver.Value) { r[5] = false },
		"wrong handler":      func(r []driver.Value) { r[6] = "private_handler" },
	} {
		t.Run(name, func(t *testing.T) {
			rows := batchPreprobeRows()
			mutate(rows[1])
			db := fakeRuleBaselineDB(t, &ruleBaselineDriverState{batchRows: rows})
			conn, err := db.Conn(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			got, err := preprobePreflightRelations(context.Background(), conn, "pure")
			if err != nil || len(got) != len(stagePreflightTables)-1 || got["db_rules"] != 0 || got["schema_migrations"] != 100 {
				t.Fatal("unsafe or absent relation admitted, or unaffected OID lost")
			}
		})
	}
}

func TestPreflightBatchStructuralCallsAndBoundSchema(t *testing.T) {
	const schema = `schema";SELECT SENSITIVE_CANARY;--`
	state := &ruleBaselineDriverState{batchRows: batchPreprobeRows()}
	db := fakeRuleBaselineDB(t, state)
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ordinary, err := preprobePreflightRelations(ctx, conn, schema)
	if err != nil {
		t.Fatal(err)
	}
	if len(state.queries) != 1 || state.batchInTx || len(state.batchArgs) != 2*len(stagePreflightTables) {
		t.Fatal("preprobe must be one metadata call before RR")
	}
	q := state.queries[0]
	if strings.Contains(q, schema) || strings.Contains(q, "SENSITIVE_CANARY") || strings.Count(q, "OPERATOR(pg_catalog.=)") != 4 {
		t.Fatal("untrusted preprobe SQL resolution")
	}
	for _, required := range []string{"::pg_catalog.text", "::pg_catalog.int8", "'pg_catalog'::pg_catalog.regnamespace", "pg_catalog.to_regclass(requested.qualified)", "pg_catalog.pg_class", "pg_catalog.pg_am", "pg_catalog.pg_proc"} {
		if !strings.Contains(q, required) {
			t.Fatal("catalog resolution anchor missing", required)
		}
	}
	for i, name := range stagePreflightTables {
		if state.batchArgs[2*i].Value != name || state.batchArgs[2*i+1].Value != preflightQualified(schema, name) {
			t.Fatal("fixed name/qualified binding lost")
		}
	}
	tx, err := conn.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	locked, err := lockPreflightRelations(ctx, tx, schema, ordinary)
	if err != nil {
		t.Fatal(err)
	}
	if !state.readonly || len(locked) != 11 || len(state.executed) != 11 {
		t.Fatal("successful locks must be 11 Exec calls, formerly 33")
	}
	for i, name := range stagePreflightTables {
		if state.executed[i] != `SAVEPOINT preflight_relation_lock; LOCK TABLE ONLY `+preflightQualified(schema, name)+` IN ACCESS SHARE MODE; RELEASE SAVEPOINT preflight_relation_lock` {
			t.Fatal("bounded quoted per-relation lock lifecycle changed")
		}
	}
}

func TestPreflightBatchLockFailureRecoveryIsClosed(t *testing.T) {
	const rollback = `ROLLBACK TO SAVEPOINT preflight_relation_lock`
	const release = `RELEASE SAVEPOINT preflight_relation_lock`
	const batch = `SAVEPOINT preflight_relation_lock; LOCK TABLE ONLY "pure"."db_rules" IN ACCESS SHARE MODE; RELEASE SAVEPOINT preflight_relation_lock`
	for _, tc := range []struct {
		name, code, step string
		cleanup          map[string]error
		success          bool
	}{
		{name: "missing relation", code: "42P01", success: true},
		{name: "wrong kind", code: "42809", success: true},
		{name: "lock timeout", code: "55P03", step: "relation_lock"},
		{name: "permission", code: "42501", step: "relation_lock"},
		{name: "cancelled SQL", code: "57014", step: "relation_lock"},
		{name: "transport error", step: "relation_lock", cleanup: map[string]error{batch: errors.New("private transport")}},
		{name: "savepoint unavailable", step: "lock_rollback", cleanup: map[string]error{batch: errors.New("private savepoint"), rollback: ruleBaselineStateError("3B001")}},
		{name: "rollback failure", code: "42P01", step: "lock_rollback", cleanup: map[string]error{rollback: errors.New("private")}},
		{name: "release failure", code: "42P01", step: "lock_release", cleanup: map[string]error{release: errors.New("private")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := &ruleBaselineDriverState{lockCode: tc.code, execErrors: tc.cleanup}
			db := fakeRuleBaselineDB(t, state)
			ctx := context.Background()
			tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()
			locked, err := lockPreflightRelations(ctx, tx, "pure", map[string]int64{"db_rules": 102, "projects": 104})
			if len(state.executed) < 2 || state.executed[1] != rollback {
				t.Fatal("batch error did not attempt rollback")
			}
			if tc.success {
				if err != nil || locked["db_rules"] || !locked["projects"] || len(state.executed) != 4 || state.executed[2] != release {
					t.Fatal("expected object-change error failed to recover and continue")
				}
			} else {
				var failure *stagePreflightStepError
				if err == nil || locked != nil || !errors.As(err, &failure) || failure.diagnostic.Step != tc.step || state.committed {
					t.Fatal("fatal failure was not closed at precise cleanup step")
				}
			}
		})
	}
}

func TestPreflightBatchContextCancellationAndQueryError(t *testing.T) {
	state := &ruleBaselineDriverState{queryError: context.Canceled}
	db := fakeRuleBaselineDB(t, state)
	conn, err := db.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	got, err := preprobePreflightRelations(context.Background(), conn, "pure")
	var failure *stagePreflightStepError
	if got != nil || !errors.As(err, &failure) || failure.diagnostic.Cause != "cancelled" {
		t.Fatal("preprobe error lost closed cancellation cause")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := preprobePreflightRelations(ctx, conn, "pure"); !errors.Is(err, context.Canceled) {
		// The public wrapper intentionally hides errors; inspect its closed cause.
		if !errors.As(err, &failure) || failure.diagnostic.Cause != "cancelled" {
			t.Fatal("cancelled context admitted query")
		}
	}
	if len(state.queries) != 1 {
		t.Fatal("cancelled context reached driver")
	}
	tx, err := conn.BeginTx(context.Background(), &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if locked, err := lockPreflightRelations(ctx, tx, "pure", map[string]int64{"db_rules": 102}); err == nil || locked != nil || len(state.executed) != 0 {
		t.Fatal("cancelled lock context reached driver or continued")
	}
}

// Authored SOURCE ONLY. Separate reviewed owned-PG authorization is required.
// All mutation precedes the read-only transaction; no concurrency/timing race.
func TestStagePreflightBatchPostgresSuccess(t *testing.T) {
	db := ruleBaselineProjectPG(t, false)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	var schema string
	if err = conn.QueryRowContext(ctx, `SELECT pg_catalog.current_schema()`).Scan(&schema); err != nil {
		t.Fatal(err)
	}
	ordinary, err := preprobePreflightRelations(ctx, conn, schema)
	if err != nil {
		t.Fatal(err)
	}
	if len(ordinary) != 5 || ordinary["db_rules"] <= 0 || ordinary["notification_schedules"] != 0 {
		t.Fatal("actual batch catalog OIDs/absent relation incorrect")
	}
	tx, err := conn.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	for _, setting := range []string{`SET LOCAL statement_timeout='5s'`, `SET LOCAL lock_timeout='1s'`} {
		if _, err = tx.ExecContext(ctx, setting); err != nil {
			t.Fatal(err)
		}
	}
	locked, err := lockPreflightRelations(ctx, tx, schema, ordinary)
	if err != nil || len(locked) != 5 {
		t.Fatal("actual batched lock lifecycle failed", err)
	}
	for name, oid := range ordinary {
		if !locked[name] || revalidatePreflightOID(ctx, tx, schema, name, oid) != nil {
			t.Fatal("post-lock OID mismatch")
		}
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

func TestStagePreflightBatchPostgresMissingRelationRecovery(t *testing.T) {
	db := ruleBaselineProjectPG(t, false)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	var schema string
	var staleOID int64
	if err = conn.QueryRowContext(ctx, `SELECT pg_catalog.current_schema()`).Scan(&schema); err != nil {
		t.Fatal(err)
	}
	if err = conn.QueryRowContext(ctx, `SELECT pg_catalog.to_regclass($1)::pg_catalog.oid::pg_catalog.int8`, preflightQualified(schema, "db_rules")).Scan(&staleOID); err != nil {
		t.Fatal(err)
	}
	// Deliberately stale observation: drop serially BEFORE preprobe and RR.
	if _, err = conn.ExecContext(ctx, `DROP TABLE `+preflightQualified(schema, "db_rules")); err != nil {
		t.Fatal(err)
	}
	ordinary, err := preprobePreflightRelations(ctx, conn, schema)
	if err != nil || ordinary["db_rules"] != 0 {
		t.Fatal("absent table must produce valid missing sentinel", err)
	}
	ordinary["db_rules"] = staleOID
	tx, err := conn.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	for _, setting := range []string{`SET LOCAL statement_timeout='5s'`, `SET LOCAL lock_timeout='1s'`} {
		if _, err = tx.ExecContext(ctx, setting); err != nil {
			t.Fatal(err)
		}
	}
	locked, err := lockPreflightRelations(ctx, tx, schema, ordinary)
	if err != nil || locked["db_rules"] || !locked["projects"] || len(locked) != 4 {
		t.Fatal("42P01 recovery failed or missing table admitted", err)
	}
	if err = revalidatePreflightOID(ctx, tx, schema, "projects", ordinary["projects"]); err != nil {
		t.Fatal("transaction remained aborted after missing-table batch", err)
	}
	if err = tx.Commit(); err != nil {
		t.Fatal("recovered read-only transaction failed", err)
	}
}
