package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/model"
)

// LockLegacyRuleHeadTx fences explicit metadata adoption against a stale pinned
// snapshot. The caller holds the project graph lock and validates the concrete
// path. The row lock changes no rule data/history; GetHeadTx remains the sole
// authoritative head projection. PostgreSQL rejects stale RR/serializable
// tuples with 40001 rather than accepting an outdated expected head.
func LockLegacyRuleHeadTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, path string) error {
	if tx == nil {
		return errors.New("legacy rule head transaction unavailable")
	}
	if p == uuid.Nil || path == "" {
		return model.ErrRuleVersionConflict
	}
	var present int
	err := tx.QueryRowContext(ctx, `SELECT 1 FROM db_rules WHERE project_id=$1 AND scope_key=$2 FOR SHARE`, p, path).Scan(&present)
	if errors.Is(err, sql.ErrNoRows) {
		return model.ErrRuleVersionConflict
	}
	return err
}
