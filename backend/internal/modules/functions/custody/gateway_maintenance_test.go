package custody

import (
	"context"
	"crypto/ed25519"
	"superso.io/core/internal/modules/functions/gateway"
	"testing"
	"time"
)

func TestReferenceSuites(t *testing.T) {
	f := setup(t)
	gatewayReferencePositiveCases(t, f.s.DB)
	gatewayReferenceNegativeCases(t, f.s.DB)
	gatewayReferenceMutationCases(t, f.s.DB)
}
func TestMaintenanceTransaction(t *testing.T) {
	db := setup(t).s.DB
	f := gatewayReferenceGraph(t, db, "input")
	ctx := context.Background()
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	var zero int64
	m := &maintenance{db: db, policy: &gatewayReferencePolicyFixture{db: db}, key: pub, permit: MaintenancePermit{Observation: f.observation, Issued: time.Now().UTC().Add(-time.Second), Expires: time.Now().UTC().Add(25 * time.Second), Admissions: &zero, Leases: &zero}}
	sign := func() {
		raw, err := m.permit.Statement()
		if err != nil {
			t.Fatal(err)
		}
		m.signature = ed25519.Sign(priv, raw)
	}
	sign()
	o := f.observation.Object
	gatewayReferenceExec(t, db, "UPDATE functions_objects SET storage_charge_state='charged',storage_charged_bytes=1,storage_charge_origin='direct',storage_charge_ref=id,storage_charged_at=clock_timestamp() WHERE id=$1", o.ID)
	gatewayReferenceExec(t, db, "UPDATE functions_quotas SET storage_bytes=1 WHERE project_id=$1", f.project)
	assertUsed := func(want int64) {
		t.Helper()
		var used int64
		if err := db.QueryRow("SELECT storage_bytes FROM functions_quotas WHERE project_id=$1", f.project).Scan(&used); err != nil || used != want {
			t.Fatal(used, err)
		}
	}
	if m.Erased(ctx, o) == nil {
		t.Fatal("ordinary context")
	}
	reject := func() {
		t.Helper()
		if m.WithObjectGuard(ctx, f.observation, func(context.Context, gateway.ReferenceState) error { t.Fatal("unexpected approval"); return nil }) == nil {
			t.Fatal("missing denial")
		}
	}
	m.signature[0] ^= 1
	reject()
	zero = 1
	sign()
	reject()
	zero = 0
	expiry := m.permit.Expires
	m.permit.Expires = time.Now().UTC().Add(4 * time.Second)
	sign()
	reject()
	m.permit.Expires = expiry
	sign()
	if m.WithObjectGuard(ctx, f.observation, func(context.Context, gateway.ReferenceState) error { return nil }) == nil {
		t.Fatal("callback did not settle")
	}
	// Simulate the private filesystem completion callback. Real gateway tests
	// exercise encrypted intents, unlink and interrupted recovery separately.
	attempt := func(fail bool) error {
		return m.WithObjectGuard(ctx, f.observation, func(c context.Context, s gateway.ReferenceState) error {
			if s.Decision != gateway.ReferenceUnreferenced {
				t.Fatal("incorrect decision")
			}
			if err := m.Erased(c, o); err != nil {
				t.Fatal(err)
			}
			if fail {
				return context.Canceled
			}
			return nil
		})
	}
	if attempt(true) == nil {
		t.Fatal("failed callback committed")
	}
	assertUsed(1)
	if err := attempt(false); err != nil {
		t.Fatal(err)
	}
	assertUsed(0)
	if err := m.WithObjectGuard(ctx, f.observation, func(c context.Context, s gateway.ReferenceState) error {
		if s.Decision != gateway.ReferenceSettled || m.Erased(c, o) == nil {
			t.Fatal("replayed erasure")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	gatewayReferenceExec(t, db, "DELETE FROM functions_audit WHERE resource_id=$1", o.ID)
	reject()
	assertUsed(0)
}
