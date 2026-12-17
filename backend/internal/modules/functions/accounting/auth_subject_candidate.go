package accounting

import (
	"context"
	"database/sql"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/security"
)

// ReserveAuthSubjectCandidateResponse is a fixed UNREGISTERED engineering
// candidate. Runtime must ALREADY authenticate original actor/key/subject/grants/
// lease and native account policy. This coarse SQL actor check is not an issuer
// or standalone authorization. The canonical reserve/parser remain unchanged.
func (l Ledger) ReserveAuthSubjectCandidateResponse(ctx context.Context, tx *sql.Tx, b BrokerInitiation) error {
	if ctx == nil || tx == nil || !validScope(b.Scope) || b.ExecutionID == uuid.Nil || b.Service != "auth" || b.MaxResponseBytes < 1 || b.MaxResponseBytes > security.AuthSubjectCandidateMaxBytes {
		return ErrInvalid
	}
	if _, e := security.AuthSubjectCandidateAction(b.Action, b.Resource); e != nil {
		return ErrInvalid
	}
	// Establish quota-before-execution ordering before the coarse locked check.
	// The shared core rechecks the same native quota+physical fence in this TX.
	if e := l.LockScope(ctx, tx, b.Scope, true); e != nil {
		return e
	}
	var application bool
	e := tx.QueryRowContext(ctx, `SELECT actor_type='application' AND actor_key_id IS NOT NULL AND actor_key_id!='00000000-0000-0000-0000-000000000000'::uuid AND subject_id IS NOT NULL AND subject_id!='' FROM functions_executions WHERE id=$1 AND project_id=$2 AND environment=$3 FOR SHARE`, b.ExecutionID, b.Scope.ProjectID, b.Scope.Environment).Scan(&application)
	if e != nil || !application {
		return ErrConflict
	}
	return l.reserveBrokerResponse(ctx, tx, b, security.AuthSubjectCandidateAction)
}
