package triggers

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/execution"
)

// Synthetic SQL hook intentionally omits the durable job/reservation. This is
// a negative seam test, never qualified admission or actual runtime acceptance.
type reviewDisconnectedAdmission struct{ deployment uuid.UUID }

func (a reviewDisconnectedAdmission) Admit(ctx context.Context, tx *sql.Tx, r AdmissionRequest) (execution.Execution, error) {
	var out execution.Execution
	err := tx.QueryRowContext(ctx, `INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at) VALUES($1,$2,$3,$4,'trigger','queued',clock_timestamp()+interval '30 seconds') RETURNING id`, r.Trigger.ProjectID, r.Trigger.Environment, r.Trigger.FunctionID, a.deployment).Scan(&out.ID)
	return out, err
}
func TestReviewScheduleRejectsDisconnectedAdmissionAtomically(t *testing.T) {
	f := setup(t)
	f.simulate()
	ctx := context.Background()
	tr, err := f.s.CreateTrigger(ctx, f.p, f.fid, uuid.New(), Create{Name: "review-schedule", Type: "schedule"})
	if err != nil {
		t.Fatal(err)
	}
	sc, err := f.s.PutSchedule(ctx, f.p, f.fid, tr.ID, uuid.New(), SchedulePut{"* * * * *", "UTC", "queue", "coalesce_latest", 0})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.s.UpdateTrigger(ctx, f.p, f.fid, tr.ID, uuid.New(), Update{ExpectedRevision: 1, Enabled: ptr(true)}); err != nil {
		t.Fatal(err)
	}
	f.exec(`UPDATE functions_schedules SET next_due_at=date_trunc('minute',clock_timestamp()) WHERE id=$1`, sc.ID)
	var before time.Time
	if err = f.s.DB.QueryRow(`SELECT next_due_at FROM functions_schedules WHERE id=$1`, sc.ID).Scan(&before); err != nil {
		t.Fatal(err)
	}
	f.s.Admission = reviewDisconnectedAdmission{f.deployment}
	if ok, err := f.s.TickSchedule(ctx, f.p.ProjectID, f.fid, tr.ID); ok || !errors.Is(err, ErrUnavailable) {
		t.Fatalf("disconnected admission accepted %v %v", ok, err)
	}
	var count int
	if err = f.s.DB.QueryRow(`SELECT (SELECT count(*) FROM functions_executions)+(SELECT count(*) FROM functions_deliveries)`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("partial admission effects %d %v", count, err)
	}
	var after time.Time
	if err = f.s.DB.QueryRow(`SELECT next_due_at FROM functions_schedules WHERE id=$1`, sc.ID).Scan(&after); err != nil || !after.Equal(before) {
		t.Fatalf("failed admission advanced occurrence %v %v", after, err)
	}
}
func TestReviewCronPhysicalSpringGapAndCancellation(t *testing.T) {
	c, err := parseCron("30 2 * * *")
	if err != nil {
		t.Fatal(err)
	}
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	next, err := c.next(context.Background(), time.Date(2026, 3, 8, 5, 0, 0, 0, time.UTC), loc)
	if err != nil || !next.Equal(time.Date(2026, 3, 9, 6, 30, 0, 0, time.UTC)) {
		t.Fatalf("nonexistent DST local minute executed: %v %v", next, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = c.next(ctx, time.Now(), loc); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("cancelled search continued %v", err)
	}
}
func TestReviewTriggerCursorSnapshotAndPurpose(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	for _, name := range []string{"review-a", "review-b", "review-c"} {
		if _, err := f.s.CreateTrigger(ctx, f.p, f.fid, uuid.New(), Create{Name: name, Type: "event", EventType: ptr("database.document.updated")}); err != nil {
			t.Fatal(err)
		}
	}
	page, err := f.s.ListTriggers(ctx, f.p, f.fid, ListOptions{Limit: 1})
	if err != nil || page.Page.NextCursor == nil {
		t.Fatal(page, err)
	}
	late, err := f.s.CreateTrigger(ctx, f.p, f.fid, uuid.New(), Create{Name: "review-late", Type: "event", EventType: ptr("database.document.updated")})
	if err != nil {
		t.Fatal(err)
	}
	next, err := f.s.ListTriggers(ctx, f.p, f.fid, ListOptions{Limit: 100, Cursor: *page.Page.NextCursor})
	if err != nil || len(next.Items) != 2 {
		t.Fatal(next, err)
	}
	if _, err = f.s.ListDeliveries(ctx, f.p, f.fid, late.ID, ListOptions{Cursor: *page.Page.NextCursor}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("cross-purpose cursor accepted %v", err)
	}
	forged := *page.Page.NextCursor
	forged = "A" + forged[1:]
	if forged == *page.Page.NextCursor {
		forged = "B" + forged[1:]
	}
	if _, err = f.s.ListTriggers(ctx, f.p, f.fid, ListOptions{Cursor: forged}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("forged cursor accepted %v", err)
	}
}
