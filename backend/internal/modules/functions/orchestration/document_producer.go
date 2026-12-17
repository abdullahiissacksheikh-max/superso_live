package orchestration

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
)

const documentCreated = "database.document.created"
const documentFanoutLimit = 32

// DocumentCreatedProducer is a startup opt-in for external document creation.
// The database service checks the external handler boundary before preparation.
// Neither this producer nor its dispatcher admits executions or runs workers.
type DocumentCreatedProducer struct {
	MaxBacklog int
	MaxFanout  int
}

func (p DocumentCreatedProducer) Validate() error {
	if p.MaxBacklog < 1 || p.MaxBacklog > 1000 || p.MaxFanout < 1 || p.MaxFanout > documentFanoutLimit {
		return ErrInvalid
	}
	return nil
}

// PrepareDocumentCreated runs inside the collection transaction, before domain
// locks. The project lock serializes quota checks with other qualified writers.
// Projects outside the development contract and projects with no subscriber
// retain legacy create behavior without storing event metadata.
func (p DocumentCreatedProducer) PrepareDocumentCreated(ctx context.Context, tx *sql.Tx, project uuid.UUID) (func(uuid.UUID) error, error) {
	if p.Validate() != nil || tx == nil || project == uuid.Nil {
		return nil, ErrInvalid
	}
	var env string
	if err := tx.QueryRowContext(ctx, `SELECT environment FROM projects WHERE id=$1 AND status='active' AND NOT is_archived FOR UPDATE NOWAIT`, project).Scan(&env); err != nil {
		return nil, ErrUnqualified
	}
	ignore := func(uuid.UUID) error { return nil }
	if env == "production" {
		return ignore, nil
	}
	if env != "development" {
		return nil, ErrUnqualified
	}
	var fenced bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_operations WHERE project_id=$1 AND kind='internal_project_delete')`, project).Scan(&fenced); err != nil || fenced {
		return nil, ErrUnqualified
	}
	var count int
	var filtered bool
	if err := tx.QueryRowContext(ctx, `SELECT count(*),coalesce(bool_or(coalesce(resource_filter,'')<>''),false)
 FROM (SELECT t.resource_filter FROM functions_triggers t JOIN functions_functions f ON f.id=t.function_id AND f.project_id=t.project_id AND f.environment=t.environment
 WHERE t.project_id=$1 AND t.environment='development' AND t.type='event' AND t.event_type=$2 AND t.enabled AND t.deleted_at IS NULL AND f.enabled AND f.state='enabled' LIMIT $3 FOR SHARE OF t,f) m`, project, documentCreated, p.MaxFanout+1).Scan(&count, &filtered); err != nil || filtered || count > p.MaxFanout {
		return nil, ErrUnqualified
	}
	if count == 0 {
		return ignore, nil
	}
	// Count retained rows, including published events. Dispatch cannot be used to
	// evade the storage cap. Retention owns their eventual safe release.
	var full bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_outbox WHERE project_id=$1 AND environment='development' AND event_type=$2 OFFSET $3 LIMIT 1)`, project, documentCreated, p.MaxBacklog-1).Scan(&full); err != nil || full {
		return nil, ErrUnqualified
	}
	eventID := uuid.New()
	return func(resource uuid.UUID) error {
		if resource == uuid.Nil {
			return ErrInvalid
		}
		if err := AppendOutbox(ctx, tx, Event{EventID: eventID, ProjectID: project, Environment: env, Type: documentCreated, ResourceID: &resource, SchemaVersion: 1}); err != nil {
			return err
		}
		// Older installations support metadata fanout only. Once the source
		// guard exists, roll back a creation it could not authenticate.
		var valid bool
		if err := tx.QueryRowContext(ctx, `SELECT NOT (to_jsonb(o) ? 'document_creation_verified') OR to_jsonb(o)->>'document_creation_verified'='true' FROM functions_outbox o WHERE event_id=$1 AND project_id=$2`, eventID, project).Scan(&valid); err != nil || !valid {
			return ErrUnqualified
		}
		return nil
	}, nil
}

// DispatchDocumentCreated only replays the minimal root event profile. One
// transaction publishes all matching deliveries or none. An unsuccessful
// attempt can be retried without repeating the domain mutation.
func (s *Scheduler) DispatchDocumentCreated(ctx context.Context, limit int) (DeliveryBatch, error) {
	if s == nil || s.DB == nil {
		return DeliveryBatch{}, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return s.dispatchOutbox(ctx, limit, true)
}

const documentProfile = `environment='development' AND event_type='database.document.created' AND schema_version=1 AND resource_id IS NOT NULL AND resource_id<>'00000000-0000-0000-0000-000000000000' AND payload_object_id IS NULL AND origin_execution_id IS NULL AND depth=0`
