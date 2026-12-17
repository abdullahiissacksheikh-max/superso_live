package artifactclosure

import (
	"bytes"
	"context"
	"database/sql"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/workerengine"
)

func (s *Store) Register(ctx context.Context, p workerengine.Peer, id uuid.UUID, r Register) (Artifact, error) {
	if !validProof(r.Proof) || id == uuid.Nil || !validDigest(r.SHA256) || !validDigest(r.ManifestSHA256) || !validDigest(r.SBOMSHA256) || r.SizeBytes < 1 || r.SizeBytes > artifact.MaxArtifactBytes {
		return Artifact{}, ErrInvalid
	}
	if !s.ready() {
		return Artifact{}, ErrUnavailable
	}
	release, e := s.Transfers.Acquire(ctx)
	if e != nil {
		return Artifact{}, e
	}
	if release == nil {
		return Artifact{}, ErrUnavailable
	}
	defer release()
	var out Artifact
	e = s.Engine.WithArtifactAuthority(ctx, p, id, r.Proof, func(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease) error {
		sc := cleanScope(p, j, l)
		if e := s.current(ctx, tx, sc); e != nil {
			return e
		}
		record, exists, e := loadUpload(ctx, tx, sc)
		if e != nil {
			return e
		}
		if !exists {
			return ErrConflict
		}
		obj, e := uploadObject(ctx, tx, sc, record)
		if e != nil {
			return e
		}
		candidate, inspection, e := s.inspectAndSeal(ctx, tx, sc, obj, &r)
		if e != nil {
			return e
		}
		changed, e := tx.ExecContext(ctx, `UPDATE functions_objects SET manifest_sha256=$2,signing_key_id=$3,updated_at=clock_timestamp() WHERE id=$1 AND state='quarantined' AND storage_charge_state='uncharged' AND (manifest_sha256 IS NULL OR manifest_sha256=$2)`, obj.ID, artifact.Digest(inspection.Manifest), candidate.ManifestKeyID)
		if e != nil {
			return ErrUnavailable
		}
		if n, e := changed.RowsAffected(); e != nil || n != 1 {
			return ErrConflict
		}
		stored, e := uploadObject(ctx, tx, sc, record)
		if e != nil || stored.ManifestSHA256 == nil || *stored.ManifestSHA256 != artifact.Digest(inspection.Manifest) || stored.SigningKeyID == nil || *stored.SigningKeyID != candidate.ManifestKeyID {
			return ErrUnavailable
		}
		if e = s.current(ctx, tx, sc); e != nil {
			return e
		}
		out = Artifact{obj.ID, obj.SHA256, obj.SizeBytes, "quarantined"}
		return nil
	})
	if e != nil {
		return Artifact{}, e
	}
	return out, nil
}

type sealedCandidate struct {
	candidate  buildplane.ArtifactCandidate
	completion buildplane.BuildCompletion
	artifact   uuid.UUID
}

func (c sealedCandidate) Verify(_ context.Context, b buildplane.BuildCompletion, id uuid.UUID) (buildplane.ArtifactCandidate, error) {
	if b != c.completion || id != c.artifact {
		return buildplane.ArtifactCandidate{}, ErrUnavailable
	}
	out := c.candidate
	out.Manifest = bytes.Clone(out.Manifest)
	out.ManifestSignature = bytes.Clone(out.ManifestSignature)
	out.ObjectReceipt = cloneSigned(out.ObjectReceipt)
	out.Verification = cloneSigned(out.Verification)
	return out, nil
}

// Commit is the authenticated native engine's terminal hook. It never commits
// tx, charges an object, sets a deployment pointer or impersonates an owner.
func (s *Store) Commit(ctx context.Context, tx *sql.Tx, p workerengine.Peer, j workerengine.Job, l workerengine.Lease, f workerengine.Finish) (workerengine.SuccessAccounting, error) {
	var out workerengine.SuccessAccounting
	if !s.ready() || tx == nil || f.Kind != "build" || f.Outcome != "succeeded" || f.ArtifactID == nil || *f.ArtifactID == uuid.Nil || f.Proof.LeaseID != l.LeaseID || f.Proof.Generation != l.Generation {
		return out, ErrUnavailable
	}
	release, e := s.Transfers.Acquire(ctx)
	if e != nil {
		return out, e
	}
	if release == nil {
		return out, ErrUnavailable
	}
	defer release()
	sc := cleanScope(p, j, l)
	if e = s.current(ctx, tx, sc); e != nil {
		return out, e
	}
	r, exists, e := loadUpload(ctx, tx, sc)
	if e != nil || !exists || r.ObjectID != *f.ArtifactID {
		return out, ErrUnavailable
	}
	obj, e := uploadObject(ctx, tx, sc, r)
	if e != nil || obj.ManifestSHA256 == nil || obj.SigningKeyID == nil {
		return out, ErrUnavailable
	}
	candidate, _, e := s.inspectAndSeal(ctx, tx, sc, obj, nil)
	if e != nil {
		return out, e
	}
	completion := buildplane.BuildCompletion{ProjectID: j.ProjectID, FunctionID: j.FunctionID, BuildID: *j.BuildID, JobID: j.ID, LeaseID: l.LeaseID, WorkerID: p.ID, Environment: j.Environment, Generation: l.Generation, PolicyEpoch: j.PolicyEpoch}
	logical, e := s.logical(ctx, tx, sc, &obj.ID)
	if e != nil {
		return out, e
	}
	plane := *s.Buildplane
	plane.ArtifactVerifier = sealedCandidate{candidate, completion, obj.ID}
	committed, e := plane.CommitVersion(ctx, tx, completion, obj.ID)
	if e != nil {
		return out, ErrUnavailable
	}
	if committed.ObjectID != obj.ID || committed.VersionID == uuid.Nil || len(committed.StorageObjectIDs) != 1 || committed.StorageObjectIDs[0] != obj.ID {
		return out, ErrUnavailable
	}
	// CommitVersion may invoke a current runtime-policy provider. Only native
	// artifact promotion/signing metadata may change; billing/source authority
	// and every charge/provenance field must remain identical before settlement.
	logical.Artifact.Object.State = "verified"
	manifestSHA := artifact.Digest(candidate.Manifest)
	logical.Artifact.Object.ManifestSHA256 = &manifestSHA
	keyID := candidate.ManifestKeyID
	logical.Artifact.Object.SigningKeyID = &keyID
	if e = s.unchangedLogical(ctx, tx, sc, &obj.ID, logical); e != nil {
		return out, e
	}
	out.VersionID = &committed.VersionID
	out.StorageObjectIDs = append([]uuid.UUID(nil), committed.StorageObjectIDs...)
	return out, nil
}

var _ workerengine.Successes = (*Store)(nil)
