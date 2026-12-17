package workerengine_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/brokercap"
	"superso.io/core/internal/modules/functions/workerengine"
)

type nativeCapKeyPolicy struct{ revoked atomic.Bool }

func (p *nativeCapKeyPolicy) Allow(context.Context, string, string) error {
	if p.revoked.Load() {
		return brokercap.ErrDenied
	}
	return nil
}

func TestNativeCapabilityMatchesOriginalSealedIdentityAndCurrentPolicy(t *testing.T) {
	for _, mode := range []string{"accepted", "execution", "epoch", "configuration", "environment", "signature", "revoked-after", "worker-after", "expires-during"} {
		t.Run(mode, func(t *testing.T) {
			f, _ := reviewNonBuild(t, "execution")
			ctx := context.Background()
			req := request()
			req.Pool = "execution"
			l, e := f.store.Claim(ctx, f.peer, req)
			if e != nil || l == nil {
				t.Fatal(e)
			}
			var job workerengine.Job
			if e = f.store.WithAuthority(ctx, f.peer, l.JobID, proof(l), func(_ context.Context, _ *sql.Tx, j workerengine.Job, _ workerengine.Lease) error {
				job = j
				return nil
			}); e != nil {
				t.Fatal(e)
			}
			pub, key, _ := ed25519.GenerateKey(rand.Reader)
			policy := &nativeCapKeyPolicy{}
			codec, e := brokercap.NewEd25519(brokercap.Options{ActiveKeyID: "fixture_cap", Issuer: "fixture-core", AllowedIssuers: []string{"fixture-core"}, PrivateKeys: map[string]ed25519.PrivateKey{"fixture_cap": key}, PublicKeys: map[string]ed25519.PublicKey{"fixture_cap": pub}, Policy: policy})
			if e != nil {
				t.Fatal(e)
			}
			f.store.BrokerCapabilities = codec
			var now time.Time
			var rev int64
			var hash string
			if e = f.db.QueryRow(`SELECT clock_timestamp(),revision,content_hash FROM functions_configurations WHERE id=$1`, job.ConfigurationID).Scan(&now, &rev, &hash); e != nil {
				t.Fatal(e)
			}
			now = now.UTC()
			c := brokercap.Claims{TokenID: uuid.New(), IssuedAt: now, ExpiresAt: now.Add(10 * time.Second), WorkerID: f.peer.ID, Pool: f.peer.Pool, CertificateFingerprint: f.peer.CertificateFingerprint, ProjectID: job.ProjectID, Environment: job.Environment, FunctionID: job.FunctionID, DeploymentID: *job.DeploymentID, ConfigurationID: *job.ConfigurationID, ConfigurationRevision: rev, ExecutionID: *job.ExecutionID, AttemptID: *l.ExecutionAttemptID, JobID: job.ID, LeaseID: l.LeaseID, Generation: l.Generation, PolicyEpoch: job.PolicyEpoch, RuntimeID: job.RuntimeID, VersionID: *job.VersionID, ArtifactID: *job.ArtifactID, ActorType: job.ActorType, ConfigurationSHA256: hash, GrantsSHA256: strings.Repeat("a", 64), PolicySHA256: strings.Repeat("b", 64), MaxCalls: 100, MaxOutstanding: 8, MaxRequestBytes: 64 << 10, MaxResponseBytes: 256 << 10}
			switch mode {
			case "execution":
				c.ExecutionID = uuid.New()
			case "epoch":
				c.PolicyEpoch++
			case "configuration":
				c.ConfigurationRevision++
			case "environment":
				c.Environment = "production"
			case "expires-during":
				c.ExpiresAt = now.Add(200 * time.Millisecond)
			}
			raw, e := codec.Issue(ctx, c, now)
			if e != nil {
				t.Fatal(e)
			}
			if mode == "signature" {
				raw += "x"
			}
			called := false
			e = f.store.WithCapabilityAuthority(ctx, f.peer, raw, func(ctx context.Context, tx *sql.Tx, j workerengine.Job, lease workerengine.Lease, c brokercap.Claims) error {
				called = true
				if lease.LeaseToken != "" || j.ID != job.ID || c.ExecutionID != *job.ExecutionID {
					t.Fatal("callback leaked worker token or wrong identity")
				}
				if actual, ok := brokercap.CurrentTransaction(ctx); !ok || actual != tx {
					t.Fatal("key policy lost current SQL transaction")
				}
				if _, e := tx.ExecContext(ctx, `UPDATE functions_quotas SET policy='{"capability_marker":true}' WHERE project_id=$1`, j.ProjectID); e != nil {
					return e
				}
				switch mode {
				case "revoked-after":
					policy.revoked.Store(true)
				case "worker-after":
					_, e := tx.ExecContext(ctx, `UPDATE functions_workers SET revoked_at=clock_timestamp() WHERE id=$1`, f.peer.ID)
					return e
				case "expires-during":
					_, e := tx.ExecContext(ctx, `SELECT pg_sleep(0.3)`)
					return e
				}
				return nil
			})
			if mode == "accepted" {
				if e != nil || !called {
					t.Fatal("valid signed capability denied", e)
				}
			} else if e == nil {
				t.Fatal("invalid/revoked capability committed")
			}
			if mode == "execution" || mode == "epoch" || mode == "configuration" || mode == "environment" || mode == "signature" {
				if called {
					t.Fatal("native identity mismatch reached metadata callback")
				}
			}
			var marked bool
			if err := f.db.QueryRow(`SELECT policy ? 'capability_marker' FROM functions_quotas WHERE project_id=$1`, f.project).Scan(&marked); err != nil {
				t.Fatal(err)
			}
			if marked != (mode == "accepted") {
				t.Fatal("capability mutation was not rolled back")
			}
		})
	}
}
