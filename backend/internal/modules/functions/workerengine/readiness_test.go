package workerengine_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/deployments"
	"superso.io/core/internal/modules/functions/management"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/modules/functions/workerengine"
)

type readinessValidator func(context.Context, *sql.Tx, deployments.Candidate) (deployments.Signed, error)

func (f readinessValidator) Validate(ctx context.Context, tx *sql.Tx, c deployments.Candidate) (deployments.Signed, error) {
	return f(ctx, tx, c)
}

// prepareSignedReadinessFixture supplies synthetic signing/charged-object metadata
// only. It calls actual native Prepare so006 immutable profile/job bindings exist.
// Shared with independent reviewer fixtures; no VM or artifact is produced.
func prepareSignedReadinessFixture(t *testing.T, f fixture, version, config uuid.UUID) uuid.UUID {
	t.Helper()
	pub, key, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	policy, e := deployments.AdmissionPolicySHA256(2, 4)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.db.Exec(`UPDATE functions_objects SET storage_charge_state='charged',storage_charged_bytes=size_bytes,storage_charge_origin='direct',storage_charge_ref=uuid_generate_v4(),storage_charged_at=clock_timestamp() WHERE id=(SELECT object_id FROM functions_versions WHERE id=$1)`, version); e != nil {
		t.Fatal(e)
	}
	store := deployments.Store{DB: f.db.DB, ProfileKeys: map[string]ed25519.PublicKey{"readiness-fixture": pub}, AdmissionPolicySHA256: policy}
	store.Validator = readinessValidator(func(ctx context.Context, tx *sql.Tx, c deployments.Candidate) (deployments.Signed, error) {
		var clock time.Time
		if e := tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&clock); e != nil {
			return deployments.Signed{}, e
		}
		p := deployments.Profile{Schema: deployments.ProfilePurpose, Candidate: c, AdmissionPolicySHA256: policy, MaxProjectPending: 2, MaxGlobalPending: 4, Protocol: "superso.functions/1", SyntheticOnly: true, Network: "none", EvidenceSHA256: strings.Repeat("7", 64), IssuedAt: clock, ExpiresAt: clock.Add(time.Minute)}
		b, _ := json.Marshal(p)
		return deployments.Signed{KeyID: "readiness-fixture", Payload: b, Signature: ed25519.Sign(key, append([]byte(deployments.ProfilePurpose+"\x00"), b...))}, nil
	})
	d, e := store.Prepare(context.Background(), deployments.Principal{ProjectID: f.project, DeveloperID: f.owner}, f.function, uuid.New(), deployments.Create{VersionID: version, ConfigurationID: config})
	if e != nil {
		t.Fatal(e)
	}
	// Store is a value in fixture; persist options for callers through shared map
	// installed by readinessSetup/reviewer before calling this helper.
	if f.store.ReadinessKeys == nil {
		t.Fatal("fixture ReadinessKeys map must be initialized before prepare")
	}
	f.store.ReadinessKeys["readiness-fixture"] = pub
	if f.store.ReadinessPolicyHash != policy {
		t.Fatal("fixture readiness policy must be initialized")
	}
	return d.ID
}

type readinessAssignment struct {
	wrongLimits bool
	input       bool
	manifest    bool
}

func (a readinessAssignment) Resolve(ctx context.Context, tx *sql.Tx, _ workerengine.Peer, j workerengine.Job) (workerengine.Assignment, error) {
	if j.ReadinessProfile == nil {
		return workerengine.Assignment{}, workerengine.ErrUnavailable
	}
	r := j.ReadinessProfile.Candidate.Resources
	var c management.Configuration
	c.ID = *j.ConfigurationID
	c.ProjectID = j.ProjectID
	c.FunctionID = j.FunctionID
	c.Environment = j.Environment
	if e := tx.QueryRowContext(ctx, `SELECT revision,created_at FROM functions_configurations WHERE id=$1`, c.ID).Scan(&c.Revision, &c.CreatedAt); e != nil {
		return workerengine.Assignment{}, e
	}
	c.ConfigurationCreate = management.ConfigurationCreate{EnvironmentVariables: map[string]string{}, Secrets: []management.SecretBinding{}, Grants: []management.Grant{}, Limits: management.ResourceLimits{MemoryMiB: r.MemoryMiB, CPUMillis: r.CPUMillis, DeadlineSeconds: r.DeadlineSeconds, TmpMiB: r.TmpMiB}}
	var vars, policy, retry []byte
	if e := tx.QueryRowContext(ctx, `SELECT environment_variables,invocation_policy,retry_policy FROM functions_configurations WHERE id=$1`, c.ID).Scan(&vars, &policy, &retry); e != nil {
		return workerengine.Assignment{}, e
	}
	if json.Unmarshal(vars, &c.EnvironmentVariables) != nil || json.Unmarshal(policy, &c.InvocationPolicy) != nil || json.Unmarshal(retry, &c.RetryPolicy) != nil {
		return workerengine.Assignment{}, workerengine.ErrUnavailable
	}

	if a.wrongLimits {
		c.Limits.MemoryMiB = 256
	}
	out := workerengine.Assignment{JobID: j.ID, Kind: j.Kind, Runtime: j.Runtime, Configuration: &c, Context: workerengine.AssignmentContext{ProjectID: j.ProjectID, Environment: j.Environment, FunctionID: j.FunctionID, DeploymentID: j.DeploymentID}, ManifestSHA256: j.ReadinessProfile.Candidate.ManifestSHA256}
	if a.input {
		out.Input = json.RawMessage(`{"not":"synthetic"}`)
	}
	if a.manifest {
		out.ManifestSHA256 = strings.Repeat("1", 64)
	}
	return out, nil
}

type readinessMeter struct{ memory, cpu, duration int64 }

func (m readinessMeter) Verify(context.Context, *sql.Tx, workerengine.Peer, workerengine.Job, workerengine.Lease, workerengine.Finish) (workerengine.Allocation, error) {
	return workerengine.Allocation{MemoryMiB: m.memory, CPUMillis: m.cpu, MaxDurationMS: m.duration}, nil
}

func readinessSetup(t *testing.T) (fixture, uuid.UUID) {
	return readinessSetupWithDeadline(t, 30)
}
func readinessSetupWithDeadline(t *testing.T, deadline int) (fixture, uuid.UUID) {
	t.Helper()
	f := setup(t)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, e := f.db.Exec(q, args...); e != nil {
			t.Fatal(e)
		}
	}
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var v uuid.UUID
		if e := f.db.QueryRow(q, args...).Scan(&v); e != nil {
			t.Fatal(e)
		}
		return v
	}
	exec(`UPDATE functions_jobs SET state='terminal' WHERE build_id=$1`, f.build)
	exec(`UPDATE functions_builds SET state='succeeded' WHERE id=$1`, f.build)
	exec(`UPDATE functions_reservations SET settled_at=clock_timestamp() WHERE build_id=$1`, f.build)
	object := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','artifact','readiness-artifact',repeat('a',64),2,'verified') RETURNING id`, f.project)
	version := testutil.SignedVersion(t, f.db.DB, f.project, f.function, f.build, f.runtime, object, 1)
	config := id(`INSERT INTO functions_configurations(project_id,environment,function_id,revision,environment_variables,limits,invocation_policy,content_hash) VALUES($1,'development',$2,1,'{}',jsonb_build_object('memory_mib',384,'cpu_millis',700,'deadline_seconds',$3::int,'tmp_mib',9),'{}',repeat('3',64)) RETURNING id`, f.project, f.function, deadline)
	f.store.ReadinessKeys = map[string]ed25519.PublicKey{}
	f.store.ReadinessPolicyHash, _ = deployments.AdmissionPolicySHA256(2, 4)
	deployment := prepareSignedReadinessFixture(t, f, version, config)
	exec(`UPDATE functions_workers SET pool='readiness' WHERE id=$1`, f.peer.ID)
	f.peer.Pool = "readiness"
	f.store.PoolSlots = map[string]int{"readiness": 2}
	f.store.Assignments = readinessAssignment{}
	f.store.Metering = readinessMeter{384, 700, 30000}
	f.store.Teardown = fixtureTeardown{}
	return f, deployment
}
func readinessRequest() workerengine.ClaimRequest { r := request(); r.Pool = "readiness"; return r }
func TestReadinessNativeProfileAllocationAndAssignment(t *testing.T) {
	f, _ := readinessSetup(t)
	l, e := f.store.Claim(context.Background(), f.peer, readinessRequest())
	if e != nil || l == nil {
		t.Fatal(l, e)
	}
	out, e := f.store.Assignment(context.Background(), f.peer, l.JobID, proof(l))
	if e != nil || out.PhysicalResources == nil || out.PhysicalResources.MemoryMiB != 384 || out.PhysicalResources.CPUMillis != 700 || out.PhysicalResources.TmpMiB != 9 || out.Configuration.Limits.MemoryMiB != 384 || out.Context.ExecutionID != nil {
		t.Fatalf("unbound readiness assignment %+v %v", out, e)
	}
	wire, _ := json.Marshal(out)
	var fields map[string]json.RawMessage
	if json.Unmarshal(wire, &fields) != nil || len(fields) != 6 || fields["context"] == nil || fields["job_id"] == nil || fields["kind"] == nil || fields["runtime"] == nil || fields["configuration"] == nil || fields["manifest_sha256"] == nil {
		t.Fatal("canonical W10 assignment keys changed", string(wire))
	}
	if strings.Contains(string(wire), "PhysicalResources") || strings.Contains(string(wire), "physical_resources") {
		t.Fatal("invented W10 wire extension")
	}
}
func TestReadinessNativeAdmissionDenyCurrentChanges(t *testing.T) {
	for _, mode := range []string{"missing-keys", "policy", "generation", "epoch", "configuration", "uncharged", "artifact", "runtime"} {
		t.Run(mode, func(t *testing.T) {
			f, _ := readinessSetup(t)
			var e error
			switch mode {
			case "missing-keys":
				f.store.ReadinessKeys = nil
			case "policy":
				f.store.ReadinessPolicyHash = strings.Repeat("0", 64)
			case "generation":
				_, e = f.db.Exec(`UPDATE functions_functions SET generation=generation+1 WHERE id=$1`, f.function)
			case "epoch":
				_, e = f.db.Exec(`UPDATE functions_functions SET policy_epoch=policy_epoch+1 WHERE id=$1`, f.function)
			case "configuration":
				_, e = f.db.Exec(`UPDATE functions_configurations SET environment_variables='{"CHANGED":"true"}' WHERE function_id=$1`, f.function)
			case "uncharged":
				_, e = f.db.Exec(`UPDATE functions_objects SET storage_charge_state='unknown',storage_charged_bytes=NULL,storage_charge_origin=NULL,storage_charge_ref=NULL,storage_charged_at=NULL WHERE kind='artifact'`)
			case "artifact":
				_, e = f.db.Exec(`UPDATE functions_objects SET sha256=repeat('9',64) WHERE kind='artifact'`)
			case "runtime":
				_, e = f.db.Exec(`UPDATE functions_runtimes SET adapter_digest=repeat('9',64) WHERE id=$1`, f.runtime)
			}
			if e != nil {
				t.Fatal(e)
			}
			l, e := f.store.Claim(context.Background(), f.peer, readinessRequest())
			if e != nil && !errors.Is(e, workerengine.ErrUnavailable) {
				t.Fatal(e)
			}
			if l != nil {
				t.Fatal("changed profile admitted")
			}
			var n int
			f.db.QueryRow(`SELECT count(*) FROM functions_job_leases WHERE kind='readiness'`).Scan(&n)
			if n != 0 {
				t.Fatal("denied physical claim persisted")
			}
		})
	}
}
func TestReadinessNativeAssignmentRejectsUnpinnedFields(t *testing.T) {
	for _, mode := range []string{"limits", "input", "manifest"} {
		t.Run(mode, func(t *testing.T) {
			f, _ := readinessSetup(t)
			l, e := f.store.Claim(context.Background(), f.peer, readinessRequest())
			if e != nil || l == nil {
				t.Fatal(e)
			}
			f.store.Assignments = readinessAssignment{wrongLimits: mode == "limits", input: mode == "input", manifest: mode == "manifest"}
			if _, e = f.store.Assignment(context.Background(), f.peer, l.JobID, proof(l)); !errors.Is(e, workerengine.ErrUnavailable) {
				t.Fatal("unbound assignment accepted", e)
			}
		})
	}
}
func TestReadinessCanceledSettlementRetainsOriginalAllocation(t *testing.T) {
	f, d := readinessSetup(t)
	l, e := f.store.Claim(context.Background(), f.peer, readinessRequest())
	if e != nil || l == nil {
		t.Fatal(e)
	}
	if _, e = f.db.Exec(`UPDATE functions_deployments SET cancel_requested_at=clock_timestamp() WHERE id=$1`, d); e != nil {
		t.Fatal(e)
	}
	if _, e = f.db.Exec(`UPDATE functions_functions SET policy_epoch=policy_epoch+1,generation=generation+1 WHERE id=$1`, f.function); e != nil {
		t.Fatal(e)
	}
	if _, e = f.db.Exec(`UPDATE functions_runtimes SET status='revoked' WHERE id=$1`, f.runtime); e != nil {
		t.Fatal(e)
	}
	f.store.ReadinessPolicyHash = strings.Repeat("0", 64)
	f.store.Qualifications = nil
	finish := failed(l)
	finish.Kind = "readiness"
	finish.Outcome = "canceled"
	finish.ErrorCode = "CANCELED"
	ack, e := f.store.Complete(context.Background(), f.peer, l.JobID, finish)
	if e != nil || !ack.Accepted {
		t.Fatal(ack, e)
	}
	var memory int64
	if e = f.db.QueryRow(`SELECT quantity FROM functions_usage_records WHERE lease_id=$1 AND meter='memory_mib_ms'`, l.LeaseID).Scan(&memory); e != nil || memory != 384*finish.DurationMS {
		t.Fatal("original allocation lost", memory, e)
	}
}

func TestReadinessLegacyProfileNeverQualifiedByHostHook(t *testing.T) {
	f, d := readinessSetup(t)
	if _, e := f.db.Exec(`UPDATE functions_jobs SET state='terminal' WHERE deployment_id=$1`, d); e != nil {
		t.Fatal(e)
	}
	var legacy uuid.UUID
	if e := f.db.QueryRow(`INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state,expected_generation) SELECT project_id,environment,function_id,version_id,configuration_id,'preparing',expected_generation FROM functions_deployments WHERE id=$1 RETURNING id`, d).Scan(&legacy); e != nil {
		t.Fatal(e)
	}
	if _, e := f.db.Exec(`INSERT INTO functions_jobs(project_id,environment,kind,function_id,deployment_id,state,available_at,deadline_at) VALUES($1,'development','readiness',$2,$3,'queued',clock_timestamp(),clock_timestamp()+interval '30 seconds')`, f.project, f.function, legacy); e != nil {
		t.Fatal(e)
	}
	l, e := f.store.Claim(context.Background(), f.peer, readinessRequest())
	if e != nil || l != nil {
		t.Fatalf("legacy profile granted physical authority %v %v", l, e)
	}
}
func TestReadinessCanceledCannotChooseSmallerAllocation(t *testing.T) {
	f, d := readinessSetup(t)
	l, e := f.store.Claim(context.Background(), f.peer, readinessRequest())
	if e != nil || l == nil {
		t.Fatal(e)
	}
	if _, e = f.db.Exec(`UPDATE functions_deployments SET cancel_requested_at=clock_timestamp() WHERE id=$1`, d); e != nil {
		t.Fatal(e)
	}
	f.store.Metering = readinessMeter{256, 500, 30000}
	f.store.Qualifications = nil
	finish := failed(l)
	finish.Kind = "readiness"
	finish.Outcome = "canceled"
	finish.ErrorCode = "CANCELED"
	if _, e = f.store.Complete(context.Background(), f.peer, l.JobID, finish); !errors.Is(e, workerengine.ErrUnavailable) {
		t.Fatal("undermetered cleanup accepted", e)
	}
	var n int
	f.db.QueryRow(`SELECT count(*) FROM functions_usage_records WHERE lease_id=$1`, l.LeaseID).Scan(&n)
	if n != 0 {
		t.Fatal("unverified allocation usage committed")
	}
}
