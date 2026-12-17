package service_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/model"
)

func TestIndexAbortReplayPreservesReplacementGeneration(t *testing.T) {
	for _, originalState := range []string{"cancelled", "failed"} {
		t.Run(originalState, func(t *testing.T) {
			db, p, svc, _ := indexesPG(t)
			ctx := context.Background()
			if originalState == "failed" {
				seedIndexDocument(t, db, p, "items", "one", `{"key":"same"}`)
				seedIndexDocument(t, db, p, "items", "two", `{"key":"same"}`)
			}
			id, original := declareIndex(t, db, p, svc, &model.Index{Name: "items_key", Collection: "items", IndexType: model.IndexTypeUnique, Fields: []model.IndexField{{Field: "key", Type: "string", Order: "asc"}}})
			err := svc.Prepare(ctx, p, original)
			if originalState == "failed" {
				if err == nil || err.Error() != "UNIQUE_CONFLICT" {
					t.Fatalf("expected failed unique build, got %v", err)
				}
				if _, err := db.Exec(`DELETE FROM db_documents WHERE project_id=$1 AND collection='items' AND doc_id='two'`, p); err != nil {
					t.Fatal(err)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				if err := svc.Abort(ctx, p, original); err != nil {
					t.Fatal(err)
				}
			}
			prior, err := svc.Jobs(ctx, p, original)
			if err != nil || len(prior) != 1 || prior[0].State != originalState {
				t.Fatalf("expected original job in %s, got %+v (%v)", originalState, prior, err)
			}
			current, err := svc.Get(ctx, p, id)
			if err != nil {
				t.Fatal(err)
			}
			replacement := uuid.New()
			if err := indexTx(t, db, func(tx *sql.Tx) error {
				_, err := svc.EnqueueTx(ctx, tx, p, replacement, &model.Index{ID: id}, &current.Revision, "rebuild")
				return err
			}); err != nil {
				t.Fatal(err)
			}
			if err := svc.Prepare(ctx, p, replacement); err != nil {
				t.Fatal(err)
			}
			jobs, err := svc.Jobs(ctx, p, replacement)
			if err != nil || len(jobs) != 1 || jobs[0].State != "prepared" || len(jobs[0].PhysicalNames) == 0 || jobs[0].Generation != prior[0].Generation {
				t.Fatalf("expected prepared replacement of same generation, got %+v (%v)", jobs, err)
			}
			for _, name := range jobs[0].PhysicalNames {
				if !physicalExists(t, db, name) {
					t.Fatal("replacement artifact missing before replay")
				}
			}
			if err := svc.Abort(ctx, p, original); err != nil {
				t.Fatal(err)
			}
			for _, name := range jobs[0].PhysicalNames {
				if !physicalExists(t, db, name) {
					t.Fatal("abort replay removed prepared replacement artifact")
				}
			}
			current, err = svc.Get(ctx, p, id)
			if err != nil || !current.ConstraintEnforced {
				t.Fatalf("replacement constraint lost after replay (%v)", err)
			}
			if err := indexTx(t, db, func(tx *sql.Tx) error { return svc.ActivateTx(ctx, tx, p, replacement) }); err != nil {
				t.Fatal(err)
			}
			if err := svc.Retire(ctx, p, replacement); err != nil {
				t.Fatal(err)
			}
			if err := svc.Abort(ctx, p, original); err != nil {
				t.Fatal(err)
			}
			active, err := svc.Status(ctx, p, id)
			if err != nil || !active.PhysicalVerified || !active.ConstraintEnforced || active.State != "ready" || active.Generation != jobs[0].Generation {
				t.Fatalf("expected ready replacement after replay (%v)", err)
			}
		})
	}
}
