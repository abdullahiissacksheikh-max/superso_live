package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"superso.io/core/internal/config"
	"testing"
)

func TestStartupModeRejectsUnknownArgumentsWithoutNormalStartup(t *testing.T) {
	for _, args := range [][]string{{"--preflight", "extra"}, {"--unknown"}, {"preflight"}, {"--preflight=production"}, {"--preflight", "--preflight"}} {
		if preflight, e := startupMode(args); e == nil || preflight {
			t.Fatal("unknown mode could enter startup")
		}
	}
	if preflight, e := startupMode(nil); e != nil || preflight {
		t.Fatal("normal startup changed")
	}
	if preflight, e := startupMode([]string{"--preflight"}); e != nil || !preflight {
		t.Fatal("explicit preflight rejected")
	}
}
func TestPreflightStartupRejectsUnqualifiedStageBeforeConnecting(t *testing.T) {
	t.Setenv("DATABASE_EXPECTED_HOST", "nonsecret-fixture.invalid")
	for _, stage := range []string{"production", "", "Development", "test", "unknown"} {
		var out bytes.Buffer
		if e := writeStagePreflight(&config.Config{AppEnv: stage, DatabaseURL: "must-never-connect"}, &out); e == nil || out.Len() != 0 {
			t.Fatal("preflight accepted unqualified stage")
		}
	}
	t.Setenv("DATABASE_EXPECTED_HOST", "")
	var out bytes.Buffer
	if e := writeStagePreflight(&config.Config{AppEnv: "development", DatabaseURL: "must-never-connect"}, &out); e == nil {
		t.Fatal("preflight accepted unbound database")
	}
}

func TestPreflightFailureCategoriesNeverExposeDiagnostics(t *testing.T) {
	for input, want := range map[string]string{
		"stage preflight connection timeout":   "connection_timeout",
		"stage preflight snapshot unavailable": "snapshot", "stage preflight schema inventory failed": "schema", "stage preflight aggregate inventory failed": "aggregate", "stage preflight ledger inventory failed": "ledger", "stage preflight limits unavailable": "limits", "stage preflight snapshot completion failed": "completion", "stage preflight connection unavailable": "connection", "stage preflight canonical migration catalog is invalid": "catalog", "explicit nonproduction stage and database binding required": "stage_binding",
		"synthetic confidential diagnostic postgres://fixture-secret@invalid.example/sql": "unknown",
		"stage preflight schema inventory failed: synthetic-private-detail":               "unknown",
	} {
		got := preflightFailureMessage(errors.New(input))
		if got != "fatal: stage preflight unavailable ("+want+")\n" || strings.Contains(got, "synthetic") || strings.Contains(got, "postgres://") {
			t.Fatal("unsafe preflight classification")
		}
	}
	if preflightFailureMessage(nil) != "fatal: stage preflight unavailable (unknown)\n" {
		t.Fatal("nil error fallback")
	}
}

type syntheticPreflightProtocolError struct{ code string }

func (e syntheticPreflightProtocolError) Error() string {
	return "synthetic confidential server diagnostic"
}
func (e syntheticPreflightProtocolError) SQLState() string { return e.code }
func TestPreflightConnectionClassificationUsesOnlyAllowedProtocolCategories(t *testing.T) {
	for _, item := range []struct {
		err      error
		category string
	}{
		{fmt.Errorf("private wrapper: %w", context.DeadlineExceeded), "connection_timeout"},
		{fmt.Errorf("private wrapper: %w", syntheticPreflightProtocolError{"28P01"}), "connection_authentication"},
		{syntheticPreflightProtocolError{"28000"}, "connection_authorization"},
		{syntheticPreflightProtocolError{"3D000"}, "connection_database"},
		{syntheticPreflightProtocolError{"XX000"}, "connection"},
		{errors.New("synthetic confidential connection info"), "connection"},
	} {
		got := preflightFailureMessage(preflightConnectionError(item.err))
		if got != "fatal: stage preflight unavailable ("+item.category+")\n" {
			t.Fatal("unsafe or incorrect connection category")
		}
	}
}

func TestPreflightFailureDiagnosticClosedJSON(t *testing.T) {
	err := preflightStepFailure("stage preflight schema inventory failed", "relation_lock", "projects", syntheticPreflightProtocolError{"42501"})
	lines := strings.Split(strings.TrimSpace(preflightFailureMessage(err)), "\n")
	if len(lines) != 2 || lines[0] != "fatal: stage preflight unavailable (schema)" {
		t.Fatal("legacy fatal category changed")
	}
	var parsed struct {
		Diagnostic stagePreflightFailureDiagnostic `json:"preflight_diagnostic"`
	}
	if json.Unmarshal([]byte(lines[1]), &parsed) != nil || parsed.Diagnostic.Version != "fixed_diagnostic_v2" || parsed.Diagnostic.Step != "relation_lock" || parsed.Diagnostic.Relation != "projects" || parsed.Diagnostic.SQLState != "42501" || parsed.Diagnostic.Cause != "sqlstate" || parsed.Diagnostic.Query != "none" {
		t.Fatal("fixed diagnostic missing")
	}
	var envelope map[string]map[string]json.RawMessage
	if json.Unmarshal([]byte(lines[1]), &envelope) != nil || len(envelope) != 1 || len(envelope["preflight_diagnostic"]) != 6 {
		t.Fatal("diagnostic v2 emitted unexpected fields")
	}
	canary := "postgres://confidential-host/private-secret"
	malformed := &stagePreflightStepError{message: "stage preflight schema inventory failed", diagnostic: stagePreflightFailureDiagnostic{Version: canary, Step: canary, Relation: canary, SQLState: canary, Cause: canary, Query: canary}}
	got := preflightFailureMessage(malformed)
	if strings.Contains(got, "confidential") || strings.Contains(got, "secret") || !strings.Contains(got, `"sqlstate":"OTHER"`) || !strings.Contains(got, `"cause":"unavailable"`) || !strings.Contains(got, `"query":"none"`) {
		t.Fatal("formatter trusts unsanitized diagnostic")
	}
}
