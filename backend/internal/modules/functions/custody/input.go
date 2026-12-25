package custody

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/nativeauth"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

// MACPolicy independently verifies dedicated key custody/revocation on EVERY
// use, including retained idempotency keys. No JWT, wrapping or engineering key
// fallback exists. It must use tx for SQL-dependent policy checks.
type MACPolicy interface {
	AllowInputMAC(context.Context, *sql.Tx, execution.InputScope, string) error
}
type MACKeys struct {
	active string
	keys   map[string][]byte
	policy MACPolicy
}

var keyID = regexp.MustCompile(`^[a-z][a-z0-9._-]{0,127}$`)

func NewMACKeys(active string, keys map[string][]byte, policy MACPolicy) (*MACKeys, error) {
	if !keyID.MatchString(active) || absent(policy) {
		return nil, ErrUnavailable
	}
	r := &MACKeys{active: active, keys: map[string][]byte{}, policy: policy}
	for id, key := range keys {
		if !keyID.MatchString(id) || len(key) != 32 {
			return nil, ErrUnavailable
		}
		r.keys[id] = append([]byte(nil), key...)
	}
	if r.keys[active] == nil {
		return nil, ErrUnavailable
	}
	return r, nil
}

type Inputs struct {
	DB      *sql.DB
	Objects *Objects
	MAC     *MACKeys
}

var _ execution.TransactionalInputPublisher = (*Inputs)(nil)

func (s *Inputs) Database() *sql.DB {
	if s == nil {
		return nil
	}
	return s.DB
}

func (s *Inputs) authorize(ctx context.Context, tx *sql.Tx, scope execution.InputScope) error {
	if s == nil || s.DB == nil || s.Objects == nil || s.MAC == nil || tx == nil || scope.Principal.ProjectID == uuid.Nil || scope.FunctionID == uuid.Nil {
		return ErrUnavailable
	}
	p := scope.Principal
	// Match the existing Core project environment domain; infrastructure stage is
	// selected by its isolated database, never by relabeling a project to staging.
	if p.Environment != "development" && p.Environment != "production" {
		return execution.ErrDenied
	}
	if e := (nativeauth.Authority{}).Authorize(ctx, tx, p, "admit"); e != nil {
		return e
	}
	var ok bool
	e := tx.QueryRowContext(ctx, `SELECT p.status='active' AND NOT p.is_archived AND NOT EXISTS(SELECT 1 FROM functions_operations o WHERE o.project_id=p.id AND o.kind='internal_project_delete') FROM projects p JOIN functions_functions f ON f.project_id=p.id AND f.environment=p.environment::text WHERE p.id=$1 AND p.environment::text=$2 AND f.id=$3 FOR SHARE OF p`, p.ProjectID, p.Environment, scope.FunctionID).Scan(&ok)
	if e != nil || !ok {
		return execution.ErrDenied
	}
	return nil
}
func canonical(raw []byte) ([]byte, error) {
	if fnruntime.ValidateJSON(raw, 256<<10) != nil {
		return nil, execution.ErrInvalid
	}
	var v any
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if d.Decode(&v) != nil {
		return nil, execution.ErrInvalid
	}
	b, e := json.Marshal(v)
	if e != nil || len(b) > 256<<10 {
		return nil, execution.ErrInvalid
	}
	return b, nil
}
func (s *Inputs) Fingerprint(ctx context.Context, tx *sql.Tx, scope execution.InputScope, id string, raw json.RawMessage) (execution.InputFingerprint, error) {
	var out execution.InputFingerprint
	if e := s.authorize(ctx, tx, scope); e != nil {
		return out, e
	}
	if id == "" {
		id = s.MAC.active
	}
	key := s.MAC.keys[id]
	if len(key) != 32 || absent(s.MAC.policy) || s.MAC.policy.AllowInputMAC(ctx, tx, scope, id) != nil {
		return out, ErrUnavailable
	}
	b, e := canonical(raw)
	if e != nil {
		return out, e
	}
	defer clear(b)
	// Function and invocation mode are bound separately by admission's request
	// hash. Actor binding prevents reuse of another user's idempotency MAC.
	p := scope.Principal
	binding, _ := json.Marshal([]any{p.ProjectID, p.Environment, p.KeyID, p.OwnerID, p.SubjectID, digest(b)})
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte("superso.functions.input-fingerprint/1\x00"))
	mac.Write(binding)
	return execution.InputFingerprint{KeyID: id, MAC: hex.EncodeToString(mac.Sum(nil)), PlaintextBytes: len(b)}, nil
}
func (s *Inputs) Plan(ctx context.Context, tx *sql.Tx, scope execution.InputScope, sha string, size int64) (execution.InputPlan, error) {
	var out execution.InputPlan
	if e := s.authorize(ctx, tx, scope); e != nil {
		return out, e
	}
	if !validDigest(sha) || size < 1 || size > 256<<10 {
		return out, execution.ErrInvalid
	}
	ledger := accounting.Ledger{}
	sc := accounting.Scope{ProjectID: scope.Principal.ProjectID, Environment: scope.Principal.Environment}
	if e := ledger.LockScope(ctx, tx, sc, true); e != nil {
		return out, e
	}
	var id uuid.UUID
	e := tx.QueryRowContext(ctx, `SELECT id FROM functions_objects WHERE project_id=$1 AND environment=$2 AND kind='input' AND sha256=$3 FOR UPDATE`, sc.ProjectID, sc.Environment, sha).Scan(&id)
	if errors.Is(e, sql.ErrNoRows) {
		return execution.InputPlan{ObjectID: uuid.New(), NewBytes: size}, nil
	}
	if e != nil {
		return out, e
	}
	c, e := ledger.Inspect(ctx, tx, sc, id)
	if e != nil || c.State != "charged" || !c.Bytes.Valid || c.Bytes.Int64 != size || c.Object.SizeBytes != size || c.Object.State != "verified" {
		return out, ErrUnavailable
	}
	return execution.InputPlan{ObjectID: id, NewBytes: 0}, nil
}
func (s *Inputs) Publish(ctx context.Context, tx *sql.Tx, a execution.AuthorizedInput, raw json.RawMessage) (execution.PublishedInput, error) {
	var out execution.PublishedInput
	if e := s.authorize(ctx, tx, a.Scope); e != nil {
		return out, e
	}
	body, e := canonical(raw)
	if e != nil {
		return out, e
	}
	defer clear(body)
	if !bytes.Equal(body, raw) || a.ObjectID == uuid.Nil || a.InputSHA256 != digest(body) || a.PlaintextBytes != len(body) || a.IdempotencyKey == uuid.Nil || a.PolicyEpoch < 0 || a.DeploymentID == uuid.Nil || a.ConfigurationID == uuid.Nil {
		return out, ErrUnavailable
	}
	now, e := clock(ctx, tx)
	if e != nil || !a.DeadlineAt.After(now) {
		return out, ErrUnavailable
	}
	var current bool
	e = tx.QueryRowContext(ctx, `SELECT f.enabled AND f.state='enabled' AND f.policy_epoch=$4 AND f.active_deployment_id=$5 AND d.state='active' AND d.configuration_id=$6 FROM functions_functions f JOIN functions_deployments d ON d.id=f.active_deployment_id AND d.function_id=f.id AND d.project_id=f.project_id AND d.environment=f.environment WHERE f.id=$1 AND f.project_id=$2 AND f.environment=$3 FOR SHARE OF f,d`, a.Scope.FunctionID, a.Scope.Principal.ProjectID, a.Scope.Principal.Environment, a.PolicyEpoch, a.DeploymentID, a.ConfigurationID).Scan(&current)
	if e != nil || !current {
		return out, ErrUnavailable
	}
	fp, e := s.Fingerprint(ctx, tx, a.Scope, a.Fingerprint.KeyID, body)
	if e != nil || fp != a.Fingerprint {
		return out, ErrUnavailable
	}
	plan, e := s.Plan(ctx, tx, a.Scope, a.InputSHA256, int64(len(body)))
	if e != nil {
		return out, e
	}
	sc := accounting.Scope{ProjectID: a.Scope.Principal.ProjectID, Environment: a.Scope.Principal.Environment}
	ledger := accounting.Ledger{}
	if plan.NewBytes == 0 {
		if plan.ObjectID != a.ObjectID || a.NewBytes != 0 {
			return out, ErrUnavailable
		}
		v, e := s.VerifyInputAtKey(ctx, tx, a.Scope, a.ObjectID, a.Fingerprint.KeyID)
		if e != nil || v.RequestFingerprint != fp.MAC || v.PlaintextBytes != len(body) {
			return out, ErrUnavailable
		}
		now, e = clock(ctx, tx)
		if e != nil || !a.DeadlineAt.After(now) {
			return out, ErrUnavailable
		}
		return execution.PublishedInput{ObjectID: a.ObjectID}, nil
	}
	if a.NewBytes != int64(len(body)) {
		return out, ErrUnavailable
	}
	obj := accounting.Object{ID: a.ObjectID, Kind: "input", SHA256: a.InputSHA256, StorageKey: strings.Join([]string{"private", sc.ProjectID.String(), sc.Environment, "input", a.InputSHA256, a.ObjectID.String()}, "/"), SizeBytes: int64(len(body)), State: "verified"}
	hold, e := ledger.ReserveDirect(ctx, tx, sc, a.NewBytes)
	if e != nil {
		return out, e
	}
	if e = ledger.InsertUncharged(ctx, tx, sc, obj); e != nil {
		return out, e
	}
	if e = s.Objects.put(ctx, tx, objectSpec(sc, obj), body); e != nil {
		return out, e
	}
	if e = ledger.ChargeDirect(ctx, tx, hold, obj.ID); e != nil {
		return out, e
	}
	v, e := s.verifyNewInput(ctx, tx, a.Scope, obj, fp.KeyID, body)
	if e != nil || v.RequestFingerprint != fp.MAC || v.PlaintextBytes != len(body) {
		return out, ErrUnavailable
	}
	now, e = clock(ctx, tx)
	if e != nil || !a.DeadlineAt.After(now) {
		return out, ErrUnavailable
	}
	return execution.PublishedInput{ObjectID: obj.ID}, nil
}

// verifyNewInput is VerifyInputAtKey for an object created in this still
// uncommitted transaction, without a custody open (the independent observer
// authorizes opens only for committed objects). What the open provided is
// already enforced before the put: canonical(raw) bounds the body to
// 256 KiB of canonical JSON and Publish requires body == raw; Objects.put
// verified the gateway-signed receipt for these exact bytes and the spec's
// size/SHA-256. Authorization, the exact charged ledger row and a fresh
// fingerprint under the current MAC policy are re-checked here.
func (s *Inputs) verifyNewInput(ctx context.Context, tx *sql.Tx, scope execution.InputScope, obj accounting.Object, key string, body []byte) (execution.VerifiedInput, error) {
	var out execution.VerifiedInput
	if e := s.authorize(ctx, tx, scope); e != nil {
		return out, e
	}
	sc := accounting.Scope{ProjectID: scope.Principal.ProjectID, Environment: scope.Principal.Environment}
	c, e := (accounting.Ledger{}).Inspect(ctx, tx, sc, obj.ID)
	if e != nil || c.Object != obj || c.State != "charged" || !c.Bytes.Valid || c.Bytes.Int64 != c.Object.SizeBytes || c.Object.State != "verified" || c.Object.Kind != "input" || c.Object.SizeBytes != int64(len(body)) || c.Object.SHA256 != digest(body) || len(body) < 1 || len(body) > 256<<10 {
		return out, ErrUnavailable
	}
	fp, e := s.Fingerprint(ctx, tx, scope, key, body)
	if e != nil {
		return out, e
	}
	return execution.VerifiedInput{RequestFingerprint: fp.MAC, PlaintextBytes: len(body)}, nil
}
func (s *Inputs) VerifyInputAtKey(ctx context.Context, tx *sql.Tx, scope execution.InputScope, id uuid.UUID, key string) (execution.VerifiedInput, error) {
	var out execution.VerifiedInput
	if e := s.authorize(ctx, tx, scope); e != nil {
		return out, e
	}
	sc := accounting.Scope{ProjectID: scope.Principal.ProjectID, Environment: scope.Principal.Environment}
	c, e := (accounting.Ledger{}).Inspect(ctx, tx, sc, id)
	if e != nil || c.State != "charged" || !c.Bytes.Valid || c.Bytes.Int64 != c.Object.SizeBytes || c.Object.State != "verified" || c.Object.Kind != "input" {
		return out, ErrUnavailable
	}
	b, e := s.Objects.open(ctx, tx, objectSpec(sc, c.Object), 256<<10)
	if e != nil {
		return out, e
	}
	defer clear(b)
	canon, e := canonical(b)
	if e != nil {
		return out, e
	}
	defer clear(canon)
	if !bytes.Equal(canon, b) {
		return out, ErrUnavailable
	}
	fp, e := s.Fingerprint(ctx, tx, scope, key, b)
	if e != nil {
		return out, e
	}
	return execution.VerifiedInput{RequestFingerprint: fp.MAC, PlaintextBytes: len(b)}, nil
}
