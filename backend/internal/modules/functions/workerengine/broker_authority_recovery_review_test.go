package workerengine_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/brokercap"
	"superso.io/core/internal/modules/functions/workerengine"
)

// Independent review fixtures use real native SQL/original AES claim custody
// and Ed25519. Qualification, physical meter/stop and key policy are SIMULATED.
// No provider, domain action, host process, guest or tenant code is executed.
type recoveryCapPolicy struct {
	revoked  atomic.Bool
	verifies atomic.Int64
}

func recoveryMutation(t *testing.T, ctx context.Context, tx *sql.Tx, q string, args ...any) error {
	t.Helper()
	result, e := tx.ExecContext(ctx, q, args...)
	if e != nil {
		t.Fatal("review mutation did not execute", e)
	}
	if n, e := result.RowsAffected(); e != nil || n != 1 {
		t.Fatal("review mutation did not affect expected native row", n, e)
	}
	return nil
}

func (p *recoveryCapPolicy) Allow(ctx context.Context, _ string, role string) error {
	if p.revoked.Load() {
		return brokercap.ErrDenied
	}
	if role == "verify" {
		p.verifies.Add(1)
		if _, ok := brokercap.CurrentTransaction(ctx); !ok {
			return brokercap.ErrDenied
		}
	}
	return nil
}

type recoveryCapFixture struct {
	f      fixture
	lease  *workerengine.Lease
	job    workerengine.Job
	claims brokercap.Claims
	codec  *brokercap.Ed25519
	policy *recoveryCapPolicy
}

func recoveryCapability(t *testing.T) recoveryCapFixture {
	t.Helper()
	f, _ := reviewNonBuild(t, "execution")
	ctx := context.Background()
	req := request()
	req.Pool = "execution"
	l, e := f.store.Claim(ctx, f.peer, req)
	if e != nil || l == nil {
		t.Fatal(e)
	}
	var j workerengine.Job
	if e = f.store.WithAuthority(ctx, f.peer, l.JobID, proof(l), func(_ context.Context, _ *sql.Tx, job workerengine.Job, _ workerengine.Lease) error {
		j = job
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	pub, key, _ := ed25519.GenerateKey(rand.Reader)
	policy := &recoveryCapPolicy{}
	codec, e := brokercap.NewEd25519(brokercap.Options{ActiveKeyID: "review_cap", Issuer: "review-core", AllowedIssuers: []string{"review-core"}, PrivateKeys: map[string]ed25519.PrivateKey{"review_cap": key}, PublicKeys: map[string]ed25519.PublicKey{"review_cap": pub}, Policy: policy})
	if e != nil {
		t.Fatal(e)
	}
	f.store.BrokerCapabilities = codec
	var now time.Time
	var revision int64
	var hash string
	if e = f.db.QueryRow(`SELECT clock_timestamp(),revision,content_hash FROM functions_configurations WHERE id=$1`, j.ConfigurationID).Scan(&now, &revision, &hash); e != nil {
		t.Fatal(e)
	}
	now = now.UTC()
	c := brokercap.Claims{TokenID: uuid.New(), IssuedAt: now, ExpiresAt: now.Add(20 * time.Second), WorkerID: f.peer.ID, Pool: "execution", CertificateFingerprint: f.peer.CertificateFingerprint, ProjectID: j.ProjectID, Environment: j.Environment, FunctionID: j.FunctionID, DeploymentID: *j.DeploymentID, ConfigurationID: *j.ConfigurationID, ConfigurationRevision: revision, ExecutionID: *j.ExecutionID, AttemptID: *l.ExecutionAttemptID, JobID: j.ID, LeaseID: l.LeaseID, Generation: l.Generation, PolicyEpoch: j.PolicyEpoch, RuntimeID: j.RuntimeID, VersionID: *j.VersionID, ArtifactID: *j.ArtifactID, ActorType: j.ActorType, ConfigurationSHA256: hash, GrantsSHA256: strings.Repeat("a", 64), PolicySHA256: strings.Repeat("b", 64), MaxCalls: 100, MaxOutstanding: 8, MaxRequestBytes: 64 << 10, MaxResponseBytes: 256 << 10}
	return recoveryCapFixture{f, l, j, c, codec, policy}
}
func recoveryToken(t *testing.T, f recoveryCapFixture, c brokercap.Claims) string {
	t.Helper()
	raw, e := f.codec.Issue(context.Background(), c, c.IssuedAt)
	if e != nil {
		t.Fatal(e)
	}
	payload, e := base64.RawURLEncoding.DecodeString(strings.Split(raw, ".")[1])
	if e != nil || bytes.Contains(payload, []byte(f.lease.LeaseToken)) || bytes.Contains(payload, []byte(`"lease_token"`)) {
		t.Fatal("privileged lease credential in capability")
	}
	return raw
}

func TestRecoveryReviewCapabilityExactNativeBindingRejectsBeforeCallback(t *testing.T) {
	for _, mode := range []string{"job", "lease", "worker", "certificate", "function", "deployment", "configuration-id", "configuration-revision", "configuration-hash", "attempt", "generation", "runtime", "version", "artifact", "actor", "opaque-token", "over-bound", "sealed-original", "closed-before"} {
		t.Run(mode, func(t *testing.T) {
			f := recoveryCapability(t)
			c := f.claims
			switch mode {
			case "job":
				c.JobID = uuid.New()
			case "lease":
				c.LeaseID = uuid.New()
			case "worker":
				c.WorkerID = uuid.New()
			case "certificate":
				c.CertificateFingerprint = strings.Repeat("1", 64)
			case "function":
				c.FunctionID = uuid.New()
			case "deployment":
				c.DeploymentID = uuid.New()
			case "configuration-id":
				c.ConfigurationID = uuid.New()
			case "configuration-revision":
				c.ConfigurationRevision++
			case "configuration-hash":
				c.ConfigurationSHA256 = strings.Repeat("0", 64)
			case "attempt":
				c.AttemptID = uuid.New()
			case "generation":
				c.Generation++
			case "runtime":
				c.RuntimeID = uuid.New()
			case "version":
				c.VersionID = uuid.New()
			case "artifact":
				c.ArtifactID = uuid.New()
			case "actor":
				c.ActorType = "application"
				c.ActorKeyID = uuid.New()
			}
			raw := recoveryToken(t, f, c)
			switch mode {
			case "opaque-token":
				raw = "not-an-sfc1-capability"
			case "over-bound":
				raw = strings.Repeat("x", brokercap.MaxTokenBytes+1)
			case "sealed-original":
				if _, e := f.f.db.Exec(`UPDATE functions_job_leases SET claim_reply_sealed=decode('00','hex') WHERE id=$1`, f.lease.LeaseID); e != nil {
					t.Fatal(e)
				}
			case "closed-before":
				if _, e := f.f.db.Exec(`UPDATE functions_job_leases SET logs_closed_at=clock_timestamp(),logs_incomplete=true WHERE id=$1`, f.lease.LeaseID); e != nil {
					t.Fatal(e)
				}
			}
			called := false
			e := f.f.store.WithCapabilityAuthority(context.Background(), f.f.peer, raw, func(context.Context, *sql.Tx, workerengine.Job, workerengine.Lease, brokercap.Claims) error {
				called = true
				return nil
			})
			if e == nil || called {
				t.Fatal("invalid original native authority reached callback", e)
			}
		})
	}
}

func TestRecoveryReviewCapabilityLateMutationsAndCurrentExpiryRollBack(t *testing.T) {
	for _, mode := range []string{"accepted", "snapshot-detached", "key-revoked", "worker-revoked", "project-archived", "epoch", "function-disabled", "runtime-revoked", "artifact-rejected", "configuration-hash", "configuration-revision", "closed-after", "lease-expired-after", "live-lease-deadline", "capability-deadline"} {
		t.Run(mode, func(t *testing.T) {
			f := recoveryCapability(t)
			c := f.claims
			if mode == "capability-deadline" {
				c.ExpiresAt = c.IssuedAt.Add(120 * time.Millisecond)
			}
			if mode == "live-lease-deadline" {
				if _, e := f.f.db.Exec(`UPDATE functions_jobs SET lease_expires_at=clock_timestamp()+interval '120 milliseconds' WHERE id=$1`, f.job.ID); e != nil {
					t.Fatal(e)
				}
			}
			raw := recoveryToken(t, f, c)
			called := false
			e := f.f.store.WithCapabilityAuthority(context.Background(), f.f.peer, raw, func(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease, claims brokercap.Claims) error {
				called = true
				if l.LeaseToken != "" || claims.ExecutionID != *f.job.ExecutionID {
					t.Fatal("callback authority/token projection")
				}
				deadline, ok := ctx.Deadline()
				if !ok || time.Until(deadline) > time.Second || deadline.After(c.ExpiresAt) {
					t.Fatal("metadata/deadline bound absent")
				}
				if original, ok := brokercap.CurrentTransaction(ctx); !ok || original != tx {
					t.Fatal("key policy lost existing transaction")
				}
				if _, e := tx.ExecContext(ctx, `UPDATE functions_quotas SET policy='{"recovery_cap_marker":true}' WHERE project_id=$1`, j.ProjectID); e != nil {
					return e
				}
				switch mode {
				case "snapshot-detached":
					*j.ConfigurationID = uuid.New()
					*l.ExecutionAttemptID = uuid.New()
					if len(j.Runtime.Capabilities) > 0 {
						j.Runtime.Capabilities[0] = 'X'
					}
				case "key-revoked":
					f.policy.revoked.Store(true)
				case "worker-revoked":
					return recoveryMutation(t, ctx, tx, `UPDATE functions_workers SET revoked_at=clock_timestamp() WHERE id=$1`, f.f.peer.ID)
				case "project-archived":
					return recoveryMutation(t, ctx, tx, `UPDATE projects SET is_archived=true WHERE id=$1`, j.ProjectID)
				case "epoch":
					return recoveryMutation(t, ctx, tx, `UPDATE functions_functions SET policy_epoch=policy_epoch+1 WHERE id=$1`, j.FunctionID)
				case "function-disabled":
					return recoveryMutation(t, ctx, tx, `UPDATE functions_functions SET enabled=false,state='disabled' WHERE id=$1`, j.FunctionID)
				case "runtime-revoked":
					return recoveryMutation(t, ctx, tx, `UPDATE functions_runtimes SET status='revoked' WHERE id=$1`, j.RuntimeID)
				case "artifact-rejected":
					return recoveryMutation(t, ctx, tx, `UPDATE functions_objects SET state='rejected' WHERE id=$1`, j.ArtifactID)
				case "configuration-hash":
					return recoveryMutation(t, ctx, tx, `UPDATE functions_configurations SET content_hash=repeat('a',64) WHERE id=$1`, j.ConfigurationID)
				case "configuration-revision":
					return recoveryMutation(t, ctx, tx, `UPDATE functions_configurations SET revision=revision+1 WHERE id=$1`, j.ConfigurationID)
				case "closed-after":
					return recoveryMutation(t, ctx, tx, `UPDATE functions_job_leases SET logs_closed_at=clock_timestamp(),logs_incomplete=true WHERE id=$1`, l.LeaseID)
				case "lease-expired-after":
					return recoveryMutation(t, ctx, tx, `UPDATE functions_job_leases SET lease_expires_at=clock_timestamp()-interval '1 second' WHERE id=$1`, l.LeaseID)
				case "live-lease-deadline", "capability-deadline":
					_, e := tx.ExecContext(ctx, `SELECT pg_sleep(0.25)`)
					return e
				}
				return nil
			})
			accepted := mode == "accepted" || mode == "snapshot-detached"
			if !called || accepted != (e == nil) {
				t.Fatal("wrong callback disposition", called, e)
			}
			var marked bool
			if e := f.f.db.QueryRow(`SELECT policy ? 'recovery_cap_marker' FROM functions_quotas WHERE project_id=$1`, f.f.project).Scan(&marked); e != nil || marked != accepted {
				t.Fatal("late authority failure committed metadata", marked, e)
			}
			if accepted && f.policy.verifies.Load() < 4 {
				t.Fatal("key role was not checked both before/after")
			}
		})
	}
}

func recoveryIntent(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease, state string) error {
	_, e := tx.ExecContext(ctx, `INSERT INTO functions_service_operations(project_id,environment,execution_id,attempt_id,operation_id,service,action,resource,request_hash,state) VALUES($1,$2,$3,$4,$5,'database','database.document.create','database/collections/reviewer',repeat('7',64),$6)`, j.ProjectID, j.Environment, j.ExecutionID, l.ExecutionAttemptID, uuid.New(), state)
	return e
}

type recoveryTerminalHooks struct {
	tx           *sql.Tx
	mode         string
	successCalls int
	lastOutcome  string
	lastOutput   []byte
}

func (h *recoveryTerminalHooks) Verify(_ context.Context, tx *sql.Tx, _ workerengine.Peer, _ workerengine.Job, _ workerengine.Lease, f workerengine.Finish) (workerengine.Allocation, error) {
	h.tx = tx
	h.lastOutcome = f.Outcome
	h.lastOutput = append([]byte(nil), f.Output...)
	return workerengine.Allocation{MemoryMiB: 256, CPUMillis: 500, MaxDurationMS: 30000}, nil
}
func (h *recoveryTerminalHooks) Stop(ctx context.Context, _ workerengine.Peer, j workerengine.Job, l workerengine.Lease) error {
	switch h.mode {
	case "after-stop-intent":
		return recoveryIntent(ctx, h.tx, j, l, "pending")
	case "clear-prior":
		_, e := h.tx.ExecContext(ctx, `UPDATE functions_attempts SET side_effect_state='none' WHERE id=$1`, l.ExecutionAttemptID)
		return e
	case "resolve-prior-intent":
		_, e := h.tx.ExecContext(ctx, `UPDATE functions_service_operations SET state='succeeded' WHERE execution_id=$1`, j.ExecutionID)
		return e
	}
	return nil
}
func (h *recoveryTerminalHooks) Commit(ctx context.Context, tx *sql.Tx, p workerengine.Peer, j workerengine.Job, l workerengine.Lease, f workerengine.Finish) (workerengine.SuccessAccounting, error) {
	h.successCalls++
	a, e := (reviewSuccess{}).Commit(ctx, tx, p, j, l, f)
	if e == nil && h.mode == "late-success-intent" {
		e = recoveryIntent(ctx, tx, j, l, "pending")
	}
	return a, e
}
func (h *recoveryTerminalHooks) VerifyFlush(ctx context.Context, tx *sql.Tx, _ workerengine.Peer, j workerengine.Job, l workerengine.Lease, _ workerengine.Finish) (bool, error) {
	if h.mode == "late-flush-intent" {
		return true, recoveryIntent(ctx, tx, j, l, "pending")
	}
	if h.mode == "late-flush-flag" {
		_, e := tx.ExecContext(ctx, `UPDATE functions_attempts SET side_effect_state='uncertain' WHERE id=$1`, l.ExecutionAttemptID)
		return true, e
	}
	return true, nil
}
func recoveryFinish(l *workerengine.Lease, outcome string) workerengine.Finish {
	f := failed(l)
	f.Kind = "execution"
	f.Outcome = outcome
	f.ErrorCode = "USER_ERROR"
	if outcome == "succeeded" {
		f.ErrorCode = ""
		f.Output = []byte("null")
	}
	return f
}
func TestRecoveryReviewUncertaintySurvivesStopMutationAndCleansOutputBeforeSuccess(t *testing.T) {
	for _, mode := range []string{"after-stop-intent", "clear-prior", "resolve-prior-intent"} {
		t.Run(mode, func(t *testing.T) {
			f, execution := reviewNonBuild(t, "execution")
			req := request()
			req.Pool = "execution"
			l, e := f.store.Claim(context.Background(), f.peer, req)
			if e != nil || l == nil {
				t.Fatal(e)
			}
			if mode == "clear-prior" {
				if _, e = f.db.Exec(`UPDATE functions_attempts SET side_effect_state='uncertain' WHERE id=$1`, l.ExecutionAttemptID); e != nil {
					t.Fatal(e)
				}
			} else if mode == "resolve-prior-intent" {
				tx, e := f.db.Begin()
				if e != nil {
					t.Fatal(e)
				}
				if e = recoveryIntent(context.Background(), tx, workerengine.Job{ProjectID: f.project, Environment: "development", ExecutionID: &execution}, *l, "pending"); e != nil {
					tx.Rollback()
					t.Fatal(e)
				}
				if e = tx.Commit(); e != nil {
					t.Fatal(e)
				}
			}
			h := &recoveryTerminalHooks{mode: mode}
			f.store.Metering = h
			f.store.Teardown = h
			f.store.Successes = h
			f.store.LogFinalization = h
			ack, e := f.store.Complete(context.Background(), f.peer, l.JobID, recoveryFinish(l, "succeeded"))
			if e != nil || !ack.Accepted || h.successCalls != 0 {
				t.Fatal("uncertainty published success", ack, h.successCalls, e)
			}
			if mode != "after-stop-intent" && (h.lastOutcome != "uncertain" || len(h.lastOutput) != 0) {
				t.Fatal("uncertainty/output not normalized before telemetry")
			}
			var exact bool
			if e = f.db.QueryRow(`SELECT e.state='dead_letter' AND e.error_code='UNCERTAIN_EFFECTS' AND e.result_object_id IS NULL AND a.state='uncertain' AND a.side_effect_state='uncertain' AND EXISTS(SELECT 1 FROM functions_dead_letters WHERE execution_id=e.id) FROM functions_executions e JOIN functions_attempts a ON a.id=$2 WHERE e.id=$1`, execution, l.ExecutionAttemptID).Scan(&exact); e != nil || !exact {
				t.Fatal("uncertainty was reset", exact, e)
			}
		})
	}
}
func TestRecoveryReviewLateSuccessAndFlushEffectsRollBackEntireSettlement(t *testing.T) {
	for _, mode := range []string{"late-success-intent", "late-flush-intent", "late-flush-flag"} {
		t.Run(mode, func(t *testing.T) {
			f, execution := reviewNonBuild(t, "execution")
			req := request()
			req.Pool = "execution"
			l, e := f.store.Claim(context.Background(), f.peer, req)
			if e != nil || l == nil {
				t.Fatal(e)
			}
			h := &recoveryTerminalHooks{mode: mode}
			f.store.Metering = h
			f.store.Teardown = h
			f.store.Successes = h
			f.store.LogFinalization = h
			outcome := "failed"
			if mode == "late-success-intent" {
				outcome = "succeeded"
			}
			ack, e := f.store.Complete(context.Background(), f.peer, l.JobID, recoveryFinish(l, outcome))
			if e == nil || ack.Accepted {
				t.Fatal("late effect committed clean outcome")
			}
			var held bool
			if e = f.db.QueryRow(`SELECT e.state='leased' AND q.running=1 AND q.reserved_storage_bytes=1310720 AND NOT EXISTS(SELECT 1 FROM functions_service_operations WHERE execution_id=e.id) AND NOT EXISTS(SELECT 1 FROM functions_usage_records WHERE lease_id=$2) AND NOT EXISTS(SELECT 1 FROM functions_objects WHERE kind='result') AND NOT EXISTS(SELECT 1 FROM functions_dead_letters WHERE execution_id=e.id) FROM functions_executions e JOIN functions_quotas q ON q.project_id=e.project_id WHERE e.id=$1`, execution, l.LeaseID).Scan(&held); e != nil || !held {
				t.Fatal("late mutation/result/charge not rolled back", held, e)
			}
		})
	}
}
func TestRecoveryReviewKnownBrokerOutcomesDoNotPoisonCleanTerminalStates(t *testing.T) {
	for _, effect := range []string{"succeeded", "failed"} {
		for _, outcome := range []string{"succeeded", "failed", "canceled", "timed_out"} {
			t.Run(effect+"/"+outcome, func(t *testing.T) {
				f, execution := reviewNonBuild(t, "execution")
				req := request()
				req.Pool = "execution"
				l, e := f.store.Claim(context.Background(), f.peer, req)
				if e != nil || l == nil {
					t.Fatal(e)
				}
				tx, e := f.db.Begin()
				if e != nil {
					t.Fatal(e)
				}
				if e = recoveryIntent(context.Background(), tx, workerengine.Job{ProjectID: f.project, Environment: "development", ExecutionID: &execution}, *l, effect); e != nil {
					tx.Rollback()
					t.Fatal(e)
				}
				if e = tx.Commit(); e != nil {
					t.Fatal(e)
				}
				h := &recoveryTerminalHooks{}
				f.store.Metering = h
				f.store.Teardown = h
				f.store.Successes = h
				f.store.LogFinalization = h
				ack, e := f.store.Complete(context.Background(), f.peer, l.JobID, recoveryFinish(l, outcome))
				if e != nil || !ack.Accepted {
					t.Fatal(ack, e)
				}
				var state string
				if e = f.db.QueryRow(`SELECT state FROM functions_executions WHERE id=$1`, execution).Scan(&state); e != nil || state != outcome {
					t.Fatal("known effects poisoned clean outcome", state, e)
				}
			})
		}
	}
}

func TestRecoveryReviewEarlierAttemptUncertaintySurvivesMissingOperationHistory(t *testing.T) {
	f, execution := reviewNonBuild(t, "execution")
	req := request()
	req.Pool = "execution"
	l, e := f.store.Claim(context.Background(), f.peer, req)
	if e != nil || l == nil {
		t.Fatal(e)
	}
	// Explicit SYNTHETIC legacy recovery history. This does not assert that an
	// automatic retry after uncertainty was valid; vanished raw operation rows
	// must never make an existing earlier uncertainty flag safe to forget.
	if _, e = f.db.Exec(`INSERT INTO functions_attempts(project_id,environment,execution_id,number,worker_id,lease_generation,state,side_effect_state,completed_at) VALUES($1,'development',$2,0,$3,0,'failed','uncertain',clock_timestamp())`, f.project, execution, f.peer.ID); e != nil {
		t.Fatal(e)
	}
	ack, e := f.store.Complete(context.Background(), f.peer, l.JobID, recoveryFinish(l, "failed"))
	if e != nil || !ack.Accepted {
		t.Fatal("physical settlement", ack, e)
	}
	var preserved bool
	if e = f.db.QueryRow(`SELECT e.state='dead_letter' AND e.error_code='UNCERTAIN_EFFECTS' AND a.state='uncertain' AND a.side_effect_state='uncertain' AND NOT EXISTS(SELECT 1 FROM functions_service_operations WHERE execution_id=e.id) FROM functions_executions e JOIN functions_attempts a ON a.id=$2 WHERE e.id=$1`, execution, l.ExecutionAttemptID).Scan(&preserved); e != nil || !preserved {
		t.Fatal("NB01 earlier uncertainty vanished when raw service operation history was absent", preserved, e)
	}
}

func TestRecoveryReviewUnrelatedExecutionUncertaintyDoesNotPoisonCurrent(t *testing.T) {
	f, execution := reviewNonBuild(t, "execution")
	req := request()
	req.Pool = "execution"
	l, e := f.store.Claim(context.Background(), f.peer, req)
	if e != nil || l == nil {
		t.Fatal(e)
	}
	var other uuid.UUID
	if e = f.db.QueryRow(`INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at,terminal_at) SELECT project_id,environment,function_id,deployment_id,'owner','failed',clock_timestamp(),clock_timestamp() FROM functions_executions WHERE id=$1 RETURNING id`, execution).Scan(&other); e != nil {
		t.Fatal(e)
	}
	if _, e = f.db.Exec(`INSERT INTO functions_attempts(project_id,environment,execution_id,number,worker_id,lease_generation,state,side_effect_state,completed_at) VALUES($1,'development',$2,0,$3,0,'failed','uncertain',clock_timestamp())`, f.project, other, f.peer.ID); e != nil {
		t.Fatal(e)
	}
	ack, e := f.store.Complete(context.Background(), f.peer, l.JobID, recoveryFinish(l, "failed"))
	if e != nil || !ack.Accepted {
		t.Fatal(ack, e)
	}
	var clean bool
	if e = f.db.QueryRow(`SELECT e.state='failed' AND a.state='failed' AND a.side_effect_state='none' AND NOT EXISTS(SELECT 1 FROM functions_dead_letters WHERE execution_id=e.id) FROM functions_executions e JOIN functions_attempts a ON a.id=$2 WHERE e.id=$1`, execution, l.ExecutionAttemptID).Scan(&clean); e != nil || !clean {
		t.Fatal("cross-execution flag polluted current outcome", clean, e)
	}
}
