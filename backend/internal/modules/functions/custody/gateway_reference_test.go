package custody

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/gateway"
)

// Simulated maintenance qualification only, never production authority.
type gatewayReferencePolicyFixture struct {
	db    *sql.DB
	calls int
	tx    *sql.Tx
	hook  func(context.Context, *sql.Tx, int) error
}

func (p *gatewayReferencePolicyFixture) Database() *sql.DB { return p.db }
func (p *gatewayReferencePolicyFixture) AuthorizeGatewayReference(ctx context.Context, tx *sql.Tx, _ gateway.ObjectObservation) error {
	p.calls++
	p.tx = tx
	if p.hook != nil {
		return p.hook(ctx, tx, p.calls)
	}
	return nil
}

func TestGatewayReferenceMissingCapabilities(t *testing.T) {
	var nilPolicy *gatewayReferencePolicyFixture
	for _, p := range []GatewayReferencePolicy{nil, nilPolicy} {
		if _, e := NewGatewayReferences(nil, p); e == nil {
			t.Fatal("missing dependency accepted")
		}
	}
	var r *GatewayReferences
	if r.WithObjectGuard(context.Background(), gateway.ObjectObservation{}, nil) == nil {
		t.Fatal("nil oracle accepted")
	}
}

type gatewayReferenceFixture struct {
	db                                                                                                *sql.DB
	project, function, runtime, source, build, version, configuration, deployment, execution, attempt uuid.UUID
	observation                                                                                       gateway.ObjectObservation
}

func gatewayReferenceExec(t *testing.T, db *sql.DB, q string, args ...any) {
	t.Helper()
	if _, e := db.ExecContext(context.Background(), q, args...); e != nil {
		t.Fatal(e)
	}
}
func gatewayReferenceID(t *testing.T, db *sql.DB, q string, args ...any) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if e := db.QueryRowContext(context.Background(), q, args...).Scan(&id); e != nil {
		t.Fatal(e)
	}
	return id
}
func gatewayReferenceObject(t *testing.T, db *sql.DB, p uuid.UUID, kind string) gateway.ObjectSpec {
	t.Helper()
	id := uuid.New()
	sha := strings.ReplaceAll(id.String(), "-", "")
	sha += sha
	s := gateway.ObjectSpec{ID: id, ProjectID: p, Environment: "development", Kind: kind, SHA256: sha, SizeBytes: 1, StorageKey: "private/" + p.String() + "/development/" + kind + "/" + sha + "/" + id.String()}
	gatewayReferenceExec(t, db, `INSERT INTO functions_objects(id,project_id,environment,kind,storage_key,sha256,size_bytes,state,storage_charge_state,storage_charged_bytes)VALUES($1,$2,'development',$3,$4,$5,1,'verified','uncharged',0)`, id, p, kind, s.StorageKey, sha)
	return s
}
func gatewayReferenceGraph(t *testing.T, db *sql.DB, kind string) gatewayReferenceFixture {
	t.Helper()
	f := gatewayReferenceFixture{db: db}
	unique := strings.ReplaceAll(uuid.NewString(), "-", "")[:22]
	owner := gatewayReferenceID(t, db, `INSERT INTO admins(email,password_hash,full_name,username)VALUES($1,'fixture-hash','Gateway metadata fixture',$2)RETURNING id`, unique+"@example.invalid", unique)
	f.project = gatewayReferenceID(t, db, `INSERT INTO projects(developer_id,name,slug)VALUES($1,'Gateway metadata fixture',$2)RETURNING id`, owner, unique)
	f.runtime = gatewayReferenceID(t, db, `INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family)VALUES($1,'javascript','synthetic-metadata',$2,$2,'linux','amd64','synthetic-metadata','{}','disabled','node')RETURNING id`, "metadata-"+unique, strings.Repeat("a", 64))
	f.function = gatewayReferenceID(t, db, `INSERT INTO functions_functions(project_id,environment,name,runtime_id,state)VALUES($1,'development','metadata',$2,'draft')RETURNING id`, f.project, f.runtime)
	gatewayReferenceExec(t, db, `INSERT INTO functions_quotas(project_id,environment,revision,max_concurrency,max_queue,max_storage_bytes,policy)VALUES($1,'development',1,2,100,10000000,'{}')`, f.project)
	sourceObj := gatewayReferenceObject(t, db, f.project, "source")
	f.source = gatewayReferenceID(t, db, `INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state)VALUES($1,'development',$2,$3,'{}','validated')RETURNING id`, f.project, f.function, sourceObj.ID)
	f.build = gatewayReferenceID(t, db, `INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at)VALUES($1,'development',$2,$3,$4,'queued',clock_timestamp()+interval '1 hour')RETURNING id`, f.project, f.function, f.source, f.runtime)
	artifactObj := gatewayReferenceObject(t, db, f.project, "artifact")
	// Legacy-null retained version metadata is allowed in SQL; never used as live
	// artifact trust/readiness evidence by this positive-presence fixture.
	f.version = gatewayReferenceID(t, db, `INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest)VALUES($1,'development',$2,$3,$4,$5,1,'{}')RETURNING id`, f.project, f.function, f.build, f.runtime, artifactObj.ID)
	f.configuration = gatewayReferenceID(t, db, `INSERT INTO functions_configurations(project_id,environment,function_id,revision,environment_variables,limits,invocation_policy,content_hash)VALUES($1,'development',$2,1,'{}','{}','{}',$3)RETURNING id`, f.project, f.function, strings.Repeat("b", 64))
	f.deployment = gatewayReferenceID(t, db, `INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state)VALUES($1,'development',$2,$3,$4,'preparing')RETURNING id`, f.project, f.function, f.version, f.configuration)
	f.execution = gatewayReferenceID(t, db, `INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at)VALUES($1,'development',$2,$3,'owner','queued',clock_timestamp()+interval '1 hour')RETURNING id`, f.project, f.function, f.deployment)
	f.attempt = gatewayReferenceID(t, db, `INSERT INTO functions_attempts(project_id,environment,execution_id,number,lease_generation,state)VALUES($1,'development',$2,1,1,'leased')RETURNING id`, f.project, f.execution)
	f.observation = gateway.ObjectObservation{Object: gatewayReferenceObject(t, db, f.project, kind), CreatedAt: time.Now().UTC().Add(-time.Hour), HeaderSHA256: strings.Repeat("c", 64)}
	return f
}

func gatewayReferenceRun(t *testing.T, f gatewayReferenceFixture, p *gatewayReferencePolicyFixture, want gateway.ReferenceDecision) {
	t.Helper()
	r, e := NewGatewayReferences(f.db, p)
	if e != nil {
		t.Fatal(e)
	}
	called := 0
	var retained context.Context
	e = r.WithObjectGuard(context.Background(), f.observation, func(ctx context.Context, s gateway.ReferenceState) error {
		called++
		retained = ctx
		if _, ok := CurrentAccess(ctx); ok {
			t.Fatal("generic object access leaked")
		}
		if s.Scope != f.observation.Object || s.Decision != want || s.Decision == gateway.ReferenceUnreferenced || s.AdmissionHolds != nil || s.LiveLeases != nil || s.CheckedAt.IsZero() {
			t.Fatalf("unexpected safe projection: %+v", s)
		}
		return nil
	})
	if e != nil || called != 1 || p.calls != 2 {
		t.Fatalf("run err=%v callback=%d gates=%d", e, called, p.calls)
	}
	if retained.Err() != context.Canceled {
		t.Fatal("callback child remained live")
	}
}

func gatewayReferencePositiveCases(t *testing.T, db *sql.DB) {
	cases := []struct {
		name, kind string
		link       func(*testing.T, gatewayReferenceFixture)
	}{
		{"source", "source", func(t *testing.T, f gatewayReferenceFixture) {
			gatewayReferenceExec(t, f.db, `INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state)VALUES($1,'development',$2,$3,'{}','quarantined')`, f.project, f.function, f.observation.Object.ID)
		}},
		{"version", "artifact", func(t *testing.T, f gatewayReferenceFixture) {
			b := gatewayReferenceID(t, f.db, `INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at)VALUES($1,'development',$2,$3,$4,'queued',clock_timestamp()+interval '1 hour')RETURNING id`, f.project, f.function, f.source, f.runtime)
			gatewayReferenceExec(t, f.db, `INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest)VALUES($1,'development',$2,$3,$4,$5,2,'{}')`, f.project, f.function, b, f.runtime, f.observation.Object.ID)
		}},
		{"input", "input", func(t *testing.T, f gatewayReferenceFixture) {
			gatewayReferenceExec(t, f.db, `UPDATE functions_executions SET input_object_id=$2 WHERE id=$1`, f.execution, f.observation.Object.ID)
		}},
		{"result", "result", func(t *testing.T, f gatewayReferenceFixture) {
			gatewayReferenceExec(t, f.db, `UPDATE functions_executions SET result_object_id=$2 WHERE id=$1`, f.execution, f.observation.Object.ID)
		}},
		{"outbox", "input", func(t *testing.T, f gatewayReferenceFixture) {
			gatewayReferenceExec(t, f.db, `INSERT INTO functions_outbox(project_id,environment,event_id,event_type,schema_version,payload_object_id,occurred_at)VALUES($1,'development',$2,'synthetic.metadata',1,$3,clock_timestamp())`, f.project, uuid.New(), f.observation.Object.ID)
		}},
		{"service-result", "result", func(t *testing.T, f gatewayReferenceFixture) {
			gatewayReferenceExec(t, f.db, `INSERT INTO functions_service_operations(project_id,environment,execution_id,attempt_id,operation_id,service,action,resource,request_hash,state,result_object_id)VALUES($1,'development',$2,$3,$4,'database','database.document.read','synthetic',$5,'succeeded',$6)`, f.project, f.execution, f.attempt, uuid.New(), strings.Repeat("d", 64), f.observation.Object.ID)
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := gatewayReferenceGraph(t, db, c.kind)
			c.link(t, f)
			gatewayReferenceRun(t, f, &gatewayReferencePolicyFixture{db: db}, gateway.ReferenceReachable)
		})
	}
}

func gatewayReferenceNegativeCases(t *testing.T, db *sql.DB) {
	t.Run("empty-is-unknown", func(t *testing.T) {
		f := gatewayReferenceGraph(t, db, "input")
		gatewayReferenceRun(t, f, &gatewayReferencePolicyFixture{db: db}, gateway.ReferenceUnknown)
	})
	t.Run("reservation-conservatively-held", func(t *testing.T) {
		f := gatewayReferenceGraph(t, db, "input")
		gatewayReferenceExec(t, db, `INSERT INTO functions_reservations(project_id,environment,execution_id,kind,budget,expires_at)VALUES($1,'development',$2,'execution','{}',clock_timestamp()+interval '1 hour')`, f.project, f.execution)
		gatewayReferenceRun(t, f, &gatewayReferencePolicyFixture{db: db}, gateway.ReferenceHeld)
	})
	t.Run("job-conservatively-held", func(t *testing.T) {
		f := gatewayReferenceGraph(t, db, "input")
		gatewayReferenceExec(t, db, `INSERT INTO functions_jobs(project_id,environment,kind,function_id,execution_id,state,available_at,deadline_at)VALUES($1,'development','execution',$2,$3,'queued',clock_timestamp(),clock_timestamp()+interval '1 hour')`, f.project, f.function, f.execution)
		gatewayReferenceRun(t, f, &gatewayReferencePolicyFixture{db: db}, gateway.ReferenceHeld)
	})
	t.Run("legacy-unknown", func(t *testing.T) {
		f := gatewayReferenceGraph(t, db, "source")
		gatewayReferenceExec(t, db, `UPDATE functions_objects SET storage_charge_state='unknown',storage_charged_bytes=NULL WHERE id=$1`, f.observation.Object.ID)
		gatewayReferenceExec(t, db, `INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state)VALUES($1,'development',$2,$3,'{}','quarantined')`, f.project, f.function, f.observation.Object.ID)
		gatewayReferenceRun(t, f, &gatewayReferencePolicyFixture{db: db}, gateway.ReferenceUnknown)
	})
	t.Run("missing-object", func(t *testing.T) {
		f := gatewayReferenceGraph(t, db, "input")
		gatewayReferenceExec(t, db, `DELETE FROM functions_objects WHERE id=$1`, f.observation.Object.ID)
		gatewayReferenceRun(t, f, &gatewayReferencePolicyFixture{db: db}, gateway.ReferenceUnknown)
	})
	t.Run("foreign-database", func(t *testing.T) {
		f := gatewayReferenceGraph(t, db, "input")
		if _, e := NewGatewayReferences(db, &gatewayReferencePolicyFixture{}); e == nil {
			t.Fatal("foreign policy accepted")
		}
		_ = f
	})
	t.Run("denied", func(t *testing.T) {
		f := gatewayReferenceGraph(t, db, "input")
		p := &gatewayReferencePolicyFixture{db: db, hook: func(context.Context, *sql.Tx, int) error { return errors.New("simulated denied") }}
		r, _ := NewGatewayReferences(db, p)
		if r.WithObjectGuard(context.Background(), f.observation, func(context.Context, gateway.ReferenceState) error { t.Fatal("denied callback"); return nil }) == nil {
			t.Fatal("missing denial")
		}
	})
}

func gatewayReferenceMutationCases(t *testing.T, db *sql.DB) {
	for _, where := range []string{"first-policy", "callback", "last-policy"} {
		t.Run(where, func(t *testing.T) {
			f := gatewayReferenceGraph(t, db, "input")
			p := &gatewayReferencePolicyFixture{db: db}
			mutate := func(ctx context.Context, tx *sql.Tx) error {
				_, e := tx.ExecContext(ctx, `UPDATE functions_quotas SET storage_bytes=storage_bytes+1 WHERE project_id=$1`, f.project)
				return e
			}
			p.hook = func(ctx context.Context, tx *sql.Tx, n int) error {
				if where == "first-policy" && n == 1 || where == "last-policy" && n == 2 {
					return mutate(ctx, tx)
				}
				return nil
			}
			r, _ := NewGatewayReferences(db, p)
			e := r.WithObjectGuard(context.Background(), f.observation, func(ctx context.Context, _ gateway.ReferenceState) error {
				if where == "callback" {
					return mutate(ctx, p.tx)
				}
				return nil
			})
			if e == nil {
				t.Fatal("mutation committed")
			}
			var used int
			if db.QueryRow(`SELECT storage_bytes FROM functions_quotas WHERE project_id=$1`, f.project).Scan(&used) != nil || used != 0 {
				t.Fatal("mutation did not roll back")
			}
		})
	}
	t.Run("callback-error", func(t *testing.T) {
		f := gatewayReferenceGraph(t, db, "input")
		p := &gatewayReferencePolicyFixture{db: db}
		r, _ := NewGatewayReferences(db, p)
		sentinel := errors.New("callback stopped")
		var child context.Context
		e := r.WithObjectGuard(context.Background(), f.observation, func(ctx context.Context, _ gateway.ReferenceState) error { child = ctx; return sentinel })
		if !errors.Is(e, sentinel) || child.Err() != context.Canceled || p.calls != 1 {
			t.Fatal("error lifetime")
		}
	})
	t.Run("callback-panic", func(t *testing.T) {
		f := gatewayReferenceGraph(t, db, "input")
		p := &gatewayReferencePolicyFixture{db: db}
		r, _ := NewGatewayReferences(db, p)
		var child context.Context
		func() {
			defer func() {
				if recover() == nil {
					t.Fatal("panic lost")
				}
			}()
			_ = r.WithObjectGuard(context.Background(), f.observation, func(ctx context.Context, _ gateway.ReferenceState) error {
				child = ctx
				_, e := p.tx.ExecContext(ctx, `UPDATE functions_quotas SET storage_bytes=1 WHERE project_id=$1`, f.project)
				if e != nil {
					t.Fatal(e)
				}
				panic("simulated callback panic")
			})
		}()
		var used int
		_ = db.QueryRow(`SELECT storage_bytes FROM functions_quotas WHERE project_id=$1`, f.project).Scan(&used)
		if child.Err() != context.Canceled || used != 0 {
			t.Fatal("panic lifetime/rollback")
		}
	})
}
