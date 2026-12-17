package custody

import (
	"bytes"
	"context"
	"database/sql"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/httpingress"
	"superso.io/core/internal/modules/functions/security"
)

// HTTPAuthKeys returns an owned current dedicated wrapping-key copy. Core
// policy uses exactly tx. It is not a tenant HMAC key or a signer fallback.
type HTTPAuthKeys interface {
	Database() *sql.DB
	RetainedHTTPWrappingKey(context.Context, *sql.Tx, httpingress.SecretScope) ([]byte, error)
}

type HTTPAuthPolicy interface {
	Database() *sql.DB
	AllowHTTPSecretUse(context.Context, *sql.Tx, httpingress.SecretScope) error
}

type HTTPAuth struct {
	db     *sql.DB
	keys   HTTPAuthKeys
	policy HTTPAuthPolicy
}

var _ httpingress.NativeAuthenticator = (*HTTPAuth)(nil)

func NewHTTPAuth(db *sql.DB, keys HTTPAuthKeys, policy HTTPAuthPolicy) (*HTTPAuth, error) {
	if db == nil || absent(keys) || absent(policy) || keys.Database() != db || policy.Database() != db {
		return nil, ErrUnavailable
	}
	return &HTTPAuth{db: db, keys: keys, policy: policy}, nil
}

func (s *HTTPAuth) Database() *sql.DB {
	if s == nil {
		return nil
	}
	return s.db
}

type httpAuthTransactionKey struct{}
type httpAuthTransaction struct {
	auth   *HTTPAuth
	db     *sql.DB
	tx     *sql.Tx
	active atomic.Bool
}

// WithTransaction is the only transaction binding entry. No arbitrary Tx can
// be adopted. A future admission caller may acquire ordered native locks and
// admit on this same writable transaction; this method itself admits nothing.
func (s *HTTPAuth) WithTransaction(parent context.Context, readOnly bool, fn func(context.Context, *sql.Tx) error) error {
	if s == nil || s.db == nil || absent(s.keys) || absent(s.policy) || fn == nil || parent == nil || parent.Err() != nil || s.keys.Database() != s.db || s.policy.Database() != s.db {
		return ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(parent, 10*time.Second)
	defer cancel()
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: readOnly})
	if err != nil {
		return ErrUnavailable
	}
	b := &httpAuthTransaction{auth: s, db: s.db, tx: tx}
	b.active.Store(true)
	defer func() { b.active.Store(false); _ = tx.Rollback() }()
	ctx = context.WithValue(ctx, httpAuthTransactionKey{}, b)
	if err = fn(ctx, tx); err != nil {
		return err
	}
	// Deactivate before Commit, including a failing commit or escaped callback.
	b.active.Store(false)
	if ctx.Err() != nil || tx.Commit() != nil {
		return ErrUnavailable
	}
	return nil
}

func (s *HTTPAuth) bound(ctx context.Context, tx *sql.Tx) bool {
	if s == nil || ctx == nil || ctx.Err() != nil || tx == nil || s.db == nil || absent(s.keys) || absent(s.policy) {
		return false
	}
	b, ok := ctx.Value(httpAuthTransactionKey{}).(*httpAuthTransaction)
	return ok && b.auth == s && b.db == s.db && b.tx == tx && b.active.Load() && s.keys.Database() == s.db && s.policy.Database() == s.db
}

type httpAuthState struct {
	scope httpingress.SecretScope
	hash  string
	now   time.Time
}

// Hash encrypted envelopes only inside SQL; no ciphertext enters the authority
// snapshot. Full relevant native rows prevent unchanged IDs hiding mutation.
const httpAuthStateSQL = `SELECT p.id,f.id,t.id,s.id,v.id,p.environment::text,v.key_id,t.revision,f.policy_epoch,s.policy_epoch,v.number,
 encode(sha256(convert_to(jsonb_build_array(p.id,p.developer_id,p.environment,p.status,p.is_archived,a.id,a.status,a.role,to_jsonb(f),to_jsonb(t),to_jsonb(s),
 jsonb_build_array(v.id,v.created_at,v.updated_at,v.project_id,v.environment,v.secret_id,v.number,v.key_id,v.revoked,v.purged_at,octet_length(v.ciphertext),octet_length(v.wrapped_key),octet_length(v.nonce),encode(sha256(v.ciphertext),'hex'),encode(sha256(v.wrapped_key),'hex'),encode(sha256(v.nonce),'hex')))::text,'UTF8')),'hex'), clock_timestamp()
 FROM functions_triggers t
 JOIN functions_functions f ON f.id=t.function_id AND f.project_id=t.project_id AND f.environment=t.environment
 JOIN projects p ON p.id=t.project_id AND p.environment::text=t.environment
 JOIN admins a ON a.id=p.developer_id
 JOIN functions_secret_versions v ON v.id=t.http_secret_version_id AND v.project_id=t.project_id AND v.environment=t.environment
 JOIN functions_secrets s ON s.id=v.secret_id AND s.project_id=v.project_id AND s.environment=v.environment
 WHERE t.id=$1 AND t.type='signed_http' AND t.enabled AND t.deleted_at IS NULL AND t.revision>0
 AND f.enabled AND f.state='enabled' AND f.deleted_at IS NULL AND f.policy_epoch>=0
 AND p.status='active' AND NOT p.is_archived AND a.status='active'
 AND NOT EXISTS(SELECT 1 FROM functions_operations o WHERE o.project_id=p.id AND o.kind='internal_project_delete')
 AND NOT EXISTS(SELECT FROM functions_secret_refs r WHERE r.secret_id=s.id)
 AND NOT s.revoked AND s.deleted_at IS NULL AND s.policy_epoch>=0 AND NOT v.revoked AND v.purged_at IS NULL AND v.number>0
 AND octet_length(v.ciphertext) BETWEEN 48 AND 16400 AND octet_length(v.wrapped_key)=61 AND octet_length(v.nonce)=12
 AND octet_length(v.key_id) BETWEEN 1 AND 120`

func (s *HTTPAuth) state(ctx context.Context, tx *sql.Tx, trigger uuid.UUID) (httpAuthState, error) {
	var v httpAuthState
	if !s.bound(ctx, tx) || trigger == uuid.Nil {
		return v, ErrUnavailable
	}
	a := &v.scope
	err := tx.QueryRowContext(ctx, httpAuthStateSQL, trigger).Scan(&a.ProjectID, &a.FunctionID, &a.TriggerID, &a.SecretID, &a.SecretVersionID, &a.Environment, &a.KeyID, &a.TriggerRevision, &a.FunctionPolicyEpoch, &a.SecretPolicyEpoch, &a.SecretVersion, &v.hash, &v.now)
	if err != nil || (a.Environment != "development" && a.Environment != "production") || !s.bound(ctx, tx) {
		return httpAuthState{}, ErrUnavailable
	}
	return v, nil
}

func (s *HTTPAuth) current(ctx context.Context, tx *sql.Tx, before httpAuthState) (httpAuthState, error) {
	after, err := s.state(ctx, tx, before.scope.TriggerID)
	if err != nil || after.scope != before.scope || after.hash != before.hash {
		return httpAuthState{}, ErrUnavailable
	}
	return after, nil
}

func (s *HTTPAuth) allow(ctx context.Context, tx *sql.Tx, before httpAuthState) error {
	if _, err := s.current(ctx, tx, before); err != nil {
		return err
	}
	if err := s.policy.AllowHTTPSecretUse(ctx, tx, before.scope); err != nil {
		return ErrUnavailable
	}
	_, err := s.current(ctx, tx, before)
	return err
}

func (s *HTTPAuth) key(ctx context.Context, tx *sql.Tx, before httpAuthState) ([]byte, error) {
	if err := s.allow(ctx, tx, before); err != nil {
		return nil, err
	}
	supplied, err := s.keys.RetainedHTTPWrappingKey(ctx, tx, before.scope)
	key := bytes.Clone(supplied)
	clear(supplied)
	if err != nil || len(key) != 32 {
		clear(key)
		return nil, ErrUnavailable
	}
	if err = s.allow(ctx, tx, before); err != nil {
		clear(key)
		return nil, err
	}
	return key, nil
}

// VerifyHTTP authenticates exact raw bytes before any JSON parse. Transport,
// attempt limits, proof writing and durable admission remain caller gates.
func (s *HTTPAuth) VerifyHTTP(parent context.Context, tx *sql.Tx, trigger uuid.UUID, headers http.Header, body []byte) (httpingress.Authenticated, error) {
	var out httpingress.Authenticated
	if !s.bound(parent, tx) || trigger == uuid.Nil {
		return out, ErrUnavailable
	}
	if len(body) < 1 || len(body) > httpingress.MaxBodyBytes || len(headers) > 64 {
		return out, httpingress.ErrInvalid
	}
	cloned := make(http.Header, len(headers))
	size := 0
	for k, vs := range headers {
		if len(k) > 256 || len(vs) > 4 {
			return out, httpingress.ErrInvalid
		}
		size += len(k)
		if size > 16384 {
			return out, httpingress.ErrInvalid
		}
		for _, v := range vs {
			size += len(v)
			if size > 16384 {
				return out, httpingress.ErrInvalid
			}
		}
		cloned[k] = append([]string(nil), vs...)
	}
	if size > 16384 {
		return out, httpingress.ErrInvalid
	}
	raw := bytes.Clone(body)
	defer clear(raw)
	ctx, cancel := context.WithTimeout(parent, time.Second)
	defer cancel()
	before, err := s.state(ctx, tx, trigger)
	if err != nil {
		return out, err
	}
	key, err := s.key(ctx, tx, before)
	if err != nil {
		return out, err
	}
	defer clear(key)
	var ciphertext, wrapped, nonce []byte
	err = tx.QueryRowContext(ctx, `SELECT CASE WHEN octet_length(ciphertext) BETWEEN 48 AND 16400 THEN ciphertext END,CASE WHEN octet_length(wrapped_key)=61 THEN wrapped_key END,CASE WHEN octet_length(nonce)=12 THEN nonce END FROM functions_secret_versions WHERE id=$1 AND project_id=$2 AND environment=$3`, before.scope.SecretVersionID, before.scope.ProjectID, before.scope.Environment).Scan(&ciphertext, &wrapped, &nonce)
	defer clear(ciphertext)
	defer clear(wrapped)
	defer clear(nonce)
	if err != nil || len(ciphertext) < 48 || len(ciphertext) > 16400 || len(wrapped) != 61 || len(nonce) != 12 {
		return out, ErrUnavailable
	}
	if _, err = s.current(ctx, tx, before); err != nil {
		return out, err
	}
	binding := security.SecretBinding{ProjectID: before.scope.ProjectID, Environment: before.scope.Environment, SecretID: before.scope.SecretID, Version: before.scope.SecretVersion, KeyID: before.scope.KeyID}
	wrapBinding := binding
	wrapBinding.KeyID = "wrap:" + binding.KeyID
	dek, err := security.OpenSecret(key, wrapped, wrapBinding)
	defer clear(dek)
	if err != nil || len(dek) != 32 {
		return out, ErrUnavailable
	}
	blob := make([]byte, 1, 1+len(nonce)+len(ciphertext))
	blob[0] = 1
	blob = append(blob, nonce...)
	blob = append(blob, ciphertext...)
	defer clear(blob)
	plain, err := security.OpenSecret(dek, blob, binding)
	defer clear(plain)
	if err != nil {
		return out, ErrUnavailable
	}
	if _, err = s.current(ctx, tx, before); err != nil {
		return out, err
	}
	latest, err := s.key(ctx, tx, before)
	defer clear(latest)
	if err != nil || !bytes.Equal(key, latest) {
		return out, ErrUnavailable
	}
	final, err := s.current(ctx, tx, before)
	if err != nil {
		return out, err
	}
	verified, err := httpingress.Verify(trigger, cloned, raw, plain, final.now)
	if err != nil {
		return out, err
	}
	if !s.bound(ctx, tx) {
		return out, ErrUnavailable
	}
	return httpingress.Authenticated{Scope: before.scope, EventID: verified.EventID, SignedAt: verified.SignedAt, BodySHA256: verified.BodySHA256}, nil
}
