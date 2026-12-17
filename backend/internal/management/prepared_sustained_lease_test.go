package management

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
)

type sustainedLeaseProbe struct {
	*preparedProbe
	original chan time.Time
	entered  chan struct{}
	release  chan struct{}
}

func (p *sustainedLeaseProbe) Stage(ctx context.Context, tx *sql.Tx, project, operation uuid.UUID, commands []Command) ([]Step, error) {
	steps, e := p.preparedProbe.Stage(ctx, tx, project, operation, commands)
	if e != nil {
		return nil, e
	}
	// Capture the actual claim deadline before staging commits and before the
	// production renewal goroutine starts. No clock or lease setting is changed.
	var original time.Time
	if e = tx.QueryRowContext(ctx, `SELECT lease_until FROM management_operations WHERE project_id=$1 AND id=$2`, project, operation).Scan(&original); e != nil {
		return nil, e
	}
	p.original <- original
	return steps, nil
}

func (p *sustainedLeaseProbe) Prepare(ctx context.Context, project, operation uuid.UUID) error {
	if e := p.preparedProbe.Prepare(ctx, project, operation); e != nil {
		return e
	}
	close(p.entered)
	select {
	case <-p.release:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Opt-in wall-clock acceptance for the real default coordinator heartbeat. It
// does not vary identity, approval, authorization policy or native job leases.
// Synthetic preparation lasts >60 seconds; no native five-minute build claim.
func TestPreparedSustainedLeaseBeyondOriginalDeadline(t *testing.T) {
	if os.Getenv("SUPERSO_SUSTAINED_LEASE_TEST") != "1" {
		t.Skip("opt in to one actual 65-second coordinator lease acceptance run")
	}
	raw := os.Getenv("MGMT_COORDINATOR_TEST_DSN")
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "postgres" || u.Host != "" || u.User != nil || u.Path != "/prog12_coordinator" || u.Fragment != "" || u.Query().Get("host") != "/Users/abdullahi/Desktop/superso_live/.run/p10/socket" || u.Query().Get("port") != "55510" || u.Query().Get("user") != "postgres" || u.Query().Get("sslmode") != "disable" {
		t.Fatal("refusing nonfixture sustained-lease database")
	}
	for key, values := range u.Query() {
		if len(values) != 1 || (key != "host" && key != "port" && key != "user" && key != "sslmode") {
			t.Fatal("refusing sustained-lease fixture options")
		}
	}
	s, probe, a := preparedProbeFixture(t)
	waiting := &sustainedLeaseProbe{preparedProbe: probe, original: make(chan time.Time, 1), entered: make(chan struct{}), release: make(chan struct{})}
	if e = s.SetPreparedAdapter(waiting); e != nil {
		t.Fatal(e)
	}
	op := submitPrepared(t, s, a, PlanInput{BaseRevision: "0", Commands: physicalCommand()})
	var baseline, baselineDigest string
	if e = probe.db.QueryRow(`SELECT configuration::text,digest FROM management_snapshots WHERE project_id=$1 AND revision=0`, a.ProjectID).Scan(&baseline, &baselineDigest); e != nil {
		t.Fatal(e)
	}
	type result struct {
		worked bool
		err    error
	}
	done := make(chan result, 1)
	exited := make(chan struct{})
	workerCtx, stop := context.WithTimeout(context.Background(), 90*time.Second)
	t.Cleanup(func() {
		// Failure cleanup stops/joins only this test-owned cooperative worker.
		stop()
		select {
		case <-exited:
		case <-time.After(5 * time.Second):
			t.Error("sustained worker cleanup did not finish")
		}
	})
	go func() {
		defer close(exited)
		worked, e := s.RunOnce(workerCtx)
		done <- result{worked, e}
	}()
	var original time.Time
	select {
	case original = <-waiting.original:
	case r := <-done:
		t.Fatalf("worker stopped before staging: %v", r.err)
	case <-time.After(10 * time.Second):
		t.Fatal("worker did not stage")
	}
	select {
	case <-waiting.entered:
	case r := <-done:
		t.Fatalf("worker stopped before preparation: %v", r.err)
	case <-time.After(10 * time.Second):
		t.Fatal("worker did not enter preparation")
	}
	hold := time.NewTimer(65 * time.Second)
	defer hold.Stop()
	select {
	case <-hold.C:
	case r := <-done:
		t.Fatalf("worker stopped before sustained observation: %v", r.err)
	}
	var state, phase string
	var originalPassed, extended, live, leased bool
	if e = probe.db.QueryRowContext(workerCtx, `SELECT state,document->>'phase',clock_timestamp()>$3,lease_until>$3,lease_until>clock_timestamp(),lease_id IS NOT NULL FROM management_operations WHERE project_id=$1 AND id=$2`, a.ProjectID, op.ID, original).Scan(&state, &phase, &originalPassed, &extended, &live, &leased); e != nil {
		t.Fatal(e)
	}
	if state != "running" || phase != "staged" || !originalPassed || !extended || !live || !leased {
		t.Fatalf("original deadline not crossed with live staged lease: state=%s phase=%s passed=%v extended=%v live=%v leased=%v", state, phase, originalPassed, extended, live, leased)
	}
	var metadata, snapshots int
	if e = probe.db.QueryRow(`SELECT count(*) FROM probe WHERE project_id=$1`, a.ProjectID).Scan(&metadata); e != nil || metadata != 0 {
		t.Fatal("held preparation activated metadata", e)
	}
	if e = probe.db.QueryRow(`SELECT count(*) FROM management_snapshots WHERE project_id=$1`, a.ProjectID).Scan(&snapshots); e != nil || snapshots != 1 {
		t.Fatal("held preparation advanced immutable snapshots", e)
	}
	close(waiting.release)
	select {
	case r := <-done:
		if r.err != nil || !r.worked {
			t.Fatalf("released sustained worker failed: worked=%v error=%v", r.worked, r.err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("released sustained worker did not finish")
	}
	current := readPrepared(t, s, a, op.ID)
	if current.State != "succeeded" || current.Phase != "retired" || current.ProjectRevision != "2" || len(current.ResidualResources) != 0 || len(current.Steps) != 1 || current.Steps[0].State != "succeeded" || current.Steps[0].Revision != "2" || current.Steps[0].ResourceID != probe.resource.String() {
		t.Fatalf("sustained completion lost exact metadata: %+v", current)
	}
	if e = probe.db.QueryRow(`SELECT lease_id IS NOT NULL OR lease_until IS NOT NULL FROM management_operations WHERE id=$1`, op.ID).Scan(&leased); e != nil || leased {
		t.Fatal("successful worker retained lease", e)
	}
	var active bool
	if e = probe.db.QueryRow(`SELECT active_operation IS NOT NULL FROM management_project_heads WHERE project_id=$1`, a.ProjectID).Scan(&active); e != nil || active {
		t.Fatal("successful worker retained active project claim", e)
	}
	if e = probe.db.QueryRow(`SELECT count(*) FROM probe WHERE project_id=$1 AND command='physical'`, a.ProjectID).Scan(&metadata); e != nil || metadata != 1 {
		t.Fatal("sustained operation did not apply exactly one metadata command", e)
	}
	var physical string
	if e = probe.db.QueryRow(`SELECT state FROM physical_probe WHERE project_id=$1 AND operation_id=$2`, a.ProjectID, op.ID).Scan(&physical); e != nil || physical != "retired" {
		t.Fatal("sustained operation did not retire probe", e)
	}
	rows, e := probe.db.Query(`SELECT revision,configuration->>'physical' FROM management_snapshots WHERE project_id=$1 ORDER BY revision`, a.ProjectID)
	if e != nil {
		t.Fatal(e)
	}
	defer rows.Close()
	index := 0
	expected := []string{"", "activated", "retired"}
	for rows.Next() {
		var revision int
		var physical string
		if e = rows.Scan(&revision, &physical); e != nil {
			t.Fatal(e)
		}
		if index >= len(expected) || revision != index || physical != expected[index] {
			t.Fatal("sustained operation produced unexpected snapshot history")
		}
		index++
	}
	if e = rows.Err(); e != nil || index != len(expected) {
		t.Fatal("sustained snapshot history incomplete", e)
	}
	rows.Close()
	var retained, retainedDigest string
	if e = probe.db.QueryRow(`SELECT configuration::text,digest FROM management_snapshots WHERE project_id=$1 AND revision=0`, a.ProjectID).Scan(&retained, &retainedDigest); e != nil || retained != baseline || retainedDigest != baselineDigest {
		t.Fatal("sustained worker rewrote baseline snapshot", e)
	}
}
