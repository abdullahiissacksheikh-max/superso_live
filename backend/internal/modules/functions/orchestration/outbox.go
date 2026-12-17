package orchestration

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"time"

	"github.com/google/uuid"
)

var ErrEventConflict = errors.New("functions outbox event identity conflict")
var eventType = regexp.MustCompile(`^[a-z][a-z0-9_.-]{0,99}$`)

type Event struct {
	EventID, ProjectID                             uuid.UUID
	Environment, Type                              string
	ResourceID, PayloadObjectID, OriginExecutionID *uuid.UUID
	SchemaVersion, Depth                           int
}

// AppendOutbox must be called in the producer domain mutation's transaction.
// It publishes no transient hints and holds no provider credentials. The caller
// must use a qualified producer contract for minimal payload and depth handling.
func AppendOutbox(ctx context.Context, tx *sql.Tx, event Event) error {
	if tx == nil || event.EventID == uuid.Nil || event.ProjectID == uuid.Nil || (event.Environment != "development" && event.Environment != "production") || !eventType.MatchString(event.Type) || event.SchemaVersion < 1 || event.Depth < 0 || event.Depth > 3 {
		return ErrInvalid
	}
	for _, id := range []*uuid.UUID{event.ResourceID, event.PayloadObjectID, event.OriginExecutionID} {
		if id != nil && *id == uuid.Nil {
			return ErrInvalid
		}
	}
	var available bool
	err := tx.QueryRowContext(ctx, `SELECT environment::text=$2 AND status='active' AND NOT is_archived FROM projects WHERE id=$1 FOR SHARE`, event.ProjectID, event.Environment).Scan(&available)
	if errors.Is(err, sql.ErrNoRows) || err == nil && !available {
		return ErrInvalid
	}
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO functions_outbox(project_id,environment,event_id,event_type,resource_id,schema_version,payload_object_id,occurred_at,origin_execution_id,depth) VALUES($1,$2,$3,$4,$5,$6,$7,clock_timestamp(),$8,$9) ON CONFLICT(event_id) DO NOTHING`, event.ProjectID, event.Environment, event.EventID, event.Type, event.ResourceID, event.SchemaVersion, event.PayloadObjectID, event.OriginExecutionID, event.Depth)
	if err != nil {
		return err
	}
	// Conflict means replay only if every immutable producer field agrees. An event
	// ID is never sufficient to silently overwrite or alias a foreign event.
	var same bool
	err = tx.QueryRowContext(ctx, `SELECT project_id=$2 AND environment=$3 AND event_type=$4 AND resource_id IS NOT DISTINCT FROM $5::uuid AND schema_version=$6 AND payload_object_id IS NOT DISTINCT FROM $7::uuid AND origin_execution_id IS NOT DISTINCT FROM $8::uuid AND depth=$9 FROM functions_outbox WHERE event_id=$1`, event.EventID, event.ProjectID, event.Environment, event.Type, event.ResourceID, event.SchemaVersion, event.PayloadObjectID, event.OriginExecutionID, event.Depth).Scan(&same)
	if err != nil {
		return err
	}
	if !same {
		return ErrEventConflict
	}
	return nil
}

type DeliveryBatch struct{ Events, Deliveries int }

// DispatchOutbox creates pending immutable trigger deliveries; it does not admit
// executions. Exact event-type matching with empty resource_filter is supported.
// A nonempty filter fails closed until its approved matching contract is wired.
// No event is marked published until all matching deliveries commit atomically.
func (s *Scheduler) DispatchOutbox(ctx context.Context, limit int) (DeliveryBatch, error) {
	return s.dispatchOutbox(ctx, limit, false)
}
func (s *Scheduler) dispatchOutbox(ctx context.Context, limit int, documents bool) (DeliveryBatch, error) {
	var result DeliveryBatch
	if limit < 1 || limit > 100 {
		return result, ErrInvalid
	}
	selection := `SELECT id,project_id,environment FROM functions_outbox o WHERE published_at IS NULL`
	if documents {
		selection += ` AND ` + documentProfile + ` AND EXISTS (SELECT FROM projects p WHERE p.id=o.project_id AND p.status='active' AND NOT p.is_archived AND p.environment::text=o.environment) AND NOT EXISTS (SELECT FROM functions_operations f WHERE f.project_id=o.project_id AND f.kind='internal_project_delete')`
	}
	rows, err := s.DB.QueryContext(ctx, selection+` ORDER BY occurred_at,id LIMIT $1`, limit)
	if err != nil {
		return result, err
	}
	type candidate struct {
		id, project uuid.UUID
		environment string
	}
	candidates := []candidate{}
	for rows.Next() {
		var c candidate
		if err = rows.Scan(&c.id, &c.project, &c.environment); err != nil {
			rows.Close()
			return result, err
		}
		candidates = append(candidates, c)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return result, err
	}
	for _, c := range candidates {
		deliveries, processed, err := s.dispatchEvent(ctx, c.id, c.project, c.environment, documents)
		if err != nil {
			return result, err
		}
		if processed {
			result.Events++
			result.Deliveries += deliveries
		}
	}
	return result, nil
}

func (s *Scheduler) dispatchEvent(ctx context.Context, id, project uuid.UUID, environment string, documents bool) (int, bool, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, false, err
	}
	defer tx.Rollback()
	var available bool
	// Project-first lock order matches the native control plane and deletion gate.
	err = tx.QueryRowContext(ctx, `SELECT environment::text=$2 AND status='active' AND NOT is_archived FROM projects WHERE id=$1 FOR SHARE`, project, environment).Scan(&available)
	if errors.Is(err, sql.ErrNoRows) || err == nil && !available {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	var eventID uuid.UUID
	var kind string
	var resource, payload *uuid.UUID
	var occurred time.Time
	var revision, depth int
	eventSQL := `SELECT event_id,event_type,resource_id,payload_object_id,occurred_at,schema_version,depth FROM functions_outbox WHERE id=$1 AND project_id=$2 AND environment=$3 AND published_at IS NULL`
	if documents {
		eventSQL += ` AND ` + documentProfile + ` AND NOT EXISTS (SELECT FROM functions_operations WHERE project_id=$2 AND kind='internal_project_delete')`
	}
	err = tx.QueryRowContext(ctx, eventSQL+` FOR UPDATE SKIP LOCKED`, id, project, environment).Scan(&eventID, &kind, &resource, &payload, &occurred, &revision, &depth)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	if documents {
		// Producer, dispatcher and worker processes can use different local zones.
		occurred = occurred.UTC()
	}
	// This hash binds the minimal event metadata and private payload digest, with no
	// raw event payload ever copied into delivery metadata or debug logs.
	var payloadDigest string
	if payload != nil {
		err = tx.QueryRowContext(ctx, `SELECT sha256 FROM functions_objects WHERE id=$1 AND project_id=$2 AND environment=$3 AND state='verified' FOR SHARE`, payload, project, environment).Scan(&payloadDigest)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, false, ErrUnqualified
		}
		if err != nil {
			return 0, false, err
		}
	}
	canonical, _ := json.Marshal(struct {
		EventID       uuid.UUID
		Type          string
		Resource      *uuid.UUID
		Occurred      time.Time
		Schema, Depth int
		Payload       string
	}{eventID, kind, resource, occurred, revision, depth, payloadDigest})
	sum := sha256.Sum256(canonical)
	hash := hex.EncodeToString(sum[:])
	var fanoutLimit any
	if documents {
		fanoutLimit = documentFanoutLimit + 1
	}
	triggers, err := tx.QueryContext(ctx, `SELECT t.id,t.revision,t.resource_filter,jsonb_build_object('id',t.id,'project_id',t.project_id,'environment',t.environment,'created_at',t.created_at,'function_id',t.function_id,'revision',t.revision,'name',t.name,'type',t.type,'enabled',t.enabled,'event_type',t.event_type) || CASE WHEN t.resource_filter IS NULL THEN '{}'::jsonb ELSE jsonb_build_object('resource_filter',t.resource_filter) END || CASE WHEN t.input_template IS NULL THEN '{}'::jsonb ELSE jsonb_build_object('input_template',t.input_template) END
 FROM functions_triggers t JOIN functions_functions f ON f.id=t.function_id AND f.project_id=t.project_id AND f.environment=t.environment
 WHERE t.project_id=$1 AND t.environment=$2 AND t.type='event' AND t.event_type=$3 AND t.enabled AND t.deleted_at IS NULL AND f.enabled AND f.state='enabled' AND (NOT $4::boolean OR (t.created_at <= $5 AND t.updated_at <= $5)) LIMIT $6 FOR SHARE OF t,f`, project, environment, kind, documents, occurred, fanoutLimit)
	if err != nil {
		return 0, false, err
	}
	type trigger struct {
		id       uuid.UUID
		revision int64
		snapshot []byte
	}
	pending := []trigger{}
	for triggers.Next() {
		var tr trigger
		var filter sql.NullString
		if err = triggers.Scan(&tr.id, &tr.revision, &filter, &tr.snapshot); err != nil {
			triggers.Close()
			return 0, false, err
		}
		if filter.Valid && filter.String != "" || documents && len(pending) >= documentFanoutLimit {
			triggers.Close()
			return 0, false, ErrUnqualified
		}
		pending = append(pending, tr)
	}
	err = triggers.Err()
	triggers.Close()
	if err != nil {
		return 0, false, err
	}
	count := 0
	for _, tr := range pending {
		r, err := tx.ExecContext(ctx, `INSERT INTO functions_deliveries(project_id,environment,trigger_id,event_id,payload_hash,state,trigger_revision,trigger_snapshot) VALUES($1,$2,$3,$4,$5,'pending',$6,$7) ON CONFLICT(trigger_id,event_id) DO NOTHING`, project, environment, tr.id, eventID, hash, tr.revision, tr.snapshot)
		if err != nil {
			return 0, false, err
		}
		n, err := r.RowsAffected()
		if err != nil {
			return 0, false, err
		}
		count += int(n)
	}
	if _, err = tx.ExecContext(ctx, `UPDATE functions_outbox SET published_at=clock_timestamp(),updated_at=clock_timestamp() WHERE id=$1`, id); err != nil {
		return 0, false, err
	}
	if err = tx.Commit(); err != nil {
		return 0, false, err
	}
	return count, true, nil
}
