package workerengine_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/workerengine"
)

func TestCustodyAuthorityCurrentPeerEpochAndRollback(t *testing.T) {
	for _, mode := range []string{"accepted", "worker-revoked", "epoch-changed", "log-closed", "deadline"} {
		t.Run(mode, func(t *testing.T) {
			f := setup(t)
			ctx := context.Background()
			l, e := f.store.Claim(ctx, f.peer, request())
			if e != nil || l == nil {
				t.Fatal(e)
			}
			if mode == "deadline" {
				if _, e = f.db.Exec(`UPDATE functions_jobs SET lease_expires_at=clock_timestamp()+interval '100 milliseconds' WHERE id=$1`, l.JobID); e != nil {
					t.Fatal(e)
				}
			}
			called := false
			e = f.store.WithArtifactAuthority(ctx, f.peer, l.JobID, proof(l), func(ctx context.Context, tx *sql.Tx, j workerengine.Job, lease workerengine.Lease) error {
				called = true
				d, ok := ctx.Deadline()
				if !ok || time.Until(d) > 10*time.Second {
					t.Fatal("unbounded object callback")
				}
				if e := (accounting.Ledger{}).LockScope(ctx, tx, accounting.Scope{ProjectID: j.ProjectID, Environment: j.Environment}, true); e != nil {
					return e
				}
				if _, e := tx.ExecContext(ctx, `UPDATE functions_quotas SET policy='{"custody_marker":true}' WHERE project_id=$1`, j.ProjectID); e != nil {
					return e
				}
				switch mode {
				case "worker-revoked":
					_, e := tx.ExecContext(ctx, `UPDATE functions_workers SET revoked_at=clock_timestamp() WHERE id=$1`, f.peer.ID)
					return e
				case "epoch-changed":
					_, e := tx.ExecContext(ctx, `UPDATE functions_functions SET policy_epoch=policy_epoch+1 WHERE id=$1`, j.FunctionID)
					return e
				case "log-closed":
					_, e := tx.ExecContext(ctx, `UPDATE functions_job_leases SET logs_closed_at=clock_timestamp(),logs_incomplete=true WHERE id=$1`, lease.LeaseID)
					return e
				case "deadline":
					_, e := tx.ExecContext(ctx, `SELECT pg_sleep(0.2)`)
					return e
				}
				return nil
			})
			if !called {
				t.Fatal("did not exercise native custody callback", e)
			}
			if mode == "accepted" && e != nil || mode != "accepted" && e == nil {
				t.Fatal("unexpected transaction disposition", e)
			}
			var marked bool
			if err := f.db.QueryRow(`SELECT policy ? 'custody_marker' FROM functions_quotas WHERE project_id=$1`, f.project).Scan(&marked); err != nil {
				t.Fatal(err)
			}
			if marked != (mode == "accepted") {
				t.Fatal("incorrect custody commit/rollback")
			}
		})
	}
}

func TestCustodyAuthorityRejectsMissingProofAndCapabilities(t *testing.T) {
	var s *workerengine.Store
	if e := s.WithArtifactAuthority(context.Background(), workerengine.Peer{}, uuid.New(), workerengine.Proof{}, func(context.Context, *sql.Tx, workerengine.Job, workerengine.Lease) error { return nil }); e == nil {
		t.Fatal("missing engine accepted")
	}
	f := setup(t)
	called := false
	e := f.store.WithArtifactAuthority(context.Background(), f.peer, uuid.New(), workerengine.Proof{}, func(context.Context, *sql.Tx, workerengine.Job, workerengine.Lease) error { called = true; return nil })
	if e == nil || called {
		t.Fatal("invalid proof reached custody")
	}
}
