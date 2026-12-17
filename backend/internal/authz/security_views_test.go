package authz

import (
	"context"
	"errors"
	"testing"
)

func TestPGDashboardSecurityViewsBindValuesToCAS(t *testing.T) {
	store, legacy, project := policyFixture(t)
	ctx := context.Background()
	modes, err := store.VersionedModes(ctx, project)
	if err != nil || len(modes) != 3 || modes[ServiceAI] != (VersionedMode{Mode: ModeEnforced}) {
		t.Fatalf("initial mode snapshot: %v %v", modes, err)
	}
	before := modes[ServiceAI].Version
	if err := store.SetModeCAS(ctx, project, ServiceAI, ModeReportOnly, &before); err != nil {
		t.Fatal(err)
	}
	if err := store.SetModeCAS(ctx, project, ServiceAI, ModeEnforced, &before); !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("stale view admitted: %v", err)
	}
	modes, err = store.VersionedModes(ctx, project)
	if err != nil || modes[ServiceAI] != (VersionedMode{Mode: ModeReportOnly, Version: 1}) {
		t.Fatalf("updated mode snapshot: %v %v", modes, err)
	}
	previous, err := store.Modes(ctx, project)
	if err != nil || previous[ServiceAI] != ModeReportOnly {
		t.Fatalf("legacy read changed: %v %v", previous, err)
	}
	others, err := store.VersionedModes(ctx, legacy)
	if err != nil || others[ServiceAI] != (VersionedMode{Mode: ModeReportOnly, Version: 1}) {
		t.Fatalf("migrated project snapshot: %v %v", others, err)
	}
	if err := store.SetPolicyCAS(ctx, project, PolicyUsersRead, "auth", "management", i64(0)); err != nil {
		t.Fatal(err)
	}
	views, err := store.Policies(ctx, project)
	if err != nil || len(views) != len(Defaults) {
		t.Fatalf("policy inventory: %v %v", views, err)
	}
	for _, view := range views {
		if view.Name == PolicyUsersRead {
			if view.IsDefault || view.Expression != "auth" || view.Version != 1 {
				t.Fatalf("explicit view: %+v", view)
			}
		} else if !view.IsDefault || view.Version != 0 || view.Expression != Defaults[view.Name] {
			t.Fatalf("default view: %+v", view)
		}
	}
}
