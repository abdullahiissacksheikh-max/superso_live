package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func canonicalCatalogConstraint(v ruleBaselineConstraint) ruleBaselineCatalogConstraint {
	count := 1
	if v.Kind == "u" {
		count = 2
	}
	return ruleBaselineCatalogConstraint{ruleBaselineConstraint: v, Enforced: true, Local: true, NoInherit: v.Kind != "n", KeyCount: count, ParentFree: true, DomainFree: true, Ordinary: true, KeyShape: true, AttributesSafe: true, AuxiliarySafe: true}
}
func canonicalCatalogConstraints(major int) []ruleBaselineCatalogConstraint {
	rows := []ruleBaselineCatalogConstraint{}
	for _, v := range canonicalRuleConstraints() {
		rows = append(rows, canonicalCatalogConstraint(v))
	}
	if major == 18 {
		for _, c := range canonicalRuleColumns() {
			if c.NotNull {
				rows = append(rows, canonicalCatalogConstraint(ruleBaselineConstraint{Name: "SENSITIVE_CANARY_" + c.Name, Kind: "n", Keys: c.Name, Validated: true}))
			}
		}
	}
	return rows
}
func TestNotNullCatalogMajorAndSQLAreClosed(t *testing.T) {
	for _, tc := range []struct {
		major, features int
		want            bool
	}{{15, 0, true}, {16, 0, true}, {17, 0, true}, {18, 2, true}, {18, 0, false}, {18, 1, false}, {18, 3, false}, {17, 2, false}, {16, 1, false}, {14, 0, false}, {19, 2, false}, {0, 0, false}} {
		if ruleConstraintCatalogSupported(tc.major, tc.features) != tc.want {
			t.Fatal("catalog major/feature shape not closed", tc)
		}
	}
	for _, major := range []int{15, 16, 17} {
		q := ruleConstraintCatalogSQL(major)
		if q == "" || strings.Contains(q, "c.conenforced") || strings.Contains(q, "c.conperiod") || !strings.Contains(q, ",true,false,") {
			t.Fatal("legacy SQL references unavailable columns")
		}
	}
	if q := ruleConstraintCatalogSQL(18); !strings.Contains(q, ",c.conenforced,c.conperiod,") {
		t.Fatal("PG18 enforcement/period not projected")
	}
	if ruleConstraintCatalogSQL(19) != "" || ruleConstraintCatalogSQL(14) != "" {
		t.Fatal("unknown engine got SQL")
	}
	for _, anchor := range []string{"c.conislocal,c.connoinherit,c.coninhcount", "pg_catalog.cardinality(c.conkey)", "c.conparentid=0,c.contypid=0", "own.relnamespace=c.connamespace", "own.relkind='r' AND NOT own.relispartition", "pg_catalog.array_ndims(c.conkey)=1", "pg_catalog.array_lower(c.conkey,1)=1", "a.attnum IS NULL OR a.attnum<=0 OR a.attisdropped OR NOT a.attislocal OR a.attinhcount<>0", "c.contype='n' AND NOT a.attnotnull", "c.conbin IS NULL AND c.conexclop IS NULL AND c.confdelsetcols IS NULL", "pg_catalog.cardinality(c.confkey)=1", "c.conpfeqop=ARRAY['pg_catalog.=(pg_catalog.uuid,pg_catalog.uuid)'::pg_catalog.regoperator]", "c.conppeqop=ARRAY[", "c.conffeqop=ARRAY[", "c.contype='n' AND c.conindid=0"} {
		if !strings.Contains(ruleConstraintCatalogSQL(18), anchor) {
			t.Fatal("semantic catalog evidence missing", anchor)
		}
	}
}
func TestNotNullCanonicalBijectionAndLegacy(t *testing.T) {
	for _, major := range []int{15, 16, 17, 18} {
		rows := canonicalCatalogConstraints(major)
		before := append([]ruleBaselineCatalogConstraint(nil), rows...)
		matched, d := qualifyRuleConstraintCatalog(major, rows)
		if !matched || len(d.Missing) != 0 || len(d.Mismatches) != 0 || len(d.ExtraKinds) != 0 || len(d.NotNullMissing) != 0 || len(d.Semantics) != 0 || !reflect.DeepEqual(rows, before) {
			t.Fatal("canonical representation rejected or mutated", major, d)
		}
	}
	if matched, _ := qualifyRuleConstraintCatalog(18, canonicalCatalogConstraints(16)); matched {
		t.Fatal("seven missing NOT NULL rows accepted")
	}
	if matched, d := qualifyRuleConstraintCatalog(16, canonicalCatalogConstraints(18)); matched || d.ExtraKinds["not_null"] != 7 {
		t.Fatal("legacy engine broadly skipped not-null kind")
	}
	if matched, _ := qualifyRuleConstraintCatalog(19, canonicalCatalogConstraints(18)); matched {
		t.Fatal("future major inferred supported")
	}
}
func TestNotNullMissingDuplicateUnknownNeverNormalize(t *testing.T) {
	for i := 3; i < 10; i++ {
		rows := canonicalCatalogConstraints(18)
		label := "not_null_" + rows[i].Keys
		rows = append(rows[:i], rows[i+1:]...)
		ok, d := qualifyRuleConstraintCatalog(18, rows)
		if ok || !reflect.DeepEqual(d.NotNullMissing, []string{label}) {
			t.Fatal("missing canonical NOT NULL column accepted", label)
		}
	}
	rows := canonicalCatalogConstraints(18)
	rows = append(rows, rows[3])
	ok, d := qualifyRuleConstraintCatalog(18, rows)
	if ok || d.ExtraKinds["not_null"] != 2 || !reflect.DeepEqual(d.Semantics["not_null_id"], []string{"duplicate"}) || !reflect.DeepEqual(d.NotNullMissing, []string{"not_null_id"}) {
		t.Fatal("duplicate column representation accepted or hidden", d)
	}
	for _, key := range []string{"collection", "deployed_at", "SENSITIVE_CANARY", "id,project_id", ""} {
		rows := canonicalCatalogConstraints(18)
		rows[3].Keys = key
		ok, d := qualifyRuleConstraintCatalog(18, rows)
		encoded, err := json.Marshal(d)
		if ok || err != nil || d.ExtraKinds["not_null"] != 1 || !reflect.DeepEqual(d.NotNullMissing, []string{"not_null_id"}) || strings.Contains(string(encoded), "SENSITIVE_CANARY") {
			t.Fatal("nullable/unknown/multikey not-null representation accepted or leaked", d)
		}
	}
}
func TestNotNullAndCoreHostileSemantics(t *testing.T) {
	mutations := map[string]func(*ruleBaselineCatalogConstraint){
		"unenforced": func(v *ruleBaselineCatalogConstraint) { v.Enforced = false }, "period": func(v *ruleBaselineCatalogConstraint) { v.Period = true },
		"not local": func(v *ruleBaselineCatalogConstraint) { v.Local = false }, "inherited": func(v *ruleBaselineCatalogConstraint) { v.Inherited = 1 }, "parent": func(v *ruleBaselineCatalogConstraint) { v.ParentFree = false }, "domain": func(v *ruleBaselineCatalogConstraint) { v.DomainFree = false },
		"nonordinary": func(v *ruleBaselineCatalogConstraint) { v.Ordinary = false }, "inheritability": func(v *ruleBaselineCatalogConstraint) { v.NoInherit = !v.NoInherit }, "bad array": func(v *ruleBaselineCatalogConstraint) { v.KeyShape = false }, "wrong cardinality": func(v *ruleBaselineCatalogConstraint) { v.KeyCount++ }, "dropped nullable inherited attribute": func(v *ruleBaselineCatalogConstraint) { v.AttributesSafe = false }, "special auxiliary": func(v *ruleBaselineCatalogConstraint) { v.AuxiliarySafe = false },
	}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			for i := 0; i < 10; i++ {
				rows := canonicalCatalogConstraints(18)
				mutate(&rows[i])
				ok, d := qualifyRuleConstraintCatalog(18, rows)
				if ok || len(d.Semantics) == 0 {
					t.Fatal("degraded constraint semantics admitted or unreported", i, d)
				}
				if i >= 3 && d.ExtraKinds["not_null"] != 1 {
					t.Fatal("degraded NOT NULL row hidden")
				}
				if i < 3 {
					legacy := canonicalCatalogConstraints(16)
					mutate(&legacy[i])
					if ok, _ := qualifyRuleConstraintCatalog(16, legacy); ok {
						t.Fatal("legacy core semantics weakened")
					}
				}
			}
		})
	}
	for name, mutate := range map[string]func(*ruleBaselineCatalogConstraint){"not validated": func(v *ruleBaselineCatalogConstraint) { v.Validated = false }, "deferred": func(v *ruleBaselineCatalogConstraint) { v.Deferred = true }, "deferrable": func(v *ruleBaselineCatalogConstraint) { v.Deferrable = true }, "reference": func(v *ruleBaselineCatalogConstraint) { v.Reference = "SENSITIVE_CANARY" }} {
		t.Run(name, func(t *testing.T) {
			for i := 0; i < 10; i++ {
				rows := canonicalCatalogConstraints(18)
				mutate(&rows[i])
				ok, d := qualifyRuleConstraintCatalog(18, rows)
				if ok {
					t.Fatal("degraded definition accepted")
				}
				if i >= 3 && (d.ExtraKinds["not_null"] != 1 || len(d.Semantics) == 0) {
					t.Fatal("degraded not-null definition hidden")
				}
			}
		})
	}
}
func TestNotNullExtraConstraintsAndPrivacyStayClosed(t *testing.T) {
	rows := canonicalCatalogConstraints(18)
	for _, kind := range []string{"c", "p", "u", "f", "SENSITIVE_CANARY"} {
		extra := canonicalCatalogConstraint(ruleBaselineConstraint{Name: "SENSITIVE_CANARY", Kind: kind, Keys: "SENSITIVE_CANARY"})
		actual := append(append([]ruleBaselineCatalogConstraint(nil), rows...), extra)
		ok, d := qualifyRuleConstraintCatalog(18, actual)
		first, _ := json.Marshal(d)
		for i, j := 0, len(actual)-1; i < j; i, j = i+1, j-1 {
			actual[i], actual[j] = actual[j], actual[i]
		}
		_, reverse := qualifyRuleConstraintCatalog(18, actual)
		second, _ := json.Marshal(reverse)
		if ok || string(first) != string(second) || strings.Contains(string(first), "SENSITIVE_CANARY") {
			t.Fatal("extra constraint admitted, order unstable or raw metadata leaked")
		}
	}
	duplicate := rows[3]
	duplicate.Validated = false
	rows = append(rows, duplicate)
	_, d := qualifyRuleConstraintCatalog(18, rows)
	first, _ := json.Marshal(d)
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	_, d = qualifyRuleConstraintCatalog(18, rows)
	second, _ := json.Marshal(d)
	if string(first) != string(second) {
		t.Fatal("degraded duplicate ordering unstable")
	}
}

// Pure SQL scanner fixture; no socket/API/migration. Exercises fixed version
// selection and all 23 row projections in the real inspection call site.
type notNullCatalogDriver struct {
	major, features int
	state           *ruleBaselineDriverState
}
type notNullCatalogConn struct {
	*ruleBaselineConn
	major, features int
}

func (d notNullCatalogDriver) Open(string) (driver.Conn, error) {
	return &notNullCatalogConn{ruleBaselineConn: &ruleBaselineConn{d.state}, major: d.major, features: d.features}, nil
}
func (c *notNullCatalogConn) QueryContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.state.queries = append(c.state.queries, q)
	rows := [][]driver.Value{}
	switch {
	case strings.Contains(q, "current_setting('server_version_num')"):
		rows = [][]driver.Value{{true, int64(c.major), int64(c.features)}}
	case strings.HasPrefix(q, "SELECT NOT EXISTS(SELECT 1 FROM pg_catalog.pg_attrdef"):
		rows = [][]driver.Value{{true}}
	case strings.HasPrefix(q, "SELECT a.attname,COALESCE(t.typname"):
		for _, v := range canonicalRuleColumns() {
			rows = append(rows, []driver.Value{v.Name, v.Type, int64(v.Typmod), int64(v.Position), v.NotNull, v.Identity, v.Generated, v.Collation, v.Default})
		}
	case q == ruleConstraintCatalogSQL(c.major):
		for _, v := range canonicalCatalogConstraints(c.major) {
			rows = append(rows, []driver.Value{v.Name, v.Kind, v.Keys, v.Reference, v.ReferenceKeys, v.Delete, v.Update, v.Match, v.Validated, v.Deferrable, v.Deferred, v.Enforced, v.Period, v.Local, v.NoInherit, int64(v.Inherited), int64(v.KeyCount), v.ParentFree, v.DomainFree, v.Ordinary, v.KeyShape, v.AttributesSafe, v.AuxiliarySafe})
		}
	case strings.HasPrefix(q, "SELECT c.relname,i.indkey"):
		for _, v := range canonicalRuleIndexes() {
			rows = append(rows, []driver.Value{v.Name, v.Keys, v.Classes, v.Collations, v.Options, v.Predicate, v.Unique, v.Primary, v.Valid, v.Ready, v.Live, v.NullsNotDistinct, int64(v.KeysCount), int64(v.AllCount)})
		}
	case strings.HasPrefix(q, "SELECT count(*) FROM pg_catalog.pg_index"):
		rows = [][]driver.Value{{int64(4)}}
	case strings.HasPrefix(q, `SELECT count(*) FROM ONLY "pure"."db_rules"`):
		rows = [][]driver.Value{{int64(0)}}
	default:
		return c.ruleBaselineConn.QueryContext(ctx, q, args)
	}
	columns := make([]string, len(rows[0]))
	return &ruleBaselineRows{columns: columns, values: rows}, nil
}
func TestNotNullInspectionSQLSelectionAndCountGate(t *testing.T) {
	for _, tc := range []struct {
		major, features int
		matched         bool
	}{{16, 0, true}, {18, 2, true}, {18, 1, false}, {19, 2, false}} {
		t.Run(string(rune('a'+tc.major))+string(rune('a'+tc.features)), func(t *testing.T) {
			state := &ruleBaselineDriverState{}
			name := "not_null_pure_" + string(rune('a'+ruleBaselineDriverID.Add(1)))
			sql.Register(name, notNullCatalogDriver{tc.major, tc.features, state})
			db, err := sql.Open(name, "")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			tx, err := db.BeginTx(context.Background(), &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()
			tables := map[string]preflightTable{"db_rules": {present: true, safe: true}, "projects": {present: true, safe: true, supported: true, columns: map[string]string{"id": "uuid"}}}
			got, err := inspectRuleBaseline(context.Background(), tx, tables, false, true, "pure")
			if err != nil {
				t.Fatal(err)
			}
			if got.ConstraintCatalogMajor != tc.major {
				t.Fatal("bounded major not captured")
			}
			if tc.matched {
				if got.Status != "matched" || got.Nonpositive.Count == nil || got.ConstraintDifferences != nil || len(state.queries) != 7 {
					t.Fatal("canonical branch/call count changed", got, len(state.queries))
				}
			} else if got.Status != "unsupported_schema" || got.Nonpositive.Count != nil || len(state.queries) != 1 {
				t.Fatal("unsupported feature shape reached definitions/data")
			}
		})
	}
}

// Authored only: strict existing P10 helper remains untouched. Repository P10
// is qualified PG16; new engine behavior requires separate PG18 acceptance.
func TestStageNotNullCompatibilityPostgresLegacy(t *testing.T) {
	db := ruleBaselineProjectPG(t, false)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	report, err := runStagePreflight(ctx, db, "development", applicationMigrations())
	if err != nil || report.RuleBaseline.ConstraintCatalogMajor != 16 || report.RuleBaseline.Status != "matched" || report.RuleBaseline.ConstraintDifferences != nil || report.RuleBaseline.Nonpositive.Count == nil {
		t.Fatal("PG16 canonical behavior not preserved", err)
	}
}
