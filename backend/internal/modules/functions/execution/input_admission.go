package execution

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

func canonicalInput(raw []byte) (json.RawMessage, error) {
	if fnruntime.ValidateJSON(raw, 256<<10) != nil {
		return nil, ErrInvalid
	}
	var v any
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if d.Decode(&v) != nil {
		return nil, ErrInvalid
	}
	b, e := json.Marshal(v)
	if e != nil || len(b) > 256<<10 {
		return nil, ErrInvalid
	}
	return b, nil
}
func inputHash(f uuid.UUID, mode, mac string) string {
	b, _ := json.Marshal(struct {
		Function          uuid.UUID
		Mode, Fingerprint string
	}{f, mode, mac})
	return digest(b)
}
func (s *Store) inputScope(ctx context.Context, tx *sql.Tx, p Principal, f uuid.UUID) error {
	if e := s.authorize(ctx, tx, p, "admit", true); e != nil {
		return e
	}
	var id uuid.UUID
	e := tx.QueryRowContext(ctx, `SELECT id FROM functions_functions WHERE id=$1 AND project_id=$2 AND environment=$3 FOR UPDATE`, f, p.ProjectID, p.Environment).Scan(&id)
	if errors.Is(e, sql.ErrNoRows) {
		return ErrNotFound
	}
	if e != nil {
		return e
	}
	if s.InputPublisher == nil {
		return ErrUnavailable
	}
	value := reflect.ValueOf(s.InputPublisher)
	switch value.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		if value.IsNil() {
			return ErrUnavailable
		}
	}
	if s.InputPublisher.Database() != s.DB {
		return ErrUnavailable
	}
	return nil
}
func (s *Store) inputFingerprint(ctx context.Context, tx *sql.Tx, p Principal, req InputAdmission, body json.RawMessage) (InputFingerprint, string, *Accepted, error) {
	var fp InputFingerprint
	if e := s.inputScope(ctx, tx, p, req.FunctionID); e != nil {
		return fp, "", nil, e
	}
	cached, hash, found, e := inputCacheLookup(ctx, tx, p, req.FunctionID, req.IdempotencyKey)
	if e != nil {
		return fp, "", nil, e
	}
	key := ""
	if found {
		key = cached.FingerprintKeyID
	}
	copyBody := append(json.RawMessage(nil), body...)
	defer clear(copyBody)
	fp, e = s.InputPublisher.Fingerprint(ctx, tx, InputScope{p, req.FunctionID}, key, copyBody)
	if e != nil || !inputKeyID.MatchString(fp.KeyID) || !validDigest(fp.MAC) || fp.PlaintextBytes != len(body) || key != "" && fp.KeyID != key {
		return fp, "", nil, ErrUnavailable
	}
	want := inputHash(req.FunctionID, req.Mode, fp.MAC)
	if found {
		if hash != want {
			return fp, "", nil, ErrConflict
		}
		return fp, want, &cached.Accepted, nil
	}
	return fp, want, nil, nil
}
func inputPlan(ctx context.Context, tx *sql.Tx, p Principal, plan InputPlan, sha string, size int64) error {
	if plan.ObjectID == uuid.Nil || (plan.NewBytes != 0 && plan.NewBytes != size) {
		return ErrUnavailable
	}
	var same uuid.UUID
	e := tx.QueryRowContext(ctx, `SELECT id FROM functions_objects WHERE project_id=$1 AND environment=$2 AND kind='input' AND sha256=$3 FOR UPDATE`, p.ProjectID, p.Environment, sha).Scan(&same)
	if errors.Is(e, sql.ErrNoRows) {
		var exists bool
		if tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_objects WHERE id=$1)`, plan.ObjectID).Scan(&exists) != nil || exists || plan.NewBytes != size {
			return ErrUnavailable
		}
		return nil
	}
	if e != nil {
		return e
	}
	if same != plan.ObjectID {
		return ErrUnavailable
	}
	c, e := (accounting.Ledger{}).Inspect(ctx, tx, accounting.Scope{ProjectID: p.ProjectID, Environment: p.Environment}, plan.ObjectID)
	if e != nil || c.Object.Kind != "input" || c.Object.State != "verified" || c.Object.SHA256 != sha || c.Object.SizeBytes != size {
		return ErrUnavailable
	}
	if c.State == "charged" && c.Bytes.Valid && c.Bytes.Int64 == size && plan.NewBytes == 0 {
		return nil
	}
	if c.State == "uncharged" && c.Bytes.Valid && c.Bytes.Int64 == 0 && plan.NewBytes == size {
		return nil
	}
	return ErrUnavailable
}
func (s *Store) planInput(ctx context.Context, tx *sql.Tx, p Principal, req InputAdmission, body json.RawMessage) (InputPlan, error) {
	if e := (accounting.Ledger{}).LockScope(ctx, tx, accounting.Scope{ProjectID: p.ProjectID, Environment: p.Environment}, true); e != nil {
		return InputPlan{}, ErrUnavailable
	}
	plan, e := s.InputPublisher.Plan(ctx, tx, InputScope{p, req.FunctionID}, digest(body), int64(len(body)))
	if e != nil {
		return plan, ErrUnavailable
	}
	return plan, inputPlan(ctx, tx, p, plan, digest(body), int64(len(body)))
}

// inputAttempt commits only authenticated request-attempt throttling. Existing
// exact replay is free; a concurrent not-yet-committed retry may consume an attempt.
func (s *Store) inputAttempt(ctx context.Context, p Principal, req InputAdmission, body json.RawMessage) (*Accepted, error) {
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	_, _, cached, e := s.inputFingerprint(ctx, tx, p, req, body)
	if e != nil {
		return nil, e
	}
	if cached != nil {
		return cached, tx.Commit()
	}
	a, e := deployment(ctx, tx, p, req.FunctionID)
	if e != nil {
		return nil, e
	}
	if e = invocationPolicy(ctx, tx, p, a.Configuration.InvocationPolicy); e != nil {
		return nil, e
	}
	plan, e := s.planInput(ctx, tx, p, req, body)
	if e != nil {
		return nil, e
	}
	budget, e := expectedReservation(a.Configuration.Limits, a.Configuration.RetryPolicy)
	if e != nil {
		return nil, e
	}
	if e = inputCapacity(ctx, tx, p, budget.StorageBytes, plan.NewBytes); e != nil {
		return nil, e
	}
	if e = inputAttempts(ctx, tx, p, req.FunctionID, a.Configuration.InvocationPolicy.MaxPerMinute); e != nil {
		return nil, e
	}
	return nil, tx.Commit()
}
func inputCapacity(ctx context.Context, tx *sql.Tx, p Principal, budget, extra int64) error {
	var queued, max int
	var used, reserved, cap int64
	e := tx.QueryRowContext(ctx, `SELECT queued,max_queue,storage_bytes,reserved_storage_bytes,max_storage_bytes FROM functions_quotas WHERE project_id=$1 FOR UPDATE`, p.ProjectID).Scan(&queued, &max, &used, &reserved, &cap)
	if e != nil {
		return ErrUnavailable
	}
	if queued < 0 || queued >= max || used < 0 || reserved < 0 || used > cap || reserved > cap-used || budget > cap-used-reserved || extra > cap-used-reserved-budget {
		return ErrQuota
	}
	var global int
	if tx.QueryRowContext(ctx, `SELECT count(*) FROM functions_executions WHERE state IN ('queued','retry_wait')`).Scan(&global) != nil {
		return ErrUnavailable
	}
	if global >= 1000 {
		return ErrQuota
	}
	return nil
}

// AdmitWithInput never publishes before current authority, policy, quotas and
// committed request-attempt budget. The second TX atomically charges input and
// creates execution/job/reservation/admission rates/replay. Physical orphans on
// rollback retain gateway holds for the independently qualified reconciler.
func (s *Store) AdmitWithInput(ctx context.Context, p Principal, req InputAdmission) (out Accepted, retErr error) {
	defer func() {
		if retErr != nil {
			out = Accepted{}
		}
	}()
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if req.FunctionID == uuid.Nil || req.IdempotencyKey == uuid.Nil || (req.Mode != "sync" && req.Mode != "async") {
		return out, ErrInvalid
	}
	body, e := canonicalInput(req.Input)
	if e != nil {
		return out, e
	}
	defer clear(body)
	if s == nil || s.DB == nil {
		return out, ErrUnavailable
	}
	cached, e := s.inputAttempt(ctx, p, req, body)
	if e != nil {
		return out, e
	}
	if cached != nil {
		return *cached, nil
	}
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return out, e
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(1398097486,1793)`); e != nil {
		return out, e
	}
	fp, hash, cached, e := s.inputFingerprint(ctx, tx, p, req, body)
	if e != nil {
		return out, e
	}
	if cached != nil {
		return *cached, tx.Commit()
	}
	// Match native parent-before-quota/object ordering before planning custody.
	pinned, e := deployment(ctx, tx, p, req.FunctionID)
	if e != nil {
		return out, e
	}
	if e = invocationPolicy(ctx, tx, p, pinned.Configuration.InvocationPolicy); e != nil {
		return out, e
	}
	plan, e := s.planInput(ctx, tx, p, req, body)
	if e != nil {
		return out, e
	}
	a, budget, e := s.admissionChecks(ctx, tx, p, req.FunctionID, plan.NewBytes)
	if e != nil {
		return out, e
	}
	var used, reserved int64
	var quotaSnapshot []byte
	if tx.QueryRowContext(ctx, `SELECT storage_bytes,reserved_storage_bytes,jsonb_build_object('queued',queued,'running',running,'max_queue',max_queue,'max_concurrency',max_concurrency,'max_storage_bytes',max_storage_bytes,'revision',revision,'environment',environment,'policy',policy) FROM functions_quotas WHERE project_id=$1`, p.ProjectID).Scan(&used, &reserved, &quotaSnapshot) != nil {
		return out, ErrUnavailable
	}
	binding := AuthorizedInput{Scope: InputScope{p, req.FunctionID}, ObjectID: plan.ObjectID, DeploymentID: a.DeploymentID, ConfigurationID: a.ConfigurationID, PolicyEpoch: a.PolicyEpoch, IdempotencyKey: req.IdempotencyKey, Fingerprint: fp, InputSHA256: digest(body), PlaintextBytes: len(body), NewBytes: plan.NewBytes, DeadlineAt: a.DeadlineAt}
	if e = s.authorize(ctx, tx, p, "admit", true); e != nil {
		return out, e
	}
	copyBody := append(json.RawMessage(nil), body...)
	published, e := s.InputPublisher.Publish(ctx, tx, binding, copyBody)
	clear(copyBody)
	if e != nil || published.ObjectID != plan.ObjectID {
		return out, ErrUnavailable
	}
	charge, e := (accounting.Ledger{}).Inspect(ctx, tx, accounting.Scope{ProjectID: p.ProjectID, Environment: p.Environment}, published.ObjectID)
	if e != nil || charge.State != "charged" || !charge.Bytes.Valid || charge.Bytes.Int64 != int64(len(body)) || charge.Object.Kind != "input" || charge.Object.State != "verified" || charge.Object.SHA256 != digest(body) || charge.Object.SizeBytes != int64(len(body)) {
		return out, ErrUnavailable
	}
	info, e := s.InputPublisher.VerifyInputAtKey(ctx, tx, InputScope{p, req.FunctionID}, published.ObjectID, fp.KeyID)
	if e != nil || info.RequestFingerprint != fp.MAC || info.PlaintextBytes != len(body) {
		return out, ErrUnavailable
	}
	var exact bool
	var afterQuota []byte
	if tx.QueryRowContext(ctx, `SELECT storage_bytes=$2+($3::bigint) AND reserved_storage_bytes=$4,jsonb_build_object('queued',queued,'running',running,'max_queue',max_queue,'max_concurrency',max_concurrency,'max_storage_bytes',max_storage_bytes,'revision',revision,'environment',environment,'policy',policy) FROM functions_quotas WHERE project_id=$1`, p.ProjectID, used, plan.NewBytes, reserved).Scan(&exact, &afterQuota) != nil || !exact || !bytes.Equal(quotaSnapshot, afterQuota) {
		return out, ErrUnavailable
	}
	if e = s.authorize(ctx, tx, p, "admit", true); e != nil {
		return out, e
	}
	// Current rows are locked; recheck absolute DB-clock validity after custody IO.
	var live bool
	if tx.QueryRowContext(ctx, `SELECT clock_timestamp()<$1`, a.DeadlineAt).Scan(&live) != nil || !live {
		return out, ErrUnavailable
	}
	out, e = insertAdmission(ctx, tx, p, Admission{FunctionID: req.FunctionID, InputObjectID: published.ObjectID, IdempotencyKey: req.IdempotencyKey, Mode: req.Mode}, a, budget, hash, fp.KeyID)
	if e != nil {
		return out, e
	}
	return out, tx.Commit()
}
