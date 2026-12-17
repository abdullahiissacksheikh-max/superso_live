package workerengine_test

import (
	"context"
	"database/sql"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/workerengine"
	"testing"
	"time"
)

func TestCustodyRecoveryIgnoredCallbackDeadlineStillRollsBack(t *testing.T) {
	f := setup(t)
	l, e := f.store.Claim(context.Background(), f.peer, request())
	if e != nil || l == nil {
		t.Fatal(e)
	}
	if _, e = f.db.Exec(`UPDATE functions_jobs SET lease_expires_at=clock_timestamp()+interval '150 milliseconds' WHERE id=$1`, l.JobID); e != nil {
		t.Fatal(e)
	}
	e = f.store.WithObjectAuthority(context.Background(), f.peer, l.JobID, proof(l), func(ctx context.Context, tx *sql.Tx, j workerengine.Job, _ workerengine.Lease) error {
		if _, e := tx.ExecContext(ctx, `UPDATE functions_quotas SET policy='{"recovery_ignored_deadline":true}' WHERE project_id=$1`, j.ProjectID); e != nil {
			return e
		}
		time.Sleep(200 * time.Millisecond) // trusted callback deliberately ignores ctx
		return nil
	})
	if e == nil {
		t.Fatal("callback outlived physical authority but committed")
	}
	var marker bool
	if e = f.db.QueryRow(`SELECT policy ? 'recovery_ignored_deadline' FROM functions_quotas WHERE project_id=$1`, f.project).Scan(&marker); e != nil || marker {
		t.Fatal("expired callback committed SQL", marker, e)
	}
}

func TestCustodyRecoveryCallbackSnapshotsCannotRewriteAuthority(t *testing.T) {
	f := setup(t)
	l, e := f.store.Claim(context.Background(), f.peer, request())
	if e != nil || l == nil {
		t.Fatal(e)
	}
	e = f.store.WithObjectAuthority(context.Background(), f.peer, l.JobID, proof(l), func(_ context.Context, _ *sql.Tx, j workerengine.Job, l workerengine.Lease) error {
		if j.BuildProfile == nil || l.SourceID == nil {
			t.Fatal("fixture lacks pinned mutable fields")
		}
		j.BuildProfile.Receipt.Payload[0] = 'X'
		j.BuildProfile.Policy.Offline.Tools["/superso/bin/npm"] = "reviewer-mutation"
		j.Runtime.Capabilities[0] = 'x'
		*l.SourceID = uuid.New()
		return nil
	})
	if e != nil {
		t.Fatal("detached callback mutation changed original authority", e)
	}
	if _, e = f.store.Assignment(context.Background(), f.peer, l.JobID, proof(l)); e != nil {
		t.Fatal("callback poisoned subsequent original assignment", e)
	}
}
