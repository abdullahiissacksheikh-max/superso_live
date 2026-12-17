package main

import (
	"context"
	"crypto/sha256"
	"database/sql/driver"
	"encoding/hex"
	"encoding/json"
	"regexp"
	"strings"
	"testing"
	"time"

	"superso.io/core/internal/database"
	projectmigrations "superso.io/core/internal/modules/project/migrations"
)

func canonicalProjectEnumMetadata(index int) preflightProjectEnum {
	want := canonicalProjectEnums[index]
	return preflightProjectEnum{relationOID: 100, typeOID: int64(200 + index), column: want.column, schema: "fixture", name: want.name, kind: "e", category: "E", length: 4, byValue: true, defined: true, alignment: "i", storage: "p", delimiter: ",", typmod: -1, attributeTypmod: -1, noDefaults: true, builtinIO: true, noHooks: true, labels: append([]string(nil), want.labels...)}
}
func TestProjectEnumExactCanonicalMetadata(t *testing.T) {
	if len(projectmigrations.All) != 1 {
		t.Fatal("canonical project001 source catalog changed")
	}
	sourceHash := sha256.Sum256([]byte(projectmigrations.All[0].SQL))
	if hex.EncodeToString(sourceHash[:]) != "4f6e0bd2bd6f6e689da1ddf3a5bfd07bb0f44954eaaccba91247d6567db48b73" {
		t.Fatal("canonical project001 source anchor changed")
	}
	for i := range canonicalProjectEnums {
		value := canonicalProjectEnumMetadata(i)
		if !value.matches("fixture", i) {
			t.Fatal("canonical enum feature rejected")
		}
		for j := range canonicalProjectEnums {
			if j != i && value.matches("fixture", j) {
				t.Fatal("enum admitted for wrong column")
			}
		}
	}
}
func TestProjectEnumMetadataDriftIsRejected(t *testing.T) {
	cases := map[string]func(*preflightProjectEnum){
		"table oid": func(v *preflightProjectEnum) { v.relationOID = 0 }, "type oid": func(v *preflightProjectEnum) { v.typeOID = 0 },
		"column": func(v *preflightProjectEnum) { v.column = "other" }, "schema": func(v *preflightProjectEnum) { v.schema = "elsewhere" }, "type name": func(v *preflightProjectEnum) { v.name = "other" },
		"domain": func(v *preflightProjectEnum) { v.kind = "d" }, "array": func(v *preflightProjectEnum) { v.category = "A" }, "base": func(v *preflightProjectEnum) { v.base = 123 },
		"length": func(v *preflightProjectEnum) { v.length = -1 }, "by value": func(v *preflightProjectEnum) { v.byValue = false }, "undefined": func(v *preflightProjectEnum) { v.defined = false }, "preferred": func(v *preflightProjectEnum) { v.preferred = true },
		"align": func(v *preflightProjectEnum) { v.alignment = "d" }, "storage": func(v *preflightProjectEnum) { v.storage = "x" }, "delimiter": func(v *preflightProjectEnum) { v.delimiter = ";" },
		"type typmod": func(v *preflightProjectEnum) { v.typmod = 0 }, "dimensions": func(v *preflightProjectEnum) { v.dimensions = 1 }, "attribute typmod": func(v *preflightProjectEnum) { v.attributeTypmod = 0 }, "attribute array": func(v *preflightProjectEnum) { v.attributeDimensions = 1 },
		"not null type": func(v *preflightProjectEnum) { v.notNull = true }, "type default": func(v *preflightProjectEnum) { v.noDefaults = false }, "IO identity": func(v *preflightProjectEnum) { v.builtinIO = false }, "custom hooks": func(v *preflightProjectEnum) { v.noHooks = false },
		"relation type": func(v *preflightProjectEnum) { v.relationType = 123 }, "element": func(v *preflightProjectEnum) { v.element = 123 }, "collation": func(v *preflightProjectEnum) { v.collation = 123 },
		"label": func(v *preflightProjectEnum) { v.labels[0] = "wrong" }, "extra label": func(v *preflightProjectEnum) { v.labels = append(v.labels, "extra") }, "missing label": func(v *preflightProjectEnum) { v.labels = v.labels[:1] }, "label order": func(v *preflightProjectEnum) { v.labels[0], v.labels[1] = v.labels[1], v.labels[0] },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			v := canonicalProjectEnumMetadata(0)
			mutate(&v)
			if v.matches("fixture", 0) {
				t.Fatal("drifted metadata accepted")
			}
		})
	}
}
func TestProjectEnumSQLUsesExactBuiltinIOAndNarrowOIDAllowance(t *testing.T) {
	for _, identity := range []string{"enum_in(cstring,oid)", "enum_out(anyenum)", "enum_recv(internal,oid)", "enum_send(anyenum)"} {
		if !strings.Contains(preflightProjectEnumsSQL, "'pg_catalog."+identity+"'::pg_catalog.regprocedure") {
			t.Fatal("IO signature not pinned")
		}
	}
	for _, hook := range []string{"t.typmodin=0", "t.typmodout=0", "t.typanalyze=0", "t.typsubscript=0"} {
		if !strings.Contains(preflightProjectEnumsSQL, hook) {
			t.Fatal("custom hook not rejected")
		}
	}
	if strings.Count(preflightRelationSafetySQL, preflightProjectColumnAllowance) != 1 || strings.Count(preflightRelationSafetySQL, preflightProjectIndexTypeAllowance) != 1 {
		t.Fatal("type exception scope changed")
	}
	for _, want := range []string{"a.attname='environment' AND t.oid=$3", "a.attname='status' AND t.oid=$4", "a.attname='color' AND t.oid=$5", "a.attname='region' AND t.oid=$6", "c.oid=$7"} {
		if !strings.Contains(preflightProjectColumnAllowance, want) {
			t.Fatal("column/OID pairing missing")
		}
	}
	if preflightColumnsMatch(preflightTable{present: true, supported: true, columns: map[string]string{"status": "project_status"}}, map[string]string{"status": "string"}) {
		t.Fatal("enum globally coerced into string/TTL family")
	}
}

// Owned disposable fixture only. This executes the actual embedded project001
// unchanged. The schema-local synthetic UUID-default adapter only binds its
// prerequisite; every seeded UUID is explicit, so the adapter never executes.
// This is NOT uuid-ossp/extension or full production-schema equivalence.
func setupCanonicalProjectEnumFixture(t *testing.T, ctx context.Context, db *database.DB) {
	t.Helper()
	for _, query := range []string{
		`CREATE TABLE admins(id UUID PRIMARY KEY)`,
		`CREATE FUNCTION uuid_generate_v4() RETURNS uuid LANGUAGE SQL AS 'SELECT pg_catalog.gen_random_uuid()'`,
	} {
		if _, err := db.ExecContext(ctx, query); err != nil {
			t.Fatal("owned canonical project prerequisite failed")
		}
	}
	if len(projectmigrations.All) != 1 || projectmigrations.All[0].Name != "project_001_create_projects_table" {
		t.Fatal("canonical project fixture source changed")
	}
	if _, err := db.ExecContext(ctx, projectmigrations.All[0].SQL); err != nil {
		t.Fatal("canonical project001 fixture failed")
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO admins(id)VALUES('11111111-1111-4111-8111-111111111111'); INSERT INTO projects(id,developer_id,name,slug)VALUES('22222222-2222-4222-8222-222222222222','11111111-1111-4111-8111-111111111111','fixture','fixture')`); err != nil {
		t.Fatal("explicit UUID fixture seeds failed")
	}
}
func TestStageProjectEnumsPostgresCanonical(t *testing.T) {
	db := ruleBaselineProjectPG(t, true)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if _, err := db.ExecContext(ctx, `INSERT INTO db_rules(id,project_id,collection,version)VALUES('33333333-3333-4333-8333-333333333333','22222222-2222-4222-8222-222222222222','fixture',1)`); err != nil {
		t.Fatal("owned rule seed failed")
	}
	report, err := runStagePreflight(ctx, db, "development", applicationMigrations())
	if err != nil {
		t.Fatal(err)
	}
	if !report.RelationSafety["projects"].Safe || report.RuleBaseline.Status != "matched" || report.RuleBaseline.Nonpositive.Count == nil || *report.RuleBaseline.Nonpositive.Count != 0 {
		t.Fatal("canonical project enums did not qualify exact rule baseline")
	}
	if report.Counts["orphan_concrete_rule_scopes"].Count == nil || *report.Counts["orphan_concrete_rule_scopes"].Count != 1 {
		t.Fatal("safe orphan count unavailable")
	}
	if len(report.UnexpectedLedgerNames) != 1 || report.UnexpectedLedgerNames[0] != "database_005" || report.RuleRevisionMigration.LedgerRecorded {
		t.Fatal("old005 was identified/adopted")
	}
	t.Logf("canonical_project001_sha256=%x synthetic_uuid_default_adapter=true explicit_uuid_seeds=true", sha256.Sum256([]byte(projectmigrations.All[0].SQL)))
}
func TestStageProjectEnumsPostgresDrift(t *testing.T) {
	cases := map[string]string{
		"extra label":             `ALTER TYPE project_status ADD VALUE 'other'`,
		"wrong label":             `ALTER TYPE project_status RENAME VALUE 'active' TO 'other'`,
		"wrong order":             `ALTER TYPE project_status RENAME TO old_project_status; CREATE TYPE project_status AS ENUM('archived','active','suspended'); ALTER TABLE projects ALTER COLUMN status DROP DEFAULT; ALTER TABLE projects ALTER COLUMN status TYPE project_status USING(status::text::project_status)`,
		"wrong namespace":         "",
		"wrong column":            `ALTER TABLE projects RENAME COLUMN status TO unrelated_status`,
		"domain":                  `ALTER TABLE projects ALTER COLUMN status DROP DEFAULT; CREATE DOMAIN fixture_status AS project_status; ALTER TABLE projects ALTER COLUMN status TYPE fixture_status USING status::fixture_status`,
		"array":                   `ALTER TABLE projects ALTER COLUMN status DROP DEFAULT; ALTER TABLE projects ALTER COLUMN status TYPE project_status[] USING ARRAY[status]`,
		"arbitrary type":          `CREATE TYPE fixture_unrelated AS ENUM('active'); ALTER TABLE projects ADD COLUMN unrelated fixture_unrelated`,
		"unsafe index dependency": `CREATE FUNCTION fixture_project_expression(uuid)RETURNS uuid LANGUAGE SQL IMMUTABLE AS 'SELECT $1'; CREATE INDEX fixture_unsafe_project_index ON projects(fixture_project_expression(id))`,
	}
	for name, statement := range cases {
		t.Run(name, func(t *testing.T) {
			db := ruleBaselineProjectPG(t, true)
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			// Namespace drift uses only newly owned namespaces and failure-retaining
			// cleanup. No custom function/default/IO is invoked by preflight.
			if name == "wrong namespace" {
				var schema string
				if err := db.QueryRowContext(ctx, `SELECT pg_catalog.current_schema()`).Scan(&schema); err != nil || !regexp.MustCompile(`^rule_baseline_[0-9a-f]{32}$`).MatchString(schema) {
					t.Fatal("owned schema metadata unavailable")
				}
				otherSchema := schema + "_enum_other"
				quoted := strings.TrimSuffix(preflightQualified(otherSchema, ""), `.""`)
				if _, err := db.ExecContext(ctx, `CREATE SCHEMA `+quoted); err != nil {
					t.Fatal("owned auxiliary enum namespace unavailable")
				}
				t.Cleanup(func() {
					if t.Failed() {
						t.Log("retained failed auxiliary owned enum namespace")
						return
					}
					cleanup, cancel := context.WithTimeout(context.Background(), 3*time.Second)
					defer cancel()
					if _, err := db.ExecContext(cleanup, `DROP SCHEMA `+quoted+` CASCADE`); err != nil {
						t.Error("owned auxiliary enum namespace cleanup failed")
						return
					}
					var present bool
					if err := db.QueryRowContext(cleanup, `SELECT EXISTS(SELECT 1 FROM pg_catalog.pg_namespace WHERE nspname=$1)`, otherSchema).Scan(&present); err != nil || present {
						t.Error("owned auxiliary enum namespace cleanup unverified")
					}
				})
				statement = `ALTER TYPE project_status SET SCHEMA ` + quoted
			}
			if _, err := db.ExecContext(ctx, statement); err != nil {
				t.Fatal("owned enum drift setup failed")
			}
			report, err := runStagePreflight(ctx, db, "development", applicationMigrations())
			if err != nil {
				t.Fatal(err)
			}
			if report.RelationSafety["projects"].Safe || report.RuleBaseline.Status == "matched" || report.RuleBaseline.Nonpositive.Count != nil {
				t.Fatal("drifted project type/index claimed safe data proof")
			}
			expectedReason := "column_type_nonbuiltin"
			if name == "unsafe index dependency" {
				expectedReason = "index_dependency_nonbuiltin"
			}
			found := false
			for _, reason := range report.RelationSafety["projects"].Reasons {
				if reason == expectedReason {
					found = true
				}
			}
			if !found {
				t.Fatal("expected fixed unsafe-feature reason absent")
			}
			// This scope affects projects eligibility only; independently safe rule and
			// collection counts keep their original behavior.
			if count := report.Counts["orphan_concrete_rule_scopes"]; count.Count == nil || *count.Count != 0 || count.Status != "available" {
				t.Fatal("project enum drift changed independent rule/collection counts")
			}
		})
	}
}

func projectEnumDriverRow(value preflightProjectEnum) []driver.Value {
	labels, _ := json.Marshal(value.labels)
	return []driver.Value{value.relationOID, value.column, value.schema, value.name, value.typeOID, value.kind, value.category, int64(value.length), value.byValue, value.defined, value.preferred, value.alignment, value.storage, value.delimiter, int64(value.typmod), int64(value.dimensions), int64(value.attributeTypmod), int64(value.attributeDimensions), value.notNull, value.noDefaults, value.builtinIO, value.noHooks, value.relationType, value.element, value.base, value.collation, string(labels)}
}
func TestProjectEnumVerifiedOIDsAreBoundOnlyForProjects(t *testing.T) {
	state := &ruleBaselineDriverState{unsafe: "db_rules"}
	for i := range canonicalProjectEnums {
		value := canonicalProjectEnumMetadata(i)
		value.schema = "pure"
		value.relationOID = 104
		state.projectEnumRows = append(state.projectEnumRows, projectEnumDriverRow(value))
	}
	_, err := runStagePreflight(context.Background(), fakeRuleBaselineDB(t, state), "development", preflightCatalog())
	if err != nil {
		t.Fatal(err)
	}
	for name, args := range state.safetyBindings {
		if len(args) != 7 {
			t.Fatal("fixed OID bindings missing")
		}
		for i := 2; i < 7; i++ {
			want := int64(0)
			if name == "projects" {
				want = int64(198 + i)
				if i == 6 {
					want = 104
				}
			}
			if args[i].Value != want {
				t.Fatal("verified OID leaked to wrong relation or binding")
			}
		}
	}
	if !strings.Contains(preflightProjectEnumsSQL, "LIMIT 8") {
		t.Fatal("fixed label metadata result not bounded")
	}
}
func TestProjectEnumMalformedMetadataStopsBeforeCounts(t *testing.T) {
	for _, name := range []string{"duplicate column", "different relation", "invalid JSON"} {
		t.Run(name, func(t *testing.T) {
			state := &ruleBaselineDriverState{unsafe: "db_rules"}
			value := canonicalProjectEnumMetadata(0)
			value.schema = "pure"
			value.relationOID = 104
			first := projectEnumDriverRow(value)
			switch name {
			case "duplicate column":
				state.projectEnumRows = [][]driver.Value{first, first}
			case "different relation":
				other := canonicalProjectEnumMetadata(1)
				other.schema = "pure"
				other.relationOID = 999
				state.projectEnumRows = [][]driver.Value{first, projectEnumDriverRow(other)}
			case "invalid JSON":
				first[len(first)-1] = "private-canary"
				state.projectEnumRows = [][]driver.Value{first}
			}
			_, err := runStagePreflight(context.Background(), fakeRuleBaselineDB(t, state), "development", preflightCatalog())
			detail, ok := err.(*stagePreflightStepError)
			if !ok || detail.diagnostic.Step != "relation_safety" || detail.diagnostic.Relation != "projects" || strings.Contains(err.Error(), "canary") || state.committed || state.ledgerRead {
				t.Fatal("malformed catalog metadata did not stop safely")
			}
		})
	}
}
