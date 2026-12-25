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
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/triggerauthority"
	"superso.io/core/internal/modules/functions/triggers"
	w "superso.io/core/internal/modules/functions/workerengine"
)

type DocumentQualification interface {
	Database() *sql.DB
	QualifyDocument(context.Context, *sql.Tx, execution.DocumentProof, execution.DeploymentAuthority, bool) error
}
type DocumentIngress struct {
	db      *sql.DB
	objects *Objects
	policy  DocumentQualification
	key     string
	keys    map[string][]byte
}

func NewDocumentIngress(db *sql.DB, objects *Objects, policy DocumentQualification, key string, keys map[string][]byte) (*DocumentIngress, error) {
	if db == nil || objects == nil || absent(objects.Gateway) || absent(policy) || policy.Database() != db || len(keys[key]) != 32 || len(keys) > 128 {
		return nil, ErrUnavailable
	}
	s := &DocumentIngress{db: db, objects: objects, policy: policy, key: key, keys: map[string][]byte{}}
	for id, k := range keys {
		if !keyID.MatchString(id) || len(k) != 32 || [32]byte(k) == [32]byte{} {
			return nil, ErrUnavailable
		}
		s.keys[id] = bytes.Clone(k)
	}
	return s, nil
}
func (s *DocumentIngress) DocumentDatabase() *sql.DB {
	if s == nil {
		return nil
	}
	return s.db
}

// documentSource checks an independently stamped root creation and its pinned
// trigger. Mutable document fields and paths are never read into the input.
func documentSource(ctx context.Context, tx *sql.Tx, id uuid.UUID, worker bool) (execution.DocumentProof, []byte, error) {
	var p execution.DocumentProof
	var occurred time.Time
	err := tx.QueryRowContext(ctx, `SELECT d.project_id,t.function_id,t.id,d.id,d.event_id,o.resource_id,t.revision,f.policy_epoch,
 d.payload_hash,encode(sha256(convert_to(d.trigger_snapshot::text,'UTF8')),'hex'),o.occurred_at
 FROM functions_deliveries d
 JOIN functions_triggers t ON t.id=d.trigger_id AND t.project_id=d.project_id AND t.environment=d.environment
 JOIN functions_functions f ON f.id=t.function_id AND f.project_id=d.project_id AND f.environment=d.environment
 JOIN functions_outbox o ON o.project_id=d.project_id AND o.environment=d.environment AND o.event_id=d.event_id
 JOIN projects pr ON pr.id=d.project_id AND pr.environment::text=d.environment
 WHERE d.id=$1 AND d.environment='development' AND pr.status='active' AND NOT pr.is_archived
 AND NOT EXISTS(SELECT FROM functions_operations WHERE project_id=d.project_id AND kind='internal_project_delete')
 AND t.type='event' AND t.event_type='database.document.created' AND t.enabled AND t.deleted_at IS NULL
 AND f.enabled AND f.state='enabled' AND f.deleted_at IS NULL
 AND t.input_template IS NULL AND coalesce(t.resource_filter,'')='' AND t.http_secret_version_id IS NULL
 AND t.revision=d.trigger_revision AND t.updated_at<=o.occurred_at AND t.created_at<=o.occurred_at
 AND d.scheduled_at IS NULL AND d.execution_id IS NULL AND d.http_execution_id IS NULL
 AND (($2 AND d.state='admitted' AND d.document_execution_id IS NOT NULL) OR
 (NOT $2 AND d.state='pending' AND d.document_execution_id IS NULL AND d.attempts<5
 AND d.created_at BETWEEN clock_timestamp()-interval '24 hours' AND clock_timestamp()
 AND (d.next_attempt_at IS NULL OR d.next_attempt_at<=clock_timestamp())))
 AND o.event_type=t.event_type AND o.document_creation_verified AND o.published_at<=clock_timestamp()
 AND o.origin_execution_id IS NULL AND o.depth=0 AND o.payload_object_id IS NULL AND o.schema_version=1
 AND d.trigger_snapshot=jsonb_build_object('id',t.id,'project_id',t.project_id,'environment',t.environment,'created_at',t.created_at,
 'function_id',t.function_id,'revision',t.revision,'name',t.name,'type',t.type,'enabled',t.enabled,'event_type',t.event_type)
 || CASE WHEN t.resource_filter IS NULL THEN '{}'::jsonb ELSE jsonb_build_object('resource_filter',t.resource_filter) END
 FOR UPDATE OF pr,f,t,d FOR SHARE OF o`, id, worker).Scan(&p.ProjectID, &p.FunctionID, &p.TriggerID, &p.DeliveryID, &p.EventID, &p.ResourceID, &p.TriggerRevision, &p.PolicyEpoch, &p.PayloadSHA, &p.SnapshotSHA, &occurred)
	if err != nil || p.ResourceID == uuid.Nil || p.EventID == uuid.Nil {
		return p, nil, ErrUnavailable
	}
	const kind = "database.document.created"
	raw, err := json.Marshal(struct {
		EventID       uuid.UUID
		Type          string
		Resource      uuid.UUID
		Occurred      time.Time
		Schema, Depth int
		Payload       string
	}{p.EventID, kind, p.ResourceID, occurred.UTC(), 1, 0, ""})
	if err != nil || digest(raw) != p.PayloadSHA {
		return p, nil, ErrUnavailable
	}
	p.Schema, p.Environment, p.OccurredAt = "document.created/1", "development", occurred.UTC()
	body, e := json.Marshal(map[string]any{"event_id": p.EventID, "type": kind, "resource_id": p.ResourceID, "schema_version": 1, "occurred_at": p.OccurredAt})
	if e != nil {
		return p, nil, ErrUnavailable
	}
	p.InputSHA, p.InputBytes = digest(body), len(body)
	return p, body, nil
}

func (s *DocumentIngress) mac(p execution.DocumentProof) string {
	if len(s.keys[p.KeyID]) != 32 {
		return ""
	}
	p.MAC = ""
	raw, e := json.Marshal(p)
	if e != nil {
		return ""
	}
	m := hmac.New(sha256.New, s.keys[p.KeyID])
	m.Write([]byte("superso.document.created/1\n"))
	m.Write(raw)
	return hex.EncodeToString(m.Sum(nil))
}

func (s *DocumentIngress) qualify(ctx context.Context, tx *sql.Tx, p execution.DocumentProof, worker bool) error {
	if s.policy.Database() != s.db {
		return ErrUnavailable
	}
	before, e := p.Snapshot(ctx, tx)
	if e != nil {
		return ErrUnavailable
	}
	a, e := p.Current(ctx, tx)
	if e != nil || s.policy.QualifyDocument(ctx, tx, p, a, worker) != nil {
		return ErrUnavailable
	}
	after, e := p.Snapshot(ctx, tx)
	if e != nil || before != after {
		return ErrUnavailable
	}
	return nil
}

func (s *DocumentIngress) Admit(ctx context.Context, tx *sql.Tx, r triggers.AdmissionRequest) (execution.Execution, error) {
	out, e := s.admit(ctx, tx, r)
	if errors.Is(e, ErrUnavailable) {
		return execution.Execution{}, execution.ErrUnavailable
	}
	return out, e
}
func (s *DocumentIngress) admit(ctx context.Context, tx *sql.Tx, r triggers.AdmissionRequest) (execution.Execution, error) {
	var empty execution.Execution
	if s.DocumentDatabase() == nil || tx == nil || r.ScheduledAt != nil || r.Trigger.Type != "event" || r.Event.Type != "database.document.created" || r.Event.SchemaVersion != 1 || r.Event.ResourceID == nil || r.Event.Depth != 0 || r.Event.OriginExecutionID != nil || r.Event.PayloadObjectID != nil {
		return empty, ErrUnavailable
	}
	var locked bool
	if tx.QueryRowContext(ctx, "SELECT pg_try_advisory_xact_lock(1398097486,1793)").Scan(&locked) != nil || !locked {
		return empty, ErrUnavailable
	}
	p, body, err := documentSource(ctx, tx, r.DeliveryID, false)
	defer clear(body)
	if err != nil || p.TriggerID != r.Trigger.ID || p.TriggerRevision != r.Trigger.Revision || p.ProjectID != r.Trigger.ProjectID || p.FunctionID != r.Trigger.FunctionID || p.Environment != r.Trigger.Environment || p.ResourceID != *r.Event.ResourceID || p.EventID != r.Event.EventID || !p.OccurredAt.Equal(r.Event.OccurredAt) {
		return empty, ErrUnavailable
	}
	sc := accounting.Scope{ProjectID: p.ProjectID, Environment: p.Environment}
	ledger := accounting.Ledger{}
	if ledger.LockScope(ctx, tx, sc, true) != nil {
		return empty, ErrUnavailable
	}
	var extra int64
	err = tx.QueryRowContext(ctx, `SELECT id FROM functions_objects WHERE project_id=$1 AND environment=$2 AND kind='input' AND sha256=$3 FOR UPDATE`, p.ProjectID, p.Environment, p.InputSHA).Scan(&p.ObjectID)
	if errors.Is(err, sql.ErrNoRows) {
		p.ObjectID = uuid.New()
		extra = int64(p.InputBytes)
	} else if err != nil {
		return empty, ErrUnavailable
	}
	p, err = execution.PrepareDocument(ctx, tx, p, extra)
	if err != nil {
		return empty, err
	}
	obj := accounting.Object{ID: p.ObjectID, Kind: "input", State: "verified", SHA256: p.InputSHA, SizeBytes: int64(p.InputBytes), StorageKey: "private/" + p.ProjectID.String() + "/" + p.Environment + "/input/" + p.InputSHA + "/" + p.ObjectID.String()}
	spec := objectSpec(sc, obj)
	p.Binding, p.KeyID = triggerauthority.BindingHash(spec), s.key
	if err = s.qualify(ctx, tx, p, false); err != nil {
		return empty, err
	}
	p.MAC = s.mac(p)
	if p.MAC == "" {
		return empty, ErrUnavailable
	}
	if extra > 0 {
		// The committed-object read-back enforces at most 2048 bytes; a new
		// object is not read back (verifyNewInput), so bound it before IO.
		if len(body) < 1 || len(body) > 2048 {
			return empty, ErrUnavailable
		}
		hold, e := ledger.ReserveDirect(ctx, tx, sc, extra)
		if e != nil {
			return empty, e
		}
		if e = ledger.InsertUncharged(ctx, tx, sc, obj); e != nil {
			return empty, e
		}
		before, e := p.Snapshot(ctx, tx)
		if e != nil || s.objects.put(ctx, tx, spec, body) != nil {
			return empty, ErrUnavailable
		}
		after, e := p.Snapshot(ctx, tx)
		if e != nil || before != after {
			return empty, ErrUnavailable
		}
		if e = ledger.ChargeDirect(ctx, tx, hold, obj.ID); e != nil {
			return empty, e
		}
	}
	verify := s.verifyInput
	if extra > 0 {
		verify = s.verifyNewInput
	}
	if verify(ctx, tx, p, body) != nil || s.qualify(ctx, tx, p, false) != nil {
		return empty, ErrUnavailable
	}
	return p.CommitGraph(ctx, tx)
}

// verifyNewInput is verifyInput for an object created in this still
// uncommitted transaction, without a custody open (the independent observer
// authorizes opens only for committed objects). The open compared the
// decrypted bytes with body (<= 2048 bytes); admit bounds body before the put
// and Objects.put verified the gateway-signed receipt for exactly these bytes
// and the spec's size/SHA-256. The charged ledger row and binding hash are
// re-checked exactly as in verifyInput.
func (s *DocumentIngress) verifyNewInput(ctx context.Context, tx *sql.Tx, p execution.DocumentProof, body []byte) error {
	sc := accounting.Scope{ProjectID: p.ProjectID, Environment: p.Environment}
	charge, e := (accounting.Ledger{}).Inspect(ctx, tx, sc, p.ObjectID)
	if e != nil || charge.State != "charged" || !charge.Bytes.Valid || charge.Bytes.Int64 != int64(len(body)) || charge.Object.Kind != "input" || charge.Object.State != "verified" || charge.Object.SHA256 != p.InputSHA || charge.Object.SHA256 != digest(body) || charge.Object.SizeBytes != int64(len(body)) || charge.Object.ManifestSHA256 != nil || charge.Object.SigningKeyID != nil || len(body) < 1 || len(body) > 2048 {
		return ErrUnavailable
	}
	if triggerauthority.BindingHash(objectSpec(sc, charge.Object)) != p.Binding {
		return ErrUnavailable
	}
	return nil
}

func (s *DocumentIngress) verifyInput(ctx context.Context, tx *sql.Tx, p execution.DocumentProof, body []byte) error {
	sc := accounting.Scope{ProjectID: p.ProjectID, Environment: p.Environment}
	charge, e := (accounting.Ledger{}).Inspect(ctx, tx, sc, p.ObjectID)
	if e != nil || charge.State != "charged" || !charge.Bytes.Valid || charge.Bytes.Int64 != int64(len(body)) || charge.Object.Kind != "input" || charge.Object.State != "verified" || charge.Object.SHA256 != p.InputSHA || charge.Object.SizeBytes != int64(len(body)) || charge.Object.ManifestSHA256 != nil || charge.Object.SigningKeyID != nil {
		return ErrUnavailable
	}
	spec := objectSpec(sc, charge.Object)
	if triggerauthority.BindingHash(spec) != p.Binding {
		return ErrUnavailable
	}
	before, e := p.Snapshot(ctx, tx)
	if e != nil {
		return ErrUnavailable
	}
	raw, e := s.objects.open(ctx, tx, spec, 2048)
	defer clear(raw)
	after, err := p.Snapshot(ctx, tx)
	if e != nil || err != nil || before != after || !bytes.Equal(raw, body) {
		return ErrUnavailable
	}
	return nil
}

func (s *DocumentIngress) authorizeJob(ctx context.Context, tx *sql.Tx, j w.Job) error {
	if (accounting.Ledger{}).LockScope(ctx, tx, accounting.Scope{ProjectID: j.ProjectID, Environment: j.Environment}, true) != nil {
		return ErrUnavailable
	}
	var raw []byte
	var id uuid.UUID
	if tx.QueryRowContext(ctx, `SELECT d.id,d.document_admission_proof FROM functions_deliveries d
 JOIN functions_executions e ON e.id=d.document_execution_id AND e.project_id=d.project_id AND e.environment=d.environment
 JOIN functions_reservations r ON r.execution_id=e.id AND r.project_id=e.project_id AND r.environment=e.environment
 WHERE d.document_execution_id=$1 AND d.project_id=$2 AND d.environment=$3 AND e.function_id=$4 AND e.deployment_id=$5 AND e.deadline_at=$6
 AND e.actor_type='trigger' AND e.actor_key_id IS NULL AND e.subject_id IS NULL AND e.cancel_requested_at IS NULL
 AND e.state IN ('queued','leased','running','retry_wait') AND e.deadline_at>clock_timestamp()
 AND e.input_object_id::text=d.document_admission_proof->>'ObjectID' AND r.id::text=d.document_admission_proof->>'ReservationID'
 AND r.kind='execution' AND r.expires_at=e.deadline_at AND r.settled_at IS NULL AND functions_impl011_known_budget(e.id,r.budget)
 FOR UPDATE OF d,e,r`, j.ExecutionID, j.ProjectID, j.Environment, j.FunctionID, j.DeploymentID, j.DeadlineAt).Scan(&id, &raw) != nil {
		return ErrUnavailable
	}
	var p execution.DocumentProof
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if dec.Decode(&p) != nil || p.ExecutionID != *j.ExecutionID || p.DeploymentID != *j.DeploymentID || p.ConfigurationID != *j.ConfigurationID || p.JobID != j.ID || !p.Deadline.Equal(j.DeadlineAt) || p.PolicyEpoch != j.PolicyEpoch || len(p.MAC) != 64 {
		return ErrUnavailable
	}
	source, body, e := documentSource(ctx, tx, id, true)
	defer clear(body)
	if e != nil {
		return ErrUnavailable
	}
	source.DeploymentID, source.ConfigurationID, source.ExecutionID, source.JobID, source.ReservationID, source.ObjectID = p.DeploymentID, p.ConfigurationID, p.ExecutionID, p.JobID, p.ReservationID, p.ObjectID
	source.Deadline, source.KeyID, source.Binding, source.MAC = p.Deadline, p.KeyID, p.Binding, p.MAC
	if source != p || s.qualify(ctx, tx, p, true) != nil || !hmac.Equal([]byte(p.MAC), []byte(s.mac(p))) || s.verifyInput(ctx, tx, p, body) != nil {
		return ErrUnavailable
	}
	return nil
}
