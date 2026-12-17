package management

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
)

// This probe tests coordinator transaction/phase invariants, not physical index
// correctness. Core's real physical preparation has separate PostgreSQL tests.
type preparedProbe struct {
	probeAdapter
	db                                 *database.DB
	service                            *Service
	resource                           uuid.UUID
	prepareFail, retireFail, stageFail bool
	failEmptyValidation                bool
}

func (p *preparedProbe) Validate(_ context.Context, _ *sql.Tx, _ uuid.UUID, commands []Command) (map[string]any, error) {
	if p.failEmptyValidation && len(commands) == 0 {
		return nil, fault(422, "VALIDATION_FAILED")
	}
	return map[string]any{}, nil
}
func (p *preparedProbe) RequiresPreparation(c []Command) bool { return len(c) > 0 }
func (p *preparedProbe) Snapshot(ctx context.Context, tx *sql.Tx, project uuid.UUID) (json.RawMessage, map[string]any, error) {
	var n int
	if e := tx.QueryRowContext(ctx, "SELECT count(*) FROM probe WHERE project_id=$1", project).Scan(&n); e != nil {
		return nil, nil, e
	}
	var state string
	e := tx.QueryRowContext(ctx, "SELECT state FROM physical_probe WHERE project_id=$1", project).Scan(&state)
	if e != nil && !errors.Is(e, sql.ErrNoRows) {
		return nil, nil, e
	}
	b, e := json.Marshal(map[string]any{"count": n, "physical": state})
	return b, map[string]any{"probe": true}, e
}
func (p *preparedProbe) Stage(ctx context.Context, tx *sql.Tx, project, op uuid.UUID, commands []Command) ([]Step, error) {
	if len(commands) == 0 {
		return []Step{}, nil
	}
	_, e := tx.ExecContext(ctx, "INSERT INTO physical_probe(project_id,operation_id,state)VALUES($1,$2,'staged')", project, op)
	if e != nil {
		return nil, e
	}
	if p.stageFail {
		return nil, fault(422, "INDEX_VALUE_INVALID")
	}
	return []Step{{ID: commands[0].ID, ResourceID: p.resource.String(), Revision: "1", State: "staged"}}, nil
}
func (p *preparedProbe) Prepare(ctx context.Context, project, op uuid.UUID) error {
	var n int
	if e := p.db.QueryRowContext(ctx, "SELECT count(*) FROM physical_probe WHERE project_id=$1 AND operation_id=$2", project, op).Scan(&n); e != nil {
		return e
	}
	if n == 0 {
		return nil
	}
	if e := p.service.AuthorizePreparation(ctx, project, op); e != nil {
		return e
	}
	var raw []byte
	if e := p.db.QueryRowContext(ctx, "SELECT document FROM management_operations WHERE project_id=$1 AND id=$2", project, op).Scan(&raw); e != nil {
		return e
	}
	var operation Operation
	if e := json.Unmarshal(raw, &operation); e != nil {
		return e
	}
	if operation.Phase != "staged" || operation.State != "running" {
		return errors.New("physical preparation before durable staging")
	}
	if p.prepareFail {
		return fault(503, "INDEX_BUILD_FAILED")
	}
	return nil
}
func (p *preparedProbe) Activate(ctx context.Context, tx *sql.Tx, project, op uuid.UUID, commands []Command, staged []Step) ([]Step, error) {
	if len(commands) == 0 {
		return []Step{}, nil
	}
	if e := p.service.AuthorizePreparation(ctx, project, op); e != nil {
		return nil, e
	}
	if _, e := tx.ExecContext(ctx, "UPDATE physical_probe SET state='activated' WHERE project_id=$1 AND operation_id=$2", project, op); e != nil {
		return nil, e
	}
	for _, c := range commands {
		if _, e := p.probeAdapter.Apply(ctx, tx, project, c); e != nil {
			return nil, e
		}
	}
	return staged, nil
}
func (p *preparedProbe) Retire(ctx context.Context, project, op uuid.UUID) error {
	var state string
	e := p.db.QueryRowContext(ctx, "SELECT state FROM physical_probe WHERE project_id=$1 AND operation_id=$2", project, op).Scan(&state)
	if errors.Is(e, sql.ErrNoRows) {
		return nil
	}
	if e != nil {
		return e
	}
	if p.retireFail {
		return fault(503, "INDEX_RETIRE_FAILED")
	}
	if state != "activated" && state != "retired" {
		return errors.New("retirement before activation")
	}
	_, e = p.db.ExecContext(ctx, "UPDATE physical_probe SET state='retired' WHERE project_id=$1 AND operation_id=$2", project, op)
	return e
}
func (p *preparedProbe) Abort(ctx context.Context, project, op uuid.UUID) error {
	var state string
	if e := p.db.QueryRowContext(ctx, "SELECT state FROM physical_probe WHERE project_id=$1 AND operation_id=$2", project, op).Scan(&state); e != nil {
		return e
	}
	if state != "staged" && state != "cancelled" {
		return errors.New("abort would remove activated resources")
	}
	_, e := p.db.ExecContext(ctx, "UPDATE physical_probe SET state='cancelled' WHERE project_id=$1 AND operation_id=$2", project, op)
	return e
}
func (p *preparedProbe) Finalize(ctx context.Context, tx *sql.Tx, project, op uuid.UUID, commands []Command, steps []Step) ([]Step, error) {
	if len(commands) == 0 {
		return []Step{}, nil
	}
	var state string
	if e := tx.QueryRowContext(ctx, "SELECT state FROM physical_probe WHERE project_id=$1 AND operation_id=$2", project, op).Scan(&state); e != nil {
		return nil, e
	}
	if state != "retired" {
		return nil, errors.New("success before retirement")
	}
	out := append([]Step(nil), steps...)
	for i := range out {
		out[i].Revision = "2"
	}
	return out, nil
}
func preparedProbeFixture(t *testing.T) (*Service, *preparedProbe, Actor) {
	t.Helper()
	db, project, owner := coordinatorFixture(t)
	if _, e := db.Exec("CREATE TABLE physical_probe(project_id UUID PRIMARY KEY,operation_id UUID,state TEXT NOT NULL)"); e != nil {
		t.Fatal(e)
	}
	p := &preparedProbe{db: db, resource: uuid.New()}
	s := New(db, p, func(context.Context, Actor) error { return nil })
	p.service = s
	a := testActor(project, owner)
	a.Scopes = append(a.Scopes, "indexes.write", "resources.delete")
	return s, p, a
}
func submitPrepared(t *testing.T, s *Service, a Actor, input PlanInput) *Operation {
	t.Helper()
	p, e := s.Plan(context.Background(), a, input, "")
	if e != nil {
		t.Fatal(e)
	}
	approval, e := s.ConfirmOwner(context.Background(), a.ActorID, a.ProjectID, p.ID, p.Digest, p.BaseRevision, "")
	if e != nil {
		t.Fatal(e)
	}
	op, e := s.Apply(context.Background(), a, p.ID, approval.ID, uuid.New(), p.BaseRevision, "")
	if e != nil {
		t.Fatal(e)
	}
	return op
}
func physicalCommand() []Command {
	return []Command{{ID: "physical", Method: "POST", Route: "/database/indexes", Spec: json.RawMessage(`{"index_type":"single_field"}`)}}
}
func readPrepared(t *testing.T, s *Service, a Actor, id uuid.UUID) *Operation {
	t.Helper()
	op, e := s.GetOperation(context.Background(), a, id)
	if e != nil {
		t.Fatal(e)
	}
	return op
}
func TestPreparedWorkerDurablePhasesAndImmutableSnapshots(t *testing.T) {
	s, p, a := preparedProbeFixture(t)
	op := submitPrepared(t, s, a, PlanInput{BaseRevision: "0", Commands: physicalCommand()})
	if done, e := s.RunOnce(context.Background()); e != nil || !done {
		t.Fatalf("run %v %v", done, e)
	}
	current := readPrepared(t, s, a, op.ID)
	if current.State != "succeeded" || current.Phase != "retired" || current.ProjectRevision != "2" || len(current.ResidualResources) != 0 || current.Steps[0].Revision != "2" {
		t.Fatalf("bad final operation %+v", current)
	}
	rows, e := p.db.Query("SELECT revision,configuration FROM management_snapshots WHERE project_id=$1 ORDER BY revision", a.ProjectID)
	if e != nil {
		t.Fatal(e)
	}
	defer rows.Close()
	states := []string{}
	for rows.Next() {
		var rev int
		var raw []byte
		if e = rows.Scan(&rev, &raw); e != nil {
			t.Fatal(e)
		}
		var v struct {
			Physical string `json:"physical"`
		}
		if e = json.Unmarshal(raw, &v); e != nil {
			t.Fatal(e)
		}
		states = append(states, v.Physical)
	}
	if e = rows.Err(); e != nil {
		t.Fatal(e)
	}
	if len(states) != 3 || states[0] != "" || states[1] != "activated" || states[2] != "retired" {
		t.Fatalf("snapshots overwritten or missing %v", states)
	}
}
func TestPreparedWorkerFailurePreservesPhaseAndRequiresApprovedRecovery(t *testing.T) {
	for _, phase := range []string{"staged", "activated"} {
		t.Run(phase, func(t *testing.T) {
			s, p, a := preparedProbeFixture(t)
			p.prepareFail = phase == "staged"
			p.retireFail = phase == "activated"
			op := submitPrepared(t, s, a, PlanInput{BaseRevision: "0", Commands: physicalCommand()})
			if _, e := s.RunOnce(context.Background()); e != nil {
				t.Fatal(e)
			}
			current := readPrepared(t, s, a, op.ID)
			if current.State != "recovery_required" || current.Phase != phase || len(current.ResidualResources) != 1 || current.Steps[0].State != phase {
				t.Fatalf("lost committed effects %+v", current)
			}
			rev := "0"
			if phase == "activated" {
				rev = "1"
			}
			if _, e := s.Plan(context.Background(), a, PlanInput{BaseRevision: rev, Commands: physicalCommand()}, ""); safeError(e) != "RECOVERY_REQUIRED" {
				t.Fatalf("normal plan ignored residuals %v", e)
			}
			if _, e := s.Plan(context.Background(), a, PlanInput{BaseRevision: rev, RecoveryOperationID: &op.ID, Commands: physicalCommand()}, ""); safeError(e) != "RECOVERY_MUST_BE_CLEANUP_ONLY" {
				t.Fatalf("replayed unapproved old commands %v", e)
			}
			p.prepareFail = false
			p.retireFail = false
			recovery := submitPrepared(t, s, a, PlanInput{BaseRevision: rev, RecoveryOperationID: &op.ID})
			p.failEmptyValidation = true // no fallible stage remains after recovery cleanup commits
			if _, e := s.RunOnce(context.Background()); e != nil {
				t.Fatal(e)
			}
			result := readPrepared(t, s, a, recovery.ID)
			old := readPrepared(t, s, a, op.ID)
			if result.State != "succeeded" || old.Phase != "recovered" || len(old.ResidualResources) != 0 {
				t.Fatalf("bad recovery new=%+v old=%+v", result, old)
			}
			var n int
			if e := p.db.QueryRow("SELECT count(*) FROM probe WHERE project_id=$1", a.ProjectID).Scan(&n); e != nil {
				t.Fatal(e)
			}
			expected := 0
			if phase == "activated" {
				expected = 1
			}
			if n != expected {
				t.Fatalf("recovery replayed commands count%d", n)
			}
			var snapshot, actual string
			if e := p.db.QueryRow("SELECT configuration->>'physical' FROM management_snapshots WHERE project_id=$1 AND revision=(SELECT revision FROM management_project_heads WHERE project_id=$1)", a.ProjectID).Scan(&snapshot); e != nil {
				t.Fatal(e)
			}
			if e := p.db.QueryRow("SELECT state FROM physical_probe WHERE project_id=$1", a.ProjectID).Scan(&actual); e != nil {
				t.Fatal(e)
			}
			if snapshot != actual {
				t.Fatalf("cleanup barrier cleared before snapshot: snapshot=%s actual=%s", snapshot, actual)
			}
		})
	}
}
func TestPreparedWorkerStageRollbackAndExpiryBookkeeping(t *testing.T) {
	t.Run("staging rollback", func(t *testing.T) {
		s, p, a := preparedProbeFixture(t)
		p.stageFail = true
		op := submitPrepared(t, s, a, PlanInput{BaseRevision: "0", Commands: physicalCommand()})
		if _, e := s.RunOnce(context.Background()); e != nil {
			t.Fatal(e)
		}
		current := readPrepared(t, s, a, op.ID)
		if current.Phase != "" || current.State != "failed" || current.Steps[0].State != "not_applied" {
			t.Fatalf("bad rolled back state %+v", current)
		}
		var n int
		p.db.QueryRow("SELECT count(*) FROM physical_probe").Scan(&n)
		if n != 0 {
			t.Fatal("staging escaped transaction")
		}
	})
	t.Run("activated lease expiry retains effects", func(t *testing.T) {
		s, p, a := preparedProbeFixture(t)
		p.retireFail = true
		op := submitPrepared(t, s, a, PlanInput{BaseRevision: "0", Commands: physicalCommand()})
		if _, e := s.RunOnce(context.Background()); e != nil {
			t.Fatal(e)
		}
		current := readPrepared(t, s, a, op.ID)
		current.State = "running"
		raw, _ := json.Marshal(current)
		if _, e := p.db.Exec("UPDATE management_operations SET state='running',document=$1,lease_id=$2,lease_until=$3 WHERE id=$4", raw, uuid.New(), time.Now().Add(-time.Minute), op.ID); e != nil {
			t.Fatal(e)
		}
		if e := s.recoverExpired(context.Background()); e != nil {
			t.Fatal(e)
		}
		current = readPrepared(t, s, a, op.ID)
		if current.Phase != "activated" || current.State != "recovery_required" || current.Steps[0].State != "activated" || current.ProjectRevision != "1" || len(current.ResidualResources) != 1 {
			t.Fatalf("expiry erased activated effects %+v", current)
		}
	})
}

func TestPreparedWorkerPriorPlanCannotIgnoreNewResiduals(t *testing.T) {
	s, p, a := preparedProbeFixture(t)
	prior := planProbe(t, s, a, physicalCommand())
	approval, e := s.ConfirmOwner(context.Background(), a.ActorID, a.ProjectID, prior.ID, prior.Digest, "0", "")
	if e != nil {
		t.Fatal(e)
	}
	p.prepareFail = true
	submitPrepared(t, s, a, PlanInput{BaseRevision: "0", Commands: physicalCommand()})
	if _, e = s.RunOnce(context.Background()); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Apply(context.Background(), a, prior.ID, approval.ID, uuid.New(), "0", ""); safeError(e) != "RECOVERY_REQUIRED" {
		t.Fatalf("stale pre-existing plan ignored physical recovery %v", e)
	}
}

func TestPreparedRecoverySnapshotFailureRetainsOriginalBarrier(t *testing.T) {
	s, p, a := preparedProbeFixture(t)
	p.retireFail = true
	op := submitPrepared(t, s, a, PlanInput{BaseRevision: "0", Commands: physicalCommand()})
	if _, e := s.RunOnce(context.Background()); e != nil {
		t.Fatal(e)
	}
	p.retireFail = false
	recovery := submitPrepared(t, s, a, PlanInput{BaseRevision: "1", RecoveryOperationID: &op.ID})
	if _, e := p.db.Exec(`CREATE FUNCTION reject_cleanup_snapshot() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.configuration->>'physical'='retired' THEN RAISE EXCEPTION 'synthetic snapshot failure'; END IF; RETURN NEW; END $$; CREATE TRIGGER reject_cleanup_snapshot BEFORE INSERT ON management_snapshots FOR EACH ROW EXECUTE FUNCTION reject_cleanup_snapshot()`); e != nil {
		t.Fatal(e)
	}
	if _, e := s.RunOnce(context.Background()); e != nil {
		t.Fatal(e)
	}
	old := readPrepared(t, s, a, op.ID)
	current := readPrepared(t, s, a, recovery.ID)
	if old.Phase != "activated" || old.State != "recovery_required" || len(old.ResidualResources) != 1 || current.State == "succeeded" {
		t.Fatalf("failed snapshot lost original recovery receipt old=%+v current=%+v", old, current)
	}
	if _, e := s.Plan(context.Background(), a, PlanInput{BaseRevision: "1", Commands: physicalCommand()}, ""); safeError(e) != "RECOVERY_REQUIRED" {
		t.Fatalf("snapshot failure opened ordinary writes %v", e)
	}
}

// Exercises ordinary long-worker lease renewal and cancellation bookkeeping.
// This is separate from the unresolved runtime authorization/preflight timing
// qualification and supplies no evidence for that restricted scenario.
type waitingPreparedProbe struct {
	*preparedProbe
	entered chan struct{}
}

func (p *waitingPreparedProbe) Prepare(ctx context.Context, project, op uuid.UUID) error {
	if e := p.preparedProbe.Prepare(ctx, project, op); e != nil {
		return e
	}
	close(p.entered)
	<-ctx.Done()
	return ctx.Err()
}
func TestPreparedWorkerRenewsLongLeaseAndRetainsCancelledIntent(t *testing.T) {
	s, p, a := preparedProbeFixture(t)
	waiting := &waitingPreparedProbe{p, make(chan struct{})}
	if e := s.SetPreparedAdapter(waiting); e != nil {
		t.Fatal(e)
	}
	op := submitPrepared(t, s, a, PlanInput{BaseRevision: "0", Commands: physicalCommand()})
	done := make(chan error, 1)
	exited := make(chan struct{})
	workerCtx, stop := context.WithCancel(context.Background())
	t.Cleanup(func() {
		stop()
		select {
		case <-exited:
		case <-time.After(3 * time.Second):
			t.Error("worker cleanup did not finish")
		}
	})
	go func() { defer close(exited); _, e := s.RunOnce(workerCtx); done <- e }()
	select {
	case <-waiting.entered:
	case <-time.After(10 * time.Second):
		t.Fatal("worker did not enter prepared phase")
	}
	var initial time.Time
	if e := p.db.QueryRow("SELECT lease_until FROM management_operations WHERE id=$1", op.ID).Scan(&initial); e != nil {
		t.Fatal(e)
	}
	deadline := time.Now().Add(8 * time.Second)
	renewed := false
	for time.Now().Before(deadline) {
		var current time.Time
		if e := p.db.QueryRow("SELECT lease_until FROM management_operations WHERE id=$1", op.ID).Scan(&current); e != nil {
			t.Fatal(e)
		}
		if current.After(initial) {
			renewed = true
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !renewed {
		t.Fatal("long preparation did not renew coordinator lease")
	}
	cancelled, e := s.Cancel(context.Background(), a, op.ID, "lease-fixture")
	if e != nil || cancelled.State != "cancel_requested" {
		t.Fatalf("cancel request %+v %v", cancelled, e)
	}
	select {
	case e = <-done:
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("cancelled preparation did not stop")
	}
	current := readPrepared(t, s, a, op.ID)
	if current.State != "recovery_required" || current.Phase != "staged" || len(current.ResidualResources) != 1 || current.Steps[0].SafeError != "OPERATION_CANCELLED" {
		t.Fatalf("cancellation discarded durable intent %+v", current)
	}
	var liveLease bool
	if e = p.db.QueryRow("SELECT lease_id IS NOT NULL OR lease_until IS NOT NULL FROM management_operations WHERE id=$1", op.ID).Scan(&liveLease); e != nil || liveLease {
		t.Fatalf("cancelled worker retained lease %v %v", liveLease, e)
	}
}
