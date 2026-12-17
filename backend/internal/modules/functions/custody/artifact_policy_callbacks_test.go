package custody

import (
	"bytes"
	"context"
	"database/sql"
	"io"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/artifactclosure"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/workerengine"
)

// Qualified providers are SIMULATED. These deliberate same-TX metadata faults
// exercise actual SQL/cipher closure, not a real scanner/signing/host service.
type policyCapturedSealer struct {
	base  artifactclosure.Sealer
	tx    *sql.Tx
	drift bool
}

func (s *policyCapturedSealer) Database() *sql.DB { return s.base.Database() }
func (s *policyCapturedSealer) Seal(ctx context.Context, tx *sql.Tx, sc artifactclosure.Scope, o accounting.Object, i artifactclosure.Inspection, scan, receipt buildplane.Signed) (buildplane.ArtifactCandidate, error) {
	s.tx = tx
	c, e := s.base.Seal(ctx, tx, sc, o, i, scan, receipt)
	if e == nil && s.drift {
		_, e = tx.ExecContext(ctx, `UPDATE functions_objects SET storage_charge_ref=$2 WHERE id=$1`, sc.Job.SourceObjectID, uuid.New())
	}
	return c, e
}

type lateArtifactPolicy struct {
	base   buildplane.PolicyAttestor
	sealer *policyCapturedSealer
	source uuid.UUID
	called bool
}

func (p *lateArtifactPolicy) Attest(ctx context.Context, r buildplane.Runtime) (buildplane.Signed, error) {
	p.called = true
	out, e := p.base.Attest(ctx, r)
	if e == nil {
		if p.sealer.tx == nil {
			return buildplane.Signed{}, ErrUnavailable
		}
		_, e = p.sealer.tx.ExecContext(ctx, `UPDATE functions_objects SET storage_charge_ref=$2 WHERE id=$1`, p.source, uuid.New())
	}
	return out, e
}
func TestArtifactNativeSealAndVersionPolicyCannotRewriteSourceAccounting(t *testing.T) {
	for _, mode := range []string{"sealer", "version-policy"} {
		t.Run(mode, func(t *testing.T) {
			f := setupArtifact(t)
			raw, m, sc := artifactOutputFixture(t, f)
			configureArtifactProviders(t, f, sc)
			sealer := &policyCapturedSealer{base: f.closure.Sealer}
			f.closure.Sealer = sealer
			ctx := context.Background()
			if _, e := f.closure.Upload(ctx, f.peer, f.lease.JobID, artifactLeaseProof(f.lease), io.NopCloser(bytes.NewReader(raw))); e != nil {
				t.Fatal(e)
			}
			manifest, _ := artifact.CanonicalManifest(m)
			req := artifactclosure.Register{Proof: artifactLeaseProof(f.lease), SHA256: digest(raw), SizeBytes: int64(len(raw)), ManifestSHA256: digest(manifest), SBOMSHA256: m.SBOMSHA256}
			var original uuid.UUID
			if e := f.s.DB.QueryRow(`SELECT storage_charge_ref FROM functions_objects WHERE id=$1`, sc.Job.SourceObjectID).Scan(&original); e != nil {
				t.Fatal(e)
			}
			if mode == "sealer" {
				sealer.drift = true
				if _, e := f.closure.Register(ctx, f.peer, f.lease.JobID, req); e == nil {
					t.Fatal("signed sealer changed source provenance")
				}
			} else {
				registered, e := f.closure.Register(ctx, f.peer, f.lease.JobID, req)
				if e != nil {
					t.Fatal(e)
				}
				p := &lateArtifactPolicy{base: f.closure.Buildplane.Policies, sealer: sealer, source: *sc.Job.SourceObjectID}
				f.closure.Buildplane.Policies = p
				finish := workerengine.Finish{Proof: artifactLeaseProof(f.lease), Kind: "build", Outcome: "succeeded", DurationMS: 1, CPUMS: 1, PeakMemoryBytes: 1, LogsIncomplete: true, ArtifactID: &registered.ID}
				ack, e := f.closure.Engine.Complete(ctx, f.peer, f.lease.JobID, finish)
				if e == nil || ack.Accepted || !p.called {
					t.Fatal("version policy drift committed or callback unexercised", ack, p.called, e)
				}
			}
			var unchanged bool
			if e := f.s.DB.QueryRow(`SELECT storage_charge_ref=$2 AND NOT EXISTS(SELECT 1 FROM functions_versions WHERE build_id=$3) FROM functions_objects WHERE id=$1`, sc.Job.SourceObjectID, original, f.build).Scan(&unchanged); e != nil || !unchanged {
				t.Fatal("callback accounting/version mutation survived rollback", unchanged, e)
			}
		})
	}
}
