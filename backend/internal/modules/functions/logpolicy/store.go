package logpolicy

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"reflect"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/security"
	"superso.io/core/internal/modules/functions/workerlogs"
)

// Keys supplies retained, currently authorized dedicated Functions wrapping
// keys only. Returned key buffers must be fresh/caller-owned and are cleared.
// No engineering, API JWT, database or environment-key fallback.
type Keys interface {
	Retained(context.Context, string) ([]byte, error)
}

// Authority validates actual original host/runtime/pool and pinned capture policy
// for this physical lease, including qualified build capture with no secrets.
// Its opaque SHA256 identity must stay stable throughout a loaded snapshot.
type Authority interface {
	Validate(context.Context, *sql.Tx, workerlogs.Scope) (string, error)
}
type Store struct {
	DB        *sql.DB
	Keys      Keys
	Authority Authority
}
type Snapshot struct {
	matcher     *Matcher
	fingerprint string
	destroyed   bool
}

func (s *Snapshot) Fingerprint() string {
	if s == nil || s.destroyed {
		return ""
	}
	return s.fingerprint
}
func (s *Snapshot) Destroy() {
	if s != nil {
		s.matcher.Destroy()
		s.destroyed = true
		s.fingerprint = ""
	}
}
func (s *Snapshot) Validate(raw []byte) error {
	if s == nil || s.destroyed {
		return ErrUnavailable
	}
	return s.matcher.Validate(raw)
}
func (s *Snapshot) Prefix(raw []byte, final bool) ([]byte, int, error) {
	if s == nil || s.destroyed {
		return nil, 0, ErrUnavailable
	}
	return s.matcher.Prefix(raw, final)
}

// Validate implements workerlogs.Redactor inside the native append transaction.
func (s *Store) Validate(ctx context.Context, tx *sql.Tx, scope workerlogs.Scope, raw []byte) error {
	policy, e := s.Load(ctx, tx, scope)
	if e != nil {
		return ErrUnavailable
	}
	defer policy.Destroy()
	return policy.Validate(raw)
}

// Current is for trusted capture assembly. No API/guest endpoint is introduced.
func (s *Store) Current(ctx context.Context, scope workerlogs.Scope) (*Snapshot, error) {
	if s == nil || s.DB == nil {
		return nil, ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return nil, ErrUnavailable
	}
	defer tx.Rollback()
	p, e := s.Load(ctx, tx, scope)
	if e != nil {
		return nil, e
	}
	if tx.Commit() != nil {
		p.Destroy()
		return nil, ErrUnavailable
	}
	return p, nil
}
func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func available(v any) bool {
	if v == nil {
		return false
	}
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Pointer, reflect.Func, reflect.Map, reflect.Slice, reflect.Interface, reflect.Chan:
		return !r.IsNil()
	}
	return true
}

func (s *Store) Load(ctx context.Context, tx *sql.Tx, scope workerlogs.Scope) (*Snapshot, error) {
	if s == nil || tx == nil || !available(s.Keys) || !available(s.Authority) {
		return nil, ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	if e := current(ctx, tx, scope); e != nil {
		return nil, e
	}
	// Authority is a callback boundary: independent deep snapshot and post-check.
	initial, e := s.checkAuthority(ctx, tx, scope)
	if e != nil {
		return nil, e
	}
	j := scope.Job
	patterns := [][]byte{}
	defer func() {
		for _, p := range patterns {
			clear(p)
		}
	}()
	binding := struct {
		Job, Lease, Config    uuid.UUID
		Generation, Epoch     int64
		Qualified, ConfigHash string
		Refs                  []string
	}{Job: j.ID, Lease: scope.Lease.LeaseID, Generation: scope.Lease.Generation, Epoch: j.PolicyEpoch, Qualified: initial}
	if j.Kind == "execution" {
		if j.ConfigurationID == nil || j.DeploymentID == nil || j.ExecutionID == nil {
			return nil, ErrUnavailable
		}
		binding.Config = *j.ConfigurationID
		var envRaw []byte
		e = tx.QueryRowContext(ctx, `SELECT c.environment_variables,c.content_hash FROM functions_configurations c JOIN functions_deployments d ON d.configuration_id=c.id JOIN functions_executions e ON e.deployment_id=d.id JOIN functions_versions v ON v.id=d.version_id JOIN functions_builds b ON b.id=v.build_id WHERE c.id=$1 AND d.id=$2 AND e.id=$3 AND c.project_id=$4 AND c.environment=$5 AND c.function_id=$6 AND v.id=$7 AND v.build_id=$8 AND v.runtime_id=$9 AND v.object_id=$10 AND b.source_id=$11 FOR SHARE OF c,d,e,v,b`, j.ConfigurationID, j.DeploymentID, j.ExecutionID, j.ProjectID, j.Environment, j.FunctionID, j.VersionID, j.BuildID, j.RuntimeID, j.ArtifactID, j.SourceID).Scan(&envRaw, &binding.ConfigHash)
		if e != nil {
			return nil, ErrUnavailable
		}
		var env map[string]json.RawMessage
		if json.Unmarshal(envRaw, &env) != nil || env == nil || len(env) > 50 {
			return nil, ErrUnavailable
		}
		total := 0
		canonicalEnv := map[string]string{}
		for name, raw := range env {
			var v string
			if !validName(name) || bytes.Equal(raw, []byte("null")) || json.Unmarshal(raw, &v) != nil || !utf8.ValidString(v) || strings.ContainsRune(v, 0) || len(v) > 4096 {
				return nil, ErrUnavailable
			}
			canonicalEnv[name] = v
			total += len(v)
			if total > 32768 {
				return nil, ErrUnavailable
			}
			if len(v) > 0 {
				patterns = append(patterns, []byte(v))
			}
		}
		encodedEnv, e := json.Marshal(canonicalEnv)
		if e != nil || len(encodedEnv) > 32768 {
			return nil, ErrUnavailable
		}
		clear(encodedEnv)
		rows, e := tx.QueryContext(ctx, `SELECT name,secret_id,version_id,project_id=$2 AND environment=$3 FROM functions_secret_refs WHERE configuration_id=$1 ORDER BY name LIMIT 21 FOR SHARE`, j.ConfigurationID, j.ProjectID, j.Environment)
		if e != nil {
			return nil, ErrUnavailable
		}
		type ref struct {
			name            string
			secret, version uuid.UUID
		}
		refs := []ref{}
		for rows.Next() {
			var r ref
			var ancestry bool
			if rows.Scan(&r.name, &r.secret, &r.version, &ancestry) != nil || !ancestry || !validName(r.name) {
				rows.Close()
				return nil, ErrUnavailable
			}
			if _, collision := env[r.name]; collision {
				rows.Close()
				return nil, ErrUnavailable
			}
			refs = append(refs, r)
		}
		e = rows.Err()
		rows.Close()
		if e != nil || len(refs) > 20 {
			return nil, ErrUnavailable
		}
		secretBytes := 0
		for _, r := range refs {
			var number int64
			var ciphertext, wrapped, nonce []byte
			var keyID string
			var active bool
			e = tx.QueryRowContext(ctx, `SELECT v.number,v.ciphertext,v.wrapped_key,v.nonce,v.key_id,NOT s.revoked AND s.deleted_at IS NULL AND NOT v.revoked AND v.purged_at IS NULL FROM functions_secret_versions v JOIN functions_secrets s ON s.id=v.secret_id WHERE v.id=$1 AND v.secret_id=$2 AND v.project_id=$3 AND v.environment=$4 AND s.project_id=v.project_id AND s.environment=v.environment FOR SHARE OF v,s`, r.version, r.secret, j.ProjectID, j.Environment).Scan(&number, &ciphertext, &wrapped, &nonce, &keyID, &active)
			if e != nil || !active || number < 1 || len(nonce) != 12 || len(ciphertext) < 17 || len(ciphertext) > 16384+16 {
				return nil, ErrUnavailable
			}
			plain, e := s.open(ctx, security.SecretBinding{ProjectID: j.ProjectID, Environment: j.Environment, SecretID: r.secret, Version: number, KeyID: keyID}, ciphertext, wrapped, nonce)
			if e != nil {
				return nil, e
			}
			secretBytes += len(plain)
			if secretBytes > 65536 || !utf8.Valid(plain) {
				clear(plain)
				return nil, ErrUnavailable
			}
			patterns = append(patterns, plain)
			binding.Refs = append(binding.Refs, r.name+":"+r.secret.String()+":"+r.version.String()+":"+digest(ciphertext)+":"+keyID)
		}
	} else if j.Kind != "build" {
		return nil, ErrUnavailable
	}
	if e = current(ctx, tx, scope); e != nil {
		return nil, e
	}
	after, e := s.checkAuthority(ctx, tx, scope)
	if e != nil || after != initial {
		return nil, ErrUnavailable
	}
	matcher, e := newMatcher(patterns)
	if e != nil {
		return nil, e
	}
	raw, e := json.Marshal(binding)
	if e != nil {
		matcher.Destroy()
		return nil, ErrUnavailable
	}
	return &Snapshot{matcher: matcher, fingerprint: digest(raw)}, nil
}
