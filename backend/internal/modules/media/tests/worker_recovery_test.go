package tests

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
	"testing"
	"time"
)

func TestWorkerRenewalAndRecovery(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host")
	s := createLiveSession(t, e, a, host, nil)
	store := e.svcs.ActiveRepository()
	ctx := context.Background()
	first, err := store.RegisterInstance(ctx, "worker1", "worker-test", 1)
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.RegisterInstance(ctx, "worker2", "worker-test", 1)
	if err != nil {
		t.Fatal(err)
	}
	j, err := store.CreateJob(ctx, &model.LiveProcessingJob{SessionID: s.ID, ProjectID: a.ProjectID, JobType: model.JobTypeTranscode, MaxRetries: 2, SourceRef: []byte("{}")})
	if err != nil {
		t.Fatal(err)
	}
	claim := func(worker string) {
		if _, err := store.ClaimJob(ctx, j.ID, worker); err != nil {
			t.Fatal(err)
		}
		if _, err := store.StartJob(ctx, j.ID, worker); err != nil {
			t.Fatal(err)
		}
	}
	expire := func() {
		if _, err := e.db.ExecContext(ctx, `UPDATE live_processing_jobs SET claimed_at=now()-interval '3 minutes' WHERE id=$1`, j.ID); err != nil {
			t.Fatal(err)
		}
	}
	sweep := func(state model.JobState) {
		if _, err := store.RequeueStaleJobs(ctx, time.Now().Add(-2*time.Minute)); err != nil {
			t.Fatal(err)
		}
		actual, err := store.GetJob(ctx, j.ID)
		if err != nil || actual.State != state {
			t.Fatalf("want %s got %v, %v", state, actual, err)
		}
	}
	claim("binary:first")
	blocked := errors.New("queue full")
	if err := store.DrainWorkerEvents(ctx, first.ID, func(ev repository.WorkerEvent) error { return blocked }); !errors.Is(err, blocked) {
		t.Fatal("dispatch should roll back", err)
	}
	for _, step := range []struct {
		id   uuid.UUID
		want int
	}{{first.ID, 2}, {second.ID, 2}, {first.ID, 0}} {
		n := 0
		if err := store.DrainWorkerEvents(ctx, step.id, func(ev repository.WorkerEvent) error {
			if ev.Job == j.ID {
				n++
			}
			return nil
		}); err != nil || n != step.want {
			t.Fatalf("got %d want %d %v", n, step.want, err)
		}
	}
	expire()
	if ok, err := store.RenewWorkerClaim(ctx, j.ID, "binary:first"); err != nil || !ok {
		t.Fatal("claim was lost", err)
	}
	sweep(model.JobStateRunning)
	expire()
	sweep(model.JobStatePending)
	claim("binary:next")
	if _, err := store.FinishJob(ctx, j.ID, "binary:first", []byte("{}")); err == nil {
		t.Fatal("stale worker committed")
	}
	expire()
	sweep(model.JobStateFailed)
	// A rolling restart cannot strand events produced with no cluster audience.
	if _, err := e.db.ExecContext(ctx, `UPDATE media_worker_events SET acks='{}',created_at=now()-interval '2 days' WHERE job_id=$1`, j.ID); err != nil {
		t.Fatal(err)
	}
	if err := store.DrainWorkerEvents(ctx, first.ID, func(ev repository.WorkerEvent) error { return nil }); err != nil {
		t.Fatal(err)
	}
	var orphan int
	if err := e.db.QueryRowContext(ctx, "SELECT count(*) FROM media_worker_events WHERE job_id=$1", j.ID).Scan(&orphan); err != nil || orphan != 0 {
		t.Fatal("orphaned dispatch rows", orphan, err)
	}
}
