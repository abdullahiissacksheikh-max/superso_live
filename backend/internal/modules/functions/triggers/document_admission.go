package triggers

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
)

const documentCreatedType = "database.document.created"

// DocumentAdmission must revalidate SQL identity, sign the immutable producer
// graph and commit it inside the delivery admission transaction.
type DocumentAdmission interface {
	Admission
	DocumentDatabase() *sql.DB
}

func (s *Store) documentAdapter() DocumentAdmission {
	switch a := s.Admission.(type) {
	case *NativeAdmission:
		if a != nil && a.DB == s.DB {
			return a.Documents
		}
	case DocumentAdmission:
		return a
	}
	return nil
}

// ValidDocumentTrigger restricts the first native producer to root metadata.
// There is no filter or template evaluator in this profile.
func ValidDocumentTrigger(t Trigger, e *Event) bool {
	if t.Type != "event" || !t.Enabled || t.Environment != "development" || t.ID == uuid.Nil || t.ProjectID == uuid.Nil || t.FunctionID == uuid.Nil || t.Revision < 1 || t.EventType == nil || *t.EventType != documentCreatedType || t.HTTPSecretVersionID != nil || len(t.InputTemplate) != 0 || t.ResourceFilter != nil && *t.ResourceFilter != "" {
		return false
	}
	return e == nil || e.EventID != uuid.Nil && e.Type == documentCreatedType && e.ResourceID != nil && *e.ResourceID != uuid.Nil && e.SchemaVersion == 1 && e.OriginExecutionID == nil && e.Depth == 0 && e.PayloadObjectID == nil && !e.OccurredAt.IsZero()
}

// PendingDocuments selects candidates only. ConsumeDelivery repeats authority,
// timing and replay checks under project, trigger and delivery locks.
func (s *Store) PendingDocuments(ctx context.Context, limit int) ([]uuid.UUID, error) {
	if s == nil || s.DB == nil || s.Qualifier == nil || limit < 1 || limit > 100 {
		return nil, ErrUnavailable
	}
	a := s.documentAdapter()
	if a == nil || a.DocumentDatabase() != s.DB {
		return nil, ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	rows, err := s.DB.QueryContext(ctx, `SELECT d.id FROM functions_deliveries d
 JOIN functions_outbox o USING(project_id,environment,event_id)
 JOIN functions_triggers t ON (t.id,t.project_id,t.environment)=(d.trigger_id,d.project_id,d.environment)
 JOIN functions_functions f ON (f.id,f.project_id,f.environment)=(t.function_id,t.project_id,t.environment)
 JOIN projects p ON p.id=d.project_id AND p.environment::text=d.environment
 WHERE d.state='pending' AND d.environment='development' AND d.scheduled_at IS NULL
 AND d.execution_id IS NULL AND d.http_execution_id IS NULL AND d.document_execution_id IS NULL
 AND (d.next_attempt_at IS NULL OR d.next_attempt_at<=clock_timestamp())
 AND o.document_creation_verified IS TRUE AND o.published_at IS NOT NULL AND o.event_type=$1 AND o.schema_version=1 AND o.resource_id IS NOT NULL
 AND o.payload_object_id IS NULL AND o.origin_execution_id IS NULL AND o.depth=0
 AND t.deleted_at IS NULL AND t.type='event' AND t.event_type=o.event_type
 AND f.enabled AND f.state='enabled' AND p.status='active' AND NOT p.is_archived
 AND NOT EXISTS (SELECT FROM functions_operations x WHERE x.project_id=p.id AND x.kind='internal_project_delete')
 ORDER BY coalesce(d.next_attempt_at,d.created_at),d.id LIMIT $2`, documentCreatedType, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := make([]uuid.UUID, 0, limit)
	for rows.Next() {
		var id uuid.UUID
		if err = rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (s *Store) verifyDocumentAdmission(ctx context.Context, tx *sql.Tx, t Trigger, id uuid.UUID, e Event, executionID uuid.UUID) error {
	var ok bool
	err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT FROM functions_deliveries d JOIN functions_outbox o USING(project_id,environment,event_id)
 WHERE d.id=$1 AND d.project_id=$2 AND d.environment='development' AND d.trigger_id=$3 AND d.trigger_revision=$4
 AND d.event_id=$5 AND d.document_execution_id=$6 AND d.execution_id IS NULL AND d.http_execution_id IS NULL
 AND d.state='admitted' AND d.attempts BETWEEN 1 AND 5 AND d.next_attempt_at IS NULL
 AND d.document_admission_proof->>'Schema'='document.created/1'
 AND d.document_admission_proof->>'ExecutionID'=d.document_execution_id::text
 AND d.document_admission_proof->>'DeliveryID'=d.id::text
 AND d.document_admission_proof->>'EventID'=d.event_id::text
 AND d.document_admission_proof->>'ResourceID'=o.resource_id::text
 AND d.document_admission_proof->>'SnapshotSHA'=encode(sha256(convert_to(d.trigger_snapshot::text,'UTF8')),'hex')
 AND o.document_creation_verified IS TRUE AND o.published_at IS NOT NULL AND o.resource_id=$7 AND o.event_type=$8 AND o.schema_version=1 AND o.depth=0
 AND o.origin_execution_id IS NULL AND o.payload_object_id IS NULL AND o.occurred_at=$9)`, id, t.ProjectID, t.ID, t.Revision, e.EventID, executionID, e.ResourceID, e.Type, e.OccurredAt).Scan(&ok)
	if err != nil || !ok {
		return ErrUnavailable
	}
	return nil
}
