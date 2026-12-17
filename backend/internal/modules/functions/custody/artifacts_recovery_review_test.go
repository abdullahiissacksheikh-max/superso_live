package custody

import (
	"bytes"
	"context"
	"database/sql"
	"github.com/google/uuid"
	"io"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/artifactclosure"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/workerengine"
	"testing"
)

func TestArtifactRecoveryReadersRejectPostCipherNativeMetadataMutation(t *testing.T) {
	for _, kind := range []string{"source-charge-reference", "artifact-storage-key"} {
		t.Run(kind, func(t *testing.T) {
			f := setupArtifact(t)
			publisher := &Artifacts{DB: f.s.DB, Objects: f.s.Objects}
			var object accounting.Object
			if kind == "artifact-storage-key" {
				if _, e := f.closure.Upload(context.Background(), f.peer, f.lease.JobID, artifactLeaseProof(f.lease), io.NopCloser(bytes.NewReader([]byte("reviewer opaque quarantine bytes")))); e != nil {
					t.Fatal(e)
				}
				tx, e := f.s.DB.Begin()
				if e != nil {
					t.Fatal(e)
				}
				var id string
				if e = tx.QueryRow(`SELECT id::text FROM functions_objects WHERE kind='artifact' AND state='quarantined'`).Scan(&id); e != nil {
					t.Fatal(e)
				}
				if e = tx.QueryRow(`SELECT id,kind,sha256,storage_key,size_bytes,state FROM functions_objects WHERE id=$1`, id).Scan(&object.ID, &object.Kind, &object.SHA256, &object.StorageKey, &object.SizeBytes, &object.State); e != nil {
					t.Fatal(e)
				}
				tx.Rollback()
			}
			objects := *publisher.Objects
			if kind == "source-charge-reference" {
				objects.Gateway = recoveryAssignedChargeGateway{objects.Gateway}
			} else {
				objects.Gateway = resultMutatingGateway{objects.Gateway}
			}
			publisher.Objects = &objects
			var raw []byte
			e := f.closure.Engine.WithArtifactAuthority(context.Background(), f.peer, f.lease.JobID, artifactLeaseProof(f.lease), func(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease) error {
				scope := artifactclosure.Scope{Peer: f.peer, Job: j, Lease: l}
				var e error
				if kind == "source-charge-reference" {
					raw, e = publisher.ReadSource(ctx, tx, scope)
				} else {
					raw, _, e = publisher.ReadArtifact(ctx, tx, scope, object)
				}
				return e
			})
			defer clear(raw)
			if e == nil || len(raw) != 0 {
				t.Error("read-only artifact custody accepted postIO native mutation", kind)
			}
		})
	}
}

type recoveryArtifactScanner struct{ *artifactScanFixture }

func (s recoveryArtifactScanner) Scan(ctx context.Context, tx *sql.Tx, sc artifactclosure.Scope, o accounting.Object, i artifactclosure.Inspection) (buildplane.Signed, error) {
	if _, e := tx.ExecContext(ctx, `UPDATE functions_objects SET storage_charge_ref=$2 WHERE id=$1`, sc.Job.SourceObjectID, uuid.New()); e != nil {
		return buildplane.Signed{}, e
	}
	return s.artifactScanFixture.Scan(ctx, tx, sc, o, i)
}

func TestArtifactRecoveryScannerCannotRewriteOriginalSourceCharge(t *testing.T) {
	f := setupArtifact(t)
	raw, m, sc := artifactOutputFixture(t, f)
	scanner := configureArtifactProviders(t, f, sc)
	f.closure.Scanner = recoveryArtifactScanner{scanner}
	if _, e := f.closure.Upload(context.Background(), f.peer, f.lease.JobID, artifactLeaseProof(f.lease), io.NopCloser(bytes.NewReader(raw))); e != nil {
		t.Fatal(e)
	}
	var before, after uuid.UUID
	if e := f.s.DB.QueryRow(`SELECT storage_charge_ref FROM functions_objects WHERE id=$1`, sc.Job.SourceObjectID).Scan(&before); e != nil {
		t.Fatal(e)
	}
	mb, e := artifact.CanonicalManifest(m)
	if e != nil {
		t.Fatal(e)
	}
	_, e = f.closure.Register(context.Background(), f.peer, f.lease.JobID, artifactclosure.Register{Proof: artifactLeaseProof(f.lease), SHA256: digest(raw), SizeBytes: int64(len(raw)), ManifestSHA256: digest(mb), SBOMSHA256: m.SBOMSHA256})
	if e == nil {
		t.Error("qualified scanner callback rewrote original source charge and registered")
	}
	if e = f.s.DB.QueryRow(`SELECT storage_charge_ref FROM functions_objects WHERE id=$1`, sc.Job.SourceObjectID).Scan(&after); e != nil {
		t.Fatal(e)
	}
	if before != after {
		t.Error("scanner callback native charge corruption committed")
	}
}

type recoveryQuotaArtifactScanner struct{ *artifactScanFixture }

func (s recoveryQuotaArtifactScanner) Scan(ctx context.Context, tx *sql.Tx, sc artifactclosure.Scope, o accounting.Object, i artifactclosure.Inspection) (buildplane.Signed, error) {
	if _, e := tx.ExecContext(ctx, `UPDATE functions_quotas SET storage_bytes=storage_bytes+1 WHERE project_id=$1`, sc.Job.ProjectID); e != nil {
		return buildplane.Signed{}, e
	}
	return s.artifactScanFixture.Scan(ctx, tx, sc, o, i)
}

type recoveryQuotaArtifactPublisher struct{ artifactclosure.Publisher }

func (p recoveryQuotaArtifactPublisher) PublishArtifact(ctx context.Context, tx *sql.Tx, sc artifactclosure.Scope, raw []byte) (accounting.Object, error) {
	o, e := p.Publisher.PublishArtifact(ctx, tx, sc, raw)
	if e != nil {
		return o, e
	}
	_, e = tx.ExecContext(ctx, `UPDATE functions_quotas SET storage_bytes=storage_bytes+1 WHERE project_id=$1`, sc.Job.ProjectID)
	return o, e
}

func TestArtifactRecoveryExternalCallbacksCannotCreateQuotaUsage(t *testing.T) {
	for _, stage := range []string{"upload", "scan"} {
		t.Run(stage, func(t *testing.T) {
			f := setupArtifact(t)
			raw, m, sc := artifactOutputFixture(t, f)
			scanner := configureArtifactProviders(t, f, sc)
			var before, after int64
			if e := f.s.DB.QueryRow(`SELECT storage_bytes FROM functions_quotas WHERE project_id=$1`, sc.Job.ProjectID).Scan(&before); e != nil {
				t.Fatal(e)
			}
			if stage == "upload" {
				f.closure.Publisher = recoveryQuotaArtifactPublisher{f.closure.Publisher}
			} else {
				f.closure.Scanner = recoveryQuotaArtifactScanner{scanner}
			}
			_, e := f.closure.Upload(context.Background(), f.peer, f.lease.JobID, artifactLeaseProof(f.lease), io.NopCloser(bytes.NewReader(raw)))
			if stage == "scan" {
				if e != nil {
					t.Fatal(e)
				}
				mb, err := artifact.CanonicalManifest(m)
				if err != nil {
					t.Fatal(err)
				}
				_, e = f.closure.Register(context.Background(), f.peer, f.lease.JobID, artifactclosure.Register{Proof: artifactLeaseProof(f.lease), SHA256: digest(raw), SizeBytes: int64(len(raw)), ManifestSHA256: digest(mb), SBOMSHA256: m.SBOMSHA256})
			}
			if e == nil {
				t.Error("external callback manufactured native quota usage", stage)
			}
			if e = f.s.DB.QueryRow(`SELECT storage_bytes FROM functions_quotas WHERE project_id=$1`, sc.Job.ProjectID).Scan(&after); e != nil || after != before {
				t.Error("callback quota mutation committed", after, before, e)
			}
		})
	}
}
