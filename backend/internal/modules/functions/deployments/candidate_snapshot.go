package deployments

import (
	"context"
	"database/sql"
)

// candidateSnapshot brackets qualified validator IO without acquiring quota or
// physical-resource locks after artifact locks. The existing project UPDATE lock
// serializes legitimate native mutations. Full row identities are hashed inside
// SQL, so large proof/encrypted envelopes are not copied into a wire projection.
func candidateSnapshot(ctx context.Context, tx *sql.Tx, c Candidate) (string, error) {
	var snapshot string
	var reservations int
	err := tx.QueryRowContext(ctx, `WITH rs AS (
	 SELECT * FROM functions_reservations WHERE project_id=$1 AND environment=$2 AND settled_at IS NULL ORDER BY id LIMIT 1001
	) SELECT encode(sha256(convert_to(jsonb_build_object(
	 'project',(SELECT sha256(convert_to(to_jsonb(p)::text,'UTF8')) FROM projects p WHERE id=$1),
	 'owner',(SELECT jsonb_build_array(a.id,a.status) FROM admins a JOIN projects p ON p.developer_id=a.id WHERE p.id=$1),
	 'function',(SELECT sha256(convert_to(to_jsonb(f)::text,'UTF8')) FROM functions_functions f WHERE id=$3 AND project_id=$1 AND environment=$2),
	 'version',(SELECT sha256(convert_to(to_jsonb(v)::text,'UTF8')) FROM functions_versions v WHERE id=$4 AND project_id=$1 AND environment=$2 AND function_id=$3),
	 'build',(SELECT sha256(convert_to(to_jsonb(b)::text,'UTF8')) FROM functions_builds b JOIN functions_versions v ON v.build_id=b.id WHERE v.id=$4),
	 'source',(SELECT sha256(convert_to(to_jsonb(s)::text,'UTF8')) FROM functions_sources s JOIN functions_builds b ON b.source_id=s.id JOIN functions_versions v ON v.build_id=b.id WHERE v.id=$4),
	 'source_object',(SELECT sha256(convert_to(to_jsonb(o)::text,'UTF8')) FROM functions_objects o JOIN functions_sources s ON s.object_id=o.id JOIN functions_builds b ON b.source_id=s.id JOIN functions_versions v ON v.build_id=b.id WHERE v.id=$4),
	 'runtime',(SELECT sha256(convert_to(to_jsonb(r)::text,'UTF8')) FROM functions_runtimes r JOIN functions_versions v ON v.runtime_id=r.id WHERE v.id=$4),
	 'artifact',(SELECT sha256(convert_to(to_jsonb(o)::text,'UTF8')) FROM functions_objects o WHERE id=$5 AND project_id=$1 AND environment=$2),
	 'configuration',(SELECT sha256(convert_to(to_jsonb(cfg)::text,'UTF8')) FROM functions_configurations cfg WHERE id=$6 AND project_id=$1 AND environment=$2 AND function_id=$3),
	 'grants',coalesce((SELECT jsonb_agg(encode(sha256(convert_to(to_jsonb(g)::text,'UTF8')),'hex') ORDER BY g.id) FROM functions_grants g WHERE configuration_id=$6),'[]'::jsonb),
	 'references',coalesce((SELECT jsonb_agg(jsonb_build_array(
	   sha256(convert_to(to_jsonb(ref)::text,'UTF8')),
	   sha256(convert_to(to_jsonb(secret)::text,'UTF8')),
	   sha256(convert_to(to_jsonb(version)::text,'UTF8'))) ORDER BY ref.id)
	   FROM functions_secret_refs ref LEFT JOIN functions_secrets secret ON secret.id=ref.secret_id
	   LEFT JOIN functions_secret_versions version ON version.id=ref.version_id WHERE ref.configuration_id=$6),'[]'::jsonb),
	 'quota',(SELECT sha256(convert_to(to_jsonb(q)::text,'UTF8')) FROM functions_quotas q WHERE project_id=$1),
	 'reservations',coalesce((SELECT jsonb_agg(encode(sha256(convert_to(to_jsonb(rs)::text,'UTF8')),'hex') ORDER BY rs.id) FROM rs),'[]'::jsonb)
	)::text,'UTF8')),'hex'),(SELECT count(*) FROM rs)`, c.ProjectID, c.Environment, c.FunctionID, c.VersionID, c.ArtifactID, c.ConfigurationID).Scan(&snapshot, &reservations)
	if err != nil || !validDigest(snapshot) || reservations > 1000 {
		return "", ErrUnavailable
	}
	return snapshot, nil
}
