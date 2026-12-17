package buildplane

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/persistence"
	"testing"
)

type identityVerifier struct {
	base *fakeArtifactVerifier
	last ArtifactCandidate
}

func (v *identityVerifier) Verify(ctx context.Context, c BuildCompletion, id uuid.UUID) (ArtifactCandidate, error) {
	out, e := v.base.Verify(ctx, c, id)
	v.last = out
	return out, e
}
func versionIdentityFixture(t *testing.T) (*fixture, BuildCompletion, persistence.LeaseIdentity, []byte, uuid.UUID, *identityVerifier) {
	t.Helper()
	f := setup(t)
	source := f.validated(t)
	build, e := f.s.CreateBuild(context.Background(), f.p, f.function, source.ID, uuid.New())
	if e != nil {
		t.Fatal(e)
	}
	completion, identity, token := f.simulatedClaim(t, build)
	id := uuid.New()
	public, private, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	verifier := &identityVerifier{base: &fakeArtifactVerifier{f: f, source: source, artifactKey: private, verifierKey: f.verifierKey(t)}}
	f.s.ArtifactKeys = map[string]ed25519.PublicKey{"fixture-artifact": public}
	f.s.ArtifactVerifier = verifier
	return f, completion, identity, token, id, verifier
}
func TestSignedVersion010PersistsExactVerifiedIdentityAndReplay(t *testing.T) {
	f, c, identity, token, id, v := versionIdentityFixture(t)
	ctx := context.Background()
	fenced := persistence.New(f.s.DB)
	var first CommittedVersion
	if e := fenced.WithLease(ctx, identity, token, func(tx *sql.Tx) error { var e error; first, e = f.s.CommitVersion(ctx, tx, c, id); return e }); e != nil {
		t.Fatal(e)
	}
	original := v.last
	var payload, signature, jsonb []byte
	var key, sha, objectKey string
	if e := f.s.DB.QueryRow(`SELECT v.signed_manifest,v.manifest_key_id,v.manifest_signature,v.manifest,o.sha256,o.signing_key_id FROM functions_versions v JOIN functions_objects o ON o.id=v.object_id WHERE v.id=$1`, first.VersionID).Scan(&payload, &key, &signature, &jsonb, &sha, &objectKey); e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(payload, original.Manifest) || !bytes.Equal(signature, original.ManifestSignature) || key != original.ManifestKeyID || objectKey != key || artifact.Verify(payload, sha, key, signature, f.s.ArtifactKeys[key]) != nil {
		t.Fatal("already verified exact signed bytes/key/signature lost")
	}
	if bytes.Equal(payload, jsonb) {
		t.Fatal("fixture did not exercise PostgreSQL JSONB reencoding")
	}
	if _, e := artifact.ParseManifest(jsonb); e == nil {
		t.Fatal("JSONB reconstruction unexpectedly canonical; preserve exact proof fixture")
	}
	var replay CommittedVersion
	if e := fenced.WithLease(ctx, identity, token, func(tx *sql.Tx) error { var e error; replay, e = f.s.CommitVersion(ctx, tx, c, id); return e }); e != nil || replay.VersionID != first.VersionID || replay.Number != first.Number {
		t.Fatal("known identity replay", e)
	}
	var exact bool
	if e := f.s.DB.QueryRow(`SELECT (SELECT count(*)=1 FROM functions_versions WHERE build_id=$1) AND (SELECT count(*)=1 FROM functions_audit WHERE action='version.created' AND resource_id=$2)`, c.BuildID, first.VersionID).Scan(&exact); e != nil || !exact {
		t.Fatal("replay created another version/audit", e)
	}
}
func TestSignedVersion010ReplayNeverAdoptsUnknownOrInvalidIdentity(t *testing.T) {
	for _, mode := range []string{"legacy-unknown", "invalid-retained-signature", "wrong-object-key"} {
		t.Run(mode, func(t *testing.T) {
			f, c, identity, token, id, v := versionIdentityFixture(t)
			ctx := context.Background()
			candidate, e := v.Verify(ctx, c, id)
			if e != nil {
				t.Fatal(e)
			}
			var version uuid.UUID
			var receipt ObjectReceipt
			if e = json.Unmarshal(candidate.ObjectReceipt.Payload, &receipt); e != nil {
				t.Fatal(e)
			}
			if e = f.s.DB.QueryRow(`INSERT INTO functions_objects(id,project_id,environment,kind,storage_key,sha256,size_bytes,state,manifest_sha256,signing_key_id,storage_charge_state,storage_charged_bytes) SELECT $1,$2,'development','artifact',$3,$4,$7,'verified',$5,$6,'uncharged',0 RETURNING id`, id, f.p.ProjectID, receipt.Object.StorageKey, receipt.Object.SHA256, digest(candidate.Manifest), candidate.ManifestKeyID, receipt.Object.SizeBytes).Scan(&version); e != nil {
				t.Fatal(e)
			}
			var payload, signature []byte
			var key any
			if mode != "legacy-unknown" {
				payload = candidate.Manifest
				signature = bytes.Repeat([]byte{1}, 64)
				if mode == "wrong-object-key" {
					signature = candidate.ManifestSignature
				}
				key = candidate.ManifestKeyID
			}
			if e = f.s.DB.QueryRow(`INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest,signed_manifest,manifest_key_id,manifest_signature) SELECT project_id,environment,function_id,id,runtime_id,$2,1,$3,$4,$5,$6 FROM functions_builds WHERE id=$1 RETURNING id`, c.BuildID, id, candidate.Manifest, payload, key, signature).Scan(&version); e != nil {
				t.Fatal(e)
			}
			if mode == "wrong-object-key" {
				// This branch has a valid persisted signature and exact receipt metadata;
				// only the current object's signing-key identity is inconsistent.
				// Select it on INSERT above, since known version signatures are immutable.
				if _, e = f.s.DB.Exec(`UPDATE functions_objects SET signing_key_id='other-key' WHERE id=$1`, id); e != nil {
					t.Fatal(e)
				}
			}
			if e = persistence.New(f.s.DB).WithLease(ctx, identity, token, func(tx *sql.Tx) error { _, e := f.s.CommitVersion(ctx, tx, c, id); return e }); !errors.Is(e, ErrIntegrity) {
				t.Fatal("unknown/invalid retained identity adopted", mode, e)
			}
			if mode == "legacy-unknown" {
				var unknown bool
				if e = f.s.DB.QueryRow(`SELECT signed_manifest IS NULL AND manifest_key_id IS NULL AND manifest_signature IS NULL FROM functions_versions WHERE id=$1`, version).Scan(&unknown); e != nil || !unknown {
					t.Fatal("legacy proof backfilled", e)
				}
			}
		})
	}
}

func TestVersionVerifierAndGatewayPurposesAreIndependent(t *testing.T) {
	f, c, identity, token, id, v := versionIdentityFixture(t)
	ctx := context.Background()
	fenced := persistence.New(f.s.DB)
	commit := func() error {
		return fenced.WithLease(ctx, identity, token, func(tx *sql.Tx) error { _, e := f.s.CommitVersion(ctx, tx, c, id); return e })
	}
	verifier, gateway := v.base.verifierKey, f.g.key
	trusted := f.s.VerifierKeys
	for _, mode := range []string{"receipt-as-verifier", "verifier-as-receipt", "shared-under-alias", "missing"} {
		t.Run(mode, func(t *testing.T) {
			defer func() { v.base.verifierKey, f.g.key, f.s.VerifierKeys = verifier, gateway, trusted }()
			switch mode {
			case "receipt-as-verifier":
				v.base.verifierKey = gateway
			case "verifier-as-receipt":
				f.g.key = verifier
			case "shared-under-alias":
				f.s.VerifierKeys = map[string]ed25519.PublicKey{"fixture-key": trusted["fixture-key"], "alias": f.s.GatewayKeys["fixture-key"]}
			case "missing":
				f.s.VerifierKeys = nil
			}
			if e := commit(); !errors.Is(e, ErrUnavailable) {
				t.Fatal("role violation", e)
			}
			var n int
			if e := f.s.DB.QueryRow("SELECT count(*) FROM functions_versions WHERE build_id=$1", c.BuildID).Scan(&n); e != nil || n != 0 {
				t.Fatal("mutated version", e)
			}
		})
	}
	if e := commit(); e != nil {
		t.Fatal("independent keys", e)
	}
}

func TestIndependentVerifiers(t *testing.T) {
	type ring = map[string]ed25519.PublicKey
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	other, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if !IndependentVerifiers(ring{"same-id": pub}, ring{"same-id": other}) {
		t.Fatal("independent roles rejected")
	}
	for _, r := range []ring{nil, {}, {"": pub}, {"invalid": {1}}, {"zero": make([]byte, 32)}, {"one": pub, "alias": pub}, {"one": pub, "two": other}} {
		if IndependentVerifiers(r, ring{"alias-of-other": other}) {
			t.Fatal("invalid verifier trust accepted")
		}
	}
}
