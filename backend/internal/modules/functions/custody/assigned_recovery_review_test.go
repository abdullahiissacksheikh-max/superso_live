package custody

import (
	"context"
	"database/sql"
	"github.com/google/uuid"
	"io"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/workerengine"
	"testing"
)

type recoveryAssignedChargeGateway struct{ buildplane.Gateway }

func (g recoveryAssignedChargeGateway) Open(ctx context.Context, s buildplane.ObjectSpec) (io.ReadCloser, buildplane.Signed, error) {
	body, receipt, e := g.Gateway.Open(ctx, s)
	if e != nil {
		return body, receipt, e
	}
	access, ok := CurrentAccess(ctx)
	if !ok {
		body.Close()
		return nil, receipt, ErrUnavailable
	}
	if _, e = access.Transaction.ExecContext(ctx, `UPDATE functions_objects SET storage_charge_ref=$2 WHERE id=$1`, s.ID, uuid.New()); e != nil {
		body.Close()
		return nil, receipt, e
	}
	return body, receipt, nil
}

func TestAssignedRecoveryCipherCallbackCannotRewriteNativeCharge(t *testing.T) {
	f, engine, peer, lease, reader, _ := assignedSourceFixture(t)
	o := *reader.Objects
	o.Gateway = recoveryAssignedChargeGateway{o.Gateway}
	reader.Objects = &o
	var before, after uuid.UUID
	if e := f.s.DB.QueryRow(`SELECT storage_charge_ref FROM functions_objects WHERE kind='source'`).Scan(&before); e != nil {
		t.Fatal(e)
	}
	var raw []byte
	e := engine.WithObjectAuthority(context.Background(), peer, lease.JobID, workerengine.Proof{LeaseToken: lease.LeaseToken, LeaseID: lease.LeaseID, Generation: lease.Generation}, func(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease) error {
		var e error
		raw, e = reader.ReadAssigned(ctx, tx, j, l, "source")
		return e
	})
	defer clear(raw)
	if e == nil || len(raw) != 0 {
		t.Error("assigned reader accepted native charge rewrite during cipher IO")
	}
	if e = f.s.DB.QueryRow(`SELECT storage_charge_ref FROM functions_objects WHERE kind='source'`).Scan(&after); e != nil {
		t.Fatal(e)
	}
	if before != after {
		t.Error("failed read committed native ledger reference mutation")
	}
}
