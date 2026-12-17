package custody

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"superso.io/core/internal/modules/functions/workerengine"
)

// Actual native SQL, original AES-sealed lease, gateway ciphertext and signature
// codecs. Host/runtime/scanner/key purpose qualification is SIMULATED. No source
// is imported/executed and no VM/compiler/provider is invoked.
type assignmentKeyPolicyFixture struct {
	deny       bool
	calls      int
	mutation   string
	mutations  int
	goMutation bool
}

func (p *assignmentKeyPolicyFixture) AllowAssignmentArtifact(ctx context.Context, tx *sql.Tx, peer workerengine.Peer, j workerengine.Job, l workerengine.Lease, key string) error {
	if p == nil || p.deny || l.LeaseToken != "" || key == "" {
		return ErrUnavailable
	}
	p.calls++
	if p.goMutation && j.ConfigurationID != nil {
		*j.ConfigurationID = uuid.New()
	}
	if p.mutation != "" {
		result, err := tx.ExecContext(ctx, p.mutation, j.ProjectID, j.ConfigurationID)
		if err == nil {
			if rows, e := result.RowsAffected(); e == nil && rows > 0 {
				p.mutations++
			}
		}
		return err
	}
	return nil
}

type assignmentCapture struct {
	next  workerengine.Assignments
	ctx   context.Context
	tx    *sql.Tx
	p     workerengine.Peer
	j     workerengine.Job
	check func(context.Context, *sql.Tx, workerengine.Peer, workerengine.Job) error
}

func (c *assignmentCapture) Resolve(ctx context.Context, tx *sql.Tx, p workerengine.Peer, j workerengine.Job) (workerengine.Assignment, error) {
	c.ctx, c.tx, c.p, c.j = ctx, tx, p, j
	if c.check != nil {
		if err := c.check(ctx, tx, p, j); err != nil {
			return workerengine.Assignment{}, err
		}
	}
	return c.next.Resolve(ctx, tx, p, j)
}
func assignmentBuildFixture(t *testing.T) (artifactFixture, *Assignments, *assignmentCapture) {
	t.Helper()
	f := setupArtifact(t)
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	resolver, err := NewAssignments(f.s.DB, f.s.Objects, map[string]ed25519.PublicKey{"assignment-test": pub}, &assignmentKeyPolicyFixture{})
	if err != nil {
		t.Fatal(err)
	}
	capture := &assignmentCapture{next: resolver}
	f.closure.Engine.Assignments = capture
	return f, resolver, capture
}
func TestNativeAssignmentBuildCanonicalManifestAndScopeLifetime(t *testing.T) {
	f, resolver, capture := assignmentBuildFixture(t)
	out, err := f.closure.Engine.Assignment(context.Background(), f.peer, f.lease.JobID, artifactLeaseProof(f.lease))
	if err != nil {
		t.Fatal("native assignment", err)
	}
	manifest, _ := json.Marshal(fnruntime.SourceManifest{RuntimeID: "custody-fixture", EntryPoint: "handler.mjs", DependencyManifest: "package.json", Lockfile: "package-lock.json", Protocol: fnruntime.Protocol})
	if out.ManifestSHA256 != digest(manifest) || out.Kind != "build" || out.Configuration != nil || len(out.Input) != 0 || out.Context.DeploymentID != nil || out.Context.ExecutionID != nil || out.Context.ExecutionAttemptID != nil || out.Context.SubjectID != nil {
		t.Fatal("build projection/hash or authority", out.ManifestSHA256)
	}
	// Even retaining context values while removing cancellation cannot reactivate
	// the callback marker. No closed transaction or original token is reused.
	retained := context.WithoutCancel(capture.ctx)
	if _, err = workerengine.AssignmentLease(retained, capture.tx, f.s.DB, capture.p, capture.j); err == nil {
		t.Fatal("scope survived callback exit")
	}
	if got, err := resolver.Resolve(retained, capture.tx, capture.p, capture.j); err == nil || got.JobID != uuid.Nil || len(got.Input) != 0 {
		t.Fatal("retained scope returned data", err)
	}
	if got, err := resolver.Resolve(context.Background(), nil, f.peer, capture.j); err == nil || got.JobID != uuid.Nil {
		t.Fatal("unbound direct resolver accepted", err)
	}
}
func TestNativeAssignmentScopeRejectsForeignDBTransactionPeerAndJob(t *testing.T) {
	f, _, capture := assignmentBuildFixture(t)
	capture.check = func(ctx context.Context, tx *sql.Tx, p workerengine.Peer, j workerengine.Job) error {
		// No foreign connection/query is needed: actual DB and TX pointer identity
		// are checked before SQL. The supplied proof never substitutes for this scope.
		if _, err := workerengine.AssignmentLease(ctx, tx, new(sql.DB), p, j); err == nil {
			t.Error("foreign DB accepted")
		}
		if _, err := workerengine.AssignmentLease(ctx, new(sql.Tx), f.s.DB, p, j); err == nil {
			t.Error("foreign TX accepted")
		}
		wrong := p
		wrong.ID = uuid.New()
		if _, err := workerengine.AssignmentLease(ctx, tx, f.s.DB, wrong, j); err == nil {
			t.Error("wrong peer accepted")
		}
		bad := j
		bad.PolicyEpoch++
		if _, err := workerengine.AssignmentLease(ctx, tx, f.s.DB, p, bad); err == nil {
			t.Error("wrong job accepted")
		}
		original, err := workerengine.AssignmentLease(ctx, tx, f.s.DB, p, j)
		if err != nil || original.LeaseID != f.lease.LeaseID || original.LeaseToken != f.lease.LeaseToken {
			t.Error("original proof not preserved", err)
		}
		original.SourceID = nil
		again, err := workerengine.AssignmentLease(ctx, tx, f.s.DB, p, j)
		if err != nil || again.SourceID == nil {
			t.Error("scope aliased returned lease", err)
		}
		return nil
	}
	if _, err := f.closure.Engine.Assignment(context.Background(), f.peer, f.lease.JobID, artifactLeaseProof(f.lease)); err != nil {
		t.Fatal(err)
	}
}
func TestNativeAssignmentBuildCallbackMutationAndProofFailClosed(t *testing.T) {
	for _, boundary := range []string{"resolver", "qualification"} {
		t.Run(boundary, func(t *testing.T) {
			f, _, capture := assignmentBuildFixture(t)
			if boundary == "resolver" {
				capture.check = func(ctx context.Context, tx *sql.Tx, p workerengine.Peer, j workerengine.Job) error {
					_, err := tx.ExecContext(ctx, `UPDATE functions_quotas SET storage_bytes=storage_bytes+1 WHERE project_id=$1`, j.ProjectID)
					return err
				}
			} else {
				f.closure.Engine.Qualifications = assignmentMutatingQualifications{}
			}
			var before int64
			if f.s.DB.QueryRow(`SELECT storage_bytes FROM functions_quotas WHERE project_id=$1`, f.scope.Principal.ProjectID).Scan(&before) != nil {
				t.Fatal("quota fixture")
			}
			got, err := f.closure.Engine.Assignment(context.Background(), f.peer, f.lease.JobID, artifactLeaseProof(f.lease))
			if err == nil || got.JobID != uuid.Nil || len(got.Input) != 0 {
				t.Fatal("mutating callback returned authority", err)
			}
			var after int64
			if f.s.DB.QueryRow(`SELECT storage_bytes FROM functions_quotas WHERE project_id=$1`, f.scope.Principal.ProjectID).Scan(&after) != nil || before != after {
				t.Fatal("callback mutation committed", before, after)
			}
		})
	}
	f, _, _ := assignmentBuildFixture(t)
	proof := artifactLeaseProof(f.lease)
	proof.Generation++
	if _, err := f.closure.Engine.Assignment(context.Background(), f.peer, f.lease.JobID, proof); err == nil {
		t.Fatal("wrong generation accepted")
	}
}

type assignmentMutatingQualifications struct{}

func (assignmentMutatingQualifications) Peer(context.Context, *sql.Tx, workerengine.Peer, []string) error {
	return nil
}
func (assignmentMutatingQualifications) Job(ctx context.Context, tx *sql.Tx, p workerengine.Peer, j workerengine.Job) error {
	_, err := tx.ExecContext(ctx, `UPDATE functions_quotas SET storage_bytes=storage_bytes+1 WHERE project_id=$1`, j.ProjectID)
	return err
}
func TestNativeAssignmentConstructorRejectsMissingProviders(t *testing.T) {
	f, _, _ := assignmentBuildFixture(t)
	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	if _, err := NewAssignments(f.s.DB, f.s.Objects, map[string]ed25519.PublicKey{"constructor-test": pub}, (*assignmentKeyPolicyFixture)(nil)); !errors.Is(err, ErrUnavailable) {
		t.Fatal("typed-nil policy", err)
	}
	if _, err := NewAssignments(nil, f.s.Objects, map[string]ed25519.PublicKey{"constructor-test": pub}, &assignmentKeyPolicyFixture{}); !errors.Is(err, ErrUnavailable) {
		t.Fatal("missing database", err)
	}
	if _, err := NewAssignments(f.s.DB, f.s.Objects, map[string]ed25519.PublicKey{}, &assignmentKeyPolicyFixture{}); !errors.Is(err, ErrUnavailable) {
		t.Fatal("missing retained keys", err)
	}
	var absentResolver *Assignments
	f.closure.Engine.Assignments = absentResolver
	if _, err := f.closure.Engine.Assignment(context.Background(), f.peer, f.lease.JobID, artifactLeaseProof(f.lease)); err == nil {
		t.Fatal("typed-nil resolver accepted")
	}
}
