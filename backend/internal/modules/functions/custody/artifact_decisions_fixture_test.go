package custody

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"io"
	"testing"

	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/artifact"
	ac "superso.io/core/internal/modules/functions/artifactclosure"
	bp "superso.io/core/internal/modules/functions/buildplane"
	w "superso.io/core/internal/modules/functions/workerengine"
)

// Export only to the external test package to avoid importing supervisorproof
// into custody. Test signatures exercise the wire, not actual scan coverage.
type ReviewFixture struct {
	Store             *ac.Store
	Scan              bp.Signed
	Candidate         bp.ArtifactCandidate
	Scanner, Verifier ed25519.PublicKey
	Size              int64
	Scope             ac.Scope
	Register          func() (ac.Artifact, error)
	Complete          func()
}

func NewReviewFixture(t *testing.T) ReviewFixture {
	t.Helper()
	f := setupArtifact(t)
	raw, m, sc := artifactOutputFixture(t, f)
	scanner := configureArtifactProviders(t, f, sc)
	ctx := context.Background()
	ack, e := f.closure.Upload(ctx, f.peer, f.lease.JobID, artifactLeaseProof(f.lease), io.NopCloser(bytes.NewReader(raw)))
	if e != nil || !ack.Accepted {
		t.Fatal("upload", e)
	}
	var o accounting.Object
	e = f.s.DB.QueryRow(`SELECT (response_metadata->>'object_id')::uuid FROM functions_idempotency WHERE project_id=$1 AND operation='internal_worker_artifact_upload' AND key=$2`, sc.Job.ProjectID, sc.Lease.LeaseID).Scan(&o.ID)
	if e != nil {
		t.Fatal("object", e)
	}
	o.SizeBytes = int64(len(raw))
	o.SHA256 = digest(raw)
	mb, _ := artifact.CanonicalManifest(m)
	files, e := artifact.ValidateZIP(raw)
	if e != nil {
		t.Fatal(e)
	}
	inspection := ac.Inspection{Parsed: m, Manifest: mb, SBOM: files["sbom.json"], Provenance: files["provenance.json"]}
	scan, e := scanner.Scan(ctx, nil, sc, o, inspection)
	if e != nil {
		t.Fatal(e)
	}
	seal, e := f.closure.Sealer.Seal(ctx, nil, sc, o, inspection, scan, bp.Signed{})
	if e != nil {
		t.Fatal(e)
	}
	f.closure.Scanner = nil
	f.closure.Sealer = nil
	return ReviewFixture{Store: f.closure, Scan: scan, Candidate: seal, Scanner: f.closure.ScanKeys[scan.KeyID], Verifier: f.closure.Buildplane.VerifierKeys[seal.Verification.KeyID], Size: o.SizeBytes, Scope: sc,
		Register: func() (ac.Artifact, error) {
			return f.closure.Register(ctx, f.peer, f.lease.JobID, ac.Register{Proof: artifactLeaseProof(f.lease), SHA256: o.SHA256, SizeBytes: o.SizeBytes, ManifestSHA256: digest(mb), SBOMSHA256: m.SBOMSHA256})
		},
		Complete: func() {
			finish := w.Finish{Proof: artifactLeaseProof(f.lease), Kind: "build", Outcome: "succeeded", DurationMS: 1, CPUMS: 1, PeakMemoryBytes: 1, LogsIncomplete: true, ArtifactID: &o.ID}
			for i := 0; i < 2; i++ {
				ack, e := f.closure.Engine.Complete(ctx, f.peer, f.lease.JobID, finish)
				if e != nil || !ack.Accepted {
					t.Fatal("finish", i, e)
				}
			}
			var ok bool
			e = f.s.DB.QueryRow(`SELECT (SELECT count(*)=1 FROM functions_versions WHERE build_id=$1) AND storage_charge_state='charged' AND storage_charged_bytes=$2 AND state='verified' FROM functions_objects WHERE id=$3`, f.build, len(raw), o.ID).Scan(&ok)
			if e != nil || !ok {
				t.Fatal("charge", e)
			}
		}}
}
