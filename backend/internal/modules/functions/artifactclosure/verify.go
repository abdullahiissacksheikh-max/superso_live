package artifactclosure

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/json"
	"io"
	"time"

	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/buildplane"
)

func copyInspection(i Inspection) Inspection {
	out := i
	out.Manifest = bytes.Clone(i.Manifest)
	out.SBOM = bytes.Clone(i.SBOM)
	out.Provenance = bytes.Clone(i.Provenance)
	out.Parsed.Files = append([]artifact.FileRecord(nil), i.Parsed.Files...)
	out.files = i.files // only OpenFile's read-only views are exported
	return out
}
func signed(raw buildplane.Signed, keys map[string]ed25519.PublicKey, domain string, out any) error {
	key := keys[raw.KeyID]
	if len(raw.KeyID) < 1 || len(raw.KeyID) > 128 || len(key) != ed25519.PublicKeySize || len(raw.Payload) > 24<<10 || !ed25519.Verify(key, append([]byte(domain+"\x00"), raw.Payload...), raw.Signature) || canonical(raw.Payload, out, 24<<10) != nil {
		return ErrUnavailable
	}
	return nil
}
func fresh(issued, expires, now, deadline time.Time) bool {
	return !issued.IsZero() && !issued.After(now.Add(5*time.Second)) && expires.After(now) && expires.After(issued) && expires.Sub(issued) <= time.Minute && !expires.After(deadline)
}
func currentObject(o buildplane.ObjectReceipt, obj accounting.Object, sc Scope, now time.Time) bool {
	return !(o.Object.ID != obj.ID || o.Object.ProjectID != sc.Job.ProjectID || o.Object.Environment != sc.Job.Environment || o.Object.Kind != "artifact" || o.Object.SHA256 != obj.SHA256 || o.Object.SizeBytes != obj.SizeBytes || o.Object.StorageKey != obj.StorageKey || o.EncryptionProtocol != "superso.functions.envelope-aes256gcm/1" || !validDigest(o.EvidenceSHA256) || !o.ExpiresAt.After(now) || o.IssuedAt.After(now.Add(5*time.Second)) || !o.ExpiresAt.After(o.IssuedAt) || o.ExpiresAt.Sub(o.IssuedAt) > time.Hour)
}

// ReviewRequester receives only a checked, lease-bound reread. The issuer
// must still return all of the original independent scan and seal proofs.
type ReviewRequester interface {
	ReviewRequested() bool
	RequestReview(context.Context, Scope, accounting.Object, Inspection, buildplane.Signed, io.Reader, int64) error
}

func (s *Store) inspectAndSeal(ctx context.Context, tx *sql.Tx, sc Scope, obj accounting.Object, expected *Register) (buildplane.ArtifactCandidate, Inspection, error) {
	var empty buildplane.ArtifactCandidate
	var zero Inspection
	if !available(s.Scanner) || !available(s.Sealer) || s.Scanner.Database() != s.DB || s.Sealer.Database() != s.DB || len(s.ScanKeys) == 0 || !validDigest(s.ScanPolicySHA256) || s.Buildplane == nil || s.Buildplane.DB != s.DB || len(s.Buildplane.ArtifactKeys) == 0 || len(s.Buildplane.GatewayKeys) == 0 || !buildplane.IndependentVerifiers(s.Buildplane.VerifierKeys, s.Buildplane.GatewayKeys, s.Buildplane.ArtifactKeys, s.Buildplane.PolicyKeys, s.ScanKeys) {
		return empty, zero, ErrUnavailable
	}
	if e := s.current(ctx, tx, sc); e != nil {
		return empty, zero, e
	}
	logical, e := s.logical(ctx, tx, sc, &obj.ID)
	if e != nil {
		return empty, zero, e
	}
	raw, receipt, e := s.Publisher.ReadArtifact(ctx, tx, cleanScope(sc.Peer, sc.Job, sc.Lease), obj)
	if e != nil {
		return empty, zero, ErrUnavailable
	}
	defer clear(raw)
	if e = s.unchangedLogical(ctx, tx, sc, &obj.ID, logical); e != nil {
		return empty, zero, e
	}
	source, e := s.Publisher.ReadSource(ctx, tx, cleanScope(sc.Peer, sc.Job, sc.Lease))
	if e != nil {
		return empty, zero, ErrUnavailable
	}
	defer clear(source)
	if e = s.unchangedLogical(ctx, tx, sc, &obj.ID, logical); e != nil {
		return empty, zero, e
	}
	inspection, e := inspect(raw, source, sc)
	if e != nil {
		return empty, zero, ErrValidation
	}
	if expected != nil && (expected.SHA256 != obj.SHA256 || expected.SizeBytes != obj.SizeBytes || expected.ManifestSHA256 != artifact.Digest(inspection.Manifest) || expected.SBOMSHA256 != inspection.Parsed.SBOMSHA256) {
		return empty, zero, ErrConflict
	}
	if obj.SHA256 != artifact.Digest(raw) || obj.SizeBytes != int64(len(raw)) || (obj.ManifestSHA256 != nil && *obj.ManifestSHA256 != artifact.Digest(inspection.Manifest)) {
		return empty, zero, ErrConflict
	}
	if e = s.current(ctx, tx, sc); e != nil {
		return empty, zero, e
	}
	if request, ok := s.Scanner.(ReviewRequester); ok && request.ReviewRequested() {
		var original buildplane.ObjectReceipt
		observed, err := dbNow(ctx, tx)
		if err != nil || signed(receipt, s.Buildplane.GatewayKeys, "superso.functions.private-object/1", &original) != nil || !currentObject(original, obj, sc, observed) {
			return empty, zero, ErrUnavailable
		}
		if request.RequestReview(ctx, cleanScope(sc.Peer, sc.Job, sc.Lease), obj, copyInspection(inspection), cloneSigned(receipt), io.MultiReader(bytes.NewReader(source), bytes.NewReader(raw)), int64(len(source))) != nil {
			return empty, zero, ErrUnavailable
		}
		if e = s.unchangedLogical(ctx, tx, sc, &obj.ID, logical); e != nil {
			return empty, zero, e
		}
	}
	scan, e := s.Scanner.Scan(ctx, tx, cleanScope(sc.Peer, sc.Job, sc.Lease), obj, copyInspection(inspection))
	if e != nil {
		return empty, zero, ErrUnavailable
	}
	if e = s.unchangedLogical(ctx, tx, sc, &obj.ID, logical); e != nil {
		return empty, zero, e
	}
	now, e := dbNow(ctx, tx)
	if e != nil {
		return empty, zero, ErrUnavailable
	}
	var proof ScanReceipt
	if signed(scan, s.ScanKeys, "superso.functions.artifact-scan/1", &proof) != nil || proof.Schema != "superso.functions.artifact-scan/1" || proof.ProjectID != sc.Job.ProjectID || proof.BuildID != *sc.Job.BuildID || proof.JobID != sc.Job.ID || proof.LeaseID != sc.Lease.LeaseID || proof.ArtifactID != obj.ID || proof.Generation != sc.Lease.Generation || proof.PolicyEpoch != sc.Job.PolicyEpoch || proof.ArtifactSHA256 != obj.SHA256 || proof.ManifestSHA256 != artifact.Digest(inspection.Manifest) || proof.SBOMSHA256 != inspection.Parsed.SBOMSHA256 || proof.ProvenanceSHA256 != inspection.Parsed.ProvenanceSHA256 || proof.ProfileSHA256 != sc.Job.BuildProfile.Policy.Runtime.ProfileSHA256 || proof.PolicySHA256 != s.ScanPolicySHA256 || !validDigest(proof.EvidenceSHA256) || !fresh(proof.IssuedAt, proof.ExpiresAt, now, sc.Job.DeadlineAt) {
		return empty, zero, ErrUnavailable
	}
	if e = s.current(ctx, tx, sc); e != nil {
		return empty, zero, e
	}
	candidate, e := s.Sealer.Seal(ctx, tx, cleanScope(sc.Peer, sc.Job, sc.Lease), obj, copyInspection(inspection), cloneSigned(scan), cloneSigned(receipt))
	if e != nil {
		return empty, zero, ErrUnavailable
	}
	if e = s.unchangedLogical(ctx, tx, sc, &obj.ID, logical); e != nil {
		return empty, zero, e
	}
	if !bytes.Equal(candidate.Manifest, inspection.Manifest) || artifact.Verify(candidate.Manifest, obj.SHA256, candidate.ManifestKeyID, candidate.ManifestSignature, s.Buildplane.ArtifactKeys[candidate.ManifestKeyID]) != nil {
		return empty, zero, ErrUnavailable
	}
	// Require the sealer's independent native verification receipt to bind the
	// exact original physical ancestry, source, profile and inventory.
	var v buildplane.ArtifactVerification
	var o buildplane.ObjectReceipt
	var original provenance
	if json.Unmarshal(inspection.Provenance, &original) != nil {
		return empty, zero, ErrUnavailable
	}
	if signed(candidate.Verification, s.Buildplane.VerifierKeys, "superso.functions.verified-build-artifact/1", &v) != nil || signed(candidate.ObjectReceipt, s.Buildplane.GatewayKeys, "superso.functions.private-object/1", &o) != nil {
		return empty, zero, ErrUnavailable
	}
	now, e = dbNow(ctx, tx)
	if e != nil {
		return empty, zero, ErrUnavailable
	}
	files, _ := json.Marshal(inspection.Parsed.Files)
	if !currentObject(o, obj, sc, now) || v.BuildID != *sc.Job.BuildID || v.SourceID != *sc.Job.SourceID || v.FunctionID != sc.Job.FunctionID || v.ProjectID != sc.Job.ProjectID || v.JobID != sc.Job.ID || v.LeaseID != sc.Lease.LeaseID || v.WorkerID != sc.Peer.ID || v.Environment != sc.Job.Environment || v.Generation != sc.Lease.Generation || v.PolicyEpoch != sc.Job.PolicyEpoch || v.ArtifactID != obj.ID || v.ArtifactSHA256 != obj.SHA256 || v.ManifestSHA256 != artifact.Digest(inspection.Manifest) || v.SourceSHA256 != artifact.Digest(source) || v.SourceManifestSHA256 != original.Request.SourceManifestSHA256 || v.BuildProfileSHA256 != proof.ProfileSHA256 || v.VerifiedFilesSHA256 != artifact.Digest(files) || !validDigest(v.EvidenceSHA256) || !fresh(v.IssuedAt, v.ExpiresAt, now, sc.Job.DeadlineAt) {
		return empty, zero, ErrUnavailable
	}
	if e = s.unchangedLogical(ctx, tx, sc, &obj.ID, logical); e != nil {
		return empty, zero, e
	}
	return candidate, inspection, nil
}
func cloneSigned(s buildplane.Signed) buildplane.Signed {
	s.Payload = bytes.Clone(s.Payload)
	s.Signature = bytes.Clone(s.Signature)
	return s
}
