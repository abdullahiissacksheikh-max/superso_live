package triggerauthority

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/management"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"time"
)

type Scope struct {
	ProjectID               uuid.UUID
	Environment             string
	FunctionID, ExecutionID uuid.UUID
	AnchorSHA256            string
}

// Snapshot matches the existing private Trigger codec; no new event/template DSL.
type Snapshot struct {
	ID                  uuid.UUID       `json:"id"`
	ProjectID           uuid.UUID       `json:"project_id"`
	Environment         string          `json:"environment"`
	CreatedAt           time.Time       `json:"created_at"`
	FunctionID          uuid.UUID       `json:"function_id"`
	Revision            int64           `json:"revision"`
	Name                string          `json:"name"`
	Type                string          `json:"type"`
	Enabled             bool            `json:"enabled"`
	EventType           *string         `json:"event_type,omitempty"`
	ResourceFilter      *string         `json:"resource_filter,omitempty"`
	InputTemplate       json.RawMessage `json:"input_template,omitempty"`
	HTTPSecretVersionID *uuid.UUID      `json:"http_secret_version_id,omitempty"`
}
type Source struct {
	Trigger     Snapshot
	ScheduledAt time.Time
}
type Event struct {
	EventID                                        uuid.UUID
	Type                                           string
	ResourceID, PayloadObjectID, OriginExecutionID *uuid.UUID
	SchemaVersion, Depth                           int
	OccurredAt                                     time.Time
}

// Read is a native integrity checker, not lease or producer authorization. Caller
// owns project→quota locks. It never converts missing/legacy proof into authority.
func Read(ctx context.Context, tx *sql.Tx, s Scope) (Proof, error) {
	var p Proof
	if tx == nil || s.ProjectID == uuid.Nil || s.FunctionID == uuid.Nil || s.ExecutionID == uuid.Nil || s.Environment != "development" && s.Environment != "production" {
		return p, ErrUnavailable
	}
	var raw []byte
	var valid bool
	err := tx.QueryRowContext(ctx, `SELECT d.admission_proof,coalesce(functions_impl011_shape(d.admission_proof) AND d.admission_proof IS NOT NULL AND d.state='admitted' AND d.execution_id=e.id AND e.actor_type='trigger' AND e.actor_key_id IS NULL AND e.subject_id IS NULL AND e.cancel_requested_at IS NULL AND e.state IN('queued','leased','running','retry_wait') AND e.deadline_at>clock_timestamp() AND e.deployment_id=(d.admission_proof->>'deployment_id')::uuid AND e.input_object_id=(d.admission_proof->>'input_object_id')::uuid AND e.created_at=(d.admission_proof->>'admitted_at')::timestamptz AND e.deadline_at=(d.admission_proof->>'deadline_at')::timestamptz AND f.policy_epoch=(d.admission_proof->>'policy_epoch')::bigint AND f.enabled AND f.state='enabled' AND p.status='active' AND NOT p.is_archived AND p.environment::text=e.environment AND NOT EXISTS(SELECT 1 FROM functions_operations WHERE project_id=p.id AND kind='internal_project_delete') AND octet_length(d.trigger_snapshot::text)<=2097152 AND (t.input_template IS NULL OR octet_length(t.input_template::text)<=2097152) AND t.event_type IS NULL AND t.http_secret_version_id IS NULL AND coalesce(t.resource_filter,'')='' AND t.enabled AND t.deleted_at IS NULL AND t.type='schedule' AND t.revision=d.trigger_revision AND d.trigger_snapshot->>'type'='schedule' AND dep.configuration_id=(d.admission_proof->>'configuration_id')::uuid AND dep.cancel_requested_at IS NULL AND dep.state='active' AND (SELECT count(*) FROM functions_deliveries other WHERE other.execution_id=e.id)=1,false)
 FROM functions_executions e JOIN projects p ON p.id=e.project_id JOIN functions_functions f ON f.id=e.function_id AND f.project_id=e.project_id AND f.environment=e.environment JOIN functions_deliveries d ON d.execution_id=e.id AND d.project_id=e.project_id AND d.environment=e.environment JOIN functions_triggers t ON t.id=d.trigger_id AND t.project_id=e.project_id AND t.environment=e.environment AND t.function_id=e.function_id JOIN functions_deployments dep ON dep.id=e.deployment_id AND dep.project_id=e.project_id AND dep.environment=e.environment AND dep.function_id=e.function_id
 WHERE e.id=$1 AND e.project_id=$2 AND e.environment=$3 AND e.function_id=$4`, s.ExecutionID, s.ProjectID, s.Environment, s.FunctionID).Scan(&raw, &valid)
	if err != nil || !valid {
		return p, ErrUnavailable
	}
	p, err = Decode(raw)
	if err != nil || p.ProjectID != s.ProjectID || p.Environment != s.Environment || p.FunctionID != s.FunctionID || p.ExecutionID != s.ExecutionID || s.AnchorSHA256 != "" && p.AnchorSHA256 != s.AnchorSHA256 {
		return Proof{}, ErrUnavailable
	}
	scheduleHash, err := ScheduleHash(ctx, tx, p.TriggerID)
	if err != nil || scheduleHash != p.ScheduleSHA256 {
		return Proof{}, ErrUnavailable
	}
	source, err := ReadSource(ctx, tx, p)
	if err != nil {
		return Proof{}, err
	}
	snap, err := json.Marshal(source.Trigger)
	if err != nil || Hash(snap) != p.TriggerSnapshotSHA256 {
		return Proof{}, ErrUnavailable
	}
	event := Event{EventID: p.EventID, Type: "schedule.tick", SchemaVersion: 1, OccurredAt: source.ScheduledAt}
	if uuid.NewSHA1(uuid.NameSpaceOID, []byte("superso.functions.schedule/1:"+p.TriggerID.String()+":"+source.ScheduledAt.UTC().Format(time.RFC3339Nano))) != p.EventID {
		return Proof{}, ErrUnavailable
	}
	payload, _ := json.Marshal(struct {
		Event Event
		Due   *time.Time
	}{event, &source.ScheduledAt})
	if Hash(payload) != p.PayloadSHA256 {
		return Proof{}, ErrUnavailable
	}
	cfg, err := management.ReadAssignmentConfiguration(ctx, tx, p.ProjectID, p.Environment, p.FunctionID, p.ConfigurationID)
	if err != nil {
		return Proof{}, ErrUnavailable
	}
	var graph bool
	expectedBudget, _ := json.Marshal(struct {
		Schema          string `json:"schema"`
		StorageBytes    int64  `json:"storage_bytes"`
		CPUMillis       int64  `json:"cpu_ms"`
		MemoryMiBMillis int64  `json:"memory_mib_ms"`
		MaxAttempts     int    `json:"max_attempts"`
	}{"superso.functions.execution-reservation/1", int64((256<<10)+(1<<20)) * int64(cfg.RetryPolicy.MaxAttempts), int64(cfg.Limits.DeadlineSeconds * cfg.Limits.CPUMillis), int64(cfg.Limits.MemoryMiB) * int64(cfg.Limits.DeadlineSeconds) * 1000, cfg.RetryPolicy.MaxAttempts})
	err = tx.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM functions_jobs WHERE execution_id=$1)=1 AND EXISTS(SELECT 1 FROM functions_jobs WHERE execution_id=$1 AND kind='execution' AND project_id=$2 AND environment=$3 AND function_id=$4 AND deadline_at=$5 AND state IN('queued','leased','running','retry_wait')) AND (SELECT count(*) FROM functions_reservations WHERE execution_id=$1)=1 AND EXISTS(SELECT 1 FROM functions_reservations WHERE execution_id=$1 AND project_id=$2 AND environment=$3 AND kind='execution' AND settled_at IS NULL AND expires_at=$5 AND budget=$6::jsonb AND charged_storage_bytes>=0 AND charged_storage_bytes<=($6::jsonb->>'storage_bytes')::bigint)`, p.ExecutionID, p.ProjectID, p.Environment, p.FunctionID, p.DeadlineAt, string(expectedBudget)).Scan(&graph)
	if err != nil || !graph {
		return Proof{}, ErrUnavailable
	}
	charge, err := (accounting.Ledger{}).Inspect(ctx, tx, accounting.Scope{ProjectID: p.ProjectID, Environment: p.Environment}, p.InputObjectID)
	spec := buildplane.ObjectSpec{ID: charge.Object.ID, ProjectID: p.ProjectID, Environment: p.Environment, Kind: charge.Object.Kind, SHA256: charge.Object.SHA256, SizeBytes: charge.Object.SizeBytes, StorageKey: charge.Object.StorageKey}
	if err != nil || charge.State != "charged" || charge.Object.Kind != "input" || charge.Object.State != "verified" || charge.Object.SHA256 != p.InputSHA256 || charge.Object.SizeBytes != int64(p.InputBytes) || !charge.Bytes.Valid || charge.Bytes.Int64 != int64(p.InputBytes) || !charge.ChargedAt.Valid || !charge.Reference.Valid || charge.ReleasedAt.Valid || charge.ReleaseEvidence.Valid || BindingHash(spec) != p.InputBindingSHA256 {
		return Proof{}, ErrUnavailable
	}
	return p, nil
}
func ReadSource(ctx context.Context, tx *sql.Tx, p Proof) (Source, error) {
	var out Source
	var stored, current []byte
	var due sql.NullTime
	var match bool
	if tx == nil {
		return out, ErrUnavailable
	}
	err := tx.QueryRowContext(ctx, `SELECT CASE WHEN octet_length(d.trigger_snapshot::text)<=2097152 THEN d.trigger_snapshot ELSE NULL END,d.scheduled_at, CASE WHEN (t.input_template IS NULL OR octet_length(t.input_template::text)<=2097152) AND coalesce(t.resource_filter,'')='' AND t.event_type IS NULL AND t.http_secret_version_id IS NULL THEN jsonb_build_object('id',t.id,'project_id',t.project_id,'environment',t.environment,'created_at',t.created_at,'function_id',t.function_id,'revision',t.revision,'name',t.name,'type',t.type,'enabled',t.enabled)||CASE WHEN t.event_type IS NULL THEN '{}'::jsonb ELSE jsonb_build_object('event_type',t.event_type) END||CASE WHEN t.resource_filter IS NULL THEN '{}'::jsonb ELSE jsonb_build_object('resource_filter',t.resource_filter) END||CASE WHEN t.input_template IS NULL THEN '{}'::jsonb ELSE jsonb_build_object('input_template',t.input_template) END||CASE WHEN t.http_secret_version_id IS NULL THEN '{}'::jsonb ELSE jsonb_build_object('http_secret_version_id',t.http_secret_version_id) END ELSE NULL END,
 d.trigger_id=$2 AND d.event_id=$3 AND d.trigger_revision=$4 AND d.payload_hash=$5 AND d.project_id=$6 AND d.environment=$7 AND t.function_id=$8 AND t.enabled AND t.type='schedule' AND t.deleted_at IS NULL
 FROM functions_deliveries d JOIN functions_triggers t ON t.id=d.trigger_id WHERE d.id=$1`, p.DeliveryID, p.TriggerID, p.EventID, p.TriggerRevision, p.PayloadSHA256, p.ProjectID, p.Environment, p.FunctionID).Scan(&stored, &due, &current, &match)
	if err != nil || !match || !due.Valid || due.Time.IsZero() {
		return out, ErrUnavailable
	}
	var original Snapshot
	var actual Snapshot
	if json.Unmarshal(stored, &original) != nil || json.Unmarshal(current, &actual) != nil {
		return out, ErrUnavailable
	}
	a, _ := json.Marshal(original)
	b, _ := json.Marshal(actual)
	if len(a) > 320<<10 || len(b) > 320<<10 || (len(original.InputTemplate) > 0 && fnruntime.ValidateJSON(original.InputTemplate, 256<<10) != nil) || !bytes.Equal(a, b) || original.Type != "schedule" || original.EventType != nil || original.HTTPSecretVersionID != nil || original.ResourceFilter != nil && *original.ResourceFilter != "" {
		return out, ErrUnavailable
	}
	out.Trigger = original
	out.ScheduledAt = due.Time.UTC()
	return out, nil
}

// CurrentProducer and InputVerifier are mandatory, read-only qualified providers.
// A current result is not represented as an original admitted producer receipt.
type CurrentProducer interface {
	CheckTriggerExecution(context.Context, *sql.Tx, Proof) error
}
type InputVerifier interface {
	VerifyTriggerExecutionInput(context.Context, *sql.Tx, Proof) error
}
type Checker struct {
	Producer CurrentProducer
	Inputs   InputVerifier
}

func (c *Checker) Authorize(ctx context.Context, tx *sql.Tx, s Scope) (Proof, error) {
	if c == nil || missing(c.Producer) || missing(c.Inputs) {
		return Proof{}, ErrUnavailable
	}
	if tx == nil {
		return Proof{}, ErrUnavailable
	}
	// Establish the same native project-exclusive gate and quota-before-object
	// order even for an unbound phase1 metadata caller. Original lease consumers
	// must still authenticate their own physical scope in the later integration.
	var locked uuid.UUID
	if tx.QueryRowContext(ctx, `SELECT id FROM projects WHERE id=$1 AND environment::text=$2 AND status='active' AND NOT is_archived FOR UPDATE`, s.ProjectID, s.Environment).Scan(&locked) != nil {
		return Proof{}, ErrUnavailable
	}
	if (accounting.Ledger{}).LockScope(ctx, tx, accounting.Scope{ProjectID: s.ProjectID, Environment: s.Environment}, true) != nil {
		return Proof{}, ErrUnavailable
	}
	p, e := Read(ctx, tx, s)
	if e != nil {
		return Proof{}, e
	}
	baseline, e := NativeSnapshot(ctx, tx, p)
	if e != nil {
		return Proof{}, e
	}
	for _, cb := range []func() error{func() error { return c.Producer.CheckTriggerExecution(ctx, tx, p) }, func() error { return c.Inputs.VerifyTriggerExecutionInput(ctx, tx, p) }} {
		if cb() != nil {
			return Proof{}, ErrUnavailable
		}
		now, e := NativeSnapshot(ctx, tx, p)
		if e != nil || now != baseline {
			return Proof{}, ErrUnavailable
		}
		v, e := Read(ctx, tx, s)
		if e != nil || v != p {
			return Proof{}, ErrUnavailable
		}
	}
	return p, nil
}

// ScheduleHash uses the database-native fixed source codec. Moving scheduler
// cursors/updated_at are excluded; created_at is formatted explicitly in UTC.
func ScheduleHash(ctx context.Context, tx *sql.Tx, trigger uuid.UUID) (string, error) {
	var h string
	if tx == nil || tx.QueryRowContext(ctx, `SELECT functions_impl011_schedule_hash($1)`, trigger).Scan(&h) != nil || !digestRE.MatchString(h) {
		return "", ErrUnavailable
	}
	return h, nil
}
