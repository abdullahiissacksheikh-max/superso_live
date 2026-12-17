package service_test

import (
	"context"
	"superso.io/core/internal/modules/database/model"
	"testing"
	"time"
)

func TestPROG14AbortCannotDropConcurrentlyActivatedCandidate(t *testing.T) {
	db, p, svc, _ := indexesPG(t)
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	id, op := declareIndex(t, db, p, svc, &model.Index{Name: "review_abort", Collection: "items", IndexType: model.IndexTypeSingleField, Fields: []model.IndexField{{Field: "title", Type: "string", Order: "asc"}}})
	if e := svc.Prepare(ctx, p, op); e != nil {
		t.Fatal(e)
	}
	jobs, e := svc.Jobs(ctx, p, op)
	if e != nil || len(jobs) != 1 {
		t.Fatalf("jobs %+v %v", jobs, e)
	}
	name := jobs[0].PhysicalNames[0]
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	if e = svc.ActivateTx(ctx, tx, p, op); e != nil {
		t.Fatal(e)
	}
	done := make(chan error, 1)
	go func() { done <- svc.Abort(ctx, p, op) }()
	// Hold the valid activation transaction open; cleanup must not discard its
	// verified candidate based on the pre-commit metadata version.
	deadline := time.NewTimer(time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(time.Millisecond * 5)
	defer tick.Stop()
	removed := false
wait:
	for {
		select {
		case <-tick.C:
			if !physicalExists(t, db, name) {
				removed = true
				break wait
			}
		case <-deadline.C:
			break wait
		}
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal("abort did not return")
	}
	status, e := svc.Status(context.Background(), p, id)
	if e != nil {
		t.Fatal(e)
	}
	if removed || !status.PhysicalVerified || status.State != "ready" {
		t.Fatalf("abort removed activated candidate: removedBeforeCommit=%v status=%+v", removed, status)
	}
}
