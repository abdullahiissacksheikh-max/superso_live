package custody

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	core "superso.io/core/internal/migrations"
	keys "superso.io/core/internal/modules/apikey/migrations"
	auth "superso.io/core/internal/modules/auth/migrations"
	ext "superso.io/core/internal/modules/extauth/migrations"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/artifactclosure"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/deployments"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/management"
	"superso.io/core/internal/modules/functions/nativeauth"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"superso.io/core/internal/modules/functions/security"
	"superso.io/core/internal/modules/functions/workerengine"
)

type assignmentAdmissionQualification struct{}

func (assignmentAdmissionQualification) Authorize(ctx context.Context, tx *sql.Tx, p execution.Principal, op string) error {
	return (nativeauth.Authority{}).Authorize(ctx, tx, p, op)
}
func (assignmentAdmissionQualification) Qualify(context.Context, *sql.Tx, execution.Principal, execution.DeploymentAuthority) error {
	return nil
} // SIMULATED host/artifact/resource policy, not runtime proof.

type assignmentExecutionFixture struct {
	artifactFixture
	engine                     *workerengine.Store
	peer                       workerengine.Peer
	lease                      *workerengine.Lease
	resolver                   *Assignments
	policy                     *assignmentKeyPolicyFixture
	expectDeferred             bool
	actor                      execution.Principal
	execution, config, version uuid.UUID
	input                      json.RawMessage
}

func (f assignmentExecutionFixture) get() (workerengine.Assignment, error) {
	return f.engine.Assignment(context.Background(), f.peer, f.lease.JobID, artifactLeaseProof(f.lease))
}

// The existing native encrypted artifact registration/terminal pipeline creates
// actual010 retained signed identity. Its scanner/host/meter/stop observations
// are explicitly SIMULATED fixture providers; no tool/source/guest runs.
func assignmentKnownVersion(t *testing.T) (artifactFixture, uuid.UUID, string) {
	t.Helper()
	f := setupArtifact(t)
	raw, m, scope := artifactOutputFixture(t, f)
	configureArtifactProviders(t, f, scope)
	ctx := context.Background()
	ack, err := f.closure.Upload(ctx, f.peer, f.lease.JobID, artifactLeaseProof(f.lease), io.NopCloser(bytes.NewReader(raw)))
	if err != nil || !ack.Accepted {
		t.Fatal("actual encrypted artifact upload", err)
	}
	manifest, _ := artifact.CanonicalManifest(m)
	registered, err := f.closure.Register(ctx, f.peer, f.lease.JobID, artifactclosure.Register{Proof: artifactLeaseProof(f.lease), SHA256: digest(raw), SizeBytes: int64(len(raw)), ManifestSHA256: digest(manifest), SBOMSHA256: m.SBOMSHA256})
	if err != nil {
		t.Fatal(err)
	}
	finish := workerengine.Finish{Proof: artifactLeaseProof(f.lease), Kind: "build", Outcome: "succeeded", DurationMS: 1, CPUMS: 1, PeakMemoryBytes: 1, LogsIncomplete: true, ArtifactID: &registered.ID}
	if completed, err := f.closure.Engine.Complete(ctx, f.peer, f.lease.JobID, finish); err != nil || !completed.Accepted {
		t.Fatal("native signed version", err)
	}
	var version uuid.UUID
	if f.s.DB.QueryRow(`SELECT id FROM functions_versions WHERE build_id=$1 AND signed_manifest IS NOT NULL`, f.build).Scan(&version) != nil {
		t.Fatal("retained signed identity missing")
	}
	return f, version, digest(manifest)
}
func assignmentBaseConfiguration() management.ConfigurationCreate {
	return management.ConfigurationCreate{EnvironmentVariables: map[string]string{"ASSIGNMENT_FIXTURE": "yes"}, Secrets: []management.SecretBinding{}, Grants: []management.Grant{}, Limits: management.ResourceLimits{MemoryMiB: 256, CPUMillis: 500, DeadlineSeconds: 30, TmpMiB: 64}, InvocationPolicy: management.InvocationPolicy{Mode: "authenticated", AllowedKeyIDs: []uuid.UUID{}, MaxPerMinute: 60}, RetryPolicy: management.RetryPolicy{Mode: "none", MaxAttempts: 1, SideEffects: "none"}}
}
func assignmentConfig(t *testing.T, f artifactFixture) uuid.UUID {
	t.Helper()
	c := assignmentBaseConfiguration()
	body, _ := json.Marshal(c)
	vars, _ := json.Marshal(c.EnvironmentVariables)
	limits, _ := json.Marshal(c.Limits)
	policy, _ := json.Marshal(c.InvocationPolicy)
	retry, _ := json.Marshal(c.RetryPolicy)
	var config uuid.UUID
	if err := f.s.DB.QueryRow(`INSERT INTO functions_configurations(project_id,environment,function_id,revision,environment_variables,limits,invocation_policy,retry_policy,content_hash) VALUES($1,'development',$2,2,$3,$4,$5,$6,$7) RETURNING id`, f.scope.Principal.ProjectID, f.scope.FunctionID, vars, limits, policy, retry, digest(body)).Scan(&config); err != nil {
		t.Fatal(err)
	}
	return config
}
func assignmentApplicationActor(t *testing.T, f artifactFixture) execution.Principal {
	t.Helper()
	all := append([]core.Migration{}, keys.All...)
	all = append(all, auth.All[:4]...)
	all = append(all, ext.All...)
	all = append(all, auth.All[4:]...)
	if err := core.NewRunner(&database.DB{DB: f.s.DB}).Run(context.Background(), all); err != nil {
		t.Fatal(err)
	}
	var key, user uuid.UUID
	if err := f.s.DB.QueryRow(`INSERT INTO api_keys(project_id,name,created_by,key_prefix,key_hash,permissions) VALUES($1,'Assignment app fixture',$2,'assignment',repeat('d',64),'["write","functions:invoke"]') RETURNING id`, f.scope.Principal.ProjectID, f.scope.Principal.OwnerID).Scan(&key); err != nil {
		t.Fatal(err)
	}
	if err := f.s.DB.QueryRow(`INSERT INTO auth_users(project_id,public_id,provider) VALUES($1,'usr_assignment_fixture','email') RETURNING id`, f.scope.Principal.ProjectID).Scan(&user); err != nil {
		t.Fatal(err)
	}
	return execution.Principal{ProjectID: f.scope.Principal.ProjectID, Environment: "development", KeyID: key, SubjectID: user.String()}
}
func setupAssignmentExecution(t *testing.T, application bool) (assignmentExecutionFixture, string) {
	return setupAssignmentExecutionBeforeClaim(t, application, nil)
}
func setupAssignmentExecutionBeforeClaim(t *testing.T, application bool, beforeClaim func(*assignmentExecutionFixture)) (assignmentExecutionFixture, string) {
	return setupAssignmentExecutionConfigured(t, application, nil, beforeClaim)
}
func setupAssignmentExecutionConfigured(t *testing.T, application bool, configure func(artifactFixture, uuid.UUID), beforeClaim func(*assignmentExecutionFixture)) (assignmentExecutionFixture, string) {
	return setupAssignmentExecutionValue(t, application, configure, beforeClaim, nil)
}
func setupAssignmentExecutionValue(t *testing.T, application bool, configure func(artifactFixture, uuid.UUID), beforeClaim func(*assignmentExecutionFixture), requested json.RawMessage) (assignmentExecutionFixture, string) {
	t.Helper()
	f, version, manifestSHA := assignmentKnownVersion(t)
	config := assignmentConfig(t, f)
	if configure != nil {
		configure(f, config)
	}
	var deployment uuid.UUID
	if err := f.s.DB.QueryRow(`INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state,activation_generation) VALUES($1,'development',$2,$3,$4,'active',2) RETURNING id`, f.scope.Principal.ProjectID, f.scope.FunctionID, version, config).Scan(&deployment); err != nil {
		t.Fatal(err)
	}
	// Controlled metadata fixture only: no activation API/probe/VM is called.
	if _, err := f.s.DB.Exec(`UPDATE functions_functions SET active_deployment_id=$2,generation=2 WHERE id=$1`, f.scope.FunctionID, deployment); err != nil {
		t.Fatal(err)
	}
	actor := f.scope.Principal
	if application {
		actor = assignmentApplicationActor(t, f)
	}
	input := append(json.RawMessage(nil), requested...)
	if len(input) == 0 {
		input = json.RawMessage(`{"native":"assignment-private-input","number":9007199254740993}`)
	}
	store := execution.Store{DB: f.s.DB, Authority: assignmentAdmissionQualification{}, InputPublisher: f.s}
	accepted, err := store.AdmitWithInput(context.Background(), actor, execution.InputAdmission{FunctionID: f.scope.FunctionID, IdempotencyKey: uuid.New(), Mode: "async", Input: input})
	if err != nil {
		t.Fatal("native actor/input admission", err)
	}
	policy := &assignmentKeyPolicyFixture{}
	resolver, err := NewAssignments(f.s.DB, f.s.Objects, f.closure.Buildplane.ArtifactKeys, policy)
	if err != nil {
		t.Fatal(err)
	}
	engine := f.closure.Engine
	engine.Assignments = resolver
	engine.PoolSlots = map[string]int{"build": 2, "execution": 2}
	var worker uuid.UUID
	if err := f.s.DB.QueryRow(`INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES('execution',repeat('9',64),'{}') RETURNING id`).Scan(&worker); err != nil {
		t.Fatal(err)
	}
	peer := workerengine.Peer{ID: worker, Pool: "execution", CertificateFingerprint: strings.Repeat("9", 64)}
	prepared := assignmentExecutionFixture{artifactFixture: f, engine: engine, peer: peer, resolver: resolver, policy: policy, actor: actor, execution: accepted.Execution.ID, config: config, version: version, input: input}
	if beforeClaim != nil {
		beforeClaim(&prepared)
	}
	lease, err := engine.Claim(context.Background(), peer, workerengine.ClaimRequest{Pool: "execution", ClaimRequestID: uuid.New(), RuntimeIDs: []string{"custody-fixture"}})
	if prepared.expectDeferred {
		var n int
		if err != nil || lease != nil || f.s.DB.QueryRow("SELECT count(*) FROM functions_audit WHERE action='job.claim_deferred'").Scan(&n) != nil || n != 1 {
			t.Fatal("missing authority must defer claim", err)
		}
		return prepared, manifestSHA
	}
	if err != nil || lease == nil {
		t.Fatal("original native execution claim", err)
	}
	prepared.lease = lease
	return prepared, manifestSHA
}
func TestNativeAssignmentExecutionActualCipherRetainedProofAndActor(t *testing.T) {
	for _, application := range []bool{false, true} {
		name := "owner"
		if application {
			name = "invoke-only-app"
		}
		t.Run(name, func(t *testing.T) {
			f, sha := setupAssignmentExecution(t, application)
			out, err := f.get()
			if err != nil {
				t.Fatal("native assignment", err)
			}
			if out.ManifestSHA256 != sha || !bytes.Equal(out.Input, f.input) || out.Configuration == nil || out.Configuration.ID != f.config || out.Configuration.EnvironmentVariables["ASSIGNMENT_FIXTURE"] != "yes" || out.Context.ExecutionID == nil || *out.Context.ExecutionID != f.execution || out.Context.ExecutionAttemptID == nil || *out.Context.ExecutionAttemptID != *f.lease.ExecutionAttemptID {
				t.Fatal("wrong original assignment projection")
			}
			if application {
				if out.Context.SubjectID == nil || *out.Context.SubjectID != f.actor.SubjectID {
					t.Fatal("original subject lost")
				}
			} else if out.Context.SubjectID != nil {
				t.Fatal("owner fabricated end-user")
			}
			if f.policy.calls < 3 {
				t.Fatal("purpose policy not checked around IO", f.policy.calls)
			}
		})
	}
}

func TestNativeAssignmentKeyPurposePolicyMutationAndRetainedMapIsolation(t *testing.T) {
	for name, mutation := range map[string]string{
		"quota":         `UPDATE functions_quotas SET storage_bytes=storage_bytes+1 WHERE project_id=$1 AND $2::uuid IS NOT NULL`,
		"configuration": `UPDATE functions_configurations SET environment_variables='{"CHANGED":"yes"}' WHERE project_id=$1 AND id=$2`,
	} {
		t.Run(name, func(t *testing.T) {
			f, _ := setupAssignmentExecution(t, false)
			f.policy.mutation = mutation
			var before int64
			f.s.DB.QueryRow(`SELECT storage_bytes FROM functions_quotas WHERE project_id=$1`, f.scope.Principal.ProjectID).Scan(&before)
			out, err := f.get()
			if err == nil || out.JobID != uuid.Nil || len(out.Input) != 0 || f.policy.mutations < 1 {
				t.Fatal("key-policy mutation accepted/not exercised", err, f.policy.mutations)
			}
			var after int64
			if f.s.DB.QueryRow(`SELECT storage_bytes FROM functions_quotas WHERE project_id=$1`, f.scope.Principal.ProjectID).Scan(&after) != nil || after != before {
				t.Fatal("key-policy mutation committed")
			}
		})
	}
	t.Run("detached-Go-identity", func(t *testing.T) {
		f, _ := setupAssignmentExecution(t, false)
		f.policy.goMutation = true
		if out, err := f.get(); err == nil || out.JobID != uuid.Nil {
			t.Fatal("mutating key policy identity accepted", err)
		}
	})
	t.Run("caller-map-changes", func(t *testing.T) {
		f, _ := setupAssignmentExecution(t, false)
		for id, key := range f.closure.Buildplane.ArtifactKeys {
			key[0] ^= 255
			delete(f.closure.Buildplane.ArtifactKeys, id)
		}
		if _, err := f.get(); err != nil {
			t.Fatal("resolver public key map aliased constructor input", err)
		}
	})
	t.Run("incorrect-retained-public-key", func(t *testing.T) {
		f, _ := setupAssignmentExecution(t, false)
		pub, _, _ := ed25519.GenerateKey(rand.Reader)
		wrong, err := NewAssignments(f.s.DB, f.s.Objects, map[string]ed25519.PublicKey{"fixture-artifact-seal": pub}, f.policy)
		if err != nil {
			t.Fatal(err)
		}
		f.engine.Assignments = wrong
		if out, err := f.get(); err == nil || out.JobID != uuid.Nil {
			t.Fatal("invalid artifact signature accepted", err)
		}
	})
	t.Run("revoked-purpose", func(t *testing.T) {
		f, _ := setupAssignmentExecution(t, false)
		f.policy.deny = true
		if out, err := f.get(); err == nil || out.JobID != uuid.Nil {
			t.Fatal("revoked key purpose accepted", err)
		}
	})
}
func TestNativeAssignmentCipherCallbackMustNotMutateCurrentScope(t *testing.T) {
	for name, mutation := range map[string]string{
		"quota":         `UPDATE functions_quotas SET storage_bytes=storage_bytes+1 WHERE project_id=$1`,
		"configuration": `UPDATE functions_configurations SET environment_variables='{"CHANGED":"yes"}' WHERE project_id=$1`,
		"input-charge":  `UPDATE functions_objects SET storage_key=storage_key||'-changed' WHERE project_id=$1 AND kind='input'`,
		"owner-status":  `UPDATE admins SET status='inactive' WHERE id=(SELECT developer_id FROM projects WHERE id=$1)`,
	} {
		t.Run(name, func(t *testing.T) {
			f, _ := setupAssignmentExecution(t, false)
			original := f.s.Objects.Gateway
			mutations := 0
			g := &triggerGatewayHook{Gateway: original, op: "open"}
			g.hook = func(ctx context.Context, spec buildplane.ObjectSpec) error {
				a, ok := CurrentAccess(ctx)
				if !ok {
					return ErrUnavailable
				}
				r, err := a.Transaction.ExecContext(ctx, mutation, spec.ProjectID)
				if err == nil {
					if n, e := r.RowsAffected(); e == nil && n > 0 {
						mutations++
					}
				}
				return err
			}
			f.s.Objects.Gateway = g
			var before int64
			f.s.DB.QueryRow(`SELECT storage_bytes FROM functions_quotas WHERE project_id=$1`, f.scope.Principal.ProjectID).Scan(&before)
			out, err := f.get()
			if err == nil || out.JobID != uuid.Nil || len(out.Input) != 0 || mutations < 1 {
				t.Fatal("cipher mutation accepted/not exercised", err, mutations)
			}
			var after int64
			if f.s.DB.QueryRow(`SELECT storage_bytes FROM functions_quotas WHERE project_id=$1`, f.scope.Principal.ProjectID).Scan(&after) != nil || after != before {
				t.Fatal("cipher mutation committed")
			}
		})
	}
	t.Run("key-revoked-during-input", func(t *testing.T) {
		f, _ := setupAssignmentExecution(t, false)
		g := &triggerGatewayHook{Gateway: f.s.Objects.Gateway, op: "open"}
		g.hook = func(context.Context, buildplane.ObjectSpec) error { f.policy.deny = true; return nil }
		f.s.Objects.Gateway = g
		if out, err := f.get(); err == nil || out.JobID != uuid.Nil || len(out.Input) != 0 {
			t.Fatal("late key revocation released input", err)
		}
	})
}

type assignmentLateQualification struct{ calls int }

func (q *assignmentLateQualification) Peer(context.Context, *sql.Tx, workerengine.Peer, []string) error {
	return nil
}
func (q *assignmentLateQualification) Job(ctx context.Context, tx *sql.Tx, p workerengine.Peer, j workerengine.Job) error {
	q.calls++
	if q.calls == 2 {
		_, err := tx.ExecContext(ctx, `UPDATE functions_quotas SET storage_bytes=storage_bytes+1 WHERE project_id=$1`, j.ProjectID)
		return err
	}
	return nil
}
func TestNativeAssignmentFinalOriginalQualificationCannotCommitMutation(t *testing.T) {
	f, _ := setupAssignmentExecution(t, false)
	q := &assignmentLateQualification{}
	f.engine.Qualifications = q
	var before int64
	f.s.DB.QueryRow(`SELECT storage_bytes FROM functions_quotas WHERE project_id=$1`, f.scope.Principal.ProjectID).Scan(&before)
	out, err := f.get()
	if err == nil || out.JobID != uuid.Nil || len(out.Input) != 0 || q.calls != 2 {
		t.Fatal("late original qualification bypassed fence", err, q.calls)
	}
	var after int64
	if f.s.DB.QueryRow(`SELECT storage_bytes FROM functions_quotas WHERE project_id=$1`, f.scope.Principal.ProjectID).Scan(&after) != nil || after != before {
		t.Fatal("late native mutation committed")
	}
}
func TestNativeAssignmentCurrentActorAndUnknownOriginalActorDenied(t *testing.T) {
	t.Run("current-app-subject", func(t *testing.T) {
		f, _ := setupAssignmentExecution(t, true)
		if _, err := f.s.DB.Exec(`UPDATE auth_users SET disabled=true WHERE id=$1`, f.actor.SubjectID); err != nil {
			t.Fatal(err)
		}
		if out, err := f.get(); err == nil || out.JobID != uuid.Nil || len(out.Input) != 0 || f.policy.calls != 0 {
			t.Fatal("disabled subject released assigned data", err, f.policy.calls)
		}
	})
	t.Run("invoke-only-key-revoked", func(t *testing.T) {
		f, _ := setupAssignmentExecution(t, true)
		if _, err := f.s.DB.Exec(`UPDATE api_keys SET permissions='["read","functions:read-execution"]' WHERE id=$1`, f.actor.KeyID); err != nil {
			t.Fatal(err)
		}
		if out, err := f.get(); err == nil || out.JobID != uuid.Nil {
			t.Fatal("read-only key substituted for invocation", err)
		}
	})
	for _, actor := range []string{"trigger", "unknown_assignment_actor"} {
		t.Run(actor, func(t *testing.T) {
			f, _ := setupAssignmentExecutionBeforeClaim(t, false, func(f *assignmentExecutionFixture) {
				f.expectDeferred = actor == "trigger"
				if _, err := f.s.DB.Exec(`UPDATE functions_executions SET actor_type=$2 WHERE id=$1`, f.execution, actor); err != nil {
					t.Fatal(err)
				}
			})
			if actor == "trigger" {
				if f.lease != nil || f.policy.calls != 0 {
					t.Fatal("unqualified trigger reached assignment")
				}
				return
			}
			if out, err := f.get(); err == nil || out.JobID != uuid.Nil || len(out.Input) != 0 || f.policy.calls != 0 {
				t.Fatal("authentic unknown original actor accepted", err, f.policy.calls)
			}
		})
	}
}
func TestNativeAssignmentUnknownRetainedVersionCannotReconstructProof(t *testing.T) {
	f, _ := setupAssignmentExecutionBeforeClaim(t, false, func(f *assignmentExecutionFixture) {
		var build, version, deployment uuid.UUID
		if err := f.s.DB.QueryRow(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) SELECT project_id,environment,function_id,source_id,runtime_id,'succeeded',clock_timestamp()+interval '1 hour' FROM functions_builds WHERE id=$1 RETURNING id`, f.build).Scan(&build); err != nil {
			t.Fatal(err)
		}
		if err := f.s.DB.QueryRow(`INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest) SELECT project_id,environment,function_id,$2,runtime_id,object_id,3,manifest FROM functions_versions WHERE id=$1 RETURNING id`, f.version, build).Scan(&version); err != nil {
			t.Fatal(err)
		}
		if err := f.s.DB.QueryRow(`INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state,activation_generation) SELECT project_id,environment,function_id,$2,configuration_id,'active',3 FROM functions_deployments WHERE id=(SELECT deployment_id FROM functions_executions WHERE id=$1) RETURNING id`, f.execution, version).Scan(&deployment); err != nil {
			t.Fatal(err)
		}
		if _, err := f.s.DB.Exec(`UPDATE functions_executions SET deployment_id=$2 WHERE id=$1`, f.execution, deployment); err != nil {
			t.Fatal(err)
		}
	})
	if out, err := f.get(); err == nil || out.JobID != uuid.Nil || len(out.Input) != 0 || f.policy.calls != 0 {
		t.Fatal("legacy JSONB reconstructed as retained proof", err, f.policy.calls)
	}
}

type assignmentReadinessValidator func(context.Context, *sql.Tx, deployments.Candidate) (deployments.Signed, error)

func (v assignmentReadinessValidator) Validate(ctx context.Context, tx *sql.Tx, c deployments.Candidate) (deployments.Signed, error) {
	return v(ctx, tx, c)
}
func assignmentUpdateConfiguration(t *testing.T, f artifactFixture, id uuid.UUID, c management.ConfigurationCreate) {
	t.Helper()
	body, _ := json.Marshal(c)
	env, _ := json.Marshal(c.EnvironmentVariables)
	limits, _ := json.Marshal(c.Limits)
	policy, _ := json.Marshal(c.InvocationPolicy)
	retry, _ := json.Marshal(c.RetryPolicy)
	if _, err := f.s.DB.Exec(`UPDATE functions_configurations SET environment_variables=$2,limits=$3,invocation_policy=$4,retry_policy=$5,content_hash=$6 WHERE id=$1`, id, env, limits, policy, retry, digest(body)); err != nil {
		t.Fatal(err)
	}
}
func assignmentSecretAndGrant(t *testing.T, f artifactFixture, config uuid.UUID) uuid.UUID {
	t.Helper()
	project := f.scope.Principal.ProjectID
	sid, vid := uuid.New(), uuid.New()
	vault, err := management.NewDedicatedKeys("assignment-secret-test", bytes.Repeat([]byte{81}, 32), bytes.Repeat([]byte{82}, 32))
	if err != nil {
		t.Fatal(err)
	}
	cipher, wrapped, nonce, err := vault.Seal(context.Background(), security.SecretBinding{ProjectID: project, Environment: "development", SecretID: sid, Version: 1, KeyID: vault.KeyID()}, []byte("SYNTHETIC ASSIGNMENT SECRET VALUE"))
	if err != nil {
		t.Fatal(err)
	}
	defer clear(cipher)
	defer clear(wrapped)
	defer clear(nonce)
	for _, step := range []struct {
		q    string
		args []any
	}{
		{`INSERT INTO functions_secrets(id,project_id,environment,name) VALUES($1,$2,'development','ASSIGNMENT_SECRET')`, []any{sid, project}},
		{`INSERT INTO functions_secret_versions(id,project_id,environment,secret_id,number,ciphertext,wrapped_key,key_id,nonce) VALUES($1,$2,'development',$3,1,$4,$5,$6,$7)`, []any{vid, project, sid, cipher, wrapped, vault.KeyID(), nonce}},
		{`UPDATE functions_secrets SET active_version_id=$2 WHERE id=$1`, []any{sid, vid}},
		{`INSERT INTO functions_secret_refs(project_id,environment,configuration_id,secret_id,version_id,name) VALUES($1,'development',$2,$3,$4,'ASSIGNMENT_SECRET')`, []any{project, config, sid, vid}},
		{`INSERT INTO functions_grants(project_id,environment,configuration_id,service,actions,resources,mode,limits) VALUES($1,'development',$2,'database','["database.document.get"]','["database/collections/items/documents/id"]','service','{"max_calls":1,"max_bytes":1024}')`, []any{project, config}},
	} {
		if _, err = f.s.DB.Exec(step.q, step.args...); err != nil {
			t.Fatal(err)
		}
	}
	c := assignmentBaseConfiguration()
	c.Secrets = []management.SecretBinding{{Name: "ASSIGNMENT_SECRET", SecretID: sid, VersionID: vid}}
	c.Grants = []management.Grant{{Service: "database", Actions: []string{"database.document.get"}, Resources: []string{"database/collections/items/documents/id"}, Mode: "service", MaxCalls: 1, Limits: management.GrantLimits{MaxBytes: 1024}}}
	assignmentUpdateConfiguration(t, f, config, c)
	return vid
}
func TestNativeAssignmentReadinessVerifiesRetainedProofAndStripsAuthority(t *testing.T) {
	f, version, manifestSHA := assignmentKnownVersion(t)
	config := assignmentConfig(t, f)
	vid := assignmentSecretAndGrant(t, f, config)
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	admission, _ := deployments.AdmissionPolicySHA256(2, 4)
	dstore := deployments.Store{DB: f.s.DB, ProfileKeys: map[string]ed25519.PublicKey{"assignment-readiness": public}, AdmissionPolicySHA256: admission}
	dstore.Validator = assignmentReadinessValidator(func(ctx context.Context, tx *sql.Tx, c deployments.Candidate) (deployments.Signed, error) {
		var now time.Time
		if tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&now) != nil {
			return deployments.Signed{}, ErrUnavailable
		}
		profile := deployments.Profile{Schema: deployments.ProfilePurpose, Candidate: c, AdmissionPolicySHA256: admission, MaxProjectPending: 2, MaxGlobalPending: 4, Protocol: fnruntime.Protocol, SyntheticOnly: true, Network: "none", EvidenceSHA256: digest([]byte("SIMULATED readiness qualification")), IssuedAt: now, ExpiresAt: now.Add(time.Minute)}
		body, _ := json.Marshal(profile)
		return deployments.Signed{KeyID: "assignment-readiness", Payload: body, Signature: ed25519.Sign(private, append([]byte(deployments.ProfilePurpose+"\x00"), body...))}, nil
	})
	deployment, err := dstore.Prepare(context.Background(), deployments.Principal{ProjectID: f.scope.Principal.ProjectID, DeveloperID: f.scope.Principal.OwnerID}, f.scope.FunctionID, uuid.New(), deployments.Create{VersionID: version, ConfigurationID: config})
	if err != nil {
		t.Fatal("native readiness prepare", err)
	}
	engine := f.closure.Engine
	policy := &assignmentKeyPolicyFixture{}
	resolver, err := NewAssignments(f.s.DB, f.s.Objects, f.closure.Buildplane.ArtifactKeys, policy)
	if err != nil {
		t.Fatal(err)
	}
	engine.Assignments = resolver
	engine.ReadinessKeys = map[string]ed25519.PublicKey{"assignment-readiness": public}
	engine.ReadinessPolicyHash = admission
	engine.PoolSlots = map[string]int{"readiness": 2}
	var worker uuid.UUID
	if err = f.s.DB.QueryRow(`INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES('readiness',repeat('8',64),'{}') RETURNING id`).Scan(&worker); err != nil {
		t.Fatal(err)
	}
	peer := workerengine.Peer{ID: worker, Pool: "readiness", CertificateFingerprint: strings.Repeat("8", 64)}
	lease, err := engine.Claim(context.Background(), peer, workerengine.ClaimRequest{Pool: "readiness", ClaimRequestID: uuid.New(), RuntimeIDs: []string{"custody-fixture"}})
	if err != nil || lease == nil {
		t.Fatal("native readiness claim", err)
	}
	assertLaunch(t, engine, peer, lease)
	out, err := engine.Assignment(context.Background(), peer, lease.JobID, artifactLeaseProof(lease))
	if err != nil {
		t.Fatal("native readiness resolver", err)
	}
	if out.ManifestSHA256 != manifestSHA || out.Context.DeploymentID == nil || *out.Context.DeploymentID != deployment.ID || out.Configuration == nil || len(out.Configuration.Secrets) != 0 || out.Configuration.Secrets == nil || len(out.Configuration.Grants) != 0 || out.Configuration.Grants == nil || out.Context.SubjectID != nil || out.Context.ExecutionID != nil || out.Context.ExecutionAttemptID != nil || !bytes.Equal(out.Input, []byte("null")) || out.PhysicalResources == nil {
		t.Fatal("readiness authority/identity projection")
	}
	wire, _ := json.Marshal(out)
	if bytes.Contains(wire, []byte(vid.String())) || bytes.Contains(wire, []byte("SYNTHETIC ASSIGNMENT SECRET VALUE")) || bytes.Contains(wire, []byte("database.document.get")) {
		t.Fatal("readiness exposed reference/value/grant")
	}
}
func TestNativeAssignmentSecretEnvelopeMutationAndRealDeadlineStopRelease(t *testing.T) {
	for _, mutation := range []string{`ciphertext=set_byte(ciphertext,0,(get_byte(ciphertext,0)+1)%256)`, `wrapped_key=set_byte(wrapped_key,0,(get_byte(wrapped_key,0)+1)%256)`, `revoked=true`} {
		t.Run(mutation[:8], func(t *testing.T) {
			var vid uuid.UUID
			f, _ := setupAssignmentExecutionConfigured(t, false, func(base artifactFixture, config uuid.UUID) { vid = assignmentSecretAndGrant(t, base, config) }, nil)
			g := &triggerGatewayHook{Gateway: f.s.Objects.Gateway, op: "open"}
			g.hook = func(ctx context.Context, spec buildplane.ObjectSpec) error {
				a, ok := CurrentAccess(ctx)
				if !ok {
					return ErrUnavailable
				}
				_, err := a.Transaction.ExecContext(ctx, `UPDATE functions_secret_versions SET `+mutation+` WHERE id=$1`, vid)
				return err
			}
			f.s.Objects.Gateway = g
			if out, err := f.get(); err == nil || out.JobID != uuid.Nil || len(out.Input) != 0 {
				t.Fatal("secret envelope/revocation changed during IO", err)
			}
		})
	}
	t.Run("absolute-native-deadline", func(t *testing.T) {
		f, _ := setupAssignmentExecutionConfigured(t, false, func(base artifactFixture, id uuid.UUID) {
			c := assignmentBaseConfiguration()
			c.Limits.DeadlineSeconds = 1
			assignmentUpdateConfiguration(t, base, id, c)
		}, nil)
		g := &triggerGatewayHook{Gateway: f.s.Objects.Gateway, op: "open"}
		g.hook = func(context.Context, buildplane.ObjectSpec) error { time.Sleep(1200 * time.Millisecond); return nil }
		f.s.Objects.Gateway = g
		if out, err := f.get(); err == nil || out.JobID != uuid.Nil || len(out.Input) != 0 {
			t.Fatal("expired actual native lease/deadline released input", err)
		}
	})
}

type assignmentCorruptGateway struct{ buildplane.Gateway }
type assignmentAppendReader struct {
	io.Reader
	io.Closer
}

func (g assignmentCorruptGateway) Open(ctx context.Context, s buildplane.ObjectSpec) (io.ReadCloser, buildplane.Signed, error) {
	reader, receipt, err := g.Gateway.Open(ctx, s)
	if err != nil {
		return reader, receipt, err
	}
	return assignmentAppendReader{Reader: io.MultiReader(reader, strings.NewReader("!")), Closer: reader}, receipt, nil
}
func TestNativeAssignmentActualCipherAndFullByteValidationRemainMandatory(t *testing.T) {
	t.Run("valid-receipt-wrong-returned-bytes", func(t *testing.T) {
		f, _ := setupAssignmentExecution(t, false)
		f.s.Objects.Gateway = assignmentCorruptGateway{Gateway: f.s.Objects.Gateway}
		if out, err := f.get(); err == nil || out.JobID != uuid.Nil || len(out.Input) != 0 {
			t.Fatal("receipt substituted for complete byte validation", err)
		}
	})
	t.Run("actual-gateway-wrapping-key-revoked", func(t *testing.T) {
		f, _ := setupAssignmentExecution(t, false)
		f.keys.revoked.Store(true)
		if out, err := f.get(); err == nil || out.JobID != uuid.Nil || len(out.Input) != 0 {
			t.Fatal("revoked actual envelope key released input", err)
		}
	})
}
func TestNativeAssignmentHealthyMaximumEnvironmentUsesCanonicalBound(t *testing.T) {
	f, _ := setupAssignmentExecutionConfigured(t, false, func(base artifactFixture, id uuid.UUID) {
		c := assignmentBaseConfiguration()
		c.EnvironmentVariables = map[string]string{}
		for n := 0; n < 50; n++ {
			c.EnvironmentVariables[fmt.Sprintf("V%02d", n)] = strings.Repeat("x", 640)
		}
		// Fill to the published compact32KiB boundary. JSONB presentation adds
		// spaces; it must not silently narrow the actual canonical value limit.
		env, _ := json.Marshal(c.EnvironmentVariables)
		c.EnvironmentVariables["V00"] += strings.Repeat("x", 32768-len(env))
		env, _ = json.Marshal(c.EnvironmentVariables)
		if len(env) != 32768 {
			t.Fatal("canonical fixture size", len(env))
		}
		assignmentUpdateConfiguration(t, base, id, c)
	}, nil)
	var formattedBytes int
	if f.s.DB.QueryRow(`SELECT octet_length(environment_variables::text) FROM functions_configurations WHERE id=$1`, f.config).Scan(&formattedBytes) != nil || formattedBytes <= 32768 {
		t.Fatal("fixture must distinguish SQL JSONB presentation from canonical bytes", formattedBytes)
	}
	out, err := f.get()
	if err != nil || out.Configuration == nil || len(out.Configuration.EnvironmentVariables) != 50 {
		t.Fatal("healthy maximum env rejected", err)
	}
}

func TestNativeAssignmentExplicitNullIsPresentAndReadOnlyReplay(t *testing.T) {
	f, sha := setupAssignmentExecutionValue(t, false, nil, nil, json.RawMessage("null"))
	var before string
	if f.s.DB.QueryRow(`SELECT jsonb_build_array(storage_bytes,reserved_storage_bytes,queued)::text FROM functions_quotas WHERE project_id=$1`, f.scope.Principal.ProjectID).Scan(&before) != nil {
		t.Fatal("native quota fixture")
	}
	for n := 0; n < 2; n++ {
		out, err := f.get()
		if err != nil || out.ManifestSHA256 != sha || !bytes.Equal(out.Input, []byte("null")) {
			t.Fatal("explicit null assignment/replay", err)
		}
		wire, _ := json.Marshal(out)
		var fields map[string]json.RawMessage
		if json.Unmarshal(wire, &fields) != nil || !bytes.Equal(fields["input"], []byte("null")) || bytes.Contains(wire, []byte(f.lease.LeaseToken)) {
			t.Fatal("input omitted or private original proof leaked")
		}
	}
	var after string
	if f.s.DB.QueryRow(`SELECT jsonb_build_array(storage_bytes,reserved_storage_bytes,queued)::text FROM functions_quotas WHERE project_id=$1`, f.scope.Principal.ProjectID).Scan(&after) != nil || before != after {
		t.Fatal("metadata replay changed native accounting")
	}
}

func TestNativeAssignmentCombinedValidFieldsCannotOverflowOrdinaryFrame(t *testing.T) {
	configure := func(base artifactFixture, id uuid.UUID) {
		c := assignmentBaseConfiguration()
		c.EnvironmentVariables = map[string]string{}
		for n := 0; n < 50; n++ {
			c.EnvironmentVariables[fmt.Sprintf("E%02d", n)] = strings.Repeat("x", 640)
		}
		env, _ := json.Marshal(c.EnvironmentVariables)
		c.EnvironmentVariables["E00"] += strings.Repeat("x", 32768-len(env))
		for _, service := range []string{"database", "realtime"} {
			g := management.Grant{Service: service, Mode: "service", MaxCalls: 1, Limits: management.GrantLimits{MaxBytes: 1024}, Resources: []string{}}
			if service == "database" {
				g.Actions = []string{"database.document.get"}
				for n := 0; n < 20; n++ {
					g.Resources = append(g.Resources, "database/collections/items/documents/"+strings.Repeat("<", 120)+fmt.Sprintf("%02d", n))
				}
			} else {
				g.Actions = []string{"realtime.channel.publish"}
				for n := 0; n < 20; n++ {
					g.Resources = append(g.Resources, "realtime/channels/"+strings.Repeat("<", 170)+fmt.Sprintf("%02d", n))
				}
			}
			c.Grants = append(c.Grants, g)
		}
		raw, _ := json.Marshal(c)
		if _, err := management.DecodeConfiguration(raw); err != nil {
			t.Fatal("schema-valid combined fixture", err)
		}
		for _, g := range c.Grants {
			actions, _ := json.Marshal(g.Actions)
			resources, _ := json.Marshal(g.Resources)
			if _, err := base.s.DB.Exec(`INSERT INTO functions_grants(project_id,environment,configuration_id,service,actions,resources,mode,limits) VALUES($1,'development',$2,$3,$4,$5,'service','{"max_calls":1,"max_bytes":1024}')`, base.scope.Principal.ProjectID, id, g.Service, actions, resources); err != nil {
				t.Fatal(err)
			}
		}
		assignmentUpdateConfiguration(t, base, id, c)
	}
	input, _ := json.Marshal("private_combined_frame_marker" + strings.Repeat("p", (256<<10)-2-len("private_combined_frame_marker")))
	f, _ := setupAssignmentExecutionValue(t, false, configure, nil, input)
	if len(input) != fnruntime.MaxValueBytes {
		t.Fatal("valid exact field cap fixture", len(input))
	}
	out, err := f.get()
	if err == nil || out.JobID != uuid.Nil || len(out.Input) != 0 || out.Configuration != nil {
		t.Fatal("oversized aggregate assignment returned plaintext", err)
	}
}
