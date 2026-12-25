package deployments

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/artifact"
)

// ManifestIdentityDigest reads the exact retained canonical identity inside an
// already authorized native transaction. It is not an authorization or signature
// verifier: the qualified artifact provider must still verify current trust, and
// the worker consumer verifies the retained signature. Legacy NULL is unknown.
func ManifestIdentityDigest(ctx context.Context, tx *sql.Tx, project uuid.UUID, environment string, function, version uuid.UUID) (string, error) {
	if tx == nil {
		return "", ErrUnavailable
	}
	return manifestIdentity(ctx, tx, project, environment, function, version, true)
}

// ObservedManifestIdentity is the lock-free, read-only path for the
// independent observer, using the same query and validation (no FOR SHARE).
func ObservedManifestIdentity(ctx context.Context, q Queryer, project uuid.UUID, environment string, function, version uuid.UUID) (string, error) {
	return manifestIdentity(ctx, q, project, environment, function, version, false)
}

func manifestIdentity(ctx context.Context, q Queryer, project uuid.UUID, environment string, function, version uuid.UUID, lock bool) (string, error) {
	if q == nil || project == uuid.Nil || function == uuid.Nil || version == uuid.Nil {
		return "", ErrUnavailable
	}
	var raw []byte
	var known bool
	var build, source uuid.UUID
	var runtime, image, adapter, os, arch, objectManifest string
	lockRows := ""
	if lock {
		lockRows = " FOR SHARE OF v,b,s,r,o"
	}
	err := q.QueryRowContext(ctx, `SELECT CASE WHEN octet_length(v.signed_manifest) BETWEEN 1 AND 1048576 THEN v.signed_manifest END,
	 coalesce(octet_length(v.manifest_signature)=64 AND octet_length(v.manifest_key_id) BETWEEN 1 AND 128
	 AND v.manifest_key_id=o.signing_key_id AND convert_from(v.signed_manifest,'UTF8')::jsonb=v.manifest,false),
	 b.id,b.source_id,r.runtime_key,r.image_digest,r.adapter_digest,r.os,r.arch,coalesce(o.manifest_sha256,'')
	 FROM functions_versions v
	 JOIN functions_builds b ON b.id=v.build_id AND b.project_id=v.project_id AND b.environment=v.environment AND b.function_id=v.function_id AND b.runtime_id=v.runtime_id
	 JOIN functions_sources s ON s.id=b.source_id AND s.project_id=b.project_id AND s.environment=b.environment AND s.function_id=b.function_id
	 JOIN functions_runtimes r ON r.id=v.runtime_id
	 JOIN functions_objects o ON o.id=v.object_id AND o.project_id=v.project_id AND o.environment=v.environment AND o.kind='artifact'
	 WHERE v.id=$1 AND v.project_id=$2 AND v.environment=$3 AND v.function_id=$4
`+lockRows, version, project, environment, function).Scan(&raw, &known, &build, &source, &runtime, &image, &adapter, &os, &arch, &objectManifest)
	if err != nil || !known {
		return "", ErrUnavailable
	}
	manifest, err := artifact.ParseManifest(raw)
	if err != nil || manifest.ProjectID != project.String() || manifest.Environment != environment || manifest.FunctionID != function.String() || manifest.BuildID != build.String() || manifest.SourceID != source.String() || manifest.RuntimeID != runtime || manifest.RuntimeImageDigest != image || manifest.AdapterDigest != adapter || manifest.OS != os || manifest.Arch != arch || digest(raw) != objectManifest {
		return "", ErrUnavailable
	}
	return digest(raw), nil
}
