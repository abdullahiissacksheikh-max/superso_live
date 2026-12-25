package custody

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	core "superso.io/core/internal/migrations"
	keys "superso.io/core/internal/modules/apikey/migrations"
	auth "superso.io/core/internal/modules/auth/migrations"
	ext "superso.io/core/internal/modules/extauth/migrations"
	"superso.io/core/internal/modules/functions/application"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/execution"
	functionsmigrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/nativeauth"
	"superso.io/core/internal/modules/functions/workerengine"
)

// Real PostgreSQL, native claim/terminal/accounting and actual AES-GCM custody;
// host/runtime/physical quota/meter/stop are SIMULATED trust providers only.
// No adapter, handler, compiler, tenant source, VM or provider is executed.
type resultQualification struct{}

func (resultQualification) Peer(context.Context, *sql.Tx, workerengine.Peer, []string) error {
	return nil
}
func (resultQualification) Job(context.Context, *sql.Tx, workerengine.Peer, workerengine.Job) error {
	return nil
}

type resultAssignment struct{}

func (resultAssignment) Resolve(_ context.Context, _ *sql.Tx, _ workerengine.Peer, j workerengine.Job) (workerengine.Assignment, error) {
	return workerengine.Assignment{JobID: j.ID, Kind: j.Kind, Runtime: j.Runtime, Context: workerengine.AssignmentContext{FunctionID: j.FunctionID, ProjectID: j.ProjectID, Environment: j.Environment}, ManifestSHA256: strings.Repeat("a", 64)}, nil
}

type resultMeter struct{}

func (resultMeter) Verify(context.Context, *sql.Tx, workerengine.Peer, workerengine.Job, workerengine.Lease, workerengine.Finish) (workerengine.Allocation, error) {
	return workerengine.Allocation{MemoryMiB: 256, CPUMillis: 500, MaxDurationMS: 30000}, nil
}

type resultStop struct{}

func (resultStop) Stop(context.Context, workerengine.Peer, workerengine.Job, workerengine.Lease) error {
	return nil
}

type resultFixture struct {
	fixture
	results   *Results
	engine    *workerengine.Store
	peer      workerengine.Peer
	execution execution.Execution
	lease     *workerengine.Lease
}

func setupResult(t *testing.T) resultFixture { return setupResultFromFixture(t, setup(t)) }
func setupResultFromFixture(t *testing.T, f fixture) resultFixture {
	t.Helper()
	db := f.s.DB
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var id uuid.UUID
		if err := db.QueryRow(q, args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	eid := id(`INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at) VALUES($1,'development',$2,$3,'owner','queued',clock_timestamp()+interval '30 seconds') RETURNING id`, f.scope.Principal.ProjectID, f.scope.FunctionID, f.deployment)
	id(`INSERT INTO functions_jobs(project_id,environment,kind,function_id,execution_id,state,available_at,deadline_at) SELECT project_id,environment,'execution',function_id,id,'queued',clock_timestamp(),deadline_at FROM functions_executions WHERE id=$1 RETURNING id`, eid)
	if _, err := db.Exec(`INSERT INTO functions_reservations(project_id,environment,execution_id,kind,budget,expires_at) SELECT project_id,environment,id,'execution','{"schema":"superso.functions.execution-reservation/1","storage_bytes":1310720,"cpu_ms":15000,"memory_mib_ms":7680000,"max_attempts":1}',deadline_at FROM functions_executions WHERE id=$1`, eid); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE functions_quotas SET queued=1,reserved_storage_bytes=1310720 WHERE project_id=$1`, f.scope.Principal.ProjectID); err != nil {
		t.Fatal(err)
	}
	worker := id(`INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES('execution',repeat('f',64),'{}') RETURNING id`)
	key := make([]byte, 32)
	rand.Read(key)
	cipher, err := workerengine.NewAESReplayCipher("result-fixture", map[string][]byte{"result-fixture": key})
	clear(key)
	if err != nil {
		t.Fatal(err)
	}
	results := &Results{DB: db, Objects: f.s.Objects}
	engine := &workerengine.Store{DB: db, Cipher: cipher, Qualifications: resultQualification{}, Assignments: resultAssignment{}, PoolSlots: map[string]int{"execution": 2}, Metering: resultMeter{}, Teardown: resultStop{}, Successes: results}
	peer := workerengine.Peer{ID: worker, Pool: "execution", CertificateFingerprint: strings.Repeat("f", 64)}
	e, err := (&execution.Store{DB: db, Authority: resultNativeAuthority{}}).Status(context.Background(), f.scope.Principal, eid)
	if err != nil {
		t.Fatal(err)
	}
	return resultFixture{fixture: f, results: results, engine: engine, peer: peer, execution: e}
}

// Status adapter uses actual native identity; runtime qualification unused.
type resultNativeAuthority struct{}

func (resultNativeAuthority) Authorize(ctx context.Context, tx *sql.Tx, p execution.Principal, op string) error {
	return (nativeauth.Authority{}).Authorize(ctx, tx, p, op)
}
func (resultNativeAuthority) Qualify(context.Context, *sql.Tx, execution.Principal, execution.DeploymentAuthority) error {
	return errors.New("not provided")
}
func (f *resultFixture) claim(t *testing.T) {
	t.Helper()
	var err error
	f.lease, err = f.engine.Claim(context.Background(), f.peer, workerengine.ClaimRequest{Pool: "execution", ClaimRequestID: uuid.New(), RuntimeIDs: []string{"custody-fixture"}})
	if err != nil || f.lease == nil {
		t.Fatal("claim", err)
	}
}
func (f resultFixture) finish(raw string) workerengine.Finish {
	return workerengine.Finish{Proof: workerengine.Proof{LeaseID: f.lease.LeaseID, Generation: f.lease.Generation, LeaseToken: f.lease.LeaseToken}, Kind: "execution", Outcome: "succeeded", Output: json.RawMessage(raw), DurationMS: 100, CPUMS: 25, ColdStartMS: 10, PeakMemoryBytes: 4096}
}
func (f resultFixture) complete(t *testing.T, raw string) {
	t.Helper()
	ack, err := f.engine.Complete(context.Background(), f.peer, f.lease.JobID, f.finish(raw))
	if err != nil || !ack.Accepted {
		t.Fatal("native completion", err)
	}
}
func (f resultFixture) read() (application.Result, error) {
	return f.results.Read(context.Background(), f.scope.Principal, f.execution, "A03")
}

func TestResultsActualCipherSuccessReplayAndExplicitNull(t *testing.T) {
	for _, raw := range []string{`{"private":"result-cipher-fixture","integer":9007199254740993}`, `null`} {
		t.Run(raw, func(t *testing.T) {
			f := setupResult(t)
			if _, err := f.read(); !errors.Is(err, application.ErrPending) {
				t.Fatal("pending", err)
			}
			f.claim(t)
			var wg sync.WaitGroup
			for i := 0; i < 4; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					ack, err := f.engine.Complete(context.Background(), f.peer, f.lease.JobID, f.finish(raw))
					if err != nil || !ack.Accepted {
						t.Error("completion/replay", err)
					}
				}()
			}
			wg.Wait()
			out, err := f.read()
			if err != nil || out.State != "succeeded" || out.Error != nil || len(out.Output) == 0 {
				t.Fatal("read", out, err)
			}
			want, _ := canonical([]byte(raw))
			if string(out.Output) != string(want) {
				t.Fatal("precision/null mismatch", string(out.Output))
			}
			encoded, _ := json.Marshal(out)
			if raw == "null" && !strings.Contains(string(encoded), `"output":null`) {
				t.Fatal("null omitted")
			}
			var used, reserved, charged, size int64
			var count int
			err = f.s.DB.QueryRow(`SELECT q.storage_bytes,q.reserved_storage_bytes,r.charged_storage_bytes,o.size_bytes,(SELECT count(*) FROM functions_usage_records WHERE lease_id=$2) FROM functions_quotas q JOIN functions_reservations r ON r.project_id=q.project_id JOIN functions_executions e ON e.id=r.execution_id JOIN functions_objects o ON o.id=e.result_object_id WHERE e.id=$1`, f.execution.ID, f.lease.LeaseID).Scan(&used, &reserved, &charged, &size, &count)
			if err != nil || used != size || charged != size || reserved != 0 || count != 4 {
				t.Fatal("atomic exactly once charge", used, reserved, charged, size, count, err)
			}
			if _, err = f.results.Read(context.Background(), f.scope.Principal, f.execution, "A01"); err != nil {
				t.Fatal("sync authority", err)
			}
			files := 0
			filepath.Walk(f.root, func(path string, info os.FileInfo, err error) error {
				if err != nil {
					return err
				}
				if strings.HasSuffix(path, ".object") {
					files++
					b, err := os.ReadFile(path)
					if err != nil {
						return err
					}
					if raw != "null" && strings.Contains(string(b), "result-cipher-fixture") {
						t.Error("plaintext persisted")
					}
				}
				return nil
			})
			if files != 1 {
				t.Fatal("cipher object count", files)
			}
		})
	}
}

func TestResultsReadRejectsCurrentCustodyAndAncestryChanges(t *testing.T) {
	f := setupResult(t)
	f.claim(t)
	f.complete(t, `{"safe":true}`)
	var originalChargedAt time.Time
	if err := f.s.DB.QueryRow(`SELECT o.storage_charged_at FROM functions_objects o JOIN functions_executions e ON e.result_object_id=o.id WHERE e.id=$1`, f.execution.ID).Scan(&originalChargedAt); err != nil {
		t.Fatal(err)
	}
	checks := []struct {
		name, q, undo string
		args          []any
	}{
		{"physical attempt", `UPDATE functions_attempts SET state='failed' WHERE id=$1`, `UPDATE functions_attempts SET state='succeeded' WHERE id=$1`, []any{f.lease.ExecutionAttemptID}},
		{"project environment", `UPDATE projects SET environment='production' WHERE id=$1`, `UPDATE projects SET environment='development' WHERE id=$1`, []any{f.scope.Principal.ProjectID}},
		{"deleted parent", `UPDATE functions_functions SET enabled=false,state='deleting' WHERE id=$1`, `UPDATE functions_functions SET enabled=true,state='enabled' WHERE id=$1`, []any{f.scope.FunctionID}},
		{"unknown charge", `UPDATE functions_objects SET storage_charge_state='unknown',storage_charged_bytes=NULL,storage_charge_origin=NULL,storage_charge_ref=NULL,storage_charged_at=NULL WHERE kind='result'`, `UPDATE functions_objects SET storage_charge_state='charged',storage_charged_bytes=size_bytes,storage_charge_origin='reservation',storage_charge_ref=(SELECT id FROM functions_reservations WHERE execution_id=$1),storage_charged_at=$2 WHERE kind='result'`, []any{f.execution.ID, originalChargedAt}},
	}
	for _, c := range checks {
		t.Run(c.name, func(t *testing.T) {
			args := c.args
			if c.name == "unknown charge" {
				args = nil
			}
			if _, err := f.s.DB.Exec(c.q, args...); err != nil {
				t.Fatal(err)
			}
			if _, err := f.read(); err == nil {
				t.Fatal("read unauthorized result")
			}
			if _, err := f.s.DB.Exec(c.undo, c.args...); err != nil {
				t.Fatal(err)
			}
		})
	}
	f.keys.revoked.Store(true)
	if _, err := f.read(); err == nil {
		t.Fatal("revoked cipher returned")
	}
	f.keys.revoked.Store(false)
	f.policy.denied.Store(true)
	if _, err := f.read(); err == nil {
		t.Fatal("revoked host policy returned")
	}
	f.policy.denied.Store(false)
	if _, err := f.results.Read(context.Background(), f.scope.Principal, f.execution, "A02"); err == nil {
		t.Fatal("unknown operation")
	}
	wrong := f.execution
	wrong.DeploymentID = uuid.New()
	if _, err := f.results.Read(context.Background(), f.scope.Principal, wrong, "A03"); err == nil {
		t.Fatal("wrong deployment")
	}
}

func TestResultsFailureProjectionAndExpiry(t *testing.T) {
	f := setupResult(t)
	f.claim(t)
	finish := f.finish("")
	finish.Outcome = "failed"
	finish.ErrorCode = "PRIVATE_ADAPTER_MESSAGE"
	if _, err := f.engine.Complete(context.Background(), f.peer, f.lease.JobID, finish); err != nil {
		t.Fatal(err)
	}
	out, err := f.read()
	if err != nil || out.Error == nil || out.Error.Code != "USER_ERROR" || len(out.Output) != 0 {
		t.Fatal("safe failure", out, err)
	}
	b, _ := json.Marshal(out)
	if strings.Contains(string(b), "PRIVATE_ADAPTER_MESSAGE") {
		t.Fatal("raw failure leaked")
	}
	legacy := setupPreAnalyticsResult(t)
	legacy.claim(t)
	failure := legacy.finish("")
	failure.Outcome = "failed"
	failure.ErrorCode = "PRIVATE_ADAPTER_MESSAGE"
	if _, err = legacy.engine.Complete(context.Background(), legacy.peer, legacy.lease.JobID, failure); err != nil {
		t.Fatal(err)
	}
	importResultHistory(t, legacy, 7*24*time.Hour+time.Second)
	installResultAnalytics(t, legacy)
	if _, err = legacy.read(); !errors.Is(err, application.ErrExpired) {
		t.Fatal("expired legacy result", err)
	}
}

func TestResultsSuccessRejectsEpochAndOversizeWithoutPublishing(t *testing.T) {
	f := setupResult(t)
	f.claim(t)
	if _, err := f.engine.Complete(context.Background(), f.peer, f.lease.JobID, f.finish(`"`+strings.Repeat("x", 256<<10)+`"`)); err == nil {
		t.Fatal("oversized output accepted")
	}
	if _, err := f.s.DB.Exec(`UPDATE functions_functions SET policy_epoch=policy_epoch+1 WHERE id=$1`, f.scope.FunctionID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.engine.Complete(context.Background(), f.peer, f.lease.JobID, f.finish(`null`)); err == nil {
		t.Fatal("revoked epoch succeeded")
	}
	var count int
	var held bool
	if err := f.s.DB.QueryRow(`SELECT (SELECT count(*) FROM functions_objects WHERE kind='result'),r.settled_at IS NULL AND q.reserved_storage_bytes=1310720 AND q.running=1 FROM functions_reservations r JOIN functions_quotas q ON q.project_id=r.project_id WHERE r.execution_id=$1`, f.execution.ID).Scan(&count, &held); err != nil || count != 0 || !held {
		t.Fatal("rejected result modified accounting", count, held, err)
	}
}

type resultDelayedOpen struct {
	buildplane.Gateway
	delay time.Duration
}

func (g resultDelayedOpen) Open(ctx context.Context, s buildplane.ObjectSpec) (io.ReadCloser, buildplane.Signed, error) {
	r, p, e := g.Gateway.Open(ctx, s)
	if e == nil {
		time.Sleep(g.delay)
	}
	return r, p, e
}

func resultApplication(t *testing.T, f resultFixture) execution.Principal {
	t.Helper()
	all := append([]core.Migration{}, keys.All...)
	all = append(all, auth.All[:4]...)
	all = append(all, ext.All...)
	all = append(all, auth.All[4:]...)
	if err := core.NewRunner(&database.DB{DB: f.s.DB}).Run(context.Background(), all); err != nil {
		t.Fatal(err)
	}
	var key, user uuid.UUID
	if err := f.s.DB.QueryRow(`INSERT INTO api_keys(project_id,name,created_by,key_prefix,key_hash,permissions,trusted_server) VALUES($1,'Result fixture',$2,'fixture',repeat('a',64),'["write","functions:invoke"]',false) RETURNING id`, f.scope.Principal.ProjectID, f.scope.Principal.OwnerID).Scan(&key); err != nil {
		t.Fatal(err)
	}
	if err := f.s.DB.QueryRow(`INSERT INTO auth_users(project_id,public_id,provider) VALUES($1,'usr_result_fixture','email') RETURNING id`, f.scope.Principal.ProjectID).Scan(&user); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.DB.Exec(`UPDATE functions_executions SET actor_type='application',actor_key_id=$2,subject_id=$3 WHERE id=$1`, f.execution.ID, key, user.String()); err != nil {
		t.Fatal(err)
	}
	return execution.Principal{ProjectID: f.scope.Principal.ProjectID, Environment: "development", KeyID: key, SubjectID: user.String()}
}
func TestResultsNativeApplicationInvokeOnlyAndCurrentSubject(t *testing.T) {
	f := setupResult(t)
	p := resultApplication(t, f)
	f.claim(t)
	f.complete(t, `null`)
	read := func(op string) error { _, err := f.results.Read(context.Background(), p, f.execution, op); return err }
	if err := read("A01"); err != nil {
		t.Fatal("invoke-only result denied", err)
	}
	if err := read("A03"); !errors.Is(err, execution.ErrDenied) {
		t.Fatal("read scope bypass", err)
	}
	if _, err := f.s.DB.Exec(`UPDATE api_keys SET permissions='["read","functions:read-execution"]' WHERE id=$1`, p.KeyID); err != nil {
		t.Fatal(err)
	}
	if err := read("A03"); err != nil {
		t.Fatal("current read scope denied", err)
	}
	if err := read("A01"); !errors.Is(err, execution.ErrDenied) {
		t.Fatal("invocation bypass", err)
	}
	wrong := p
	wrong.SubjectID = uuid.NewString()
	if _, err := f.results.Read(context.Background(), wrong, f.execution, "A03"); err == nil {
		t.Fatal("foreign subject")
	}
	if _, err := f.s.DB.Exec(`UPDATE auth_users SET disabled=true WHERE id=$1`, p.SubjectID); err != nil {
		t.Fatal(err)
	}
	if err := read("A03"); !errors.Is(err, execution.ErrDenied) {
		t.Fatal("disabled subject read", err)
	}
}

func TestResultsExpiryAndKeyExpiryDuringCipherIO(t *testing.T) {
	t.Run("payload", func(t *testing.T) {
		f := setupPreAnalyticsResult(t)
		f.claim(t)
		f.complete(t, `null`)
		// Import historical source facts BEFORE008 is installed. Current observers
		// remain active for all reads and are never disabled or bypassed.
		importResultHistory(t, f, 7*24*time.Hour-1500*time.Millisecond)
		installResultAnalytics(t, f)
		o := *f.results.Objects
		o.Gateway = resultDelayedOpen{Gateway: o.Gateway, delay: 2 * time.Second}
		r := *f.results
		r.Objects = &o
		if out, err := r.Read(context.Background(), f.scope.Principal, f.execution, "A03"); !errors.Is(err, application.ErrExpired) || len(out.Output) != 0 {
			t.Fatal("expired during IO", out, err)
		}
	})
	t.Run("key", func(t *testing.T) {
		f := setupResult(t)
		p := resultApplication(t, f)
		f.claim(t)
		f.complete(t, `null`)
		if _, err := f.s.DB.Exec(`UPDATE api_keys SET permissions='["read","functions:read-execution"]',expires_at=clock_timestamp()+interval '250 milliseconds' WHERE id=$1`, p.KeyID); err != nil {
			t.Fatal(err)
		}
		o := *f.results.Objects
		o.Gateway = resultDelayedOpen{Gateway: o.Gateway, delay: 400 * time.Millisecond}
		r := *f.results
		r.Objects = &o
		if out, err := r.Read(context.Background(), p, f.execution, "A03"); !errors.Is(err, execution.ErrDenied) || len(out.Output) != 0 {
			t.Fatal("key expired during IO", out, err)
		}
	})
}

func TestResultsTrulyUnstartedCancellationHasSafeResult(t *testing.T) {
	f := setupResult(t)
	store := execution.Store{DB: f.s.DB, Authority: resultNativeAuthority{}}
	if _, err := store.Cancel(context.Background(), f.scope.Principal, f.execution.ID, uuid.New(), "fixture reason"); err != nil {
		t.Fatal(err)
	}
	out, err := f.read()
	if err != nil || out.State != "canceled" || out.Error == nil || out.Error.Code != "EXECUTION_CANCELED" {
		t.Fatal("unstarted cancel", out, err)
	}
	var count int
	if err = f.s.DB.QueryRow(`SELECT count(*) FROM functions_usage_records WHERE project_id=$1`, f.scope.Principal.ProjectID).Scan(&count); err != nil || count != 0 {
		t.Fatal("fabricated telemetry", count, err)
	}
}

type resultRejectAfterPublication struct{ results *Results }

func (r resultRejectAfterPublication) Commit(ctx context.Context, tx *sql.Tx, p workerengine.Peer, j workerengine.Job, l workerengine.Lease, f workerengine.Finish) (workerengine.SuccessAccounting, error) {
	a, e := r.results.Commit(ctx, tx, p, j, l, f)
	if e != nil {
		return a, e
	}
	return a, errors.New("SIMULATED post-publication transaction rejection")
}
func TestResultsRollbackLeavesPhysicalOrphanAndNoLogicalSettlement(t *testing.T) {
	f := setupResult(t)
	f.claim(t)
	f.engine.Successes = resultRejectAfterPublication{f.results}
	if _, err := f.engine.Complete(context.Background(), f.peer, f.lease.JobID, f.finish(`{"rollback":true}`)); err == nil {
		t.Fatal("simulated rejection ignored")
	}
	var n int
	var held bool
	if err := f.s.DB.QueryRow(`SELECT (SELECT count(*) FROM functions_objects WHERE kind='result'),r.settled_at IS NULL AND q.storage_bytes=0 AND q.reserved_storage_bytes=1310720 AND e.result_object_id IS NULL AND e.state='leased' FROM functions_reservations r JOIN functions_quotas q ON q.project_id=r.project_id JOIN functions_executions e ON e.id=r.execution_id WHERE e.id=$1`, f.execution.ID).Scan(&n, &held); err != nil || n != 0 || !held {
		t.Fatal("rollback accounting", n, held, err)
	}
	files := 0
	if err := filepath.Walk(f.root, func(p string, i os.FileInfo, e error) error {
		if strings.HasSuffix(p, ".object") {
			files++
		}
		return e
	}); err != nil || files != 1 {
		t.Fatal("explicit physical orphan", files, err)
	}
}

func TestResultsDedupSharesOnlyKnownAuthenticatedCharge(t *testing.T) {
	f := setupResult(t)
	f.claim(t)
	f.complete(t, `{"shared":"cipher"}`)
	var original uuid.UUID
	var used int64
	if err := f.s.DB.QueryRow(`SELECT result_object_id FROM functions_executions WHERE id=$1`, f.execution.ID).Scan(&original); err != nil {
		t.Fatal(err)
	}
	if err := f.s.DB.QueryRow(`SELECT storage_bytes FROM functions_quotas WHERE project_id=$1`, f.scope.Principal.ProjectID).Scan(&used); err != nil {
		t.Fatal(err)
	}
	var next uuid.UUID
	if err := f.s.DB.QueryRow(`INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at) VALUES($1,'development',$2,$3,'owner','queued',clock_timestamp()+interval '30 seconds') RETURNING id`, f.scope.Principal.ProjectID, f.scope.FunctionID, f.deployment).Scan(&next); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.DB.Exec(`INSERT INTO functions_jobs(project_id,environment,kind,function_id,execution_id,state,available_at,deadline_at) SELECT project_id,environment,'execution',function_id,id,'queued',clock_timestamp(),deadline_at FROM functions_executions WHERE id=$1`, next); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.DB.Exec(`INSERT INTO functions_reservations(project_id,environment,execution_id,kind,budget,expires_at) SELECT project_id,environment,id,'execution','{"schema":"superso.functions.execution-reservation/1","storage_bytes":1310720,"cpu_ms":15000,"memory_mib_ms":7680000,"max_attempts":1}',deadline_at FROM functions_executions WHERE id=$1`, next); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.DB.Exec(`UPDATE functions_quotas SET queued=1,reserved_storage_bytes=1310720 WHERE project_id=$1`, f.scope.Principal.ProjectID); err != nil {
		t.Fatal(err)
	}
	f.execution.ID = next
	f.claim(t)
	f.complete(t, `{"shared":"cipher"}`)
	var object uuid.UUID
	var actual, charged, reserved int64
	if err := f.s.DB.QueryRow(`SELECT e.result_object_id,q.storage_bytes,r.charged_storage_bytes,q.reserved_storage_bytes FROM functions_executions e JOIN functions_reservations r ON r.execution_id=e.id JOIN functions_quotas q ON q.project_id=e.project_id WHERE e.id=$1`, next).Scan(&object, &actual, &charged, &reserved); err != nil || object != original || actual != used || charged != 0 || reserved != 0 {
		t.Fatal("dedup charge", object, actual, charged, reserved, err)
	}
	if _, err := f.read(); err != nil {
		t.Fatal("shared physical result ancestry", err)
	}
	// Authenticated ciphertext is mandatory even for a known zero-delta share.
	if err := filepath.Walk(f.root, func(path string, i os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if strings.HasSuffix(path, ".object") {
			if err = os.Chmod(path, 0600); err != nil {
				return err
			}
			return os.WriteFile(path, []byte("owned intentionally corrupt result cipher"), 0600)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if out, err := f.read(); err == nil || len(out.Output) != 0 {
		t.Fatal("corrupt shared cipher returned", out, err)
	}
}

func TestResultsMissingProvidersFailClosed(t *testing.T) {
	for _, s := range []*Results{nil, {}, {DB: &sql.DB{}}} {
		if _, err := s.Read(context.Background(), execution.Principal{}, execution.Execution{}, "A03"); !errors.Is(err, application.ErrUnavailable) {
			t.Fatal("missing native result reader provider", err)
		}
		if _, err := s.Commit(context.Background(), nil, workerengine.Peer{}, workerengine.Job{}, workerengine.Lease{}, workerengine.Finish{}); err == nil {
			t.Fatal("missing native publisher provider")
		}
	}
}

type resultMutatingGateway struct{ buildplane.Gateway }

func (g resultMutatingGateway) Open(ctx context.Context, s buildplane.ObjectSpec) (io.ReadCloser, buildplane.Signed, error) {
	r, p, err := g.Gateway.Open(ctx, s)
	if err != nil {
		return r, p, err
	}
	a, ok := CurrentAccess(ctx)
	if !ok {
		r.Close()
		return nil, p, ErrUnavailable
	}
	// Deliberately invalid trusted-provider behavior within its same Core tx.
	if _, err = a.Transaction.ExecContext(ctx, `UPDATE functions_objects SET storage_key=storage_key||'-changed' WHERE id=$1`, s.ID); err != nil {
		r.Close()
		return nil, p, err
	}
	return r, p, nil
}
func TestResultsPostIOLogicalObjectMutationRollsBack(t *testing.T) {
	t.Run("publisher", func(t *testing.T) {
		f := setupResult(t)
		f.claim(t)
		o := *f.results.Objects
		o.Gateway = resultMutatingGateway{o.Gateway}
		f.results.Objects = &o
		// The publisher no longer opens its new result inside the creating
		// transaction (committed-only observer rule), so the mutating Open is
		// unreachable: completion succeeds and the object is unchanged. The
		// reader below keeps the post-IO mutation guard for committed results.
		ack, err := f.engine.Complete(context.Background(), f.peer, f.lease.JobID, f.finish(`null`))
		if err != nil || !ack.Accepted {
			t.Fatal("publisher completion", err)
		}
		var unchanged bool
		if err := f.s.DB.QueryRow(`SELECT count(*)=1 AND bool_and(storage_key NOT LIKE '%-changed') FROM functions_objects WHERE kind='result'`).Scan(&unchanged); err != nil || !unchanged {
			t.Fatal("publisher opened its new result", unchanged, err)
		}
	})
	t.Run("reader", func(t *testing.T) {
		f := setupResult(t)
		f.claim(t)
		f.complete(t, `null`)
		o := *f.results.Objects
		o.Gateway = resultMutatingGateway{o.Gateway}
		f.results.Objects = &o
		if out, err := f.read(); err == nil || len(out.Output) != 0 {
			t.Fatal("changed object metadata returned", out, err)
		}
		f.results.Objects = f.s.Objects
		if _, err := f.read(); err != nil {
			t.Fatal("failed read mutated committed object", err)
		}
	})
}

// A genuine upgrade fixture seeds legacy history before enabling the current
// observer. It never rewrites a terminal event/physical ancestry under008.
func setupPreAnalyticsResult(t *testing.T) resultFixture {
	t.Helper()
	list := []core.Migration{}
	for _, m := range functionsmigrations.All {
		if m.Name != functionsmigrations.AnalyticsExtension.Name {
			list = append(list, m)
		}
	}
	return setupResultFromFixture(t, setupWithFunctionMigrations(t, list))
}
func installResultAnalytics(t *testing.T, f resultFixture) {
	t.Helper()
	if err := core.NewRunner(&database.DB{DB: f.s.DB}).Run(context.Background(), []core.Migration{functionsmigrations.AnalyticsExtension}); err != nil {
		t.Fatal(err)
	}
}
func importResultHistory(t *testing.T, f resultFixture, age time.Duration) {
	t.Helper()
	tx, err := f.s.DB.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	var active bool
	if err = tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM information_schema.tables WHERE table_name='functions_analytics_events')`).Scan(&active); err != nil || active {
		t.Fatal("historical fixture must precede analytics observer")
	}
	micros := age.Microseconds()
	queries := []string{
		`UPDATE functions_executions SET created_at=created_at-$2*interval '1 microsecond',updated_at=updated_at-$2*interval '1 microsecond',deadline_at=deadline_at-$2*interval '1 microsecond',terminal_at=terminal_at-$2*interval '1 microsecond' WHERE id=$1`,
		`UPDATE functions_jobs SET created_at=created_at-$2*interval '1 microsecond',updated_at=updated_at-$2*interval '1 microsecond',available_at=available_at-$2*interval '1 microsecond',deadline_at=deadline_at-$2*interval '1 microsecond',lease_expires_at=lease_expires_at-$2*interval '1 microsecond' WHERE execution_id=$1`,
		`UPDATE functions_attempts SET created_at=created_at-$2*interval '1 microsecond',updated_at=updated_at-$2*interval '1 microsecond',started_at=started_at-$2*interval '1 microsecond',completed_at=completed_at-$2*interval '1 microsecond' WHERE execution_id=$1`,
		`UPDATE functions_job_leases SET created_at=created_at-$2*interval '1 microsecond',updated_at=updated_at-$2*interval '1 microsecond',leased_at=leased_at-$2*interval '1 microsecond',lease_expires_at=lease_expires_at-$2*interval '1 microsecond',finished_at=finished_at-$2*interval '1 microsecond',logs_closed_at=logs_closed_at-$2*interval '1 microsecond' WHERE execution_id=$1`,
		`UPDATE functions_reservations SET created_at=created_at-$2*interval '1 microsecond',updated_at=updated_at-$2*interval '1 microsecond',expires_at=expires_at-$2*interval '1 microsecond',settled_at=settled_at-$2*interval '1 microsecond' WHERE execution_id=$1`,
		`UPDATE functions_objects SET created_at=created_at-$2*interval '1 microsecond',updated_at=updated_at-$2*interval '1 microsecond',storage_charged_at=storage_charged_at-$2*interval '1 microsecond' WHERE id IN (SELECT result_object_id FROM functions_executions WHERE id=$1)`,
	}
	for _, q := range queries {
		if _, err = tx.Exec(q, f.execution.ID, micros); err != nil {
			t.Fatal(err)
		}
	}
	// Raw telemetry may be pruned; the native physical per-lease meter markers
	// remain. The legacy aggregate date follows the imported physical source day.
	if _, err = tx.Exec(`DELETE FROM functions_usage_records WHERE attempt_id IN (SELECT id FROM functions_attempts WHERE execution_id=$1)`, f.execution.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(`UPDATE functions_usage_daily SET day=((clock_timestamp()-$2*interval '1 microsecond') AT TIME ZONE 'UTC')::date WHERE project_id=$1`, f.scope.Principal.ProjectID, micros); err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
}
