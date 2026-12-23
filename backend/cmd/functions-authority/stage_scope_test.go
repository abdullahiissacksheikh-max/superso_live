package main

import (
	"testing"

	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

func TestControlTargetStageBinding(t *testing.T) {
	for _, c := range []struct {
		stage, db, role string
		ok              bool
	}{
		{"staging", "superso_staging", "superso_stage_local", true},
		{"production", "superso_production", "superso_live", true},
		{"staging", "superso_production", "superso_live", false},
		{"production", "superso_staging", "superso_stage_local", false},
		{"production", "superso_production", "superso_stage_local", false},
		{"development", "superso_development", "superso_dev_local", false},
		{"", "", "", false},
	} {
		if controlTarget(c.stage, c.db, c.role) != c.ok {
			t.Fatalf("controlTarget(%q,%q,%q)", c.stage, c.db, c.role)
		}
	}
}

func TestStageEnvironmentScope(t *testing.T) {
	for _, c := range []struct {
		stage, env string
		ok         bool
	}{
		{"development", "development", true}, {"staging", "development", true}, {"production", "development", true},
		{"production", "production", true}, {"staging", "production", false}, {"development", "production", false},
		{"production", "test", false}, {"staging", "", false},
	} {
		if sp.StageEnvironment(c.stage, c.env) != c.ok {
			t.Fatalf("sp.StageEnvironment(%q,%q)", c.stage, c.env)
		}
	}
}
