package analytics

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"testing"
)

// Independent fixtures use synthetic native rows in owned PostgreSQL only.
func TestAnalyticsRecoveryRollbackCannotPublishObservation(t *testing.T) {
	f := setup(t, true)
	tx, e := f.db.BeginTx(context.Background(), nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	_, e = tx.Exec(`INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at) VALUES($1,'development',$2,$3,'owner','queued',clock_timestamp()+interval '1 minute')`, f.p.ProjectID, f.function, f.deployment)
	if e != nil {
		t.Fatal(e)
	}
	if e = tx.Rollback(); e != nil {
		t.Fatal(e)
	}
	to := f.end()
	u, e := f.s.Usage(context.Background(), f.p, Options{From: &f.covered, To: &to})
	if e != nil || u.ExecutionCount != 0 {
		t.Fatalf("rolled back admission became usage: %+v %v", u, e)
	}
}

func TestAnalyticsRecoveryCurrentOwnerAndDeleteFence(t *testing.T) {
	f := setup(t, true)
	f.admit(t, f.end())
	to := f.end()
	o := Options{From: &f.covered, To: &to}
	if _, e := f.s.Usage(context.Background(), Principal{ProjectID: f.p.ProjectID, DeveloperID: uuid.New()}, o); !errors.Is(e, ErrNotFound) {
		t.Fatalf("foreign owner: %v", e)
	}
	f.exec(t, `UPDATE projects SET is_archived=true WHERE id=$1`, f.p.ProjectID)
	if _, e := f.s.Metrics(context.Background(), f.p, o); !errors.Is(e, ErrNotFound) {
		t.Fatalf("archived project: %v", e)
	}
	f.exec(t, `UPDATE projects SET is_archived=false WHERE id=$1`, f.p.ProjectID)
	f.exec(t, `INSERT INTO functions_operations(project_id,environment,kind,resource_id,state) VALUES($1,'development','internal_project_delete',$1,'draining')`, f.p.ProjectID)
	if _, e := f.s.Usage(context.Background(), f.p, o); !errors.Is(e, ErrNotFound) {
		t.Fatalf("draining project: %v", e)
	}
}
