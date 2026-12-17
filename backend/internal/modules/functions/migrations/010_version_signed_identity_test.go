package migrations

import (
	"bytes"
	_ "embed"
	"github.com/google/uuid"
	"path/filepath"
	"strings"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"testing"
)

//go:embed 010_version_signed_identity.sql
var versionSignedIdentityTestSQL string

func TestVersionIdentity010PreservesUnknownAndBoundsKnownProjection(t *testing.T) {
	// Seed a genuine pre010 database so the forward migration must preserve
	// historical JSONB-only versions without manufacturing signed identities.
	f := usageSetupRegistry(t, All[:9])
	var legacy uuid.UUID
	if e := f.db.QueryRow(`SELECT id FROM functions_versions WHERE function_id=$1`, f.function).Scan(&legacy); e != nil {
		t.Fatal(e)
	}
	if _, e := f.db.Exec(versionSignedIdentityTestSQL); e != nil {
		t.Fatal(e)
	}
	var unknown bool
	if e := f.db.QueryRow(`SELECT signed_manifest IS NULL AND manifest_key_id IS NULL AND manifest_signature IS NULL FROM functions_versions WHERE id=$1`, legacy).Scan(&unknown); e != nil || !unknown {
		t.Fatal("migration manufactured legacy signature", unknown, e)
	}
	if _, e := f.db.Exec(`UPDATE functions_versions SET signed_manifest=convert_to(manifest::text,'UTF8'),manifest_key_id='test-key',manifest_signature=decode(repeat('ab',64),'hex') WHERE id=$1`, legacy); e == nil {
		t.Fatal("legacy unknown adopted through update")
	}
	insert := func(payload []byte, key any, sig []byte) error {
		tx, e := f.db.Begin()
		if e != nil {
			return e
		}
		defer tx.Rollback()
		var build uuid.UUID
		if e = tx.QueryRow(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) SELECT project_id,environment,function_id,source_id,runtime_id,'succeeded',clock_timestamp()+interval '1 hour' FROM functions_builds WHERE id=$1 RETURNING id`, f.build).Scan(&build); e != nil {
			return e
		}
		_, e = tx.Exec(`INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest,signed_manifest,manifest_key_id,manifest_signature) SELECT project_id,environment,function_id,$2,runtime_id,object_id,2,'{"known":true}',$3,$4,$5 FROM functions_versions WHERE id=$1`, legacy, build, payload, key, sig)
		if e != nil {
			return e
		}
		return tx.Commit()
	}
	sig := bytes.Repeat([]byte{0xab}, 64)
	for _, x := range []struct {
		name    string
		payload []byte
		key     any
		sig     []byte
	}{
		{"partial", []byte(`{"known":true}`), nil, sig}, {"empty-payload", []byte{}, "test", sig}, {"large", bytes.Repeat([]byte{' '}, 1048577), "test", sig}, {"empty-key", []byte(`{"known":true}`), "", sig}, {"long-key", []byte(`{"known":true}`), string(bytes.Repeat([]byte{'k'}, 129)), sig}, {"signature-length", []byte(`{"known":true}`), "test", sig[:63]}, {"projection", []byte(`{"known":false}`), "test", sig}, {"invalid-json", []byte(`broken`), "test", sig}, {"invalid-utf8", []byte{255}, "test", sig},
	} {
		t.Run(x.name, func(t *testing.T) {
			if e := insert(x.payload, x.key, x.sig); e == nil {
				t.Fatal("invalid known shape accepted")
			}
		})
	}
	if e := insert([]byte(`{"known":true}`), "test-key", sig); e != nil {
		t.Fatal("bounded known shape denied", e)
	}
	var known uuid.UUID
	if e := f.db.QueryRow(`SELECT id FROM functions_versions WHERE function_id=$1 AND signed_manifest IS NOT NULL`, f.function).Scan(&known); e != nil {
		t.Fatal(e)
	}
	for _, set := range []string{`signed_manifest=NULL,manifest_key_id=NULL,manifest_signature=NULL`, `manifest_key_id='changed'`, `manifest_signature=decode(repeat('cd',64),'hex')`, `manifest='{"known":false}'`, `object_id=uuid_generate_v4()`} {
		if _, e := f.db.Exec(`UPDATE functions_versions SET `+set+` WHERE id=$1`, known); e == nil {
			t.Fatal("known identity rewritten", set)
		}
	}
	// Scope is narrow: unrelated metadata timestamp updates retain identity, and
	// historical unknown manifests retain their old mutation semantics.
	if _, e := f.db.Exec(`UPDATE functions_versions SET updated_at=clock_timestamp() WHERE id=$1`, known); e != nil {
		t.Fatal(e)
	}
	if _, e := f.db.Exec(`UPDATE functions_versions SET manifest='{"legacy":"still unknown"}' WHERE id=$1`, legacy); e != nil {
		t.Fatal("broadened legacy immutability", e)
	}
	// Restore the actual schema/data into a second database in this fixture's
	// owned cluster, preserving unknown and exact bytes without reconstruction.
	var socket string
	if e := f.db.QueryRow(`SHOW unix_socket_directories`).Scan(&socket); e != nil {
		t.Fatal(e)
	}
	dump := filepath.Join(t.TempDir(), "version-identity.sql")
	for _, step := range []struct {
		name string
		args []string
	}{
		{"pg_dump", []string{"-h", socket, "-d", "postgres", "-f", dump}},
		{"createdb", []string{"-h", socket, "version_identity_restore"}},
		{"psql", []string{"-h", socket, "-d", "version_identity_restore", "-v", "ON_ERROR_STOP=1", "-f", dump}},
	} {
		if out, e := testutil.Command(step.name, step.args...).CombinedOutput(); e != nil {
			t.Fatalf("owned restore %s: %v %s", step.name, e, out)
		}
	}
	query := `SELECT count(*)=2 AND count(signed_manifest)=1 AND bool_or(signed_manifest=convert_to('{"known":true}','UTF8') AND manifest_key_id='test-key' AND manifest_signature=decode(repeat('ab',64),'hex')) FROM functions_versions`
	out, e := testutil.Command("psql", "-h", socket, "-d", "version_identity_restore", "-At", "-v", "ON_ERROR_STOP=1", "-c", query).CombinedOutput()
	if e != nil || strings.TrimSpace(string(out)) != "t" {
		t.Fatal("restore lost exact signed identity/legacyUNKNOWN", e)
	}
	if _, e = testutil.Command("psql", "-h", socket, "-d", "version_identity_restore", "-v", "ON_ERROR_STOP=1", "-c", `UPDATE functions_versions SET manifest_key_id='changed' WHERE signed_manifest IS NOT NULL`).CombinedOutput(); e == nil {
		t.Fatal("restore lost known identity immutability")
	}

}
