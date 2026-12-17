package deployments

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestReadinessCanonicalRetainedManifestIdentityInSignedProfile(t *testing.T) {
	f := newFixture(t)
	var payload, projection []byte
	if err := f.s.DB.QueryRow(`SELECT signed_manifest,manifest FROM functions_versions WHERE id=$1`, f.version).Scan(&payload, &projection); err != nil {
		t.Fatal(err)
	}
	mapEncoding, err := canonicalJSON(projection)
	if err != nil || digest(mapEncoding) == digest(payload) {
		t.Fatal("fixture must distinguish JSONB map encoding from original signed bytes", err)
	}
	d := f.prepare(t)
	var encoded []byte
	var hash string
	if err = f.s.DB.QueryRow(`SELECT readiness_profile,readiness_profile_digest FROM functions_deployments WHERE id=$1`, d.ID).Scan(&encoded, &hash); err != nil {
		t.Fatal(err)
	}
	profile, err := ParseRecordedProfile(encoded, hash, f.s.ProfileKeys)
	if err != nil || profile.Candidate.ManifestSHA256 != digest(payload) {
		t.Fatal("profile did not retain exact original manifest identity", err)
	}
}

func TestReadinessCurrentCandidateRecheckedAfterQualification(t *testing.T) {
	for _, mode := range []string{"object-digest", "configuration", "policy-epoch"} {
		t.Run(mode, func(t *testing.T) {
			f := newFixture(t)
			snapshot := func() string {
				var value string
				if err := f.s.DB.QueryRow(`SELECT jsonb_build_array(
				 (SELECT to_jsonb(f) FROM functions_functions f WHERE id=$1),
				 (SELECT to_jsonb(c) FROM functions_configurations c WHERE id=$2),
				 (SELECT to_jsonb(o) FROM functions_objects o JOIN functions_versions v ON v.object_id=o.id WHERE v.id=$3))::text`, f.fid, f.config, f.version).Scan(&value); err != nil {
					t.Fatal(err)
				}
				return value
			}
			before := snapshot()
			base := f.s.Validator
			f.s.Validator = validatorFunc(func(ctx context.Context, tx *sql.Tx, c Candidate) (Signed, error) {
				receipt, err := base.Validate(ctx, tx, c)
				if err != nil {
					return Signed{}, err
				}
				switch mode {
				case "object-digest":
					_, err = tx.ExecContext(ctx, `UPDATE functions_objects SET sha256=repeat('1',64) WHERE id=$1`, c.ArtifactID)
				case "configuration":
					_, err = tx.ExecContext(ctx, `UPDATE functions_configurations SET environment_variables='{"CHANGED":"yes"}' WHERE id=$1`, c.ConfigurationID)
				case "policy-epoch":
					_, err = tx.ExecContext(ctx, `UPDATE functions_functions SET policy_epoch=policy_epoch+1 WHERE id=$1`, c.FunctionID)
				}
				return receipt, err
			})
			if _, err := f.s.Prepare(context.Background(), f.p, f.fid, uuid.New(), Create{f.version, f.config}); !errors.Is(err, ErrUnavailable) {
				t.Fatal("changed current candidate admitted", err)
			}
			if snapshot() != before {
				t.Fatal("qualification mutation committed")
			}
		})
	}
}

func TestReadinessUnknownOrMismatchedRetainedIdentityNeverAdmitted(t *testing.T) {
	for _, mode := range []string{"legacy-unknown", "other-build-proof", "object-manifest", "object-key"} {
		t.Run(mode, func(t *testing.T) {
			f := newFixture(t)
			version := f.version
			if mode == "legacy-unknown" || mode == "other-build-proof" {
				var build uuid.UUID
				if err := f.s.DB.QueryRow(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) SELECT b.project_id,b.environment,b.function_id,b.source_id,b.runtime_id,'succeeded',clock_timestamp()+interval '1 minute' FROM functions_builds b JOIN functions_versions v ON v.build_id=b.id WHERE v.id=$1 RETURNING id`, f.version).Scan(&build); err != nil {
					t.Fatal(err)
				}
				proof := "NULL,NULL,NULL"
				if mode == "other-build-proof" {
					proof = "signed_manifest,manifest_key_id,manifest_signature"
				}
				if err := f.s.DB.QueryRow(`INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest,signed_manifest,manifest_key_id,manifest_signature) SELECT project_id,environment,function_id,$2,runtime_id,object_id,2,manifest,`+proof+` FROM functions_versions WHERE id=$1 RETURNING id`, f.version, build).Scan(&version); err != nil {
					t.Fatal(err)
				}
			} else {
				field := "manifest_sha256"
				value := digest([]byte("different native object manifest"))
				if mode == "object-key" {
					field, value = "signing_key_id", "different-key"
				}
				if _, err := f.s.DB.Exec(`UPDATE functions_objects SET `+field+`=$2 WHERE id=(SELECT object_id FROM functions_versions WHERE id=$1)`, f.version, value); err != nil {
					t.Fatal(err)
				}
			}
			_, err := f.s.Prepare(context.Background(), f.p, f.fid, uuid.New(), Create{version, f.config})
			if !errors.Is(err, ErrUnavailable) {
				t.Fatal("unknown/mismatched original identity admitted", err)
			}
			var empty bool
			if err = f.s.DB.QueryRow(`SELECT NOT EXISTS(SELECT 1 FROM functions_deployments WHERE project_id=$1) AND NOT EXISTS(SELECT 1 FROM functions_jobs WHERE project_id=$1)`, f.p.ProjectID).Scan(&empty); err != nil || !empty {
				t.Fatal("failed preparation created durable work", empty, err)
			}
		})
	}
}
