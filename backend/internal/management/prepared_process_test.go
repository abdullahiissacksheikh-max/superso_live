package management

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
)

const processFixtureMarker = "SUPERSO_PREPARED_PROCESS_FIXTURE"

type processExitProbe struct {
	*preparedProbe
	mode               string
	project, operation uuid.UUID
}

func (p *processExitProbe) exit(project, operation uuid.UUID, boundary string) {
	if project == p.project && operation == p.operation && p.mode == boundary {
		// This is the explicitly launched test child only. No deferred cleanup,
		// lease release or normal worker error bookkeeping executes after exit.
		os.Exit(86)
	}
}
func (p *processExitProbe) Prepare(ctx context.Context, project, operation uuid.UUID) error {
	if e := p.preparedProbe.Prepare(ctx, project, operation); e != nil {
		return e
	}
	p.exit(project, operation, "staged")
	return nil
}
func (p *processExitProbe) Retire(ctx context.Context, project, operation uuid.UUID) error {
	p.exit(project, operation, "activated")
	return p.preparedProbe.Retire(ctx, project, operation)
}
func (p *processExitProbe) Finalize(ctx context.Context, tx *sql.Tx, project, operation uuid.UUID, commands []Command, steps []Step) ([]Step, error) {
	result, e := p.preparedProbe.Finalize(ctx, tx, project, operation, commands, steps)
	if e != nil {
		return nil, e
	}
	p.exit(project, operation, "retired_before_finalize")
	return result, nil
}

// The parent launches exactly this helper via os.Executable. No arbitrary DSN,
// inherited environment, application configuration or public server is used.
func TestPreparedProcessChild(t *testing.T) {
	if os.Getenv(processFixtureMarker) != "1" {
		return
	}
	schema := os.Getenv("SUPERSO_PREPARED_PROCESS_SCHEMA")
	mode := os.Getenv("SUPERSO_PREPARED_PROCESS_MODE")
	if !regexp.MustCompile(`^coord_[0-9a-f]{32}$`).MatchString(schema) || (mode != "staged" && mode != "activated" && mode != "retired_before_finalize") {
		t.Fatal("refusing invalid process fixture scope")
	}
	ids := make([]uuid.UUID, 3)
	for i, key := range []string{"PROJECT", "OPERATION", "RESOURCE"} {
		raw := os.Getenv("SUPERSO_PREPARED_PROCESS_" + key)
		id, e := uuid.Parse(raw)
		if e != nil || id == uuid.Nil || id.String() != raw {
			t.Fatal("refusing invalid process fixture identity")
		}
		ids[i] = id
	}
	// This fixed socket/database is the canonical disposable coordinator fixture.
	query := url.Values{"host": {"/Users/abdullahi/Desktop/superso_live/.run/p10/socket"}, "port": {"55510"}, "user": {"postgres"}, "sslmode": {"disable"}, "search_path": {schema}}
	db, e := database.Connect("postgres:///prog12_coordinator?" + query.Encode())
	if e != nil {
		t.Fatal("process fixture unavailable")
	}
	defer db.Close()
	var valid bool
	if e = db.QueryRow(`SELECT current_schema()=$1 AND EXISTS(SELECT 1 FROM projects WHERE id=$2) AND EXISTS(SELECT 1 FROM management_operations WHERE id=$3 AND project_id=$2 AND state='queued')`, schema, ids[0], ids[1]).Scan(&valid); e != nil || !valid {
		t.Fatal("process fixture does not own the expected queued operation")
	}
	probe := &preparedProbe{db: db, resource: ids[2]}
	adapter := &processExitProbe{preparedProbe: probe, mode: mode, project: ids[0], operation: ids[1]}
	s := New(db, adapter, func(context.Context, Actor) error { return nil })
	probe.service = s
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	_, _ = s.RunOnce(ctx)
	t.Fatal("process fixture returned without its committed boundary exit")
}

func TestPreparedProcessLossRequiresFreshApprovedRecovery(t *testing.T) {
	// Guard the parent before its existing fixture creates any schema. The child
	// independently pins this same database/socket and accepts only its schema.
	raw := os.Getenv("MGMT_COORDINATOR_TEST_DSN")
	if raw == "" {
		t.Skip("requires explicit disposable coordinator fixture")
	}
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "postgres" || u.Host != "" || u.User != nil || u.Path != "/prog12_coordinator" || u.Fragment != "" || u.Query().Get("host") != "/Users/abdullahi/Desktop/superso_live/.run/p10/socket" || u.Query().Get("port") != "55510" || u.Query().Get("user") != "postgres" || u.Query().Get("sslmode") != "disable" {
		t.Fatal("refusing nonfixture process-test database")
	}
	for key, values := range u.Query() {
		if len(values) != 1 || (key != "host" && key != "port" && key != "user" && key != "sslmode") {
			t.Fatal("refusing process fixture database options")
		}
	}
	for _, mode := range []string{"staged", "activated", "retired_before_finalize"} {
		t.Run(mode, func(t *testing.T) {
			s, probe, a := preparedProbeFixture(t)
			op := submitPrepared(t, s, a, PlanInput{BaseRevision: "0", Commands: physicalCommand()})
			unrelatedProject, unrelatedOperation := uuid.New(), uuid.New()
			if _, e := probe.db.Exec(`INSERT INTO projects(id,developer_id)VALUES($1,$2)`, unrelatedProject, a.ActorID); e != nil {
				t.Fatal(e)
			}
			if _, e := probe.db.Exec(`INSERT INTO physical_probe(project_id,operation_id,state)VALUES($1,$2,'unrelated')`, unrelatedProject, unrelatedOperation); e != nil {
				t.Fatal(e)
			}
			var schema string
			if e := probe.db.QueryRow(`SELECT current_schema()`).Scan(&schema); e != nil {
				t.Fatal(e)
			}
			if !regexp.MustCompile(`^coord_[0-9a-f]{32}$`).MatchString(schema) {
				t.Fatal("parent does not own a coordinator fixture schema")
			}
			executable, e := os.Executable()
			if e != nil {
				t.Fatal(e)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			// CommandContext's timeout kills only this stored child Process handle.
			// There are no shell commands, process groups, PID scans or server kills.
			cmd := exec.CommandContext(ctx, executable, "-test.run=^TestPreparedProcessChild$", "-test.count=1", "-test.timeout=15s")
			cmd.Env = []string{processFixtureMarker + "=1", "SUPERSO_PREPARED_PROCESS_SCHEMA=" + schema, "SUPERSO_PREPARED_PROCESS_MODE=" + mode, "SUPERSO_PREPARED_PROCESS_PROJECT=" + a.ProjectID.String(), "SUPERSO_PREPARED_PROCESS_OPERATION=" + op.ID.String(), "SUPERSO_PREPARED_PROCESS_RESOURCE=" + probe.resource.String()}
			output, e := cmd.CombinedOutput()
			var exited *exec.ExitError
			if !errors.As(e, &exited) || exited.ExitCode() != 86 {
				t.Fatalf("owned child did not exit at its boundary: %v, fixture output: %s", e, output)
			}
			current := readPrepared(t, s, a, op.ID)
			phase, physical, revision, effects := "staged", "staged", "0", 0
			if mode != "staged" {
				phase, physical, revision, effects = "activated", "activated", "1", 1
			}
			if mode == "retired_before_finalize" {
				physical = "retired"
			}
			if current.State != "running" || current.Phase != phase || current.ProjectRevision != revision || len(current.ResidualResources) != 1 || current.ResidualResources[0] != probe.resource.String() {
				t.Fatalf("process exit lost committed intent: %+v", current)
			}
			var actual string
			if e = probe.db.QueryRow(`SELECT state FROM physical_probe WHERE project_id=$1 AND operation_id=$2`, a.ProjectID, op.ID).Scan(&actual); e != nil || actual != physical {
				t.Fatalf("physical fixture checkpoint=%s want=%s error=%v", actual, physical, e)
			}
			var cutoff int64
			if e = probe.db.QueryRow(`SELECT revision FROM management_project_heads WHERE project_id=$1`, a.ProjectID).Scan(&cutoff); e != nil {
				t.Fatal(e)
			}
			immutable := processSnapshotsThrough(t, s, a.ProjectID, cutoff)
			if _, e = probe.db.Exec(`UPDATE management_operations SET lease_until=clock_timestamp()-interval '1 second' WHERE project_id=$1 AND id=$2`, a.ProjectID, op.ID); e != nil {
				t.Fatal(e)
			}
			freshProbe := &preparedProbe{db: probe.db, resource: probe.resource}
			fresh := New(probe.db, freshProbe, func(context.Context, Actor) error { return nil })
			freshProbe.service = fresh
			for sweep := 0; sweep < 2; sweep++ {
				if worked, e := fresh.RunOnce(ctx); e != nil || worked {
					t.Fatalf("restart replayed an interrupted operation: %v %v", worked, e)
				}
			}
			current = readPrepared(t, fresh, a, op.ID)
			if current.State != "recovery_required" || current.Phase != phase || len(current.ResidualResources) != 1 {
				t.Fatalf("restart cleared residual obligation: %+v", current)
			}
			var leased, active bool
			if e = probe.db.QueryRow(`SELECT lease_id IS NOT NULL OR lease_until IS NOT NULL FROM management_operations WHERE id=$1`, op.ID).Scan(&leased); e != nil || leased {
				t.Fatal("restart retained worker lease", e)
			}
			if e = probe.db.QueryRow(`SELECT active_operation IS NOT NULL FROM management_project_heads WHERE project_id=$1`, a.ProjectID).Scan(&active); e != nil || active {
				t.Fatal("restart retained project claim", e)
			}
			var audits int
			if e = probe.db.QueryRow(`SELECT count(*) FROM management_audit WHERE operation_id=$1 AND event='operation.lease_expired'`, op.ID).Scan(&audits); e != nil || audits != 1 {
				t.Fatal("process restart duplicated or omitted expiry audit", e)
			}
			if processSnapshotsThrough(t, fresh, a.ProjectID, cutoff) != immutable {
				t.Fatal("expiry rewrote committed snapshots")
			}
			if _, e = fresh.Plan(ctx, a, PlanInput{BaseRevision: revision, Commands: physicalCommand()}, "process-barrier"); safeError(e) != "RECOVERY_REQUIRED" {
				t.Fatalf("ordinary plan ignored process-loss residuals: %v", e)
			}
			// Explicitly obtain a NEW plan and owner receipt; never reuse the old
			// receipt or replay its commands. Identity/approval clocks are unchanged.
			recovery := submitPrepared(t, fresh, a, PlanInput{BaseRevision: revision, RecoveryOperationID: &op.ID})
			if worked, e := fresh.RunOnce(ctx); e != nil || !worked {
				t.Fatalf("fresh approved cleanup did not run: %v %v", worked, e)
			}
			result, old := readPrepared(t, fresh, a, recovery.ID), readPrepared(t, fresh, a, op.ID)
			if result.State != "succeeded" || result.Phase != "retired" || len(result.ResidualResources) != 0 || old.Phase != "recovered" || len(old.ResidualResources) != 0 {
				t.Fatalf("cleanup receipt incomplete: new=%+v old=%+v", result, old)
			}
			if mode == "staged" {
				physical = "cancelled"
			} else {
				physical = "retired"
			}
			var snapshot string
			if e = probe.db.QueryRow(`SELECT state FROM physical_probe WHERE project_id=$1`, a.ProjectID).Scan(&actual); e != nil || actual != physical {
				t.Fatal("cleanup physical result incorrect", e)
			}
			if e = probe.db.QueryRow(`SELECT configuration->>'physical' FROM management_snapshots WHERE project_id=$1 AND revision=(SELECT revision FROM management_project_heads WHERE project_id=$1)`, a.ProjectID).Scan(&snapshot); e != nil || snapshot != actual {
				t.Fatal("cleanup obligation cleared without matching snapshot", e)
			}
			var count int
			if e = probe.db.QueryRow(`SELECT count(*) FROM probe WHERE project_id=$1`, a.ProjectID).Scan(&count); e != nil || count != effects {
				t.Fatal("cleanup replayed original commands", e)
			}
			if e = probe.db.QueryRow(`SELECT state FROM physical_probe WHERE project_id=$1 AND operation_id=$2`, unrelatedProject, unrelatedOperation).Scan(&actual); e != nil || actual != "unrelated" {
				t.Fatal("cleanup changed unrelated project artifact", e)
			}
			if processSnapshotsThrough(t, fresh, a.ProjectID, cutoff) != immutable {
				t.Fatal("cleanup rewrote historical snapshots")
			}
		})
	}
}

func processSnapshotsThrough(t *testing.T, s *Service, project uuid.UUID, cutoff int64) string {
	t.Helper()
	var raw string
	if e := s.db.QueryRow(`SELECT COALESCE(jsonb_agg(jsonb_build_object('revision',revision,'configuration',configuration,'digest',digest,'operation_id',operation_id) ORDER BY revision),'[]'::jsonb)::text FROM management_snapshots WHERE project_id=$1 AND revision<=$2`, project, cutoff).Scan(&raw); e != nil {
		t.Fatal(e)
	}
	return raw
}
