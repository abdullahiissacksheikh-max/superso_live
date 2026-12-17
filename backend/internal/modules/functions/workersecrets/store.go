package workersecrets

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"reflect"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/logpolicy"
	"superso.io/core/internal/modules/functions/nativeauth"
	"superso.io/core/internal/modules/functions/security"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
)

type Store struct {
	DB        *sql.DB
	Engine    *workerengine.Store
	Keys      logpolicy.Keys
	Authority Authority
}

var _ Service = (*Store)(nil)

func (s *Store) Database() *sql.DB {
	if s == nil {
		return nil
	}
	return s.DB
}
func missing(v any) bool {
	if v == nil {
		return true
	}
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return r.IsNil()
	}
	return false
}
func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func validDigest(s string) bool {
	b, e := hex.DecodeString(s)
	return e == nil && len(b) == 32 && hex.EncodeToString(b) == s
}

var namePattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,63}$`)

func validName(s string) bool { return namePattern.MatchString(s) && !strings.HasPrefix(s, "SUPERSO_") }

// ValidMaterial is also the private transport's output guard; it reveals no data.
func ValidMaterial(m Material) bool {
	if m.Bindings == nil || len(m.Bindings) > 20 {
		return false
	}
	names := map[string]bool{}
	total := 0
	for _, b := range m.Bindings {
		if !validName(b.Name) || names[b.Name] || b.VersionID == uuid.Nil || len(b.Value) < 1 || len(b.Value) > 16384 || !utf8.Valid(b.Value) {
			return false
		}
		names[b.Name] = true
		total += len(b.Value)
		if total > 65536 {
			return false
		}
	}
	return true
}

type sealed struct {
	Name                       string
	Secret, Version            uuid.UUID
	Number                     int64
	Ciphertext, Wrapped, Nonce []byte
	KeyID                      string
}
type snapshot struct {
	Config, Grants, Quota []byte
	Versions              []sealed
}

func (s *Store) qualified(ctx context.Context, tx *sql.Tx, scope workerlogs.Scope) (string, error) {
	detached := logpolicy.DetachedScope(scope)
	id, err := s.Authority.Validate(ctx, tx, detached)
	if err != nil || !validDigest(id) || !reflect.DeepEqual(detached, scope) || ctx.Err() != nil {
		return "", ErrUnavailable
	}
	return id, nil
}
func current(ctx context.Context, tx *sql.Tx, p workerengine.Peer, j workerengine.Job, l workerengine.Lease) error {
	// The current producer must be verified within the original worker lease.
	if j.ActorType != "owner" && j.ActorType != "application" && !workerengine.TriggerAuthorized(ctx, tx, j) {
		return workerengine.ErrDenied
	}
	if tx == nil || p.Pool != "execution" || j.Kind != "execution" || j.ExecutionID == nil || j.DeploymentID == nil || j.ConfigurationID == nil || l.ExecutionAttemptID == nil || l.Kind != j.Kind || l.JobID != j.ID || l.ProjectID != j.ProjectID || l.Environment != j.Environment || l.FunctionID != j.FunctionID || l.ResourceID != j.ResourceID || j.ResourceID != *j.ExecutionID {
		return workerengine.ErrDenied
	}
	var ok bool
	err := tx.QueryRowContext(ctx, `SELECT coalesce(p.environment::text=j.environment AND p.status='active' AND NOT p.is_archived AND NOT EXISTS(SELECT 1 FROM functions_operations WHERE project_id=p.id AND kind='internal_project_delete') AND f.enabled AND f.state='enabled' AND f.policy_epoch=$6 AND w.state='active' AND w.revoked_at IS NULL AND w.pool='execution' AND w.certificate_fingerprint=$7 AND j.kind='execution' AND l.kind=j.kind AND j.state IN ('leased','running') AND l.state IN ('leased','running') AND l.execution_id=e.id AND l.execution_attempt_id=j.attempt_id AND l.execution_attempt_id=$8 AND l.lease_token_hash=$9 AND e.state IN ('leased','running') AND e.cancel_requested_at IS NULL AND e.deadline_at=j.deadline_at AND j.deadline_at=$10 AND e.deployment_id=$11 AND d.configuration_id=$12 AND a.execution_id=e.id AND a.worker_id=w.id AND a.lease_generation=l.generation AND a.state IN ('leased','running') AND a.completed_at IS NULL AND j.deadline_at>clock_timestamp() AND j.lease_expires_at>clock_timestamp() AND l.lease_expires_at>clock_timestamp(),false)
 FROM functions_jobs j JOIN projects p ON p.id=j.project_id JOIN functions_functions f ON f.id=j.function_id AND f.project_id=j.project_id AND f.environment=j.environment JOIN functions_job_leases l ON l.id=j.lease_id AND l.job_id=j.id AND l.project_id=j.project_id AND l.environment=j.environment AND l.worker_id=j.worker_id AND l.generation=j.generation JOIN functions_workers w ON w.id=l.worker_id JOIN functions_executions e ON e.id=j.execution_id AND e.project_id=j.project_id AND e.environment=j.environment AND e.function_id=j.function_id JOIN functions_deployments d ON d.id=e.deployment_id AND d.project_id=e.project_id AND d.environment=e.environment AND d.function_id=e.function_id JOIN functions_configurations c ON c.id=d.configuration_id AND c.project_id=e.project_id AND c.environment=e.environment AND c.function_id=e.function_id JOIN functions_attempts a ON a.id=l.execution_attempt_id AND a.project_id=e.project_id AND a.environment=e.environment
 WHERE j.id=$1 AND l.id=$2 AND l.worker_id=$3 AND l.generation=$4 AND j.function_id=$5 FOR SHARE OF p,f,j,l,w,e,d,c,a`, j.ID, l.LeaseID, p.ID, l.Generation, j.FunctionID, j.PolicyEpoch, p.CertificateFingerprint, l.ExecutionAttemptID, digest([]byte(l.LeaseToken)), j.DeadlineAt, j.DeploymentID, j.ConfigurationID).Scan(&ok)
	if err != nil || !ok || ctx.Err() != nil {
		return workerengine.ErrStale
	}
	// Keep signing keys outside every guest, including owner and application jobs.
	var collision bool
	if tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM functions_secret_refs r
 JOIN functions_secret_versions v ON v.secret_id=r.secret_id
 JOIN functions_triggers t ON t.http_secret_version_id=v.id
 WHERE r.configuration_id=$1 AND t.type='signed_http')`, j.ConfigurationID).Scan(&collision) != nil || collision {
		return workerengine.ErrDenied
	}
	if j.ActorType == "application" {
		if j.ActorKeyID == nil {
			return workerengine.ErrDenied
		}
		subject := ""
		if j.SubjectID != nil {
			subject = *j.SubjectID
		}
		if err = (nativeauth.Authority{}).Authorize(ctx, tx, execution.Principal{ProjectID: j.ProjectID, Environment: j.Environment, KeyID: *j.ActorKeyID, SubjectID: subject}, "invoke-status"); err != nil {
			return workerengine.ErrDenied
		}
	}
	if j.ActorType == "owner" {
		var owner uuid.UUID
		if tx.QueryRowContext(ctx, `SELECT developer_id FROM projects WHERE id=$1`, j.ProjectID).Scan(&owner) != nil {
			return workerengine.ErrDenied
		}
		if err = (nativeauth.Authority{}).Authorize(ctx, tx, execution.Principal{ProjectID: j.ProjectID, Environment: j.Environment, OwnerID: owner}, "invoke-status"); err != nil {
			return workerengine.ErrDenied
		}
	}
	return nil
}
func load(ctx context.Context, tx *sql.Tx, j workerengine.Job) (snapshot, error) {
	out := snapshot{Versions: []sealed{}}
	var envRaw []byte
	err := tx.QueryRowContext(ctx, `SELECT jsonb_build_object('content_hash',content_hash,'environment_variables',environment_variables,'limits',limits,'invocation_policy',invocation_policy,'retry_policy',retry_policy),environment_variables FROM functions_configurations WHERE id=$1 AND project_id=$2 AND environment=$3 AND function_id=$4 FOR SHARE`, j.ConfigurationID, j.ProjectID, j.Environment, j.FunctionID).Scan(&out.Config, &envRaw)
	if err != nil {
		return out, ErrUnavailable
	}
	var count int
	var ancestry bool
	err = tx.QueryRowContext(ctx, `SELECT count(*),coalesce(bool_and(project_id=$2 AND environment=$3 AND octet_length(actions::text)<=327680 AND octet_length(resources::text)<=327680 AND octet_length(limits::text)<=4096),true),coalesce(jsonb_agg(CASE WHEN octet_length(actions::text)<=327680 AND octet_length(resources::text)<=327680 AND octet_length(limits::text)<=4096 THEN jsonb_build_object('service',service,'actions',actions,'resources',resources,'mode',mode,'limits',limits) ELSE NULL END ORDER BY service),'[]'::jsonb) FROM (SELECT project_id,environment,service,actions,resources,mode,limits FROM functions_grants WHERE configuration_id=$1 ORDER BY service LIMIT 21 FOR SHARE) g`, j.ConfigurationID, j.ProjectID, j.Environment).Scan(&count, &ancestry, &out.Grants)
	if err != nil || count > 20 || !ancestry || len(out.Grants) > 1<<20 {
		return out, ErrUnavailable
	}
	err = tx.QueryRowContext(ctx, `SELECT CASE WHEN octet_length(policy::text)<=327680 THEN to_jsonb(q)-'updated_at'-'created_at' ELSE NULL END FROM functions_quotas q WHERE project_id=$1 FOR SHARE`, j.ProjectID).Scan(&out.Quota)
	if err != nil || len(out.Quota) == 0 {
		return out, ErrUnavailable
	}
	var env map[string]json.RawMessage
	if json.Unmarshal(envRaw, &env) != nil || env == nil || len(env) > 50 {
		return out, ErrUnavailable
	}
	rows, err := tx.QueryContext(ctx, `SELECT r.name,r.secret_id,r.version_id,v.number,CASE WHEN octet_length(v.ciphertext) BETWEEN 17 AND 16400 THEN v.ciphertext ELSE NULL END,CASE WHEN octet_length(v.wrapped_key)=61 THEN v.wrapped_key ELSE NULL END,CASE WHEN octet_length(v.nonce)=12 THEN v.nonce ELSE NULL END,CASE WHEN octet_length(v.key_id) BETWEEN 1 AND 120 THEN v.key_id ELSE NULL END,coalesce(r.project_id=$2 AND r.environment=$3 AND v.project_id=r.project_id AND v.environment=r.environment AND v.secret_id=r.secret_id AND s.project_id=v.project_id AND s.environment=v.environment AND NOT s.revoked AND s.deleted_at IS NULL AND NOT v.revoked AND v.purged_at IS NULL,false) FROM functions_secret_refs r LEFT JOIN functions_secret_versions v ON v.id=r.version_id LEFT JOIN functions_secrets s ON s.id=v.secret_id WHERE r.configuration_id=$1 ORDER BY r.name LIMIT 21 FOR SHARE OF r`, j.ConfigurationID, j.ProjectID, j.Environment)
	if err != nil {
		return out, ErrUnavailable
	}
	defer rows.Close()
	for rows.Next() {
		var v sealed
		var allowed bool
		if rows.Scan(&v.Name, &v.Secret, &v.Version, &v.Number, &v.Ciphertext, &v.Wrapped, &v.Nonce, &v.KeyID, &allowed) != nil || !allowed || !validName(v.Name) || v.Secret == uuid.Nil || v.Version == uuid.Nil || v.Number < 1 || len(v.Ciphertext) < 17 || len(v.Ciphertext) > 16384+16 || len(v.Wrapped) != 61 || len(v.Nonce) != 12 || len(v.KeyID) < 1 || len(v.KeyID) > 120 {
			return out, ErrUnavailable
		}
		if _, collision := env[v.Name]; collision {
			return out, ErrUnavailable
		}
		out.Versions = append(out.Versions, v)
	}
	if rows.Err() != nil || len(out.Versions) > 20 {
		return out, ErrUnavailable
	}
	// Lock exact pinned vault rows too. LEFT JOIN above preserves missing ancestry
	// as denial rather than silently dropping a reference through an inner join.
	for _, v := range out.Versions {
		var allowed bool
		if tx.QueryRowContext(ctx, `SELECT NOT s.revoked AND s.deleted_at IS NULL AND NOT v.revoked AND v.purged_at IS NULL FROM functions_secret_versions v JOIN functions_secrets s ON s.id=v.secret_id WHERE v.id=$1 AND v.secret_id=$2 AND v.project_id=$3 AND v.environment=$4 AND s.project_id=v.project_id AND s.environment=v.environment FOR SHARE OF v,s`, v.Version, v.Secret, j.ProjectID, j.Environment).Scan(&allowed) != nil || !allowed {
			return out, ErrUnavailable
		}
	}
	return out, nil
}
func (s *Store) open(ctx context.Context, j workerengine.Job, v sealed) ([]byte, string, error) {
	b := security.SecretBinding{ProjectID: j.ProjectID, Environment: j.Environment, SecretID: v.Secret, Version: v.Number, KeyID: v.KeyID}
	supplied, err := s.Keys.Retained(ctx, v.KeyID)
	key := bytes.Clone(supplied)
	clear(supplied)
	defer clear(key)
	if err != nil || len(key) != 32 || ctx.Err() != nil {
		return nil, "", ErrUnavailable
	}
	wrap := b
	wrap.KeyID = "wrap:" + b.KeyID
	dek, err := security.OpenSecret(key, v.Wrapped, wrap)
	if err != nil || len(dek) != 32 {
		clear(dek)
		return nil, "", ErrUnavailable
	}
	defer clear(dek)
	blob := append([]byte{1}, v.Nonce...)
	blob = append(blob, v.Ciphertext...)
	defer clear(blob)
	plain, err := security.OpenSecret(dek, blob, b)
	if err != nil {
		return nil, "", ErrUnavailable
	}
	latest, err := s.Keys.Retained(ctx, v.KeyID)
	defer clear(latest)
	if err != nil || len(latest) != 32 || !bytes.Equal(key, latest) || ctx.Err() != nil {
		clear(plain)
		return nil, "", ErrUnavailable
	}
	return plain, digest(key), nil
}
func (s *Store) Resolve(ctx context.Context, p workerengine.Peer, id uuid.UUID, proof workerengine.Proof) (out Material, retErr error) {
	defer func() {
		if retErr != nil {
			out.Destroy()
			out = Material{}
		}
	}()
	if s == nil || s.DB == nil || s.Engine == nil || s.Engine.DB != s.DB || missing(s.Keys) || missing(s.Authority) {
		return out, ErrUnavailable
	}
	if p.Pool != "execution" {
		return out, workerengine.ErrDenied
	}
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	err := s.Engine.WithObjectAuthority(ctx, p, id, proof, func(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease) error {
		if err := current(ctx, tx, p, j, l); err != nil {
			return err
		}
		scope := workerlogs.Scope{Job: j, Lease: l}
		before, err := load(ctx, tx, j)
		if err != nil {
			return err
		}
		identity, err := s.qualified(ctx, tx, scope)
		if err != nil {
			return err
		}
		approved, err := load(ctx, tx, j)
		if err != nil || !reflect.DeepEqual(before, approved) {
			return ErrUnavailable
		}
		if err = current(ctx, tx, p, j, l); err != nil {
			return err
		}
		out.Bindings = []Binding{}
		keyFingerprints := map[string]string{}
		for _, v := range before.Versions {
			plain, keyFingerprint, err := s.open(ctx, j, v)
			if err != nil {
				return err
			}
			if prior, ok := keyFingerprints[v.KeyID]; ok && prior != keyFingerprint {
				clear(plain)
				return ErrUnavailable
			}
			keyFingerprints[v.KeyID] = keyFingerprint
			out.Bindings = append(out.Bindings, Binding{Name: v.Name, VersionID: v.Version, Value: plain})
			if !ValidMaterial(out) {
				return ErrUnavailable
			}
		}
		if err = current(ctx, tx, p, j, l); err != nil {
			return err
		}
		after, err := load(ctx, tx, j)
		if err != nil || !reflect.DeepEqual(before, after) {
			return ErrUnavailable
		}
		latest, err := s.qualified(ctx, tx, scope)
		if err != nil || latest != identity {
			return ErrUnavailable
		}
		for id, want := range keyFingerprints {
			current, err := s.Keys.Retained(ctx, id)
			good := err == nil && len(current) == 32 && digest(current) == want && ctx.Err() == nil
			clear(current)
			if !good {
				return ErrUnavailable
			}
		}
		// Qualification is an external callback: do not let it mutate the same SQL
		// transaction after the post-IO snapshot and escape the final fence.
		final, err := load(ctx, tx, j)
		if err != nil || !reflect.DeepEqual(before, final) {
			return ErrUnavailable
		}
		return current(ctx, tx, p, j, l)
	})
	if err != nil {
		return out, err
	}
	if ctx.Err() != nil || !ValidMaterial(out) {
		return out, ErrUnavailable
	}
	return out, nil
}
