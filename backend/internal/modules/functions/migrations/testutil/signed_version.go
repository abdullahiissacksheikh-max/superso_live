package testutil

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/artifact"
)

// SignedVersion seeds explicit simulated artifact metadata with a real canonical
// manifest/signature for isolated readiness/profile tests. It does not build or
// execute an archive, qualify a host, or adopt a historical unknown version.
func SignedVersion(t *testing.T, db *sql.DB, project, function, build, runtime, object uuid.UUID, number int) uuid.UUID {
	t.Helper()
	var source uuid.UUID
	var environment, key, image, adapter, os, arch, objectSHA string
	err := db.QueryRow(`SELECT b.source_id,b.environment,r.runtime_key,r.image_digest,r.adapter_digest,r.os,r.arch,o.sha256
	 FROM functions_builds b JOIN functions_runtimes r ON r.id=b.runtime_id JOIN functions_objects o ON o.id=$5 AND o.project_id=b.project_id AND o.environment=b.environment
	 WHERE b.id=$1 AND b.project_id=$2 AND b.function_id=$3 AND b.runtime_id=$4`, build, project, function, runtime, object).Scan(&source, &environment, &key, &image, &adapter, &os, &arch, &objectSHA)
	if err != nil {
		t.Fatal(err)
	}
	content := sha256.Sum256([]byte("trusted static fixture; never executed"))
	sha := hex.EncodeToString(content[:])
	manifest, err := artifact.CanonicalManifest(artifact.Manifest{Protocol: "superso.functions/1", ProjectID: project.String(), Environment: environment, FunctionID: function.String(), SourceID: source.String(), BuildID: build.String(), RuntimeID: key, RuntimeImageDigest: image, AdapterDigest: adapter, OS: os, Arch: arch, EntryPoint: "handler.mjs", Files: []artifact.FileRecord{{Path: "handler.mjs", SHA256: sha, SizeBytes: 1}}, SBOMSHA256: sha, ProvenanceSHA256: sha})
	if err != nil {
		t.Fatal(err)
	}
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	const signer = "fixture-version-proof"
	signature, err := artifact.Sign(manifest, objectSHA, signer, private)
	if err != nil || artifact.Verify(manifest, objectSHA, signer, signature, public) != nil {
		t.Fatal("fixture canonical signature", err)
	}
	clear(private)
	hash := sha256.Sum256(manifest)
	if _, err = db.Exec(`UPDATE functions_objects SET manifest_sha256=$2,signing_key_id=$3 WHERE id=$1`, object, hex.EncodeToString(hash[:]), signer); err != nil {
		t.Fatal(err)
	}
	var id uuid.UUID
	err = db.QueryRow(`INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest,signed_manifest,manifest_key_id,manifest_signature) VALUES($1,$2,$3,$4,$5,$6,$7,convert_from($8::bytea,'UTF8')::jsonb,$8::bytea,$9,$10) RETURNING id`, project, environment, function, build, runtime, object, number, manifest, signer, signature).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}
