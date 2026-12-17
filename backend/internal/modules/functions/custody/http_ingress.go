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
	"github.com/google/uuid"
	"io"
	"net/http"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/execution"
	h "superso.io/core/internal/modules/functions/httpingress"
	"superso.io/core/internal/modules/functions/triggerauthority"
	"time"
)

var ErrHTTPConflict = h.ErrHTTPConflict

type HTTPQualification interface {
	Database() *sql.DB
	QualifyHTTP(context.Context, *sql.Tx, execution.HTTPProof, execution.DeploymentAuthority, bool) error
}

// HTTPIngress is intentionally private to native composition. No public route
// may use this until worker authority, transport and both migration gates pass.
type HTTPIngress struct {
	auth    *HTTPAuth
	objects *Objects
	policy  HTTPQualification
	key     string
	keys    map[string][]byte
}

func NewHTTPIngress(auth *HTTPAuth, objects *Objects, policy HTTPQualification, key string, keys map[string][]byte) (*HTTPIngress, error) {
	if auth.Database() == nil || objects == nil || absent(objects.Gateway) || absent(policy) || policy.Database() != auth.Database() || len(keys[key]) != 32 || len(keys) > 128 {
		return nil, ErrUnavailable
	}
	s := &HTTPIngress{auth: auth, objects: objects, policy: policy, key: key, keys: map[string][]byte{}}
	for id, k := range keys {
		if !keyID.MatchString(id) || len(k) != 32 || [32]byte(k) == [32]byte{} {
			return nil, ErrUnavailable
		}
		s.keys[id] = bytes.Clone(k)
	}
	return s, nil
}

// A positive wait is an already committed attempt limit, never an admission.
func (s *HTTPIngress) Admit(ctx context.Context, budget *h.BodyBudget, limit int, id uuid.UUID, headers http.Header, body io.Reader) (time.Duration, error) {
	if s == nil || s.auth.Database() == nil || absent(s.policy) || s.policy.Database() != s.auth.Database() {
		return 0, ErrUnavailable
	}
	return s.auth.WithVerifiedHTTP(ctx, budget, limit, id, headers, body, s.admit)
}

func (s *HTTPIngress) qualify(ctx context.Context, tx *sql.Tx, p execution.HTTPProof, replay bool) error {
	before, err := p.Snapshot(ctx, tx)
	if err != nil {
		return ErrUnavailable
	}
	a, err := p.Current(ctx, tx)
	if err != nil || s.policy.QualifyHTTP(ctx, tx, p, a, replay) != nil {
		return ErrUnavailable
	}
	after, err := p.Snapshot(ctx, tx)
	if err != nil || before != after {
		return ErrUnavailable
	}
	return nil
}

func (s *HTTPIngress) mac(p execution.HTTPProof) string {
	key := s.keys[p.KeyID]
	if len(key) != 32 {
		return ""
	}
	p.MAC = ""
	b, e := json.Marshal(p)
	if e != nil {
		return ""
	}
	m := hmac.New(sha256.New, key)
	m.Write([]byte("superso.signed-http/1\n"))
	m.Write(b)
	return hex.EncodeToString(m.Sum(nil))
}

func (s *HTTPIngress) admit(ctx context.Context, tx *sql.Tx, v h.Authenticated, input h.SignedEventInput) error {
	if !s.auth.bound(ctx, tx) {
		return ErrUnavailable
	}
	a := v.Scope
	initial, err := s.auth.state(ctx, tx, a.TriggerID)
	if err != nil || initial.scope != a {
		return ErrUnavailable
	}
	p := execution.HTTPProof{Schema: "signed_http/1", Scope: a, EventID: v.EventID, RawSHA: v.BodySHA256, InputSHA: digest(input.Input), InputBytes: len(input.Input), KeyID: s.key}
	err = tx.QueryRowContext(ctx, `INSERT INTO functions_deliveries(project_id,environment,trigger_id,event_id,payload_hash,state,trigger_revision,trigger_snapshot)
 SELECT t.project_id,t.environment,t.id,$2,$3,'pending',t.revision,to_jsonb(t) FROM functions_triggers t WHERE t.id=$1
 ON CONFLICT(trigger_id,event_id) DO NOTHING RETURNING id`, a.TriggerID, v.EventID, v.BodySHA256).Scan(&p.DeliveryID)
	if errors.Is(err, sql.ErrNoRows) {
		if err = s.replay(ctx, tx, p); err != nil {
			return err
		}
		_, err = s.auth.current(ctx, tx, initial)
		return err
	}
	if err != nil {
		return ErrUnavailable
	}
	sc := accounting.Scope{ProjectID: a.ProjectID, Environment: a.Environment}
	var extra int64
	err = tx.QueryRowContext(ctx, `SELECT id FROM functions_objects WHERE project_id=$1 AND environment=$2 AND kind='input' AND sha256=$3 FOR UPDATE`, a.ProjectID, a.Environment, p.InputSHA).Scan(&p.ObjectID)
	if errors.Is(err, sql.ErrNoRows) {
		p.ObjectID = uuid.New()
		extra = int64(p.InputBytes)
	} else if err != nil {
		return ErrUnavailable
	}
	p, err = execution.PrepareHTTP(ctx, tx, p, extra)
	if err != nil {
		return err
	}
	obj := accounting.Object{ID: p.ObjectID, Kind: "input", State: "verified", SHA256: p.InputSHA, SizeBytes: int64(p.InputBytes), StorageKey: "private/" + a.ProjectID.String() + "/" + a.Environment + "/input/" + p.InputSHA + "/" + p.ObjectID.String()}
	spec := objectSpec(sc, obj)
	p.Binding = triggerauthority.BindingHash(spec)
	if err = s.qualify(ctx, tx, p, false); err != nil {
		return err
	}
	p.MAC = s.mac(p)
	if p.MAC == "" {
		return ErrUnavailable
	}
	ledger := accounting.Ledger{}
	if extra > 0 {
		hold, e := ledger.ReserveDirect(ctx, tx, sc, extra)
		if e != nil {
			return e
		}
		if e = ledger.InsertUncharged(ctx, tx, sc, obj); e != nil {
			return e
		}
		before, e := p.Snapshot(ctx, tx)
		if e != nil || s.objects.put(ctx, tx, spec, input.Input) != nil {
			return ErrUnavailable
		}
		after, e := p.Snapshot(ctx, tx)
		if e != nil || before != after {
			return ErrUnavailable
		}
		if e = ledger.ChargeDirect(ctx, tx, hold, obj.ID); e != nil {
			return e
		}
	}
	raw, e := s.readInput(ctx, tx, p)
	defer clear(raw)
	if e != nil || !bytes.Equal(raw, input.Input) || s.qualify(ctx, tx, p, false) != nil {
		return ErrUnavailable
	}
	if _, err = s.auth.current(ctx, tx, initial); err != nil {
		return err
	}
	return p.CommitGraph(ctx, tx)
}

func (s *HTTPIngress) readInput(ctx context.Context, tx *sql.Tx, p execution.HTTPProof) ([]byte, error) {
	sc := accounting.Scope{ProjectID: p.Scope.ProjectID, Environment: p.Scope.Environment}
	charge, e := (accounting.Ledger{}).Inspect(ctx, tx, sc, p.ObjectID)
	if e != nil || charge.State != "charged" || !charge.Bytes.Valid || charge.Bytes.Int64 != int64(p.InputBytes) || charge.Object.Kind != "input" || charge.Object.State != "verified" || charge.Object.SHA256 != p.InputSHA || charge.Object.SizeBytes != int64(p.InputBytes) || charge.Object.ManifestSHA256 != nil || charge.Object.SigningKeyID != nil {
		return nil, ErrUnavailable
	}
	spec := objectSpec(sc, charge.Object)
	if triggerauthority.BindingHash(spec) != p.Binding {
		return nil, ErrUnavailable
	}
	before, e := p.Snapshot(ctx, tx)
	if e != nil {
		return nil, ErrUnavailable
	}
	raw, e := s.objects.open(ctx, tx, spec, 256<<10)
	after, err := p.Snapshot(ctx, tx)
	if e != nil || err != nil || before != after || digest(raw) != p.InputSHA {
		clear(raw)
		return nil, ErrUnavailable
	}
	return raw, nil
}

func (s *HTTPIngress) replay(ctx context.Context, tx *sql.Tx, want execution.HTTPProof) error {
	var hash string
	var raw []byte
	var id uuid.UUID
	var valid sql.NullBool
	err := tx.QueryRowContext(ctx, `SELECT d.payload_hash,d.http_admission_proof,d.id,
 d.state='admitted' AND d.execution_id IS NULL AND d.scheduled_at IS NULL AND d.trigger_revision=t.revision AND d.trigger_snapshot=to_jsonb(t)
 AND d.http_execution_id::text=d.http_admission_proof->>'ExecutionID'
 AND EXISTS(SELECT FROM functions_executions e WHERE e.id=d.http_execution_id AND e.project_id=d.project_id AND e.environment=d.environment AND e.function_id=t.function_id AND e.actor_type='trigger' AND e.deployment_id::text=d.http_admission_proof->>'DeploymentID' AND e.input_object_id::text=d.http_admission_proof->>'ObjectID' AND e.deadline_at=(d.http_admission_proof->>'Deadline')::timestamptz)
 FROM functions_deliveries d JOIN functions_triggers t ON t.id=d.trigger_id AND t.project_id=d.project_id AND t.environment=d.environment
 WHERE d.trigger_id=$1 AND d.event_id=$2 AND d.project_id=$3 AND d.environment=$4 FOR UPDATE OF d`, want.Scope.TriggerID, want.EventID, want.Scope.ProjectID, want.Scope.Environment).Scan(&hash, &raw, &id, &valid)
	if err != nil {
		return ErrUnavailable
	}
	if hash != want.RawSHA {
		return ErrHTTPConflict
	}
	var p execution.HTTPProof
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if !valid.Valid || !valid.Bool || dec.Decode(&p) != nil || p.DeliveryID != id || p.Schema != want.Schema || p.Scope != want.Scope || p.EventID != want.EventID || p.RawSHA != hash || p.InputSHA != want.InputSHA || p.InputBytes != want.InputBytes || len(p.MAC) != 64 || s.qualify(ctx, tx, p, true) != nil || !hmac.Equal([]byte(p.MAC), []byte(s.mac(p))) {
		return ErrUnavailable
	}
	return nil
}
