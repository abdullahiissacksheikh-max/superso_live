package deletion

import (
	"context"
	"database/sql"
	"errors"
	"github.com/google/uuid"
	"testing"
)

// Signed fixtures prove exact metadata/proof and saga boundaries only; no
// storage bytes, real sandbox drain or encrypted erasure is performed.
type reviewMutatingProof struct{ inner simulatedProof }

func (p reviewMutatingProof) Prove(ctx context.Context, s Snapshot) (SignedProof, error) {
	if len(s.Objects) > 0 {
		s.Objects[0].Retain = true
	}
	return p.inner.Prove(ctx, s)
}
func TestReviewProofCannotShrinkOriginalOwnedObjectSnapshot(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	_, object := f.source()
	op, e := f.s.DeleteFunction(ctx, f.p, f.function, uuid.New(), 0)
	if e != nil {
		t.Fatal(e)
	}
	d, a := proofs(t, f.s)
	f.s.Drainer = reviewMutatingProof{d}
	f.s.Eraser = a
	settlements := 0
	f.s.SettleStorage = func(context.Context, *sql.Tx, Snapshot) error { settlements++; return nil }
	if _, e = f.s.Cleanup(ctx, f.p, op.ID); !errors.Is(e, ErrPending) {
		t.Fatal("mutated receipt scope accepted", e)
	}
	var intact bool
	if e = f.s.DB.QueryRow(`SELECT o.state='verified' AND f.state='deleting' AND NOT f.enabled FROM functions_objects o JOIN functions_functions f ON f.id=$2 WHERE o.id=$1`, object, f.function).Scan(&intact); e != nil || !intact || settlements != 0 {
		t.Fatal("mutated provider changed original snapshot", intact, settlements, e)
	}
}

type reviewProviderEffect struct {
	inner  simulatedProof
	effect *bool
}

func (p reviewProviderEffect) Prove(ctx context.Context, s Snapshot) (SignedProof, error) {
	*p.effect = true
	return p.inner.Prove(ctx, s)
}
func TestReviewCleanupRollbackCannotReenableFunctionAfterProviderEffect(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	_, object := f.source()
	op, e := f.s.DeleteFunction(ctx, f.p, f.function, uuid.New(), 0)
	if e != nil {
		t.Fatal(e)
	}
	d, a := proofs(t, f.s)
	effect := false
	f.s.Drainer = d
	f.s.Eraser = reviewProviderEffect{a, &effect}
	f.s.SettleStorage = func(context.Context, *sql.Tx, Snapshot) error { return errors.New("synthetic ledger unavailable") }
	if _, e = f.s.Cleanup(ctx, f.p, op.ID); !errors.Is(e, ErrPending) || !effect {
		t.Fatal("provider effect failure not held pending", effect, e)
	}
	var fenced bool
	if e = f.s.DB.QueryRow(`SELECT f.state='deleting' AND NOT f.enabled AND f.active_deployment_id IS NULL AND f.deleted_at IS NULL AND o.state='verified' AND p.state='draining' FROM functions_functions f JOIN functions_objects o ON o.id=$2 JOIN functions_operations p ON p.id=$3 WHERE f.id=$1`, f.function, object, op.ID).Scan(&fenced); e != nil || !fenced {
		t.Fatal("rollback resurrected function authority", fenced, e)
	}
	// A retry uses fresh exact-snapshot proofs and idempotent provider behavior;
	// it does not recreate or reactivate erased bytes or authority. The proven
	// unreferenced Core row is removed; its immutable-ID gateway tombstone remains
	// in qualified custody, outside this synthetic proof fixture.
	f.s.SettleStorage = func(context.Context, *sql.Tx, Snapshot) error { return nil }
	done, e := f.s.Cleanup(ctx, f.p, op.ID)
	if e != nil || done.State != "succeeded" {
		t.Fatal("safe metadata retry", done, e)
	}
	if e = f.s.DB.QueryRow(`SELECT f.state='deleted' AND NOT f.enabled AND f.active_deployment_id IS NULL AND NOT EXISTS(SELECT 1 FROM functions_objects o WHERE o.id=$2) FROM functions_functions f WHERE f.id=$1`, f.function, object).Scan(&fenced); e != nil || !fenced {
		t.Fatal("retry restored deleted authority", fenced, e)
	}
}
