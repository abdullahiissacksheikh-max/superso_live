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
	"strings"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/triggerauthority"
)

// TriggerMACPolicy qualifies dedicated trigger-input keys on every use. It must
// use this transaction for Core policy and never fall back to owner/app keys.
type TriggerMACPolicy interface {
	AllowTriggerInputMAC(context.Context, *sql.Tx, execution.TriggerIdentity, string) error
}
type TriggerMACKeys struct {
	active string
	keys   map[string][]byte
	policy TriggerMACPolicy
}

func NewTriggerMACKeys(active string, keys map[string][]byte, policy TriggerMACPolicy) (*TriggerMACKeys, error) {
	if !keyID.MatchString(active) || absent(policy) {
		return nil, ErrUnavailable
	}
	out := &TriggerMACKeys{active: active, keys: map[string][]byte{}, policy: policy}
	for id, k := range keys {
		if !keyID.MatchString(id) || len(k) != 32 {
			return nil, ErrUnavailable
		}
		out.keys[id] = append([]byte(nil), k...)
	}
	if len(out.keys[active]) != 32 {
		return nil, ErrUnavailable
	}
	return out, nil
}

// TriggerInputs publishes actual private encrypted literal schedule inputs. It
// has no event interpolation, plaintext SQL store or installed qualification.
type TriggerInputs struct {
	DB      *sql.DB
	Objects *Objects
	MAC     *TriggerMACKeys
}

var _ execution.TriggerInputs = (*TriggerInputs)(nil)

func (s *TriggerInputs) Database() *sql.DB {
	if s == nil {
		return nil
	}
	return s.DB
}
func (s *TriggerInputs) authorize(ctx context.Context, tx *sql.Tx, i execution.TriggerIdentity) error {
	if s == nil || s.DB == nil || s.Objects == nil || absent(s.Objects.Gateway) || s.MAC == nil || absent(s.MAC.policy) || tx == nil {
		return ErrUnavailable
	}
	return execution.CheckTriggerIdentity(ctx, tx, i)
}
func (s *TriggerInputs) literal(ctx context.Context, tx *sql.Tx, i execution.TriggerIdentity) ([]byte, error) {
	if err := s.authorize(ctx, tx, i); err != nil {
		return nil, err
	}
	var raw []byte
	if tx.QueryRowContext(ctx, `SELECT coalesce(input_template,'null'::jsonb) FROM functions_triggers WHERE id=$1 AND project_id=$2 AND environment=$3 AND function_id=$4 AND type='schedule' AND enabled AND deleted_at IS NULL`, i.Request.TriggerID, i.Request.ProjectID, i.Request.Environment, i.Request.FunctionID).Scan(&raw) != nil {
		return nil, ErrUnavailable
	}
	out, err := canonical(raw)
	clear(raw)
	return out, err
}
func (s *TriggerInputs) fingerprint(ctx context.Context, tx *sql.Tx, i execution.TriggerIdentity, id string, body []byte, object uuid.UUID) (execution.InputFingerprint, error) {
	var out execution.InputFingerprint
	if err := s.authorize(ctx, tx, i); err != nil {
		return out, err
	}
	if id == "" {
		id = s.MAC.active
	}
	key := s.MAC.keys[id]
	if len(key) != 32 {
		return out, ErrUnavailable
	}
	before, err := execution.TriggerNativeSnapshot(ctx, tx, i, object)
	if err != nil {
		return out, err
	}
	if err = s.MAC.policy.AllowTriggerInputMAC(ctx, tx, i, id); err != nil {
		return out, ErrUnavailable
	}
	after, err := execution.TriggerNativeSnapshot(ctx, tx, i, object)
	if err != nil || before != after {
		return out, ErrUnavailable
	}
	binding, _ := json.Marshal(struct {
		Identity    execution.TriggerIdentity
		InputSHA256 string
	}{i, digest(body)})
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte("superso.functions.trigger-input-fingerprint/1\x00"))
	mac.Write(binding)
	clear(binding)
	return execution.InputFingerprint{KeyID: id, MAC: hex.EncodeToString(mac.Sum(nil)), PlaintextBytes: len(body)}, nil
}
func triggerInputScope(i execution.TriggerIdentity) accounting.Scope {
	return accounting.Scope{ProjectID: i.Request.ProjectID, Environment: i.Request.Environment}
}
func triggerInputStorageKey(i execution.TriggerIdentity, sha string, id uuid.UUID) string {
	return strings.Join([]string{"private", i.Request.ProjectID.String(), i.Request.Environment, "input", sha, id.String()}, "/")
}
func validTriggerInputCharge(c accounting.Charge, i execution.TriggerIdentity) bool {
	return c.State == "charged" && c.Bytes.Valid && c.Bytes.Int64 == c.Object.SizeBytes && c.Object.Kind == "input" && c.Object.State == "verified" && c.Object.ManifestSHA256 == nil && c.Object.SigningKeyID == nil && c.Object.StorageKey == triggerInputStorageKey(i, c.Object.SHA256, c.Object.ID) && c.Origin.Valid && c.Reference.Valid && c.ChargedAt.Valid && !c.ReleasedAt.Valid && !c.ReleaseEvidence.Valid
}
func (s *TriggerInputs) verify(ctx context.Context, tx *sql.Tx, i execution.TriggerIdentity, object uuid.UUID, key string, want []byte) (execution.InputFingerprint, error) {
	var out execution.InputFingerprint
	if err := s.authorize(ctx, tx, i); err != nil {
		return out, err
	}
	ledger := accounting.Ledger{}
	sc := triggerInputScope(i)
	c, err := ledger.Inspect(ctx, tx, sc, object)
	if err != nil || !validTriggerInputCharge(c, i) {
		return out, ErrUnavailable
	}
	before, err := execution.TriggerNativeSnapshot(ctx, tx, i, object)
	if err != nil {
		return out, err
	}
	raw, err := s.Objects.open(ctx, tx, objectSpec(sc, c.Object), 256<<10)
	if err != nil {
		return out, err
	}
	defer clear(raw)
	after, err := execution.TriggerNativeSnapshot(ctx, tx, i, object)
	if err != nil || before != after {
		return out, ErrUnavailable
	}
	canon, err := canonical(raw)
	if err != nil {
		return out, err
	}
	defer clear(canon)
	if !bytes.Equal(raw, canon) || !bytes.Equal(want, canon) {
		return out, ErrUnavailable
	}
	return s.fingerprint(ctx, tx, i, key, canon, object)
}
func (s *TriggerInputs) PlanTrigger(ctx context.Context, tx *sql.Tx, i execution.TriggerIdentity) (execution.TriggerInputPlan, error) {
	var out execution.TriggerInputPlan
	body, err := s.literal(ctx, tx, i)
	if err != nil {
		return out, err
	}
	defer clear(body)
	sc := triggerInputScope(i)
	ledger := accounting.Ledger{}
	if err = ledger.LockScope(ctx, tx, sc, true); err != nil {
		return out, err
	}
	var object uuid.UUID
	err = tx.QueryRowContext(ctx, `SELECT id FROM functions_objects WHERE project_id=$1 AND environment=$2 AND kind='input' AND sha256=$3 FOR UPDATE`, sc.ProjectID, sc.Environment, digest(body)).Scan(&object)
	var fp execution.InputFingerprint
	newBytes := int64(len(body))
	if errors.Is(err, sql.ErrNoRows) {
		object = uuid.New()
		fp, err = s.fingerprint(ctx, tx, i, "", body, object)
	} else if err == nil {
		newBytes = 0
		fp, err = s.verify(ctx, tx, i, object, "", body)
	}
	if err != nil {
		return out, err
	}
	return execution.TriggerInputPlan{ObjectID: object, SHA256: digest(body), Fingerprint: fp.MAC, KeyID: fp.KeyID, PlaintextBytes: fp.PlaintextBytes, NewBytes: newBytes}, nil
}
func (s *TriggerInputs) PublishTrigger(ctx context.Context, tx *sql.Tx, i execution.TriggerIdentity, p execution.TriggerInputPlan) (uuid.UUID, error) {
	body, err := s.literal(ctx, tx, i)
	if err != nil {
		return uuid.Nil, err
	}
	defer clear(body)
	if p.ObjectID == uuid.Nil || p.SHA256 != digest(body) || p.PlaintextBytes != len(body) || p.NewBytes != 0 && p.NewBytes != int64(len(body)) {
		return uuid.Nil, ErrUnavailable
	}
	fp, err := s.fingerprint(ctx, tx, i, p.KeyID, body, p.ObjectID)
	if err != nil || fp.MAC != p.Fingerprint || fp.PlaintextBytes != p.PlaintextBytes {
		return uuid.Nil, ErrUnavailable
	}
	sc := triggerInputScope(i)
	ledger := accounting.Ledger{}
	if p.NewBytes == 0 {
		fp, err = s.verify(ctx, tx, i, p.ObjectID, p.KeyID, body)
		if err != nil || fp.MAC != p.Fingerprint {
			return uuid.Nil, ErrUnavailable
		}
		return p.ObjectID, nil
	}
	var exists bool
	if tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_objects WHERE project_id=$1 AND environment=$2 AND kind='input' AND sha256=$3)`, sc.ProjectID, sc.Environment, p.SHA256).Scan(&exists) != nil || exists {
		return uuid.Nil, ErrUnavailable
	}
	hold, err := ledger.ReserveDirect(ctx, tx, sc, p.NewBytes)
	if err != nil {
		return uuid.Nil, err
	}
	obj := accounting.Object{ID: p.ObjectID, Kind: "input", SHA256: p.SHA256, StorageKey: triggerInputStorageKey(i, p.SHA256, p.ObjectID), SizeBytes: int64(len(body)), State: "verified"}
	if err = ledger.InsertUncharged(ctx, tx, sc, obj); err != nil {
		return uuid.Nil, err
	}
	before, err := execution.TriggerNativeSnapshot(ctx, tx, i, p.ObjectID)
	if err != nil {
		return uuid.Nil, err
	}
	if err = s.Objects.put(ctx, tx, objectSpec(sc, obj), body); err != nil {
		return uuid.Nil, err
	}
	after, err := execution.TriggerNativeSnapshot(ctx, tx, i, p.ObjectID)
	if err != nil || before != after {
		return uuid.Nil, ErrUnavailable
	}
	if err = ledger.ChargeDirect(ctx, tx, hold, p.ObjectID); err != nil {
		return uuid.Nil, err
	}
	fp, err = s.verifyNew(ctx, tx, i, obj, p.KeyID, body)
	if err != nil || fp.MAC != p.Fingerprint {
		return uuid.Nil, ErrUnavailable
	}
	return p.ObjectID, nil
}

// verifyNew is verify for an object created in this still uncommitted
// transaction, without a custody open (the independent observer authorizes
// opens only for committed objects). What the open provided is enforced
// before the put: literal() returns canonical(template), bounded to 256 KiB
// of canonical JSON, and Objects.put verified the gateway-signed receipt for
// these exact bytes and the spec's size/SHA-256. Authorization, the exact
// charged ledger row and a fresh fingerprint (with its native snapshot fence
// and MAC policy) are re-checked here.
func (s *TriggerInputs) verifyNew(ctx context.Context, tx *sql.Tx, i execution.TriggerIdentity, obj accounting.Object, key string, body []byte) (execution.InputFingerprint, error) {
	var out execution.InputFingerprint
	if err := s.authorize(ctx, tx, i); err != nil {
		return out, err
	}
	c, err := (accounting.Ledger{}).Inspect(ctx, tx, triggerInputScope(i), obj.ID)
	if err != nil || c.Object != obj || !validTriggerInputCharge(c, i) || c.Object.SizeBytes != int64(len(body)) || c.Object.SHA256 != digest(body) || len(body) < 1 || len(body) > 256<<10 {
		return out, ErrUnavailable
	}
	return s.fingerprint(ctx, tx, i, key, body, obj.ID)
}

// VerifyTriggerExecutionInput verifies the ORIGINAL durable schedule fingerprint
// and actual ciphertext after admission. It releases no plaintext and activates
// no W10/W11/broker consumer. Current producer authorization is separate.
func (s *TriggerInputs) VerifyTriggerExecutionInput(ctx context.Context, tx *sql.Tx, p triggerauthority.Proof) error {
	if s == nil || s.DB == nil || s.Objects == nil || absent(s.Objects.Gateway) || s.MAC == nil || absent(s.MAC.policy) || tx == nil {
		return ErrUnavailable
	}
	scope := triggerauthority.Scope{ProjectID: p.ProjectID, Environment: p.Environment, FunctionID: p.FunctionID, ExecutionID: p.ExecutionID, AnchorSHA256: p.AnchorSHA256}
	current, err := triggerauthority.Read(ctx, tx, scope)
	if err != nil || current != p {
		return ErrUnavailable
	}
	source, err := triggerauthority.ReadSource(ctx, tx, p)
	if err != nil {
		return ErrUnavailable
	}
	snapshot, err := json.Marshal(source.Trigger)
	if err != nil {
		return ErrUnavailable
	}
	event, err := json.Marshal(triggerauthority.Event{EventID: p.EventID, Type: "schedule.tick", SchemaVersion: 1, OccurredAt: source.ScheduledAt})
	if err != nil {
		return ErrUnavailable
	}
	i := execution.TriggerIdentity{Request: execution.TriggerRequest{ProjectID: p.ProjectID, FunctionID: p.FunctionID, TriggerID: p.TriggerID, DeliveryID: p.DeliveryID, EventID: p.EventID, Environment: p.Environment, Snapshot: string(snapshot), Event: string(event), Revision: p.TriggerRevision, ScheduledAt: source.ScheduledAt}, DeploymentID: p.DeploymentID, ConfigurationID: p.ConfigurationID, PolicyEpoch: p.PolicyEpoch, SnapshotSHA256: p.TriggerSnapshotSHA256, PayloadSHA256: p.PayloadSHA256, DeadlineAt: p.DeadlineAt}
	key := s.MAC.keys[p.InputMACKeyID]
	if len(key) != 32 {
		return ErrUnavailable
	}
	baseline, err := triggerauthority.NativeSnapshot(ctx, tx, p)
	if err != nil {
		return ErrUnavailable
	}
	if s.MAC.policy.AllowTriggerInputMAC(ctx, tx, i, p.InputMACKeyID) != nil {
		return ErrUnavailable
	}
	after, err := triggerauthority.NativeSnapshot(ctx, tx, p)
	if err != nil || after != baseline {
		return ErrUnavailable
	}
	binding, err := json.Marshal(struct {
		Identity    execution.TriggerIdentity
		InputSHA256 string
	}{i, p.InputSHA256})
	if err != nil {
		return ErrUnavailable
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte("superso.functions.trigger-input-fingerprint/1\x00"))
	mac.Write(binding)
	clear(binding)
	expected, err := hex.DecodeString(p.InputMAC)
	if err != nil || !hmac.Equal(mac.Sum(nil), expected) {
		return ErrUnavailable
	}
	charge, err := (accounting.Ledger{}).Inspect(ctx, tx, triggerInputScope(i), p.InputObjectID)
	if err != nil || !validTriggerInputCharge(charge, i) {
		return ErrUnavailable
	}
	spec := objectSpec(triggerInputScope(i), charge.Object)
	if triggerauthority.BindingHash(spec) != p.InputBindingSHA256 {
		return ErrUnavailable
	}
	body, err := s.Objects.open(ctx, tx, spec, 256<<10)
	defer clear(body)
	if err != nil || len(body) != p.InputBytes || digest(body) != p.InputSHA256 {
		return ErrUnavailable
	}
	canon, err := canonical(body)
	defer clear(canon)
	if err != nil || !bytes.Equal(canon, body) {
		return ErrUnavailable
	}
	if s.MAC.policy.AllowTriggerInputMAC(ctx, tx, i, p.InputMACKeyID) != nil {
		return ErrUnavailable
	}
	after, err = triggerauthority.NativeSnapshot(ctx, tx, p)
	if err != nil || after != baseline {
		return ErrUnavailable
	}
	current, err = triggerauthority.Read(ctx, tx, scope)
	if err != nil || current != p {
		return ErrUnavailable
	}
	return nil
}
