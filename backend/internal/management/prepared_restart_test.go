package management

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
)

// These deliberately seeded checkpoints test restart bookkeeping, not process
// death, native DDL, or concurrent authorization changes. Only the worker lease
// is expired; the original actor, plan and approval clocks remain untouched.
func TestPreparedRestartRecoversClaimAndCommittedStage(t *testing.T) {
	for _, staged := range []bool{false, true} {
		name := "claim_before_stage"
		if staged {
			name = "committed_stage"
		}
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			s, probe, a := preparedProbeFixture(t)
			op := submitPrepared(t, s, a, PlanInput{BaseRevision: "0", Commands: physicalCommand()})
			before := restartSnapshotRecord(t, s, a.ProjectID)
			lease := uuid.New()
			// Seed a committed claim using the actual approved operation and audit.
			tx, e := s.begin(ctx)
			if e != nil {
				t.Fatal(e)
			}
			t.Cleanup(func() { tx.Rollback() })
			op.State = "running"
			now := time.Now().UTC()
			op.StartedAt = &now
			raw, e := json.Marshal(op)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = tx.ExecContext(ctx, `UPDATE management_operations SET state='running',document=$1,lease_id=$2,lease_until=clock_timestamp()+interval '60 seconds' WHERE id=$3 AND project_id=$4`, raw, lease, op.ID, a.ProjectID); e != nil {
				t.Fatal(e)
			}
			if e = audit(ctx, tx, a, "operation.running", &op.PlanID, &op.ID, nil, nil, "", "restart-fixture"); e != nil {
				t.Fatal(e)
			}
			if e = tx.Commit(); e != nil {
				t.Fatal(e)
			}
			if staged {
				tx, e := s.begin(ctx)
				if e != nil {
					t.Fatal(e)
				}
				defer tx.Rollback()
				op.Steps, e = probe.Stage(ctx, tx, a.ProjectID, op.ID, physicalCommand())
				if e != nil {
					t.Fatal(e)
				}
				op.Phase = "staged"
				op.ResidualResources = preparedResources(op.Steps)
				if e = writePrepared(ctx, tx, *op, lease); e != nil {
					t.Fatal(e)
				}
				if e = audit(ctx, tx, a, "operation.staged", &op.PlanID, &op.ID, nil, nil, "", "restart-fixture"); e != nil {
					t.Fatal(e)
				}
				if e = commitPrepared(tx); e != nil {
					t.Fatal(e)
				}
			}
			if _, e = probe.db.ExecContext(ctx, `UPDATE management_operations SET lease_until=clock_timestamp()-interval '1 second' WHERE id=$1`, op.ID); e != nil {
				t.Fatal(e)
			}
			// New service and adapter retain no old worker's in-memory state.
			freshProbe := &preparedProbe{db: probe.db, resource: probe.resource}
			fresh := New(probe.db, freshProbe, func(context.Context, Actor) error { return nil })
			freshProbe.service = fresh
			for sweep := 0; sweep < 2; sweep++ {
				if worked, e := fresh.RunOnce(ctx); e != nil || worked {
					t.Fatalf("expiry must not replay an operation: worked=%v error=%v", worked, e)
				}
			}
			current := readPrepared(t, fresh, a, op.ID)
			if current.State != "recovery_required" || current.Phase != op.Phase || current.CompletedAt == nil || current.ProjectRevision != op.ProjectRevision {
				t.Fatalf("restart lost durable checkpoint: %+v", current)
			}
			var leased, active bool
			if e = probe.db.QueryRowContext(ctx, `SELECT lease_id IS NOT NULL OR lease_until IS NOT NULL FROM management_operations WHERE id=$1`, op.ID).Scan(&leased); e != nil || leased {
				t.Fatalf("restart retained lease: %v %v", leased, e)
			}
			if e = probe.db.QueryRowContext(ctx, `SELECT active_operation IS NOT NULL FROM management_project_heads WHERE project_id=$1`, a.ProjectID).Scan(&active); e != nil || active {
				t.Fatalf("restart retained active claim: %v %v", active, e)
			}
			var audits, rows int
			if e = probe.db.QueryRowContext(ctx, `SELECT count(*) FROM management_audit WHERE operation_id=$1 AND event='operation.lease_expired'`, op.ID).Scan(&audits); e != nil || audits != 1 {
				t.Fatalf("expiry audit count=%d error=%v", audits, e)
			}
			if e = probe.db.QueryRowContext(ctx, `SELECT count(*) FROM probe WHERE project_id=$1`, a.ProjectID).Scan(&rows); e != nil || rows != 0 {
				t.Fatal("restart replayed metadata commands", e)
			}
			if staged {
				if len(current.ResidualResources) != 1 || current.ResidualResources[0] != probe.resource.String() || len(current.Steps) != 1 || current.Steps[0].State != "staged" {
					t.Fatalf("staged residual obligation discarded: %+v", current)
				}
				var physical string
				if e = probe.db.QueryRowContext(ctx, `SELECT state FROM physical_probe WHERE project_id=$1 AND operation_id=$2`, a.ProjectID, op.ID).Scan(&physical); e != nil || physical != "staged" {
					t.Fatal("restart implicitly cleaned physical probe", e)
				}
				if _, e = fresh.Plan(ctx, a, PlanInput{BaseRevision: "0", Commands: physicalCommand()}, "restart-barrier"); safeError(e) != "RECOVERY_REQUIRED" {
					t.Fatalf("ordinary plan ignored residual barrier: %v", e)
				}
			} else {
				if len(current.ResidualResources) != 0 {
					t.Fatal("claim-only restart invented physical effects")
				}
				if e = probe.db.QueryRowContext(ctx, `SELECT count(*) FROM physical_probe`).Scan(&rows); e != nil || rows != 0 {
					t.Fatal("claim-only restart provisioned physical probe", e)
				}
			}
			// A detached worker's old lease cannot write or replace bookkeeping.
			tx, e = fresh.begin(ctx)
			if e != nil {
				t.Fatal(e)
			}
			if e = writePrepared(ctx, tx, *op, lease); safeError(e) != "VERSION_CONFLICT" {
				tx.Rollback()
				t.Fatalf("stale worker wrote checkpoint: %v", e)
			}
			tx.Rollback()
			if e = fresh.failOperation(ctx, *op, lease, fault(503, "DETACHED_WORKER")); e != nil {
				t.Fatal(e)
			}
			after := readPrepared(t, fresh, a, op.ID)
			left, _ := json.Marshal(current)
			right, _ := json.Marshal(after)
			if string(left) != string(right) || restartSnapshotRecord(t, fresh, a.ProjectID) != before {
				t.Fatal("restart/stale lease changed operation or immutable snapshot")
			}
		})
	}
}

func restartSnapshotRecord(t *testing.T, s *Service, project uuid.UUID) string {
	t.Helper()
	var record string
	if e := s.db.QueryRow(`SELECT COALESCE(jsonb_agg(jsonb_build_object('revision',revision,'configuration',configuration,'digest',digest,'operation_id',operation_id) ORDER BY revision),'[]'::jsonb)::text FROM management_snapshots WHERE project_id=$1`, project).Scan(&record); e != nil {
		t.Fatal(e)
	}
	return record
}
