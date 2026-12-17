package buildplane

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/artifact"
)

// CommitVersion is an injected transactional worker-finish hook, not an endpoint.
// Caller MUST hold the private engine's verified lease/peer/epoch locks in tx and
// perform its post-callback clock check/terminal CAS. This hook never commits tx,
// changes a build/job/lease state, activates a deployment or settles reservations.
// Its exact object IDs let that engine charge and settle through the ledger;
// advisory byte counts are never independent quota authority.
func (s *Store) CommitVersion(ctx context.Context, tx *sql.Tx, c BuildCompletion, artifactID uuid.UUID) (CommittedVersion, error) {
	var out CommittedVersion
	if tx == nil || s.ArtifactVerifier == nil || len(s.ArtifactKeys) == 0 || s.Gateway == nil || len(s.GatewayKeys) == 0 || !IndependentVerifiers(s.VerifierKeys, s.GatewayKeys, s.ArtifactKeys, s.PolicyKeys) {
		return out, ErrUnavailable
	}
	if c.ProjectID == uuid.Nil || c.FunctionID == uuid.Nil || c.BuildID == uuid.Nil || c.JobID == uuid.Nil || c.LeaseID == uuid.Nil || c.WorkerID == uuid.Nil || artifactID == uuid.Nil || c.Generation < 1 || c.PolicyEpoch < 0 || (c.Environment != "development" && c.Environment != "production") {
		return out, ErrInvalid
	}
	// Defense-in-depth ancestry/time checks do not replace the caller's mTLS and
	// secret lease-token verification. Job and lease must name this physical build.
	var sourceID uuid.UUID
	var key string
	var valid bool
	e := tx.QueryRowContext(ctx, `SELECT b.source_id,r.runtime_key,
 NOT EXISTS(SELECT 1 FROM functions_operations op WHERE op.project_id=p.id AND op.kind='internal_project_delete') AND p.status='active' AND NOT p.is_archived AND p.environment::text=$2 AND f.state NOT IN ('deleting','deleted') AND f.policy_epoch=$9
 AND b.state IN ('leased','running') AND b.cancel_requested_at IS NULL AND b.deadline_at>clock_timestamp()
 AND j.kind='build' AND j.state IN ('leased','running') AND j.lease_id=l.id AND j.worker_id=l.worker_id AND j.generation=l.generation AND j.generation=$8
 AND l.kind='build' AND l.state IN ('leased','running') AND j.lease_expires_at>clock_timestamp() AND l.lease_expires_at>clock_timestamp() AND j.deadline_at>clock_timestamp()
 FROM functions_builds b JOIN projects p ON p.id=b.project_id JOIN functions_functions f ON f.id=b.function_id
 JOIN functions_runtimes r ON r.id=b.runtime_id JOIN functions_jobs j ON j.build_id=b.id JOIN functions_job_leases l ON l.job_id=j.id
 WHERE b.id=$3 AND b.project_id=$1 AND b.environment=$2 AND b.function_id=$4 AND j.id=$5 AND l.id=$6 AND l.worker_id=$7`, c.ProjectID, c.Environment, c.BuildID, c.FunctionID, c.JobID, c.LeaseID, c.WorkerID, c.Generation, c.PolicyEpoch).Scan(&sourceID, &key, &valid)
	if errors.Is(e, sql.ErrNoRows) {
		return out, ErrNotFound
	}
	if e != nil {
		return out, e
	}
	if !valid {
		return out, ErrConflict
	}
	ledger := accounting.Ledger{}
	scope := accounting.Scope{ProjectID: c.ProjectID, Environment: c.Environment}
	if e = ledger.LockScope(ctx, tx, scope, true); e != nil {
		return out, ledgerError(e)
	}
	r, e := runtimeRow(ctx, tx, key)
	if e != nil {
		return out, e
	}
	policy, e := s.policy(ctx, tx, r)
	if e != nil {
		return out, e
	}
	p := Principal{ProjectID: c.ProjectID}
	source, sourceObjectSpec, e := sourceObject(ctx, tx, p, c.Environment, c.FunctionID, sourceID)
	if e != nil {
		return out, e
	}
	if source.State != "validated" {
		return out, ErrConflict
	}
	if source.Manifest.RuntimeID != r.Key {
		return out, ErrIntegrity
	}
	var sourceVerified bool
	if e = tx.QueryRowContext(ctx, `SELECT state='verified' FROM functions_objects WHERE id=$1`, sourceObjectSpec.ID).Scan(&sourceVerified); e != nil {
		return out, e
	}
	if !sourceVerified {
		return out, ErrIntegrity
	}
	var budget []byte
	e = tx.QueryRowContext(ctx, `SELECT budget FROM functions_reservations WHERE build_id=$1 AND kind='build' AND settled_at IS NULL FOR UPDATE`, c.BuildID).Scan(&budget)
	if errors.Is(e, sql.ErrNoRows) {
		return out, ErrConflict
	}
	if e != nil {
		return out, e
	}
	reserved, e := parseBuildBudget(budget)
	if e != nil {
		return out, e
	}
	sourceManifest, _ := json.Marshal(source.Manifest)
	expectedProfile := reserved.Profile
	var err error
	if reserved.Schema == "superso.functions.build-reservation/3" {
		if policy.offline == nil || policy.ProfileSHA256 != reserved.Profile {
			return out, ErrIntegrity
		}
	} else {
		expectedProfile, err = profileForBudget(r.Language, reserved.Schema)
	}
	if err != nil {
		return out, err
	}
	if reserved.Bytes != artifactReservation || reserved.Slots != 1 || (reserved.Schema != "superso.functions.build-reservation/1" && reserved.Admission != policy.AdmissionPolicySHA256) || reserved.Profile != expectedProfile || reserved.Image != r.ImageDigest || reserved.Adapter != r.AdapterDigest || reserved.Source != source.SHA256 || reserved.Manifest != digest(sourceManifest) {
		return out, ErrIntegrity
	}
	candidate, e := s.ArtifactVerifier.Verify(ctx, c, artifactID)
	if e != nil {
		return out, ErrUnavailable
	}
	now, e := dbNow(ctx, tx)
	if e != nil {
		return out, e
	}
	var objectReceipt ObjectReceipt
	if e = signedDecode(candidate.ObjectReceipt, s.GatewayKeys, "superso.functions.private-object/1", &objectReceipt); e != nil {
		return out, e
	}
	object := objectReceipt.Object
	if object.ID != artifactID || object.ProjectID != c.ProjectID || object.Environment != c.Environment || object.Kind != "artifact" || object.SizeBytes < 1 || object.SizeBytes > artifact.MaxArtifactBytes || !validDigest(object.SHA256) {
		return out, ErrIntegrity
	}
	if _, e = s.objectReceipt(candidate.ObjectReceipt, object, now); e != nil {
		return out, e
	}
	keyBytes := s.ArtifactKeys[candidate.ManifestKeyID]
	if len(candidate.ManifestKeyID) < 1 || len(candidate.ManifestKeyID) > 128 || len(candidate.ManifestSignature) != ed25519.SignatureSize {
		return out, ErrIntegrity
	}
	if artifact.Verify(candidate.Manifest, object.SHA256, candidate.ManifestKeyID, candidate.ManifestSignature, keyBytes) != nil {
		return out, ErrIntegrity
	}
	manifest, e := artifact.ParseManifest(candidate.Manifest)
	if e != nil {
		return out, ErrIntegrity
	}
	if manifest.ProjectID != c.ProjectID.String() || manifest.Environment != c.Environment || manifest.FunctionID != c.FunctionID.String() || manifest.SourceID != sourceID.String() || manifest.BuildID != c.BuildID.String() || manifest.RuntimeID != r.Key || manifest.RuntimeImageDigest != r.ImageDigest || manifest.AdapterDigest != r.AdapterDigest || manifest.OS != r.OS || manifest.Arch != r.Arch {
		return out, ErrIntegrity
	}
	files, _ := json.Marshal(manifest.Files)
	var verified ArtifactVerification
	if e = signedDecode(candidate.Verification, s.VerifierKeys, "superso.functions.verified-build-artifact/1", &verified); e != nil {
		return out, e
	}
	if !validTime(verified.IssuedAt, verified.ExpiresAt, now) || !validDigest(verified.EvidenceSHA256) || verified.ProjectID != c.ProjectID || verified.FunctionID != c.FunctionID || verified.BuildID != c.BuildID || verified.SourceID != sourceID || verified.JobID != c.JobID || verified.LeaseID != c.LeaseID || verified.WorkerID != c.WorkerID || verified.Environment != c.Environment || verified.Generation != c.Generation || verified.PolicyEpoch != c.PolicyEpoch || verified.ArtifactID != artifactID || verified.ArtifactSHA256 != object.SHA256 || verified.ManifestSHA256 != digest(candidate.Manifest) || verified.SourceSHA256 != source.SHA256 || verified.SourceManifestSHA256 != digest(sourceManifest) || verified.BuildProfileSHA256 != expectedProfile || verified.VerifiedFilesSHA256 != digest(files) {
		return out, ErrIntegrity
	}
	// Independent finishes for one function serialize version-number allocation
	// without upgrading the shared function authority lock held by WithLease.
	sum, _ := hex.DecodeString(digest([]byte("superso.functions.version-allocation/1:" + c.FunctionID.String())))
	// #nosec G115 -- wraparound is intended: hash bits used as an advisory lock key
	lock := int64(binary.BigEndian.Uint64(sum[:8]))
	if _, e = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, lock); e != nil {
		return out, e
	}
	now, e = dbNow(ctx, tx)
	if e != nil {
		return out, e
	}
	if !policy.ExpiresAt.After(now) || !objectReceipt.ExpiresAt.After(now) || !verified.ExpiresAt.After(now) {
		return out, ErrUnavailable
	}
	var current bool
	e = tx.QueryRowContext(ctx, `SELECT b.deadline_at>clock_timestamp() AND j.deadline_at>clock_timestamp() AND j.lease_expires_at>clock_timestamp() AND l.lease_expires_at>clock_timestamp() FROM functions_builds b JOIN functions_jobs j ON j.build_id=b.id JOIN functions_job_leases l ON l.id=j.lease_id WHERE b.id=$1 AND j.id=$2 AND l.id=$3`, c.BuildID, c.JobID, c.LeaseID).Scan(&current)
	if e != nil {
		return out, e
	}
	if !current {
		return out, ErrConflict
	}
	var retainedManifest, retainedSignature []byte
	var retainedKey sql.NullString
	e = tx.QueryRowContext(ctx, `SELECT id,object_id,number,signed_manifest,manifest_key_id,manifest_signature FROM functions_versions WHERE build_id=$1`, c.BuildID).Scan(&out.VersionID, &out.ObjectID, &out.Number, &retainedManifest, &retainedKey, &retainedSignature)
	if e == nil {
		if out.ObjectID != artifactID {
			return out, ErrConflict
		}
		// Legacy JSONB-only rows are unknown, not replayable signed versions. Never
		// adopt them or reconstruct canonical bytes from PostgreSQL JSONB encoding.
		if !retainedKey.Valid || retainedKey.String != candidate.ManifestKeyID || !bytes.Equal(retainedManifest, candidate.Manifest) || !bytes.Equal(retainedSignature, candidate.ManifestSignature) || artifact.Verify(retainedManifest, object.SHA256, retainedKey.String, retainedSignature, s.ArtifactKeys[retainedKey.String]) != nil {
			return out, ErrIntegrity
		}
		charge, err := ledger.Inspect(ctx, tx, scope, out.ObjectID)
		if err != nil {
			return out, ledgerError(err)
		}
		if charge.Object.Kind != "artifact" || charge.Object.State != "verified" || charge.Object.SHA256 != object.SHA256 || charge.Object.SizeBytes != object.SizeBytes || charge.Object.StorageKey != object.StorageKey || charge.Object.ManifestSHA256 == nil || *charge.Object.ManifestSHA256 != digest(retainedManifest) || charge.Object.SigningKeyID == nil || *charge.Object.SigningKeyID != retainedKey.String {
			return out, ErrIntegrity
		}
		if charge.State == "uncharged" {
			out.UnchargedStorageBytes = charge.Object.SizeBytes
		} else if charge.State != "charged" {
			return out, ErrIntegrity
		}
		out.StorageObjectIDs = []uuid.UUID{out.ObjectID}
		return out, nil
	}
	if !errors.Is(e, sql.ErrNoRows) {
		return out, e
	}
	var existingID uuid.UUID
	var existingSHA, existingManifest, existingStorageKey, state string
	var existingSize int64
	var existingSigningKey sql.NullString
	e = tx.QueryRowContext(ctx, `SELECT id,sha256,coalesce(manifest_sha256,''),storage_key,state,size_bytes,signing_key_id FROM functions_objects WHERE project_id=$1 AND environment=$2 AND kind='artifact' AND (id=$3 OR sha256=$4) FOR UPDATE`, c.ProjectID, c.Environment, artifactID, object.SHA256).Scan(&existingID, &existingSHA, &existingManifest, &existingStorageKey, &state, &existingSize, &existingSigningKey)
	if e == nil {
		if existingID != artifactID || existingSHA != object.SHA256 || existingSize != object.SizeBytes || existingStorageKey != object.StorageKey || (existingManifest != "" && existingManifest != digest(candidate.Manifest)) || (state != "verified" && state != "quarantined") || (existingSigningKey.Valid && existingSigningKey.String != candidate.ManifestKeyID) {
			return out, ErrIntegrity
		}
		if _, e = tx.ExecContext(ctx, `UPDATE functions_objects SET state='verified',manifest_sha256=$2,signing_key_id=$3,updated_at=clock_timestamp() WHERE id=$1`, artifactID, digest(candidate.Manifest), candidate.ManifestKeyID); e != nil {
			return out, e
		}
	} else if errors.Is(e, sql.ErrNoRows) {
		manifestHash := digest(candidate.Manifest)
		if e = ledger.InsertUncharged(ctx, tx, scope, accounting.Object{ID: artifactID, Kind: "artifact", SHA256: object.SHA256, StorageKey: object.StorageKey, State: "verified", SizeBytes: object.SizeBytes, ManifestSHA256: &manifestHash, SigningKeyID: &candidate.ManifestKeyID}); e != nil {
			return out, ledgerError(e)
		}
	} else {
		return out, e
	}
	if reserved.Charged != 0 {
		return out, ErrIntegrity
	}
	charge, err := ledger.Inspect(ctx, tx, scope, artifactID)
	if err != nil {
		return out, ledgerError(err)
	}
	switch charge.State {
	case "uncharged":
		out.UnchargedStorageBytes = object.SizeBytes
	case "charged":
		if !charge.Bytes.Valid || charge.Bytes.Int64 != object.SizeBytes {
			return out, ErrIntegrity
		}
	default:
		return out, ErrIntegrity
	}
	out.StorageObjectIDs = []uuid.UUID{artifactID}
	if e = tx.QueryRowContext(ctx, `SELECT coalesce(max(number),0)+1 FROM functions_versions WHERE function_id=$1`, c.FunctionID).Scan(&out.Number); e != nil {
		return out, e
	}
	out.ObjectID = artifactID
	e = tx.QueryRowContext(ctx, `INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest,signed_manifest,manifest_key_id,manifest_signature,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,clock_timestamp(),clock_timestamp()) RETURNING id`, c.ProjectID, c.Environment, c.FunctionID, c.BuildID, r.ID, artifactID, out.Number, candidate.Manifest, candidate.Manifest, candidate.ManifestKeyID, candidate.ManifestSignature).Scan(&out.VersionID)
	if e != nil {
		return out, e
	}
	metadata, _ := json.Marshal(struct {
		VersionID uuid.UUID `json:"version_id"`
		BuildID   uuid.UUID `json:"build_id"`
	}{out.VersionID, c.BuildID})
	_, e = tx.ExecContext(ctx, `INSERT INTO functions_audit(project_id,environment,actor_id,actor_type,action,resource_id,request_id,outcome,metadata,created_at,updated_at) VALUES($1,$2,$3,'worker','version.created',$4,$5,'succeeded',$6,clock_timestamp(),clock_timestamp())`, c.ProjectID, c.Environment, c.WorkerID.String(), out.VersionID, c.LeaseID, metadata)
	return out, e
}
