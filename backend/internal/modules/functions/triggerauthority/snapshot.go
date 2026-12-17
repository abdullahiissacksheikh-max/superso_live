package triggerauthority

import (
	"context"
	"database/sql"
)

// NativeSnapshot returns only a SQL digest. Full immutable authority/charge/quota
// state fences EVERY external policy/cipher callback. Secret envelopes are hashed
// inside SQL, never returned as ciphertext or plaintext.
func NativeSnapshot(ctx context.Context, tx *sql.Tx, p Proof) (string, error) {
	if tx == nil {
		return "", ErrUnavailable
	}
	var hash sql.NullString
	var refs, grants, reservations int
	err := tx.QueryRowContext(ctx, `WITH rs AS(SELECT * FROM functions_reservations WHERE project_id=$1 AND environment=$2 AND settled_at IS NULL ORDER BY id LIMIT 1001), cfg AS(SELECT * FROM functions_configurations WHERE id=$3), refs AS(SELECT * FROM functions_secret_refs WHERE configuration_id=$3 ORDER BY id LIMIT 21), grants AS(SELECT * FROM functions_grants WHERE configuration_id=$3 ORDER BY id LIMIT 21),
 data AS(SELECT jsonb_build_object(
 'project',(SELECT jsonb_build_array(id,environment,status,is_archived) FROM projects WHERE id=$1),
 'delete',(SELECT count(*) FROM functions_operations WHERE project_id=$1 AND kind='internal_project_delete'),
 'function',(SELECT to_jsonb(f) FROM functions_functions f WHERE id=$4),
 'trigger',(SELECT to_jsonb(t) FROM functions_triggers t WHERE id=$5),
 'schedule',(SELECT to_jsonb(s) FROM functions_schedules s WHERE trigger_id=$5),
 'deliveries',(SELECT jsonb_agg(to_jsonb(d) ORDER BY id) FROM (SELECT * FROM functions_deliveries WHERE execution_id=$6 ORDER BY id LIMIT 2)d),
 'execution',(SELECT to_jsonb(e) FROM functions_executions e WHERE id=$6),
 'jobs',(SELECT jsonb_agg(to_jsonb(j) ORDER BY id) FROM (SELECT * FROM functions_jobs WHERE execution_id=$6 ORDER BY id LIMIT 2)j),
 'configuration',(SELECT to_jsonb(cfg) FROM cfg),
 'deployment',(SELECT to_jsonb(d) FROM functions_deployments d WHERE id=$7),
 'version',(SELECT (to_jsonb(v)-'signed_manifest'-'manifest_signature')||jsonb_build_object('manifest_length',octet_length(v.signed_manifest),'manifest_sha',encode(sha256(v.signed_manifest),'hex'),'signature_sha',encode(sha256(v.manifest_signature),'hex')) FROM functions_versions v JOIN functions_deployments d ON d.version_id=v.id WHERE d.id=$7),
 'runtime',(SELECT to_jsonb(r) FROM functions_runtimes r JOIN functions_versions v ON v.runtime_id=r.id JOIN functions_deployments d ON d.version_id=v.id WHERE d.id=$7),
 'artifact',(SELECT to_jsonb(o) FROM functions_objects o JOIN functions_versions v ON v.object_id=o.id JOIN functions_deployments d ON d.version_id=v.id WHERE d.id=$7),
 'input',(SELECT to_jsonb(o) FROM functions_objects o WHERE id=$8),
 'grants',coalesce((SELECT jsonb_agg(to_jsonb(grants) ORDER BY id) FROM grants),'[]'::jsonb),
 'refs',coalesce((SELECT jsonb_agg(jsonb_build_array(to_jsonb(refs),to_jsonb(s),(to_jsonb(v)-'ciphertext'-'nonce'-'wrapped_key')||jsonb_build_object('ciphertext_sha',encode(sha256(v.ciphertext),'hex'),'ciphertext_len',octet_length(v.ciphertext),'nonce_sha',encode(sha256(v.nonce),'hex'),'wrapped_sha',encode(sha256(v.wrapped_key),'hex'))) ORDER BY refs.id) FROM refs LEFT JOIN functions_secrets s ON s.id=refs.secret_id LEFT JOIN functions_secret_versions v ON v.id=refs.version_id),'[]'::jsonb),
 'quota',(SELECT to_jsonb(q) FROM functions_quotas q WHERE project_id=$1),
 'reservations',coalesce((SELECT jsonb_agg(to_jsonb(rs) ORDER BY id) FROM rs),'[]'::jsonb))::text AS body)
 SELECT CASE WHEN octet_length(body)<=2097152 THEN encode(sha256(convert_to(body,'UTF8')),'hex') ELSE NULL END,(SELECT count(*) FROM refs),(SELECT count(*) FROM grants),(SELECT count(*) FROM rs) FROM data`, p.ProjectID, p.Environment, p.ConfigurationID, p.FunctionID, p.TriggerID, p.ExecutionID, p.DeploymentID, p.InputObjectID).Scan(&hash, &refs, &grants, &reservations)
	if err != nil || !hash.Valid || !digestRE.MatchString(hash.String) || refs > 20 || grants > 20 || reservations > 1000 {
		return "", ErrUnavailable
	}
	return hash.String, nil
}
