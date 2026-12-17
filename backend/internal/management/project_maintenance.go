package management

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"

	"github.com/google/uuid"
)

// RecordProjectIndexMaintenanceTx records an already-authorized project-delete
// lifecycle, not an external management grant. The durable module receipt is
// the recovery authority while this archived project is being retired. Ordinary
// configuration snapshots must not wrap nontransactional physical cleanup.
func (s *Service) RecordProjectIndexMaintenanceTx(ctx context.Context, tx *sql.Tx, project, owner, receipt uuid.UUID, event string) error {
	if tx == nil || project == uuid.Nil || owner == uuid.Nil || receipt == uuid.Nil {
		return fault(400, "VALIDATION_FAILED")
	}
	state := ""
	switch event {
	case "project.index_cleanup_started":
		state = "cleaning"
	case "project.index_cleanup_completed":
		state = "ready"
	default:
		return fault(400, "VALIDATION_FAILED")
	}
	var valid bool
	e := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM projects p JOIN db_project_index_maintenance m ON m.project_id=p.id WHERE p.id=$1 AND p.developer_id=$2 AND p.status='archived' AND COALESCE((to_jsonb(p)->>'is_archived')::boolean,FALSE) AND m.actor_id=$2 AND m.receipt_id=$3 AND m.state=$4)`, project, owner, receipt, state).Scan(&valid)
	if e != nil {
		return e
	}
	if !valid {
		return fault(403, "MANAGEMENT_FORBIDDEN")
	}
	var manifest []byte
	if e = tx.QueryRowContext(ctx, "SELECT manifest FROM db_project_index_maintenance WHERE project_id=$1 AND receipt_id=$2", project, receipt).Scan(&manifest); e != nil {
		return e
	}
	hash := sha256.Sum256(manifest)
	// Grant and management-operation IDs remain NULL. request_id correlates the
	// fixed lifecycle event to its receipt without inventing a management grant.
	_, e = tx.ExecContext(ctx, `INSERT INTO management_audit(id,project_id,actor_id,event,request_id,digest,result)VALUES($1,$2,$3,$4,$5,$6,'success')`, uuid.New(), project, owner, event, "maintenance:"+receipt.String(), hex.EncodeToString(hash[:]))
	return e
}
