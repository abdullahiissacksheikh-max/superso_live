package accounting

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"regexp"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/security"
)

// BrokerOperation's attempt is the ORIGINAL initiation audit. Stable request
// identity belongs to execution/config/actor/action/input, not a retry attempt.
type BrokerOperation struct {
	Scope                                                           Scope
	ID, ExecutionID, AttemptID, OperationID, ConfigurationID        uuid.UUID
	Service, Action, Resource, RequestHash, FingerprintKeyID, State string
	ReservedBytes, ConsumedBytes                                    sql.NullInt64
	SettledAt                                                       sql.NullTime
	ResultObjectID                                                  uuid.NullUUID
}
type BrokerInitiation struct {
	Scope                                                             Scope
	ID, ExecutionID, AttemptID, OperationID, ConfigurationID, LeaseID uuid.UUID
	Generation                                                        int64
	Service, Action, Resource, RequestHash, FingerprintKeyID          string
	MaxResponseBytes                                                  int64
}

// A verifier must authenticate current encrypted receipt/full bounded JSON bytes
// and current native caller authority inside THIS transaction. It must not open
// another Core connection, mutate its input or native accounting, or commit.
type BrokerResponseVerifier interface {
	VerifyBrokerResponse(context.Context, *sql.Tx, BrokerOperation, Object) error
}

var brokerFingerprintID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

func missingBrokerCapability(v any) bool {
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
func brokerRow(ctx context.Context, tx *sql.Tx, s Scope, id uuid.UUID) (BrokerOperation, error) {
	o := BrokerOperation{Scope: s, ID: id}
	var ancestry, validClock bool
	err := tx.QueryRowContext(ctx, `SELECT o.execution_id,o.attempt_id,o.operation_id,d.configuration_id,o.service,o.action,o.resource,o.request_hash,o.state,o.result_object_id,o.response_reserved_bytes,o.response_consumed_bytes,CASE WHEN isfinite(o.response_settled_at) THEN o.response_settled_at ELSE NULL END,o.fingerprint_key_id,e.project_id=o.project_id AND e.environment=o.environment AND d.project_id=e.project_id AND d.environment=e.environment AND d.function_id=e.function_id AND c.project_id=e.project_id AND c.environment=e.environment AND c.function_id=e.function_id AND a.project_id=e.project_id AND a.environment=e.environment AND a.execution_id=e.id,isfinite(o.created_at) AND o.created_at<=clock_timestamp() AND (o.response_settled_at IS NULL OR isfinite(o.response_settled_at) AND o.response_settled_at>=o.created_at AND o.response_settled_at<=clock_timestamp()) FROM functions_service_operations o JOIN functions_executions e ON e.id=o.execution_id JOIN functions_attempts a ON a.id=o.attempt_id JOIN functions_deployments d ON d.id=e.deployment_id JOIN functions_configurations c ON c.id=d.configuration_id WHERE o.id=$1 AND o.project_id=$2 AND o.environment=$3 FOR UPDATE OF o FOR SHARE OF e,a,d,c`, id, s.ProjectID, s.Environment).Scan(&o.ExecutionID, &o.AttemptID, &o.OperationID, &o.ConfigurationID, &o.Service, &o.Action, &o.Resource, &o.RequestHash, &o.State, &o.ResultObjectID, &o.ReservedBytes, &o.ConsumedBytes, &o.SettledAt, &sqlNullableString{&o.FingerprintKeyID}, &ancestry, &validClock)
	if errors.Is(err, sql.ErrNoRows) {
		return o, ErrConflict
	}
	if err != nil {
		return o, err
	}
	if !ancestry || !validClock || !o.ReservedBytes.Valid || !o.ConsumedBytes.Valid || o.ReservedBytes.Int64 < 1 || o.ReservedBytes.Int64 > 256<<10 || o.ConsumedBytes.Int64 < 0 || o.ConsumedBytes.Int64 > o.ReservedBytes.Int64 || !brokerFingerprintID.MatchString(o.FingerprintKeyID) || !validDigest(o.RequestHash) {
		return o, ErrUnknown
	}
	if !o.SettledAt.Valid && (o.ConsumedBytes.Int64 != 0 || o.ResultObjectID.Valid || o.State != "pending" && o.State != "uncertain") || o.SettledAt.Valid && (o.State != "succeeded" || !o.ResultObjectID.Valid) {
		return o, ErrUnknown
	}
	return o, nil
}

type sqlNullableString struct{ target *string }

func (s *sqlNullableString) Scan(v any) error {
	var n sql.NullString
	if err := n.Scan(v); err != nil {
		return err
	}
	*s.target = n.String
	return nil
}
func (l Ledger) InspectBrokerOperation(ctx context.Context, tx *sql.Tx, s Scope, id uuid.UUID) (BrokerOperation, error) {
	if _, err := lockQuota(ctx, tx, s, false); err != nil {
		return BrokerOperation{}, err
	}
	return brokerRow(ctx, tx, s, id)
}

// ReserveBrokerResponse atomically INSERTS a new pending operation and a durable
// direct response hold. It never adopts an old unknown/legacy row or reconstructs
// an in-memory DirectHold after a transaction has committed.
func (l Ledger) ReserveBrokerResponse(ctx context.Context, tx *sql.Tx, b BrokerInitiation) error {
	return l.reserveBrokerResponse(ctx, tx, b, security.ParseAction)
}

// reserveBrokerResponse is the unchanged reserve core shared with one literal
// unregistered candidate wrapper; no arbitrary parsed-action public API exists.
func (l Ledger) reserveBrokerResponse(ctx context.Context, tx *sql.Tx, b BrokerInitiation, parse func(string, string) (security.Action, error)) error {
	if parse == nil {
		return ErrInvalid
	}
	if !validScope(b.Scope) || b.ID == uuid.Nil || b.ExecutionID == uuid.Nil || b.AttemptID == uuid.Nil || b.OperationID == uuid.Nil || b.ConfigurationID == uuid.Nil || b.LeaseID == uuid.Nil || b.Generation < 1 || !validDigest(b.RequestHash) || !brokerFingerprintID.MatchString(b.FingerprintKeyID) || b.MaxResponseBytes < 1 || b.MaxResponseBytes > 256<<10 {
		return ErrInvalid
	}
	action, err := parse(b.Action, b.Resource)
	if err != nil || action.Service != b.Service || action.Resource != b.Resource {
		return ErrInvalid
	}
	q, err := lockQuota(ctx, tx, b.Scope, true)
	if err != nil {
		return err
	}
	if q.Used > q.Max || q.Reserved > q.Max-q.Used || b.MaxResponseBytes > q.Max-q.Used-q.Reserved {
		return ErrQuota
	}
	var current bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_executions e JOIN functions_deployments d ON d.id=e.deployment_id AND d.project_id=e.project_id AND d.environment=e.environment AND d.function_id=e.function_id JOIN functions_configurations c ON c.id=d.configuration_id AND c.project_id=e.project_id AND c.environment=e.environment AND c.function_id=e.function_id JOIN functions_attempts a ON a.id=$4 AND a.execution_id=e.id AND a.project_id=e.project_id AND a.environment=e.environment JOIN functions_jobs j ON j.execution_id=e.id AND j.project_id=e.project_id AND j.environment=e.environment AND j.function_id=e.function_id AND j.attempt_id=a.id JOIN functions_job_leases l ON l.id=j.lease_id AND l.job_id=j.id AND l.project_id=j.project_id AND l.environment=j.environment AND l.worker_id=j.worker_id AND l.generation=j.generation AND l.execution_attempt_id=a.id AND l.execution_id=e.id WHERE e.id=$1 AND e.project_id=$2 AND e.environment=$3 AND d.configuration_id=$5 AND l.id=$6 AND l.generation=$7 AND j.kind='execution' AND l.kind=j.kind AND a.worker_id=l.worker_id AND a.lease_generation=l.generation AND a.state IN ('leased','running') AND a.completed_at IS NULL AND e.state IN ('leased','running') AND e.cancel_requested_at IS NULL AND j.state IN ('leased','running') AND l.state IN ('leased','running') AND j.deadline_at=e.deadline_at AND j.deadline_at>clock_timestamp() AND j.lease_expires_at>clock_timestamp() AND l.lease_expires_at>clock_timestamp())`, b.ExecutionID, b.Scope.ProjectID, b.Scope.Environment, b.AttemptID, b.ConfigurationID, b.LeaseID, b.Generation).Scan(&current)
	if err != nil || !current {
		return ErrConflict
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO functions_service_operations(id,project_id,environment,execution_id,attempt_id,operation_id,service,action,resource,request_hash,state,response_reserved_bytes,response_consumed_bytes,fingerprint_key_id,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,'pending',$11,0,$12,clock_timestamp(),clock_timestamp())`, b.ID, b.Scope.ProjectID, b.Scope.Environment, b.ExecutionID, b.AttemptID, b.OperationID, b.Service, b.Action, b.Resource, b.RequestHash, b.MaxResponseBytes, b.FingerprintKeyID)
	if err != nil {
		var state interface{ SQLState() string }
		if errors.As(err, &state) && state.SQLState() == "23505" {
			return ErrConflict
		}
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE functions_quotas SET reserved_storage_bytes=reserved_storage_bytes+$2,updated_at=clock_timestamp() WHERE project_id=$1`, b.Scope.ProjectID, b.MaxResponseBytes)
	return err
}

// SettleBrokerResponse verifies known ciphertext in the current native TX,
// charges new actual object bytes with direct origin/ref=service-operation UUID,
// releases its entire unused durable hold, and records the immutable known result
// atomically. Terminal/log reservations are never touched. A retry can return a
// known identical charged result but cannot charge/release the hold twice.
func (l Ledger) SettleBrokerResponse(ctx context.Context, tx *sql.Tx, s Scope, id, objectID uuid.UUID, v BrokerResponseVerifier) (int64, error) {
	if missingBrokerCapability(v) {
		return 0, ErrUnavailable
	}
	q, err := lockQuota(ctx, tx, s, true)
	if err != nil {
		return 0, err
	}
	o, err := brokerRow(ctx, tx, s, id)
	if err != nil {
		return 0, err
	}
	c, err := row(ctx, tx, s, objectID)
	if err != nil {
		return 0, err
	}
	if c.Object.Kind != "result" || c.Object.State != "verified" || c.Object.SizeBytes < 1 || c.Object.SizeBytes > o.ReservedBytes.Int64 || c.Object.ManifestSHA256 != nil || c.Object.SigningKeyID != nil || !c.Bytes.Valid || !(c.State == "charged" && c.Bytes.Int64 == c.Object.SizeBytes || c.State == "uncharged" && c.Bytes.Int64 == 0) {
		return 0, ErrUnknown
	}
	if o.SettledAt.Valid && (!o.ResultObjectID.Valid || o.ResultObjectID.UUID != objectID || c.State != "charged") {
		return 0, ErrConflict
	}
	input := o
	object := c.Object
	if v.VerifyBrokerResponse(ctx, tx, input, object) != nil {
		return 0, ErrUnavailable
	}
	after, err := brokerRow(ctx, tx, s, id)
	if err != nil || !reflect.DeepEqual(o, after) {
		return 0, ErrUnknown
	}
	charged, err := row(ctx, tx, s, objectID)
	if err != nil || !reflect.DeepEqual(c, charged) {
		return 0, ErrUnknown
	}
	currentQuota, err := lockQuota(ctx, tx, s, true)
	if err != nil || currentQuota != q {
		return 0, ErrUnknown
	}
	if o.SettledAt.Valid {
		return 0, nil
	}
	delta := int64(0)
	if c.State == "uncharged" {
		delta = c.Object.SizeBytes
	}
	if q.Used > q.Max || q.Reserved > q.Max-q.Used || q.Reserved < o.ReservedBytes.Int64 || delta > o.ReservedBytes.Int64 {
		return 0, ErrUnknown
	}
	if delta > 0 {
		if _, err = tx.ExecContext(ctx, `UPDATE functions_objects SET storage_charge_state='charged',storage_charged_bytes=size_bytes,storage_charge_origin='direct',storage_charge_ref=$2,storage_charged_at=clock_timestamp(),updated_at=clock_timestamp() WHERE id=$1`, objectID, id); err != nil {
			return 0, err
		}
	}
	if _, err = tx.ExecContext(ctx, `UPDATE functions_quotas SET reserved_storage_bytes=reserved_storage_bytes-$2,storage_bytes=storage_bytes+$3,updated_at=clock_timestamp() WHERE project_id=$1`, s.ProjectID, o.ReservedBytes.Int64, delta); err != nil {
		return 0, err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE functions_service_operations SET state='succeeded',result_object_id=$2,response_consumed_bytes=$3,response_settled_at=clock_timestamp(),updated_at=clock_timestamp() WHERE id=$1`, id, objectID, delta); err != nil {
		return 0, err
	}
	return delta, nil
}

// BrokerResponseHold never expires by time alone. Pending/uncertain hold release
// requires separately qualified reconciliation/erasure evidence, not a blind
// decrement or retry of the native effect. No such fallback is supplied here.
