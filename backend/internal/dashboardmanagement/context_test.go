package dashboardmanagement

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestPGOwnerContextObservesExactRevisionWithoutProvisioning(t *testing.T) {
	f, s, _, _ := serviceFixture(t)
	ctx := context.Background()
	var before int
	if e := f.db.QueryRow(`SELECT count(*) FROM management_grants`).Scan(&before); e != nil {
		t.Fatal(e)
	}
	got, e := s.Context(ctx, ownerSession(f))
	if e != nil || got.ProjectRevision != "0" {
		t.Fatalf("absent head: %v %v", got, e)
	}
	var count int
	if e = f.db.QueryRow(`SELECT count(*) FROM management_project_heads WHERE project_id=$1`, f.project).Scan(&count); e != nil || count != 0 {
		t.Fatal("context created a head")
	}
	if _, e = f.db.Exec(`INSERT INTO management_project_heads(project_id,revision) VALUES($1,9007199254740993)`, f.project); e != nil {
		t.Fatal(e)
	}
	got, e = s.Context(ctx, ownerSession(f))
	if e != nil || got.ProjectRevision != "9007199254740993" {
		t.Fatalf("lossy revision: %v %v", got, e)
	}
	if e = f.db.QueryRow(`SELECT count(*) FROM management_grants`).Scan(&count); e != nil || count != before {
		t.Fatal("context issued authority")
	}
}

func TestPGOwnerContextRejectsWrongIdentityAndLifecycle(t *testing.T) {
	f, s, _, _ := serviceFixture(t)
	ctx := context.Background()
	for _, o := range []OwnerSession{{f.project, f.otherOwner, 0}, {f.otherProject, f.owner, 0}, {f.project, f.owner, 1}, {uuid.Nil, f.owner, 0}, {f.project, uuid.Nil, 0}, {f.project, f.owner, -1}} {
		if _, e := s.Context(ctx, o); e == nil {
			t.Fatal("context accepted unverified owner")
		}
	}
	if _, e := f.db.Exec(`UPDATE admins SET status='inactive' WHERE id=$1`, f.owner); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Context(ctx, ownerSession(f)); e == nil {
		t.Fatal("context accepted inactive owner")
	}
}

func TestPGIntentViewDiscoversOnlyCanonicalApproval(t *testing.T) {
	f, s, c, _ := serviceFixture(t)
	ctx := context.Background()
	o := ownerSession(f)
	v, e := s.Create(ctx, o, createRequest(), "")
	if e != nil {
		t.Fatal(e)
	}
	if v.Approval != nil {
		t.Fatal("prepare approved itself")
	}
	receipt, e := c.ConfirmOwner(ctx, f.owner, f.project, v.Plan.ID, v.Plan.Digest, v.Plan.BaseRevision, "synthetic-explicit-confirmation")
	if e != nil {
		t.Fatal(e)
	}
	got, e := s.Get(ctx, o, v.ID)
	if e != nil {
		t.Fatal(e)
	}
	if got.Approval == nil || got.Approval.ID != receipt.ID || got.Approval.PlanID != v.Plan.ID || got.Approval.Digest != v.Plan.Digest || !got.Approval.ExpiresAt.Equal(receipt.ExpiresAt) {
		t.Fatal("missing or substituted canonical receipt")
	}
	if got.Operation != nil {
		t.Fatal("receipt discovery queued work")
	}
	raw, e := json.Marshal(got)
	if e != nil {
		t.Fatal(e)
	}
	for _, forbidden := range []string{"grant_id", "approved_scopes", "receipt_id", "\"actor\"", "dashboard_intent_id", "token"} {
		if strings.Contains(string(raw), forbidden) {
			t.Fatal("authority metadata serialized")
		}
	}
	for _, bad := range []OwnerSession{{f.project, f.otherOwner, 0}, {f.otherProject, f.owner, 0}, {f.project, f.owner, 1}} {
		if _, e = s.Get(ctx, bad, v.ID); e == nil {
			t.Fatal("wrong identity read receipt")
		}
	}
	// A stale receipt may be visible as historical metadata but cannot authorize
	// application; canonical Apply checks the receipt deadline itself.
	if _, e = f.db.Exec(`UPDATE management_approvals SET expires_at=now()-interval '1 minute' WHERE id=$1`, receipt.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Apply(ctx, o, v.ID, receipt.ID, v.Plan.Digest, ""); e == nil {
		t.Fatal("expired receipt applied")
	}
}
