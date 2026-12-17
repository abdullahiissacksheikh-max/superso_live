package custody

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/launch"
	"superso.io/core/internal/modules/functions/workerengine"
	"testing"
)

func TestNativeLaunchFromStoredVersion(t *testing.T) {
	for _, app := range []bool{false, true} {
		f, _ := setupAssignmentExecution(t, app)
		pub, key, _ := ed25519.GenerateKey(nil)
		issuer := launch.Issuer{Engine: f.engine, Key: key, KeyID: "fixture"}
		packet, e := issuer.Issue(context.Background(), f.peer, f.lease.JobID, artifactLeaseProof(f.lease))
		if e != nil {
			t.Fatal("issue", e)
		}
		if err := f.engine.WithAuthority(context.Background(), f.peer, f.lease.JobID, artifactLeaseProof(f.lease), func(_ context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease) error {
			digest, err := workerengine.PhysicalDigest(f.peer, j, l)
			var deadline int64
			if err != nil || packet.Request.PhysicalSHA256 != digest || tx.QueryRow("SELECT (limits->>'deadline_seconds')::bigint FROM functions_configurations WHERE id=$1", j.ConfigurationID).Scan(&deadline) != nil || packet.Request.MaxDurationMS != deadline*1000 {
				return workerengine.ErrUnavailable
			}
			return nil
		}); err != nil {
			t.Fatal("unbound meter", err)
		}
		b, e := packet.Verify(map[string]ed25519.PublicKey{"fixture": pub})
		if e != nil || !packet.Matches(*f.lease, b) || b.ExecutionID == nil || *b.ExecutionID != f.execution {
			t.Fatal("binding", e)
		}
	}
}

func assertLaunch(t *testing.T, engine *workerengine.Store, peer workerengine.Peer, l *workerengine.Lease) {
	t.Helper()
	pub, key, _ := ed25519.GenerateKey(nil)
	issuer := launch.Issuer{Engine: engine, Key: key, KeyID: "fixture"}
	p, e := issuer.Issue(context.Background(), peer, l.JobID, artifactLeaseProof(l))
	if e != nil {
		t.Fatal(l.Kind, "issue", e)
	}
	b, e := p.Verify(map[string]ed25519.PublicKey{"fixture": pub})
	if e != nil || !p.Matches(*l, b) || b.Kind != l.Kind {
		t.Fatal("launch binding", e)
	}
}
func TestNativeBuildLaunch(t *testing.T) {
	f := setupArtifact(t)
	pub, _, _ := ed25519.GenerateKey(nil)
	a, e := NewAssignments(f.s.DB, f.s.Objects, map[string]ed25519.PublicKey{"test": pub}, &assignmentKeyPolicyFixture{})
	if e != nil {
		t.Fatal(e)
	}
	f.closure.Engine.Assignments = a
	assertLaunch(t, f.closure.Engine, f.peer, f.lease)
}
func TestNativeLaunchSettings(t *testing.T) {
	f, _ := setupAssignmentExecutionConfigured(t, false, func(base artifactFixture, id uuid.UUID) { assignmentSecretAndGrant(t, base, id) }, nil)
	assertLaunch(t, f.engine, f.peer, f.lease)
}
