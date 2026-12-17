package workerengine

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/google/uuid"
	"reflect"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"sync/atomic"
)

type assignmentScopeKey struct{}
type assignmentScope struct {
	db      *sql.DB
	tx      *sql.Tx
	peer    Peer
	job     Job
	lease   Lease
	active  atomic.Bool
	trigger bool
}

// AssignmentLease is trusted Go-only original lease context, never wire proof.
// Only the engine writes its marker. The database/transaction/peer/job and active
// lifetime must all match; callers receive a detached original lease snapshot.
func AssignmentLease(ctx context.Context, tx *sql.Tx, db *sql.DB, p Peer, j Job) (Lease, error) {
	b, ok := ctx.Value(assignmentScopeKey{}).(*assignmentScope)
	if !ok || b == nil || !b.active.Load() || ctx.Err() != nil || tx == nil || db == nil || b.tx != tx || b.db != db || b.peer != p || !reflect.DeepEqual(b.job, j) {
		return Lease{}, ErrUnavailable
	}
	return cloneLease(b.lease), nil
}

// AssignmentSnapshot is only available inside the original engine callback.
// No body, original sealed reply, secret envelope or lease token is returned.
func AssignmentSnapshot(ctx context.Context, tx *sql.Tx, db *sql.DB, p Peer, j Job) (string, error) {
	l, err := AssignmentLease(ctx, tx, db, p, j)
	if err != nil {
		return "", err
	}
	return assignmentNativeSnapshot(ctx, tx, p, j.ID, l.LeaseID)
}
func (s *Store) withAssignmentAuthority(ctx context.Context, p Peer, job uuid.UUID, proof Proof, fn func(context.Context, *sql.Tx, Job, Lease) error) error {
	guard := func(ctx context.Context, tx *sql.Tx) (string, error) {
		return assignmentNativeSnapshot(ctx, tx, p, job, proof.LeaseID)
	}
	return s.withCustodyAuthorityChecked(ctx, p, job, proof, false, guard, func(ctx context.Context, tx *sql.Tx, j Job, l Lease) error {
		trigger := j.ActorType == "trigger" && j.Kind == "execution"
		if trigger && !TriggerAuthorized(ctx, tx, j) {
			return ErrDenied
		}
		b := &assignmentScope{trigger: trigger, db: s.DB, tx: tx, peer: p, job: cloneJob(j), lease: cloneLease(l)}
		b.active.Store(true)
		defer b.active.Store(false)
		if err := fn(context.WithValue(ctx, assignmentScopeKey{}, b), tx, cloneJob(j), cloneLease(l)); err != nil {
			return err
		}
		return nil
	})
}

// assignmentNativeSnapshot runs after project/quota locks. Lock native resource,
// worker and physical rows in the same order as resolveTx, before any provider
// callback. Authentication still ALWAYS uses the original resolveTx afterwards.
func assignmentNativeSnapshot(ctx context.Context, tx *sql.Tx, p Peer, job, lease uuid.UUID) (string, error) {
	j, err := loadJob(ctx, tx, job)
	if err != nil {
		return "", err
	}
	if _, err = peer(ctx, tx, p, true); err != nil {
		return "", err
	}
	var locked uuid.UUID
	if err = tx.QueryRowContext(ctx, `SELECT l.id FROM functions_job_leases l JOIN functions_jobs j ON j.id=l.job_id WHERE l.id=$1 AND j.id=$2 AND l.worker_id=$3 FOR UPDATE OF l,j`, lease, job, p.ID).Scan(&locked); err != nil {
		return "", ErrStale
	}
	actorState := "not-application"
	if j.Kind == "execution" && j.ActorType == "application" {
		if j.ActorKeyID == nil {
			return "", ErrUnavailable
		}
		if tx.QueryRowContext(ctx, `SELECT encode(sha256(convert_to(jsonb_build_array(id,project_id,permissions,trusted_server,is_active,expires_at)::text,'UTF8')),'hex') FROM api_keys WHERE id=$1 AND project_id=$2`, j.ActorKeyID, j.ProjectID).Scan(&actorState) != nil {
			return "", ErrUnavailable
		}
		if j.SubjectID != nil && *j.SubjectID != "" {
			uid, err := uuid.Parse(*j.SubjectID)
			if err != nil {
				return "", ErrUnavailable
			}
			var subjectState string
			if tx.QueryRowContext(ctx, `SELECT encode(sha256(convert_to(jsonb_build_array(id,project_id,disabled,deleted_at)::text,'UTF8')),'hex') FROM auth_users WHERE id=$1 AND project_id=$2`, uid, j.ProjectID).Scan(&subjectState) != nil {
				return "", ErrUnavailable
			}
			actorState += subjectState
		}
	}
	var snapshot sql.NullString
	var refs, grants, reservations int
	err = tx.QueryRowContext(ctx, `WITH j AS (SELECT * FROM functions_jobs WHERE id=$1),
 l AS (SELECT * FROM functions_job_leases WHERE id=$2 AND job_id=$1 AND worker_id=$3),
 e AS (SELECT e.* FROM functions_executions e JOIN j ON j.execution_id=e.id),
 d AS (SELECT d.* FROM functions_deployments d JOIN j ON d.id=coalesce(j.deployment_id,(SELECT deployment_id FROM e))),
 v AS (SELECT v.* FROM functions_versions v JOIN d ON d.version_id=v.id),
 b AS (SELECT b.* FROM functions_builds b JOIN j ON b.id=coalesce(j.build_id,(SELECT build_id FROM v))),
 source AS (SELECT s.* FROM functions_sources s JOIN b ON b.source_id=s.id),
 cfg AS (SELECT c.* FROM functions_configurations c JOIN d ON d.configuration_id=c.id),
 refs AS (SELECT r.* FROM functions_secret_refs r JOIN cfg ON cfg.id=r.configuration_id ORDER BY r.id LIMIT 21),
 grants AS (SELECT g.* FROM functions_grants g JOIN cfg ON cfg.id=g.configuration_id ORDER BY g.id LIMIT 21),
 rs AS (SELECT * FROM functions_reservations WHERE project_id=$4 AND environment=$5 AND settled_at IS NULL ORDER BY id LIMIT 1001),
 state AS (SELECT jsonb_build_object(
 'project',(SELECT jsonb_build_array(id,developer_id,environment,status,is_archived) FROM projects WHERE id=$4),
 'deletion',(SELECT count(*) FROM functions_operations WHERE project_id=$4 AND kind='internal_project_delete'),
 'function',(SELECT to_jsonb(f) FROM functions_functions f WHERE id=$6),
 'worker',(SELECT to_jsonb(w) FROM functions_workers w WHERE id=$3),
 'job',(SELECT to_jsonb(j) FROM j),
 'lease',(SELECT (to_jsonb(l)-'claim_reply_sealed'-'lease_token_hash')||jsonb_build_object('sealed_length',octet_length(l.claim_reply_sealed),'sealed_sha256',encode(sha256(l.claim_reply_sealed),'hex'),'token_hash_sha256',encode(sha256(convert_to(l.lease_token_hash,'UTF8')),'hex')) FROM l),
 'execution',(SELECT to_jsonb(e) FROM e),
 'owner',(SELECT jsonb_build_array(a.id,a.status) FROM admins a JOIN projects p ON p.developer_id=a.id WHERE p.id=$4),
 'actor_authority',$8::text,
 'attempt',(SELECT to_jsonb(a) FROM functions_attempts a JOIN l ON l.execution_attempt_id=a.id),
 'deployment',(SELECT to_jsonb(d) FROM d),
 'version',(SELECT (to_jsonb(v)-'signed_manifest'-'manifest_signature')||jsonb_build_object('signed_manifest_length',octet_length(v.signed_manifest),'signed_manifest_sha256',encode(sha256(v.signed_manifest),'hex'),'signature_length',octet_length(v.manifest_signature),'signature_sha256',encode(sha256(v.manifest_signature),'hex')) FROM v),
 'build',(SELECT to_jsonb(b) FROM b),
 'source',(SELECT to_jsonb(source) FROM source),
 'source_object',(SELECT to_jsonb(o) FROM functions_objects o JOIN source ON source.object_id=o.id),
 'artifact',(SELECT to_jsonb(o) FROM functions_objects o JOIN v ON v.object_id=o.id),
 'input',(SELECT to_jsonb(o) FROM functions_objects o JOIN e ON e.input_object_id=o.id),
 'runtime',(SELECT to_jsonb(r) FROM functions_runtimes r WHERE id=$7),
 'configuration',(SELECT to_jsonb(cfg) FROM cfg),
 'grants',coalesce((SELECT jsonb_agg(to_jsonb(grants) ORDER BY grants.id) FROM grants),'[]'::jsonb),
 'references',coalesce((SELECT jsonb_agg(jsonb_build_object('reference',to_jsonb(refs),'secret',to_jsonb(s),'version',(to_jsonb(sv)-'ciphertext'-'wrapped_key'-'nonce')||jsonb_build_object('ciphertext_length',octet_length(sv.ciphertext),'ciphertext_sha256',encode(sha256(sv.ciphertext),'hex'),'nonce_sha256',encode(sha256(sv.nonce),'hex'),'wrapped_key_sha256',encode(sha256(sv.wrapped_key),'hex'))) ORDER BY refs.id) FROM refs LEFT JOIN functions_secrets s ON s.id=refs.secret_id LEFT JOIN functions_secret_versions sv ON sv.id=refs.version_id),'[]'::jsonb),
 'quota',(SELECT to_jsonb(q) FROM functions_quotas q WHERE project_id=$4),
 'reservations',coalesce((SELECT jsonb_agg(to_jsonb(rs) ORDER BY rs.id) FROM rs),'[]'::jsonb))::text AS body)
 SELECT CASE WHEN octet_length(body)<=4194304 THEN encode(sha256(convert_to(body,'UTF8')),'hex') ELSE NULL END,(SELECT count(*) FROM refs),(SELECT count(*) FROM grants),(SELECT count(*) FROM rs) FROM state`, job, lease, p.ID, j.ProjectID, j.Environment, j.FunctionID, j.RuntimeID, actorState).Scan(&snapshot, &refs, &grants, &reservations)
	if err != nil || !snapshot.Valid || !validDigest(snapshot.String) || refs > 20 || grants > 20 || reservations > 1000 {
		return "", ErrUnavailable
	}
	return snapshot.String, nil
}

// ValidAssignmentFrame applies the canonical ordinary data-frame cap to the
// complete projection. HTTP envelopes are separately bounded by workerapi.
// It never truncates input/configuration and clears the temporary plaintext.
func ValidAssignmentFrame(out Assignment) bool {
	encoded, err := json.Marshal(out)
	defer clear(encoded)
	return err == nil && len(encoded) <= fnruntime.MaxFrameBytes
}

// TriggerAssignment is valid only inside the engine's original sealed lease
// callback after native producer proof verification in the same transaction.
func TriggerAssignment(ctx context.Context, tx *sql.Tx, j Job) bool {
	if ctx == nil || tx == nil || ctx.Err() != nil || j.Kind != "execution" || j.ActorType != "trigger" || j.ActorKeyID != nil || j.SubjectID != nil {
		return false
	}
	b, ok := ctx.Value(assignmentScopeKey{}).(*assignmentScope)
	return ok && b != nil && b.active.Load() && b.trigger && b.tx == tx && reflect.DeepEqual(b.job, j)
}
func (s *Store) verifyTrigger(ctx context.Context, tx *sql.Tx, j Job) error {
	if missingCustodyCapability(s.TriggerVerifier) || s.TriggerVerifier.Database() != s.DB || s.TriggerVerifier.AuthorizeJob(ctx, tx, cloneJob(j)) != nil {
		return ErrDenied
	}
	return nil
}
