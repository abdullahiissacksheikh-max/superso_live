package logpolicy

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/hex"
	"reflect"
	"regexp"
	"strings"

	"superso.io/core/internal/modules/functions/security"
	"superso.io/core/internal/modules/functions/workerlogs"
)

var namePattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,63}$`)

func validName(n string) bool { return namePattern.MatchString(n) && !strings.HasPrefix(n, "SUPERSO_") }
func current(ctx context.Context, tx *sql.Tx, s workerlogs.Scope) error {
	j, l := s.Job, s.Lease
	if j.ID != l.JobID || j.ProjectID != l.ProjectID || j.FunctionID != l.FunctionID || j.Environment != l.Environment || j.Kind != l.Kind || j.ResourceID != l.ResourceID || j.PolicyEpoch < 0 || len(l.LeaseToken) < 32 || len(l.LeaseToken) > 256 {
		return ErrUnavailable
	}
	var project bool
	if tx.QueryRowContext(ctx, `SELECT environment::text=$2 AND status='active' AND NOT is_archived AND NOT EXISTS(SELECT 1 FROM functions_operations WHERE project_id=projects.id AND kind='internal_project_delete') FROM projects WHERE id=$1 FOR SHARE`, j.ProjectID, j.Environment).Scan(&project) != nil || !project {
		return ErrUnavailable
	}
	var ok bool
	e := tx.QueryRowContext(ctx, `SELECT coalesce(j.state IN ('leased','running') AND l.state IN ('leased','running') AND l.logs_closed_at IS NULL AND l.logs_incomplete IS NULL AND j.kind=$3 AND l.kind=j.kind AND (j.kind!='build' OR j.build_id IS NOT DISTINCT FROM $4::uuid) AND j.execution_id IS NOT DISTINCT FROM $5::uuid AND (j.kind!='readiness' OR j.deployment_id IS NOT DISTINCT FROM $6::uuid) AND j.attempt_id IS NOT DISTINCT FROM $7::uuid AND j.function_id=$8 AND j.project_id=$9 AND j.environment=$10 AND j.generation=$11 AND l.generation=$11 AND l.lease_token_hash=$12 AND f.policy_epoch=$13 AND f.state NOT IN ('deleting','deleted') AND (j.kind!='execution' OR (f.enabled AND f.state='enabled')) AND w.state='active' AND w.revoked_at IS NULL AND w.pool=j.kind AND j.deadline_at=$14 AND j.deadline_at>clock_timestamp() AND j.lease_expires_at>clock_timestamp() AND l.lease_expires_at>clock_timestamp(),false) FROM functions_jobs j JOIN functions_job_leases l ON l.id=j.lease_id AND l.job_id=j.id AND l.worker_id=j.worker_id AND l.project_id=j.project_id AND l.environment=j.environment JOIN functions_functions f ON f.id=j.function_id AND f.project_id=j.project_id AND f.environment=j.environment JOIN functions_workers w ON w.id=l.worker_id WHERE j.id=$1 AND l.id=$2 FOR SHARE OF j,l,f,w`, j.ID, l.LeaseID, j.Kind, j.BuildID, j.ExecutionID, j.DeploymentID, l.ExecutionAttemptID, j.FunctionID, j.ProjectID, j.Environment, l.Generation, digest([]byte(l.LeaseToken)), j.PolicyEpoch, j.DeadlineAt).Scan(&ok)
	if e != nil || !ok || ctx.Err() != nil {
		return ErrUnavailable
	}
	return nil
}

// Generic exported-field deep copies also cover newly added pinned profile maps
// and signed payloads; unexported time internals remain immutable value state.
func clone(v reflect.Value) reflect.Value {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return reflect.Zero(v.Type())
		}
		o := reflect.New(v.Type().Elem())
		o.Elem().Set(clone(v.Elem()))
		return o
	case reflect.Slice:
		if v.IsNil() {
			return reflect.Zero(v.Type())
		}
		o := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
		for i := 0; i < v.Len(); i++ {
			o.Index(i).Set(clone(v.Index(i)))
		}
		return o
	case reflect.Map:
		if v.IsNil() {
			return reflect.Zero(v.Type())
		}
		o := reflect.MakeMapWithSize(v.Type(), v.Len())
		it := v.MapRange()
		for it.Next() {
			o.SetMapIndex(clone(it.Key()), clone(it.Value()))
		}
		return o
	case reflect.Interface:
		if v.IsNil() {
			return reflect.Zero(v.Type())
		}
		o := reflect.New(v.Type()).Elem()
		o.Set(clone(v.Elem()))
		return o
	case reflect.Struct:
		o := reflect.New(v.Type()).Elem()
		o.Set(v)
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).PkgPath == "" {
				o.Field(i).Set(clone(v.Field(i)))
			}
		}
		return o
	case reflect.Array:
		o := reflect.New(v.Type()).Elem()
		for i := 0; i < v.Len(); i++ {
			o.Index(i).Set(clone(v.Index(i)))
		}
		return o
	default:
		return v
	}
}
func (s *Store) checkAuthority(ctx context.Context, tx *sql.Tx, scope workerlogs.Scope) (string, error) {
	input := clone(reflect.ValueOf(scope)).Interface().(workerlogs.Scope)
	id, e := s.Authority.Validate(ctx, tx, input)
	b, decode := hex.DecodeString(id)
	if e != nil || decode != nil || len(b) != 32 || hex.EncodeToString(b) != id || !reflect.DeepEqual(input, scope) || ctx.Err() != nil {
		return "", ErrUnavailable
	}
	return id, nil
}
func (s *Store) open(ctx context.Context, b security.SecretBinding, ciphertext, wrapped, nonce []byte) ([]byte, error) {
	if len(nonce) != 12 || b.KeyID == "" || len(b.KeyID) > 120 {
		return nil, ErrUnavailable
	}
	supplied, e := s.Keys.Retained(ctx, b.KeyID)
	key := bytes.Clone(supplied)
	clear(supplied)
	defer clear(key)
	if e != nil || len(key) != 32 || ctx.Err() != nil {
		return nil, ErrUnavailable
	}
	wrapBinding := b
	wrapBinding.KeyID = "wrap:" + b.KeyID
	data, e := security.OpenSecret(key, wrapped, wrapBinding)
	if e != nil || len(data) != 32 {
		clear(data)
		return nil, ErrUnavailable
	}
	defer clear(data)
	blob := make([]byte, 1, 1+len(nonce)+len(ciphertext))
	blob[0] = 1
	blob = append(blob, nonce...)
	blob = append(blob, ciphertext...)
	defer clear(blob)
	plain, e := security.OpenSecret(data, blob, b)
	if e != nil {
		return nil, ErrUnavailable
	}
	latest, e := s.Keys.Retained(ctx, b.KeyID)
	defer clear(latest)
	if e != nil || len(latest) != 32 || !bytes.Equal(key, latest) || ctx.Err() != nil {
		clear(plain)
		return nil, ErrUnavailable
	}
	return plain, nil
}

// DetachedScope creates a callback-safe snapshot, not proof or authorization.
func DetachedScope(scope workerlogs.Scope) workerlogs.Scope {
	return clone(reflect.ValueOf(scope)).Interface().(workerlogs.Scope)
}
