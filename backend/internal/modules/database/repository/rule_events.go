package repository

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/model"
)

// RuleEventsTx reads the existing immutable Core ledger, including deployments
// that do not create new rule content. Only the owning project's exact scope
// participates. Migration content linkage does not imply it was ever deployed.
func RuleEventsTx(ctx context.Context, tx *sql.Tx, project uuid.UUID, collection *string, before int64, limit int) ([]model.RuleEvent, error) {
	if limit < 1 || limit > 101 {
		limit = 50
	}
	rows, err := tx.QueryContext(ctx, `SELECT e.id,e.head_revision,COALESCE(e.revision,CASE WHEN e.event='migration' THEN (SELECT r.revision FROM db_rule_revisions r WHERE r.project_id=e.project_id AND r.scope_key=e.scope_key AND r.source='migration' ORDER BY r.revision LIMIT 1) END),e.event,e.actor_id,e.created_at FROM db_rule_events e WHERE e.project_id=$1 AND e.scope_key=$2 AND ($3::bigint=0 OR e.head_revision<$3) ORDER BY e.head_revision DESC,e.id DESC LIMIT $4`, project, ruleScope(collection), before, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []model.RuleEvent{}
	for rows.Next() {
		var event model.RuleEvent
		var revision sql.NullInt64
		if err = rows.Scan(&event.ID, &event.HeadRevision, &revision, &event.Event, &event.ActorID, &event.CreatedAt); err != nil {
			return nil, err
		}
		if revision.Valid {
			value := int(revision.Int64)
			event.Revision = &value
		}
		result = append(result, event)
	}
	return result, rows.Err()
}
