package main

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestRuleConstraintDiagnosticCanonicalAndMissing(t *testing.T) {
	got := ruleConstraintDifferences(canonicalRuleConstraints())
	if len(got.Missing) != 0 || len(got.Mismatches) != 0 || len(got.ExtraKinds) != 0 || got.ExtraKindsTruncated {
		t.Fatal("canonical constraints produced drift details")
	}
	labels := []string{"primary_key", "project_collection_unique", "project_foreign_key"}
	for i, label := range labels {
		rows := canonicalRuleConstraints()
		rows = append(rows[:i], rows[i+1:]...)
		got := ruleConstraintDifferences(rows)
		if !reflect.DeepEqual(got.Missing, []string{label}) || len(got.Mismatches) != 0 || len(got.ExtraKinds) != 0 || ruleConstraintsMatch(rows) {
			t.Fatal("missing canonical definition was not identified", label)
		}
	}
	got = ruleConstraintDifferences(nil)
	if !reflect.DeepEqual(got.Missing, labels) {
		t.Fatal("missing all definitions lost closed canonical labels")
	}
}

func TestRuleConstraintDiagnosticExpectationFields(t *testing.T) {
	for field, mutate := range map[string]func(*ruleBaselineConstraint){
		"kind":           func(v *ruleBaselineConstraint) { v.Kind = "SENSITIVE_CANARY" },
		"keys":           func(v *ruleBaselineConstraint) { v.Keys = "SENSITIVE_CANARY" },
		"reference":      func(v *ruleBaselineConstraint) { v.Reference = "SENSITIVE_CANARY" },
		"reference_keys": func(v *ruleBaselineConstraint) { v.ReferenceKeys = "SENSITIVE_CANARY" },
		"delete":         func(v *ruleBaselineConstraint) { v.Delete = "SENSITIVE_CANARY" },
		"update":         func(v *ruleBaselineConstraint) { v.Update = "SENSITIVE_CANARY" },
		"match":          func(v *ruleBaselineConstraint) { v.Match = "SENSITIVE_CANARY" },
		"validated":      func(v *ruleBaselineConstraint) { v.Validated = !v.Validated },
		"deferrable":     func(v *ruleBaselineConstraint) { v.Deferrable = !v.Deferrable },
		"deferred":       func(v *ruleBaselineConstraint) { v.Deferred = !v.Deferred },
	} {
		t.Run(field, func(t *testing.T) {
			for i, label := range []string{"primary_key", "project_collection_unique", "project_foreign_key"} {
				rows := canonicalRuleConstraints()
				mutate(&rows[i])
				before := append([]ruleBaselineConstraint(nil), rows...)
				got := ruleConstraintDifferences(rows)
				if !reflect.DeepEqual(got.Mismatches, map[string][]string{label: {field}}) || len(got.Missing) != 0 || len(got.ExtraKinds) != 0 || !reflect.DeepEqual(rows, before) {
					t.Fatal("expectation mismatch incorrect or diagnostic mutated fetched rows")
				}
				encoded, err := json.Marshal(got)
				if err != nil || strings.Contains(string(encoded), "SENSITIVE_CANARY") || ruleConstraintsMatch(rows) {
					t.Fatal("diagnostic leaked observed values or changed matcher decision")
				}
			}
		})
	}
}

func TestRuleConstraintDiagnosticAdditionalKindsAndBounds(t *testing.T) {
	for kind, label := range map[string]string{"p": "primary_key", "u": "unique", "f": "foreign_key", "c": "check", "x": "exclusion", "n": "not_null", "t": "other", "SENSITIVE_CANARY": "other", "": "other"} {
		rows := append(canonicalRuleConstraints(), ruleBaselineConstraint{Name: "SENSITIVE_CANARY", Kind: kind, Keys: "SENSITIVE_CANARY", Reference: "SENSITIVE_CANARY"})
		got := ruleConstraintDifferences(rows)
		if !reflect.DeepEqual(got.ExtraKinds, map[string]int{label: 1}) || len(got.Missing) != 0 || len(got.Mismatches) != 0 || got.ExtraKindsTruncated || ruleConstraintsMatch(rows) {
			t.Fatal("additional kind was not closed/classified", label)
		}
		encoded, err := json.Marshal(got)
		if err != nil || strings.Contains(string(encoded), "SENSITIVE_CANARY") {
			t.Fatal("unknown kind or name leaked")
		}
	}
	rows := canonicalRuleConstraints()
	for i := 0; i < 101; i++ {
		rows = append(rows, ruleBaselineConstraint{Name: "SENSITIVE_CANARY", Kind: "c"})
	}
	got := ruleConstraintDifferences(rows)
	if got.ExtraKinds["check"] != 100 || !got.ExtraKindsTruncated {
		t.Fatal("additional counts not capped with explicit overflow")
	}
	got = ruleConstraintDifferences(rows[:len(rows)-1])
	if got.ExtraKinds["check"] != 100 || got.ExtraKindsTruncated {
		t.Fatal("exact count cap incorrectly marked overflow")
	}
}

func TestRuleConstraintDiagnosticNamesAndOrderAreClosed(t *testing.T) {
	rows := canonicalRuleConstraints()
	rows[1].Name = "SENSITIVE_CANARY"
	got := ruleConstraintDifferences(rows)
	if !reflect.DeepEqual(got.Missing, []string{"project_collection_unique"}) || !reflect.DeepEqual(got.ExtraKinds, map[string]int{"unique": 1}) || ruleConstraintsMatch(rows) {
		t.Fatal("renamed constraint did not remain missing plus extra")
	}
	rows = append(canonicalRuleConstraints(), canonicalRuleConstraints()[0])
	rows[3].Keys = "SENSITIVE_CANARY"
	before := append([]ruleBaselineConstraint(nil), rows...)
	first, err := json.Marshal(ruleConstraintDifferences(rows))
	if err != nil {
		t.Fatal(err)
	}
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	second, err := json.Marshal(ruleConstraintDifferences(rows))
	if err != nil || string(first) != string(second) || strings.Contains(string(second), "SENSITIVE_CANARY") || strings.Contains(string(second), "db_rules_pkey") {
		t.Fatal("duplicate-order diagnostic unstable or raw identifier leaked")
	}
	if ruleConstraintsMatch(before) {
		t.Fatal("diagnostic weakened duplicate constraint rejection")
	}
}

func TestRuleConstraintDiagnosticNotEvaluatedStaysAbsent(t *testing.T) {
	for name, input := range map[string]struct {
		tables   map[string]preflightTable
		recorded bool
	}{
		"recorded": {recorded: true}, "missing": {}, "unsafe": {tables: map[string]preflightTable{"db_rules": {present: true}, "projects": {present: true}}},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := inspectRuleBaseline(context.Background(), nil, input.tables, input.recorded, false, "pure")
			encoded, marshalErr := json.Marshal(got)
			if err != nil || marshalErr != nil || got.ConstraintDifferences != nil || strings.Contains(string(encoded), "constraint_differences") {
				t.Fatal("unevaluated constraints acquired inferred diagnostics")
			}
		})
	}
}

// SOURCE ONLY until distinct review/root owned-PG GO. Fresh strict P10 helper;
// all alterations are serial, before each runner's own read-only transaction.
func TestStageConstraintDiagnosticPostgresMissingAndExtra(t *testing.T) {
	db := ruleBaselineProjectPG(t, false)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	report, err := runStagePreflight(ctx, db, "development", applicationMigrations())
	if err != nil || report.RuleBaseline.Status != "matched" || report.RuleBaseline.ConstraintDifferences != nil {
		t.Fatal("canonical fixture gained a diagnostic or lost baseline match", err)
	}
	if _, err = db.ExecContext(ctx, `ALTER TABLE db_rules DROP CONSTRAINT db_rules_project_id_fkey; ALTER TABLE db_rules ADD CONSTRAINT fixture_check_version CHECK(version>=0) NOT VALID`); err != nil {
		t.Fatal("owned constraint diagnostic fixture setup failed", err)
	}
	report, err = runStagePreflight(ctx, db, "development", applicationMigrations())
	if err != nil || report.RuleBaseline.Status != "drift" || report.RuleBaseline.Nonpositive.Count != nil {
		t.Fatal("constraint drift did not preserve unavailable baseline count", err)
	}
	got := report.RuleBaseline.ConstraintDifferences
	if got == nil || !reflect.DeepEqual(got.Missing, []string{"project_foreign_key"}) || !reflect.DeepEqual(got.ExtraKinds, map[string]int{"check": 1}) || len(got.Mismatches) != 0 || got.ExtraKindsTruncated {
		t.Fatal("actual missing/additional constraint projection incorrect")
	}
}
