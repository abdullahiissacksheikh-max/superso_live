package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"superso.io/core/internal/database"
	dbmigrations "superso.io/core/internal/modules/database/migrations"
)

func TestRuleBaselineCanonicalDefinitions(t *testing.T) {
	if !ruleColumnsMatch(canonicalRuleColumns()) || !ruleConstraintsMatch(canonicalRuleConstraints()) || !ruleIndexesMatch(canonicalRuleIndexes()) {
		t.Fatal("known canonical baseline does not match")
	}
	if ruleBaselineSourceHash() != "39481f22b190b3e4eb73e9fc8173b4e5b4c9e04e07f95ebfe423dcf4fc22ddd7" {
		t.Fatal("embedded canonical source hash unavailable")
	}
	if !canonicalRuleDefault("rules", `'{"write":false,"read":false}'::jsonb`) {
		t.Fatal("same jsonb default lost object semantics")
	}
	if !preflightTableStorageSafe("p", "heap", true, "heap_tableam_handler") {
		t.Fatal("canonical permanent heap rejected")
	}
}

func TestRuleBaselineColumnDrift(t *testing.T) {
	cases := map[string]func([]ruleBaselineColumn){
		"wrong type":              func(v []ruleBaselineColumn) { v[2].Type = "varchar" },
		"nullable version":        func(v []ruleBaselineColumn) { v[4].NotNull = false },
		"changed version default": func(v []ruleBaselineColumn) { v[4].Default = "0" },
		"permissive JSON":         func(v []ruleBaselineColumn) { v[3].Default = `'{"read":true,"write":false}'::jsonb` },
		"missing JSON key":        func(v []ruleBaselineColumn) { v[3].Default = `'{"read":false}'::jsonb` },
		"custom default":          func(v []ruleBaselineColumn) { v[0].Default = "private_function()" },
		"identity":                func(v []ruleBaselineColumn) { v[4].Identity = "a" },
		"generated":               func(v []ruleBaselineColumn) { v[2].Generated = "s" },
		"collation":               func(v []ruleBaselineColumn) { v[2].Collation = "C" },
		"column order":            func(v []ruleBaselineColumn) { v[2].Position = 11 },
		"timestamp precision":     func(v []ruleBaselineColumn) { v[6].Typmod = 0 },
		"read JSON null":          func(v []ruleBaselineColumn) { v[3].Default = `'{"read":null,"write":false}'::jsonb` },
		"write JSON null":         func(v []ruleBaselineColumn) { v[3].Default = `'{"read":false,"write":null}'::jsonb` },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			v := canonicalRuleColumns()
			mutate(v)
			if ruleColumnsMatch(v) {
				t.Fatal("column drift treated as matched")
			}
		})
	}
	if ruleColumnsMatch(canonicalRuleColumns()[:9]) {
		t.Fatal("missing old column accepted")
	}
	if ruleColumnsMatch(append(canonicalRuleColumns(), ruleBaselineColumn{Name: "extra"})) {
		t.Fatal("extra old column accepted")
	}
}

func TestRuleBaselineConstraintDrift(t *testing.T) {
	cases := map[string]func([]ruleBaselineConstraint){
		"PK keys":            func(v []ruleBaselineConstraint) { v[0].Keys = "project_id" },
		"unique columns":     func(v []ruleBaselineConstraint) { v[1].Keys = "project_id" },
		"FK target":          func(v []ruleBaselineConstraint) { v[2].Reference = "other_relation" },
		"FK delete":          func(v []ruleBaselineConstraint) { v[2].Delete = "a" },
		"FK unvalidated":     func(v []ruleBaselineConstraint) { v[2].Validated = false },
		"deferrable":         func(v []ruleBaselineConstraint) { v[2].Deferrable = true },
		"initially deferred": func(v []ruleBaselineConstraint) { v[2].Deferred = true },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			v := canonicalRuleConstraints()
			mutate(v)
			if ruleConstraintsMatch(v) {
				t.Fatal("constraint drift accepted")
			}
		})
	}
}

func TestRuleBaselineIndexDrift(t *testing.T) {
	cases := map[string]func([]ruleBaselineIndex){
		"NULLS NOT DISTINCT": func(v []ruleBaselineIndex) { v[1].NullsNotDistinct = true },
		"invalid":            func(v []ruleBaselineIndex) { v[2].Valid = false },
		"not ready":          func(v []ruleBaselineIndex) { v[2].Ready = false },
		"predicate":          func(v []ruleBaselineIndex) { v[2].Predicate = "(is_deployed = false)" },
		"opclass":            func(v []ruleBaselineIndex) { v[2].Classes = "private.uuid_ops,pg_catalog.bool_ops" },
		"collation":          func(v []ruleBaselineIndex) { v[1].Collations = "-,pg_catalog.C" },
		"included column":    func(v []ruleBaselineIndex) { v[0].AllCount = 2 },
		"sort order":         func(v []ruleBaselineIndex) { v[2].Options = "0 3" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			v := canonicalRuleIndexes()
			mutate(v)
			if ruleIndexesMatch(v) {
				t.Fatal("index drift accepted")
			}
		})
	}
	if ruleIndexesMatch(append(canonicalRuleIndexes(), ruleBaselineIndex{Name: "unknown"})) {
		t.Fatal("unknown index accepted")
	}
}

func TestRuleBaselineAppliedMissingUnsafeNeverReadsData(t *testing.T) {
	// A nil tx is deliberate: each decision must return before any SQL access.
	for name, input := range map[string]struct {
		tables   map[string]preflightTable
		recorded bool
		status   string
	}{
		"recorded": {nil, true, "not_applicable"},
		"missing":  {map[string]preflightTable{}, false, "missing_table"},
		"unsafe":   {map[string]preflightTable{"db_rules": {present: true}, "projects": {present: true}}, false, "unsupported_schema"},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := inspectRuleBaseline(context.Background(), nil, input.tables, input.recorded, false, "pure")
			if err != nil || got.Status != input.status || got.Nonpositive.Count != nil {
				t.Fatal("unsafe/missing/applied baseline returned data proof")
			}
		})
	}
}

// Pure database/sql driver: no sockets/PG/API, and no migration SQL accepted.
// It verifies transaction ordering and count suppression, not PostgreSQL syntax.
type ruleBaselineDriverState struct {
	metadataRows       [][]driver.Value
	metadataArgs       []driver.NamedValue
	metadataError      error
	metadataRowsError  error
	metadataCloseError error
	batchRowsError     error
	batchCloseError    error
	batchRows          [][]driver.Value
	batchArgs          []driver.NamedValue
	batchInTx          bool
	execErrors         map[string]error
	queryError         error

	unsafe             string
	guardError         bool
	queries            []string
	readonly           bool
	limits             int
	committed          bool
	ledgerRead         bool
	executed           []string
	viewPreprobe       bool
	differentOID       bool
	recheckMismatch    bool
	locked             int
	queryBeforeLocks   bool
	lockCode           string
	storage            []driver.Value
	diagnosticFeatures []bool
	projectEnumRows    [][]driver.Value
	safetyBindings     map[string][]driver.NamedValue
}
type ruleBaselineDriver struct{ state *ruleBaselineDriverState }
type ruleBaselineConn struct{ state *ruleBaselineDriverState }
type ruleBaselineTx struct{ state *ruleBaselineDriverState }
type ruleBaselineRows struct {
	terminalError error
	closeError    error
	columns       []string
	values        [][]driver.Value
	at            int
}

var ruleBaselineDriverID atomic.Int64

func (d ruleBaselineDriver) Open(string) (driver.Conn, error) { return &ruleBaselineConn{d.state}, nil }
func (c *ruleBaselineConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("no statements")
}
func (c *ruleBaselineConn) Close() error { return nil }
func (c *ruleBaselineConn) Begin() (driver.Tx, error) {
	return nil, errors.New("explicit read-only options required")
}
func (c *ruleBaselineConn) BeginTx(_ context.Context, o driver.TxOptions) (driver.Tx, error) {
	c.state.readonly = o.ReadOnly && o.Isolation == driver.IsolationLevel(sql.LevelRepeatableRead)
	if !c.state.readonly {
		return nil, errors.New("unsafe transaction")
	}
	return &ruleBaselineTx{c.state}, nil
}
func (t *ruleBaselineTx) Commit() error       { t.state.committed = true; return nil }
func (t *ruleBaselineTx) Rollback() error     { return nil }
func (r *ruleBaselineRows) Columns() []string { return r.columns }
func (r *ruleBaselineRows) Close() error      { return r.closeError }
func (r *ruleBaselineRows) Next(out []driver.Value) error {
	if r.at == len(r.values) {
		if r.terminalError != nil {
			return r.terminalError
		}
		return io.EOF
	}
	copy(out, r.values[r.at])
	r.at++
	return nil
}
func (c *ruleBaselineConn) ExecContext(ctx context.Context, q string, _ []driver.NamedValue) (driver.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.state.executed = append(c.state.executed, q)
	if err := c.state.execErrors[q]; err != nil {
		return nil, err
	}
	if strings.HasPrefix(q, `SAVEPOINT preflight_relation_lock; LOCK TABLE ONLY `) {
		c.state.locked++
		if c.state.lockCode != "" && strings.Contains(q, `"pure"."db_rules"`) {
			return nil, ruleBaselineStateError(c.state.lockCode)
		}
	}
	if q == `SET LOCAL search_path = pg_catalog, "pure", pg_temp` || q == `SAVEPOINT preflight_relation_lock` || q == `ROLLBACK TO SAVEPOINT preflight_relation_lock` || q == `RELEASE SAVEPOINT preflight_relation_lock` || strings.HasPrefix(q, `SAVEPOINT preflight_relation_lock; LOCK TABLE ONLY `) {
		return driver.RowsAffected(0), nil
	}
	if q != `SET LOCAL statement_timeout='5s'` && q != `SET LOCAL lock_timeout='1s'` {
		return nil, errors.New("mutation refused")
	}
	c.state.limits++
	return driver.RowsAffected(0), nil
}

type ruleBaselineStateError string

func (e ruleBaselineStateError) Error() string    { return "private lock diagnostic" }
func (e ruleBaselineStateError) SQLState() string { return string(e) }

func TestRuleBaselineWrongKindLockRollsBackAndCannotCount(t *testing.T) {
	state := &ruleBaselineDriverState{lockCode: "42809"}
	report, err := runStagePreflight(context.Background(), fakeRuleBaselineDB(t, state), "development", preflightCatalog())
	if err != nil {
		t.Fatal(err)
	}
	if c := report.Counts["duplicate_default_rule_groups"]; c.Count != nil || c.Status != "unsupported_schema" {
		t.Fatal("failed lock permitted data count")
	}
	rolled := false
	for _, q := range state.executed {
		if q == `ROLLBACK TO SAVEPOINT preflight_relation_lock` {
			rolled = true
		}
	}
	if !rolled {
		t.Fatal("failed lock did not recover through bounded savepoint")
	}
}

func TestRuleBaselineLockFailureDoesNotFallback(t *testing.T) {
	state := &ruleBaselineDriverState{lockCode: "55P03"}
	_, err := runStagePreflight(context.Background(), fakeRuleBaselineDB(t, state), "development", preflightCatalog())
	if err == nil || err.Error() != "stage preflight schema inventory failed" || state.ledgerRead || state.committed {
		t.Fatal("lock failure did not fail closed with safe error")
	}
}
func (c *ruleBaselineConn) QueryContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.state.queries = append(c.state.queries, q)
	expectedLocks := 4
	if c.state.viewPreprobe || c.state.storage != nil {
		expectedLocks = 3
	}
	if c.state.readonly && c.state.locked < expectedLocks {
		c.state.queryBeforeLocks = true
	}
	if q == `SELECT pg_catalog.current_schema()` {
		return &ruleBaselineRows{columns: []string{"schema"}, values: [][]driver.Value{{"pure"}}}, nil
	}
	nameFromArg := func() string { return strings.Trim(strings.TrimPrefix(args[0].Value.(string), `"pure".`), `"`) }
	oids := map[string]int64{"schema_migrations": 101, "db_rules": 102, "db_collections": 103, "projects": 104}
	if strings.Contains(q, "/* preflight_relation_preprobe_batch */") {
		c.state.batchArgs = append([]driver.NamedValue(nil), args...)
		c.state.batchInTx = c.state.readonly
		if c.state.queryError != nil {
			return nil, c.state.queryError
		}
		r := &ruleBaselineRows{columns: []string{"name", "kind", "oid", "persistence", "method", "builtin", "handler"}, terminalError: c.state.batchRowsError, closeError: c.state.batchCloseError}
		if c.state.batchRows != nil {
			r.values = c.state.batchRows
			return r, nil
		}
		for _, name := range stagePreflightTables {
			kind := ""
			oid := oids[name]
			storage := []driver.Value{"", "", false, ""}
			if oid > 0 {
				kind = "r"
				storage = []driver.Value{"p", "heap", true, "heap_tableam_handler"}
			}
			if c.state.viewPreprobe && name == "db_rules" {
				kind = "v"
			}
			if name == "db_rules" && c.state.storage != nil {
				storage = c.state.storage
			}
			r.values = append(r.values, append([]driver.Value{name, kind, oid}, storage...))
		}
		return r, nil
	}
	if strings.HasPrefix(q, `SELECT pg_catalog.to_regclass($1)::pg_catalog.oid::pg_catalog.int8`) {
		oid := oids[nameFromArg()]
		if c.state.recheckMismatch {
			oid++
		}
		return &ruleBaselineRows{columns: []string{"oid"}, values: [][]driver.Value{{oid}}}, nil
	}
	if strings.Contains(q, "/* preflight_table_metadata_batch */") {
		c.state.metadataArgs = append([]driver.NamedValue(nil), args...)
		if c.state.metadataError != nil {
			return nil, c.state.metadataError
		}
		r := &ruleBaselineRows{columns: []string{"name", "kind", "column", "type", "oid"}, terminalError: c.state.metadataRowsError, closeError: c.state.metadataCloseError}
		if c.state.metadataRows != nil {
			r.values = c.state.metadataRows
			return r, nil
		}
		for _, name := range stagePreflightTables {
			switch name {
			case "schema_migrations":
				r.values = append(r.values, []driver.Value{name, "r", "name", "text", int64(101)})
			case "db_rules":
				oid := int64(102)
				if c.state.differentOID {
					oid++
				}
				for _, col := range canonicalRuleColumns() {
					r.values = append(r.values, []driver.Value{name, "r", col.Name, col.Type, oid})
				}
			case "projects":
				r.values = append(r.values, []driver.Value{name, "r", "id", "uuid", int64(104)})
			case "db_collections":
				r.values = append(r.values, []driver.Value{name, "r", "project_id", "uuid", int64(103)}, []driver.Value{name, "r", "path", "text", int64(103)})
			default:
				r.values = append(r.values, []driver.Value{name, nil, nil, nil, nil})
			}
		}
		return r, nil
	}
	if strings.Contains(q, "/* preflight_project_enums */") {
		columns := make([]string, 27)
		for i := range columns {
			columns[i] = "metadata"
		}
		return &ruleBaselineRows{columns: columns, values: c.state.projectEnumRows}, nil
	}
	if strings.Contains(q, "/* preflight_relation_safety */") {
		if c.state.safetyBindings == nil {
			c.state.safetyBindings = map[string][]driver.NamedValue{}
		}
		c.state.safetyBindings[nameFromArg()] = append([]driver.NamedValue(nil), args...)
		if c.state.guardError {
			return nil, errors.New("private diagnostic postgres://hidden-secret")
		}
		storage := []driver.Value{"p", "heap", true, "heap_tableam_handler"}
		if nameFromArg() == "db_rules" && c.state.storage != nil {
			storage = c.state.storage
		}
		columns := []string{"safe", "persistence", "method", "builtin", "handler"}
		values := append([]driver.Value{nameFromArg() != c.state.unsafe}, storage...)
		for i := range preflightSafetyFeatures {
			columns = append(columns, "feature")
			flag := true
			if i < len(c.state.diagnosticFeatures) {
				flag = c.state.diagnosticFeatures[i]
			}
			values = append(values, flag)
		}
		return &ruleBaselineRows{columns: columns, values: [][]driver.Value{values}}, nil
	}
	if q == `SELECT name FROM ONLY "pure"."schema_migrations" ORDER BY name` {
		c.state.ledgerRead = true
		return &ruleBaselineRows{columns: []string{"name"}}, nil
	}
	if strings.Contains(q, `FROM ONLY "pure"."db_rules"`) {
		return nil, errors.New("UNSAFE DATA COUNT REACHED")
	}
	// Remaining fixed rule005 observations are metadata EXISTS booleans only.
	if strings.HasPrefix(q, "SELECT EXISTS(") {
		return &ruleBaselineRows{columns: []string{"present"}, values: [][]driver.Value{{false}}}, nil
	}
	return nil, errors.New("unexpected query")
}

func TestRuleBaselineLocksBeforeSnapshotAndTrustedResolution(t *testing.T) {
	state := &ruleBaselineDriverState{unsafe: "db_rules"}
	_, err := runStagePreflight(context.Background(), fakeRuleBaselineDB(t, state), "development", preflightCatalog())
	if err != nil {
		t.Fatal(err)
	}
	if state.queryBeforeLocks || state.locked != 4 {
		t.Fatal("RR catalog snapshot preceded fixed relation locks")
	}
	found := false
	for _, q := range state.executed {
		if q == `SET LOCAL search_path = pg_catalog, "pure", pg_temp` {
			found = true
		}
	}
	if !found {
		t.Fatal("operator/type/temp resolution not pinned")
	}
	for _, q := range stagePreflightQueries(`schema"quoted`) {
		for name := range q.required {
			qualified := preflightQualified(`schema"quoted`, name)
			if !strings.Contains(q.sql, `FROM ONLY `+qualified) && !strings.Contains(q.sql, `JOIN ONLY `+qualified) {
				t.Fatal("data input not explicitly schema qualified", name)
			}
		}
	}
}

func TestRuleBaselineViewPreprobeAndReplacedOIDStayUnsupported(t *testing.T) {
	for name, state := range map[string]*ruleBaselineDriverState{"view": {viewPreprobe: true}, "changedOID": {differentOID: true}} {
		t.Run(name, func(t *testing.T) {
			report, err := runStagePreflight(context.Background(), fakeRuleBaselineDB(t, state), "development", preflightCatalog())
			if err != nil {
				t.Fatal(err)
			}
			if c := report.Counts["duplicate_default_rule_groups"]; c.Count != nil || c.Status != "unsupported_schema" {
				t.Fatal("unlocked/replaced relation counted")
			}
			if state.viewPreprobe {
				for _, q := range state.executed {
					if strings.Contains(q, `LOCK TABLE ONLY "pure"."db_rules" IN ACCESS SHARE MODE`) {
						t.Fatal("known view locked recursively")
					}
				}
			}
		})
	}
}

func TestRuleBaselineOIDRecheckFailsBeforeLedgerData(t *testing.T) {
	state := &ruleBaselineDriverState{unsafe: "db_rules", recheckMismatch: true}
	_, err := runStagePreflight(context.Background(), fakeRuleBaselineDB(t, state), "development", preflightCatalog())
	if err == nil || err.Error() != "stage preflight schema inventory failed" || state.ledgerRead {
		t.Fatal("changed resolved OID reached ledger/data read")
	}
}
func fakeRuleBaselineDB(t *testing.T, state *ruleBaselineDriverState) *database.DB {
	t.Helper()
	name := "rule_baseline_pure_" + string(rune('a'+ruleBaselineDriverID.Add(1)))
	sql.Register(name, ruleBaselineDriver{state})
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return &database.DB{DB: db}
}

func TestRuleBaselineUnsafeCountInputsAreSuppressedInSnapshot(t *testing.T) {
	state := &ruleBaselineDriverState{unsafe: "db_rules"}
	report, err := runStagePreflight(context.Background(), fakeRuleBaselineDB(t, state), "development", preflightCatalog())
	if err != nil {
		t.Fatal(err)
	}
	if !state.readonly || state.limits != 2 || !state.committed || !state.ledgerRead {
		t.Fatal("bounded RO snapshot changed")
	}
	for _, name := range []string{"duplicate_default_rule_groups", "duplicate_normalized_rule_groups", "empty_rule_scopes", "nonconcrete_rule_scopes", "orphan_concrete_rule_scopes"} {
		if c := report.Counts[name]; c.Count != nil || c.Status != "unsupported_schema" {
			t.Fatal("unsafe rule count presented as available", name)
		}
	}
	if report.RuleBaseline.Nonpositive.Count != nil {
		t.Fatal("unsafe version count evaluated")
	}
}

func TestRuleBaselineCatalogErrorsAreSanitized(t *testing.T) {
	state := &ruleBaselineDriverState{guardError: true}
	_, err := runStagePreflight(context.Background(), fakeRuleBaselineDB(t, state), "development", preflightCatalog())
	if err == nil || err.Error() != "stage preflight schema inventory failed" || strings.Contains(err.Error(), "secret") {
		t.Fatal("raw catalog diagnostic escaped")
	}
}

func TestRuleBaselineUnsupportedStorageNeverCounts(t *testing.T) {
	cases := map[string][]driver.Value{
		"unlogged":           {"u", "heap", true, "heap_tableam_handler"},
		"custom table AM":    {"p", "private_fixture_am", true, "heap_tableam_handler"},
		"nonbuiltin handler": {"p", "heap", false, "heap_tableam_handler"},
		"different handler":  {"p", "heap", true, "private_fixture_handler"},
	}
	for name, storage := range cases {
		t.Run(name, func(t *testing.T) {
			state := &ruleBaselineDriverState{storage: storage}
			report, err := runStagePreflight(context.Background(), fakeRuleBaselineDB(t, state), "development", preflightCatalog())
			if err != nil {
				t.Fatal(err)
			}
			for _, key := range []string{"duplicate_default_rule_groups", "duplicate_normalized_rule_groups", "empty_rule_scopes", "nonconcrete_rule_scopes", "orphan_concrete_rule_scopes"} {
				v := report.Counts[key]
				if v.Status != "unsupported_schema" || v.Count != nil {
					t.Fatal("unsafe storage reached data COUNT", key)
				}
			}
			if report.RuleBaseline.Status != "unsupported_schema" || report.RuleBaseline.Nonpositive.Count != nil {
				t.Fatal("unsupported storage claimed baseline/version proof")
			}
			for _, q := range state.executed {
				if strings.Contains(q, `LOCK TABLE ONLY "pure"."db_rules" IN ACCESS SHARE MODE`) {
					t.Fatal("known unsupported storage reached LOCK")
				}
			}
		})
	}
}

func TestRuleBaselineReportHasNoDefinitionsOrIdentity(t *testing.T) {
	report, err := inspectRuleBaseline(context.Background(), nil, nil, true, false, "pure")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"gen_random_uuid", "CREATE TABLE", "database_005\"", "postgres://", "historical_equivalent"} {
		if strings.Contains(string(raw), bad) {
			t.Fatal("report exposed definitions or alias claim")
		}
	}
}

// SOURCE ONLY until separate owned-PG GO. Same designated disposable UDS as
// stagePreflightPG, with strict options and failure-retaining cleanup here.
// These cases do not identify actual historical005 or touch a shared stage.
func ruleBaselineCanonicalPG(t *testing.T) *database.DB { return ruleBaselineProjectPG(t, false) }

func ruleBaselineProjectPG(t *testing.T, canonicalProjects bool) *database.DB {
	t.Helper()
	raw := os.Getenv("MGMT_CORE_TEST_DSN")
	if raw == "" {
		t.Skip("explicit owned disposable rule-baseline fixture required")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "postgres" || u.Host != "" || u.User != nil || u.Path != "/prog12_core" || u.Fragment != "" || u.Query().Get("host") != "/Users/abdullahi/Desktop/superso_live/.run/p10/socket" || u.Query().Get("port") != "55510" || u.Query().Get("user") != "postgres" || u.Query().Get("sslmode") != "disable" {
		t.Fatal("refusing nonfixture rule-baseline database")
	}
	for key, values := range u.Query() {
		if len(values) != 1 || (key != "host" && key != "port" && key != "user" && key != "sslmode") {
			t.Fatal("refusing rule-baseline fixture options")
		}
	}
	master, err := database.Connect(raw)
	if err != nil {
		t.Fatal("owned rule-baseline fixture unavailable")
	}
	schema := "rule_baseline_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	quoted := strings.TrimSuffix(preflightQualified(schema, ""), `.""`)
	setupCtx, setupCancel := context.WithTimeout(context.Background(), 5*time.Second)
	_, err = master.ExecContext(setupCtx, `CREATE SCHEMA `+quoted)
	setupCancel()
	if err != nil {
		master.Close()
		t.Fatal("fresh rule-baseline schema unavailable")
	}
	var db *database.DB
	t.Cleanup(func() {
		if db != nil {
			db.Close()
		}
		defer master.Close()
		if t.Failed() {
			t.Logf("retained failed owned rule-baseline schema: %s", schema)
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if _, cleanupErr := master.ExecContext(cleanupCtx, `DROP SCHEMA `+quoted+` CASCADE`); cleanupErr != nil {
			t.Errorf("owned schema cleanup failed; retained: %s", schema)
			return
		}
		var present bool
		if cleanupErr := master.QueryRowContext(cleanupCtx, `SELECT EXISTS(SELECT 1 FROM pg_catalog.pg_namespace WHERE nspname=$1)`, schema).Scan(&present); cleanupErr != nil || present {
			t.Error("owned schema cleanup not verified")
		}
	})
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	db, err = database.Connect(u.String())
	if err != nil {
		t.Fatal("owned schema connection unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if canonicalProjects {
		setupCanonicalProjectEnumFixture(t, ctx, db)
	} else if _, err := db.ExecContext(ctx, `CREATE TABLE projects(id UUID PRIMARY KEY)`); err != nil {
		t.Fatal("fixture project prerequisite failed")
	}
	for _, q := range []string{`CREATE TABLE schema_migrations(name TEXT PRIMARY KEY)`} {
		if _, err := db.ExecContext(ctx, q); err != nil {
			t.Fatal("fixture prerequisites failed", err)
		}
	}
	for _, m := range dbmigrations.All {
		if m.Name == "database_001" || m.Name == "database_002" || m.Name == "database_003" || m.Name == "database_004" {
			if _, err := db.ExecContext(ctx, m.SQL); err != nil {
				t.Fatal("canonical fixture migration failed", err)
			}
			if _, err := db.ExecContext(ctx, `INSERT INTO schema_migrations(name) VALUES($1)`, m.Name); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO schema_migrations(name) VALUES('database_005')`); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestStageRuleBaselinePostgresCanonicalAndVersionCount(t *testing.T) {
	db := ruleBaselineCanonicalPG(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	report, err := runStagePreflight(ctx, db, "development", applicationMigrations())
	if err != nil {
		t.Fatal(err)
	}
	if report.RuleBaseline.Status != "matched" || report.RuleBaseline.Nonpositive.Count == nil || *report.RuleBaseline.Nonpositive.Count != 0 {
		t.Fatal("canonical rule baseline not proven", report.RuleBaseline)
	}
	if len(report.UnexpectedLedgerNames) != 1 || report.UnexpectedLedgerNames[0] != "database_005" || report.RuleRevisionMigration.LedgerRecorded {
		t.Fatal("historical marker was adopted/aliased")
	}
	if _, err = db.ExecContext(ctx, `INSERT INTO projects(id)VALUES('11111111-1111-4111-8111-111111111111'); INSERT INTO db_rules(project_id,version)VALUES('11111111-1111-4111-8111-111111111111',0)`); err != nil {
		t.Fatal(err)
	}
	report, err = runStagePreflight(ctx, db, "development", applicationMigrations())
	if err != nil {
		t.Fatal(err)
	}
	if report.RuleBaseline.Nonpositive.Count == nil || *report.RuleBaseline.Nonpositive.Count != 1 {
		t.Fatal("invalid version was not counted explicitly")
	}
	var marker int
	if err = db.QueryRowContext(ctx, `SELECT count(*) FROM schema_migrations WHERE name='database_005'`).Scan(&marker); err != nil || marker != 1 {
		t.Fatal("readonly comparator changed ledger")
	}
}

func TestStageRuleBaselinePostgresDriftAndUnsafe(t *testing.T) {
	cases := map[string]struct {
		sql    string
		unsafe bool
	}{
		"default":               {`ALTER TABLE db_rules ALTER COLUMN version SET DEFAULT 0`, false},
		"timestamp precision":   {`ALTER TABLE db_rules ALTER COLUMN deployed_at TYPE timestamptz(0)`, false},
		"JSON null default":     {`ALTER TABLE db_rules ALTER COLUMN rules SET DEFAULT '{"read":null,"write":false}'::jsonb`, false},
		"unlogged table":        {`ALTER TABLE db_rules SET UNLOGGED`, true},
		"nullability":           {`ALTER TABLE db_rules ALTER COLUMN version DROP NOT NULL`, false},
		"FK cascade":            {`ALTER TABLE db_rules DROP CONSTRAINT db_rules_project_id_fkey; ALTER TABLE db_rules ADD CONSTRAINT db_rules_project_id_fkey FOREIGN KEY(project_id)REFERENCES projects(id) ON DELETE RESTRICT`, false},
		"unique NULL semantics": {`ALTER TABLE db_rules DROP CONSTRAINT db_rules_project_collection_unique; ALTER TABLE db_rules ADD CONSTRAINT db_rules_project_collection_unique UNIQUE NULLS NOT DISTINCT(project_id,collection)`, false},
		"index method":          {`DROP INDEX idx_db_rules_project; CREATE INDEX idx_db_rules_project ON db_rules USING hash(project_id)`, false},
		"RLS policy":            {`ALTER TABLE db_rules ENABLE ROW LEVEL SECURITY; CREATE POLICY private_fixture_policy ON db_rules USING(false)`, true},
		"inheritance":           {`CREATE TABLE private_fixture_child()INHERITS(db_rules)`, true},
		"user trigger":          {`CREATE FUNCTION private_fixture_trigger()RETURNS trigger LANGUAGE plpgsql AS $$BEGIN RETURN NEW;END$$; CREATE TRIGGER private_fixture_trigger BEFORE UPDATE ON db_rules FOR EACH ROW EXECUTE FUNCTION private_fixture_trigger()`, true},
		"view":                  {`DROP TABLE db_rules; CREATE VIEW db_rules AS SELECT NULL::uuid AS id,NULL::uuid AS project_id,NULL::text AS collection,'{}'::jsonb AS rules,1::int AS version,false AS is_deployed,NULL::timestamptz AS deployed_at,NULL::text AS deployed_by,now() AS created_at,now() AS updated_at`, true},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			db := ruleBaselineCanonicalPG(t)
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			if _, err := db.ExecContext(ctx, test.sql); err != nil {
				t.Fatal("synthetic drift setup failed", err)
			}
			report, err := runStagePreflight(ctx, db, "development", applicationMigrations())
			if err != nil {
				t.Fatal(err)
			}
			if report.RuleBaseline.Status == "matched" || report.RuleBaseline.Nonpositive.Count != nil {
				t.Fatal("drift/unsafe relation claimed qualifying baseline")
			}
			if test.unsafe {
				for _, key := range []string{"duplicate_default_rule_groups", "duplicate_normalized_rule_groups", "empty_rule_scopes", "nonconcrete_rule_scopes", "orphan_concrete_rule_scopes"} {
					v := report.Counts[key]
					if v.Status != "unsupported_schema" || v.Count != nil {
						t.Fatal("unsafe input evaluated by data COUNT", key)
					}
				}
			}
		})
	}
}

func TestStageRuleBaselinePostgresAlreadyAppliedAndTempShadow(t *testing.T) {
	db := ruleBaselineCanonicalPG(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for _, m := range dbmigrations.All {
		if m.Name == "database_005_rule_revisions" {
			if _, err := db.ExecContext(ctx, m.SQL); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO schema_migrations(name)VALUES('database_005_rule_revisions')`); err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(ctx, `CREATE TEMP TABLE db_rules(secret text); CREATE TEMP TABLE schema_migrations(secret text)`); err != nil {
		t.Fatal(err)
	}
	report, err := runStagePreflight(ctx, db, "development", applicationMigrations())
	if err != nil {
		t.Fatal(err)
	}
	if report.RuleBaseline.Status != "not_applicable" || report.RuleBaseline.Nonpositive.Count != nil || !report.RuleRevisionMigration.LedgerRecorded {
		t.Fatal("applied005/temp shadow not distinguished")
	}
	if report.Counts["duplicate_default_rule_groups"].Count == nil {
		t.Fatal("trusted schema relation did not survive temp shadow")
	}
}

func TestRuleBaselineDiagnosticProjectionPreservesGuard(t *testing.T) {
	original := strings.Replace(preflightRelationSafetySQL, "\n/* fixed_safety_diagnostic_projection */", "", 1)
	original = strings.ReplaceAll(original, preflightProjectColumnAllowance, "")
	original = strings.ReplaceAll(original, "(ty.typnamespace<>'pg_catalog'::pg_catalog.regnamespace"+preflightProjectIndexTypeAllowance+")", "ty.typnamespace<>'pg_catalog'::pg_catalog.regnamespace")
	if fmt.Sprintf("%x", sha256.Sum256([]byte(original))) != "f2e1ef6d6b7c96a5d3b2846bcbb7e994d81d4cf3a89cb6728369e51e4e883256" {
		t.Fatal("original eligibility SQL changed")
	}
	predicates := []string{}
	for _, feature := range preflightSafetyFeatures {
		predicates = append(predicates, feature.sql)
	}
	expected := strings.SplitN(strings.TrimPrefix(preflightRelationSafetySQL, "/* preflight_relation_safety */\nSELECT "), ",c.relpersistence", 2)[0]
	normalize := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	if normalize(strings.Join(predicates, " AND ")) != normalize(expected) {
		t.Fatal("diagnostic predicates diverged")
	}
	if strings.Count(preflightRelationSafetySQL, "/* fixed_safety_diagnostic_projection */") != 1 || strings.Contains(preflightRelationInspectionSQL(), "/* fixed_safety_diagnostic_projection */") {
		t.Fatal("projection marker not uniquely expanded")
	}
}
func TestRuleBaselineDiagnosticDoesNotControlEligibility(t *testing.T) {
	flags := make([]bool, len(preflightSafetyFeatures))
	state := &ruleBaselineDriverState{unsafe: "db_rules", diagnosticFeatures: flags}
	report, err := runStagePreflight(context.Background(), fakeRuleBaselineDB(t, state), "development", preflightCatalog())
	if err != nil {
		t.Fatal(err)
	}
	if !report.LedgerCompatible || report.RelationSafety["db_rules"].Safe || report.Counts["duplicate_default_rule_groups"].Count != nil {
		t.Fatal("projection changed authoritative guards")
	}
	if !report.RelationSafety["schema_migrations"].Safe {
		t.Fatal("diagnostic flag changed eligibility")
	}
	if len(report.RelationSafety["db_rules"].Reasons) != len(flags) {
		t.Fatal("fixed reasons missing")
	}
	flags = make([]bool, len(preflightSafetyFeatures))
	for i := range flags {
		flags[i] = true
	}
	got := relationSafetyDiagnostic(false, true, true, true, true, flags)
	if got.Safe || len(got.Reasons) != 1 || got.Reasons[0] != "guard_unsupported" {
		t.Fatal("old rejection became eligible")
	}
}
func TestRuleBaselineFailureDiagnosticSanitization(t *testing.T) {
	canary := "postgres://private-secret@hidden/forbidden"
	got := safePreflightDiagnostic(stagePreflightFailureDiagnostic{Version: canary, Step: canary, Relation: canary, SQLState: canary, Cause: canary, Query: canary})
	encoded, _ := json.Marshal(got)
	if strings.Contains(string(encoded), "private") || got.Version != "fixed_diagnostic_v2" || got.Step != "unknown" || got.Relation != "none" || got.SQLState != "OTHER" || got.Cause != "unavailable" || got.Query != "none" {
		t.Fatal("diagnostic not closed")
	}
	for _, code := range []string{"42501", "55P03", "57014", "42P01", "28P01", "XX000"} {
		err := preflightStepFailure("stage preflight schema inventory failed", "relation_lock", "projects", syntheticPreflightProtocolError{code})
		detail := err.(*stagePreflightStepError).diagnostic
		want := code
		if code == "XX000" {
			want = "OTHER"
		}
		if detail.SQLState != want || detail.Step != "relation_lock" || detail.Relation != "projects" || err.Error() != "stage preflight schema inventory failed" || errors.Unwrap(err) != nil {
			t.Fatal("unsafe failure detail")
		}
		if preflightStepFailure("outer", "aggregate", "none", err) != err {
			t.Fatal("precise inner step lost")
		}
	}
	state := &ruleBaselineDriverState{guardError: true}
	_, err := runStagePreflight(context.Background(), fakeRuleBaselineDB(t, state), "development", preflightCatalog())
	detail, ok := err.(*stagePreflightStepError)
	if !ok || detail.diagnostic.Step != "relation_safety" || detail.diagnostic.Relation != "schema_migrations" || detail.diagnostic.SQLState != "UNAVAILABLE" {
		t.Fatal("actual failing step missing")
	}
}

func TestRuleBaselineFailureCauseClassification(t *testing.T) {
	for _, item := range []struct {
		name, kind, state string
		err               error
	}{
		{"absent", "unavailable", "UNAVAILABLE", nil},
		{"deadline", "deadline", "UNAVAILABLE", fmt.Errorf("SENSITIVE_CANARY: %w", context.DeadlineExceeded)},
		{"cancelled", "cancelled", "UNAVAILABLE", fmt.Errorf("SENSITIVE_CANARY: %w", context.Canceled)},
		{"no_rows", "no_rows", "UNAVAILABLE", fmt.Errorf("SENSITIVE_CANARY: %w", sql.ErrNoRows)},
		{"protocol", "sqlstate", "57014", syntheticPreflightProtocolError{"57014"}},
		{"unknown_protocol", "sqlstate", "OTHER", syntheticPreflightProtocolError{"SENSITIVE_CANARY"}},
		{"other", "other", "UNAVAILABLE", errors.New("SENSITIVE_CANARY postgres://private-secret")},
	} {
		t.Run(item.name, func(t *testing.T) {
			err := preflightStepFailure("stage preflight aggregate inventory failed", "aggregate", "db_rules", item.err)
			detail := err.(*stagePreflightStepError).diagnostic
			if detail.Cause != item.kind || detail.SQLState != item.state || detail.Version != "fixed_diagnostic_v2" || detail.Query != "none" {
				t.Fatal("cause classification lost fixed semantics")
			}
			encoded, e := json.Marshal(detail)
			if e != nil || strings.Contains(string(encoded), "CANARY") || strings.Contains(string(encoded), "secret") || errors.Unwrap(err) != nil {
				t.Fatal("cause retained confidential error content")
			}
		})
	}
}

func TestRuleBaselineAggregateQueryDiagnostic(t *testing.T) {
	for _, query := range stagePreflightQueries("public") {
		t.Run(query.name, func(t *testing.T) {
			err := preflightAggregateFailure(query.name, "db_rules", context.DeadlineExceeded)
			detail := err.(*stagePreflightStepError).diagnostic
			if detail.Query != query.name || detail.Cause != "deadline" || detail.Step != "aggregate" || detail.Relation != "db_rules" || detail.SQLState != "UNAVAILABLE" || err.Error() != "stage preflight aggregate inventory failed" {
				t.Fatal("canonical query identity or cause was not preserved")
			}
		})
	}
	unknown := preflightAggregateFailure("postgres://SENSITIVE_CANARY", "SENSITIVE_CANARY", errors.New("SENSITIVE_CANARY"))
	detail := unknown.(*stagePreflightStepError).diagnostic
	encoded, _ := json.Marshal(detail)
	if detail.Query != "none" || detail.Relation != "none" || strings.Contains(string(encoded), "CANARY") {
		t.Fatal("caller label leaked into query metadata")
	}
}

func TestRuleBaselineAggregateKeepsInnerFailure(t *testing.T) {
	inner := preflightStepFailure("stage preflight schema inventory failed", "relation_lock", "db_rules", context.Canceled)
	if preflightAggregateFailure("orphan_concrete_rule_scopes", "none", inner) != inner {
		t.Fatal("aggregate wrapper replaced precise inner failure")
	}
	detail := inner.(*stagePreflightStepError).diagnostic
	if detail.Cause != "cancelled" || detail.Step != "relation_lock" || detail.Query != "none" {
		t.Fatal("inner diagnostic was mutated")
	}
}

func TestRuleBaselineLockFailureHasFixedDiagnostic(t *testing.T) {
	state := &ruleBaselineDriverState{lockCode: "42501"}
	_, err := runStagePreflight(context.Background(), fakeRuleBaselineDB(t, state), "development", preflightCatalog())
	detail, ok := err.(*stagePreflightStepError)
	if !ok || err.Error() != "stage preflight schema inventory failed" || detail.diagnostic.Step != "relation_lock" || detail.diagnostic.Relation != "db_rules" || detail.diagnostic.SQLState != "42501" {
		t.Fatal("lock failure lost safe precise metadata")
	}
	if state.committed || state.ledgerRead {
		t.Fatal("failed lock continued snapshot")
	}
}
