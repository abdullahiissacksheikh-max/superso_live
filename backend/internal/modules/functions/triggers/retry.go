package triggers

import (
	"context"
	"database/sql"
	"errors"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/execution"
)

func markDeadLetter(ctx context.Context, tx *sql.Tx, id uuid.UUID, reason string) error {
	if _, e := tx.ExecContext(ctx, `UPDATE functions_deliveries SET state='dead_letter',reason=$2,next_attempt_at=NULL,updated_at=clock_timestamp() WHERE id=$1`, id, reason); e != nil {
		return e
	}
	_, e := tx.ExecContext(ctx, `INSERT INTO functions_dead_letters(project_id,environment,delivery_id,reason,created_at,updated_at) SELECT project_id,environment,id,$2,clock_timestamp(),clock_timestamp() FROM functions_deliveries WHERE id=$1 AND NOT EXISTS(SELECT 1 FROM functions_dead_letters WHERE delivery_id=$1)`, id, reason)
	return e
}

// Failed SQL admission has no execution effects. Roll back its savepoint before
// recording retry metadata. Never retry current auth/validation denial or any
// unknown error; qualified temporary capacity/unavailability retries at most5.
func failedAdmission(ctx context.Context, tx *sql.Tx, id uuid.UUID, attempts int, cause error) error {
	if _, e := tx.ExecContext(ctx, `ROLLBACK TO SAVEPOINT delivery_admission`); e != nil {
		return e
	}
	transient := errors.Is(cause, ErrUnavailable) || errors.Is(cause, execution.ErrUnavailable) || errors.Is(cause, execution.ErrQuota) || errors.Is(cause, execution.ErrRate)
	if _, e := tx.ExecContext(ctx, `UPDATE functions_deliveries SET attempts=attempts+1,updated_at=clock_timestamp() WHERE id=$1`, id); e != nil {
		return e
	}
	if !transient || attempts+1 >= 5 {
		return markDeadLetter(ctx, tx, id, "admission_failed")
	}
	delay := 1 << attempts
	if delay > 30 {
		delay = 30
	}
	_, e := tx.ExecContext(ctx, `UPDATE functions_deliveries SET next_attempt_at=clock_timestamp()+$2*interval '1 second',reason='admission_unavailable',updated_at=clock_timestamp() WHERE id=$1`, id, delay)
	return e
}
