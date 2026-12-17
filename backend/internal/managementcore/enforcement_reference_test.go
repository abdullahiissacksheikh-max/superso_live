package managementcore

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	"superso.io/core/internal/management"
)

func TestPGEnforcementRequiresNonblankCoverageReference(t *testing.T) {
	db, project, owner, _, _, adapter := coreFixture(t)
	ctx := context.Background()
	actor := management.Actor{ProjectID: project, ActorID: owner, GrantID: uuid.New(), ExpiresAt: time.Now().Add(time.Hour),
		Scopes: []string{"configuration.plan", "configuration.apply", "operations.read", "security.write"}}
	core := management.New(db, adapter, func(context.Context, management.Actor) error { return nil })
	modes := func() map[string]authz.VersionedMode {
		t.Helper()
		result, err := adapter.Policies.VersionedModes(ctx, project)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	before := modes()
	if before["storage"].Mode != authz.ModeReportOnly || before["ai"].Mode != authz.ModeReportOnly {
		t.Fatal("fixture requires stored report-only modes")
	}
	vector := map[string]string{}
	for name, view := range before {
		vector[name] = strconv.FormatInt(view.Version, 10)
	}
	command := func(services map[string]string, evidence []string) management.PlanInput {
		t.Helper()
		spec, err := json.Marshal(enforcementSpec{Services: services, CoverageEvidenceIDs: evidence})
		if err != nil {
			t.Fatal(err)
		}
		return management.PlanInput{BaseRevision: "0", Commands: []management.Command{{
			Method: "PUT", Route: "/security/enforcement", ExpectedRevision: modeETag(vector), Spec: spec,
		}}}
	}
	for _, tc := range []struct {
		name string
		refs []string
	}{
		{"omitted", nil}, {"empty", []string{""}}, {"whitespace", []string{" \t", "\n\u2003"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// The earlier AI service update in the same preview must roll back too.
			_, err := core.Plan(ctx, actor, command(map[string]string{"ai": "report_only", "storage": "enforced"}, tc.refs), "")
			var fault *management.Fault
			if !errors.As(err, &fault) || fault.Status != 400 || fault.Code != "COVERAGE_EVIDENCE_REQUIRED" {
				t.Fatalf("unexpected validation result: %v", err)
			}
			if !reflect.DeepEqual(before, modes()) {
				t.Fatal("rejection changed service state or revisions")
			}
			var records int
			if err := db.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM management_project_heads WHERE project_id=$1) +
				(SELECT count(*) FROM management_plans WHERE project_id=$1) +
				(SELECT count(*) FROM management_operations WHERE project_id=$1)`, project).Scan(&records); err != nil || records != 0 {
				t.Fatalf("unexpected persisted coordination state: count=%d err=%v", records, err)
			}
		})
	}
	checker := authz.Checker{Store: adapter.Policies}
	flow := t.Name() + "/storage_flow"
	if !t.Run("storage_flow", func(t *testing.T) {
		for _, tc := range []struct {
			subject  authz.Subject
			expected authz.Decision
		}{
			{authz.Subject{}, authz.Decision{Allowed: true, PolicyDeny: true, ReportOnly: true}},
			{authz.Subject{UserID: "fixture-owner"}, authz.Decision{Allowed: true}},
		} {
			got, err := checker.Check(ctx, project, authz.PolicyStorageWrite, tc.subject)
			if err != nil || got != tc.expected {
				t.Fatalf("storage authorization: %+v %v", got, err)
			}
		}
	}) {
		t.FailNow()
	}
	plan, err := core.Plan(ctx, actor, command(map[string]string{"storage": "enforced"}, []string{"", flow}), "")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, modes()) {
		t.Fatal("planning changed live state")
	}
	approval, err := core.ConfirmOwner(ctx, owner, project, plan.ID, plan.Digest, "0", "")
	if err != nil {
		t.Fatal(err)
	}
	op, err := core.Apply(ctx, actor, plan.ID, approval.ID, uuid.New(), "0", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = core.RunOnce(ctx); err != nil {
		t.Fatal(err)
	}
	done, err := core.GetOperation(ctx, actor, op.ID)
	if err != nil || done.State != "succeeded" {
		t.Fatalf("enforcement operation: %+v %v", done, err)
	}
	want := before["storage"]
	want.Mode = authz.ModeEnforced
	want.Version++
	if got := modes()["storage"]; got != want {
		t.Fatalf("expected %+v, got %+v", want, got)
	}
	guest, err := checker.Check(ctx, project, authz.PolicyStorageWrite, authz.Subject{})
	if err != nil || guest.Allowed || !guest.PolicyDeny || guest.ReportOnly {
		t.Fatalf("enforced guest decision: %+v %v", guest, err)
	}
}
