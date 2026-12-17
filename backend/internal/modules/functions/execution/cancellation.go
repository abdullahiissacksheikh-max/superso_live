package execution

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"time"
	"unicode/utf8"
)

// Cancel requests immediate online authority revocation for a running execution.
// A queued execution terminalizes and releases its unused reservation atomically.
// Killing a live guest remains the authenticated supervisor's responsibility.
func (s *Store) Cancel(ctx context.Context, p Principal, id, key uuid.UUID, reason string) (out Execution, retErr error) {
	defer func() {
		if retErr != nil {
			out = Execution{}
		}
	}()
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if id == uuid.Nil || key == uuid.Nil || !utf8.ValidString(reason) || utf8.RuneCountInString(reason) > 200 {
		return out, ErrInvalid
	}
	if s == nil || s.DB == nil {
		return out, ErrUnavailable
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	if err = s.authorize(ctx, tx, p, "cancel", true); err != nil {
		return out, err
	}
	current, err := visible(ctx, tx, p, id, true)
	if err != nil {
		return out, err
	}
	request, _ := json.Marshal(struct {
		ID     uuid.UUID
		Reason string
	}{id, reason})
	hash := digest(request)
	operation := "A04"
	if owner(p) {
		operation = "M37"
	}
	reply, found, err := replay(ctx, tx, p, operation, key, hash)
	if err != nil {
		return out, err
	}
	if found {
		var clock time.Time
		if err = tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&clock); err != nil {
			return out, err
		}
		out, err = cancelReply(reply, p, current, id, clock)
		if err != nil {
			return out, err
		}
		return out, tx.Commit()
	}
	out = current
	if out.State == "queued" && out.AttemptCount == 0 {
		if _, err = unstartedJob(ctx, tx, id); err != nil {
			return out, err
		}
		if err = settleUnstartedReservation(ctx, tx, accounting.Scope{ProjectID: p.ProjectID, Environment: p.Environment}, id); err != nil {
			return out, err
		}
		result, err := tx.ExecContext(ctx, `UPDATE functions_quotas SET queued=queued-1,updated_at=clock_timestamp() WHERE project_id=$1 AND queued>0`, p.ProjectID)
		if err != nil {
			return out, err
		}
		n, err := result.RowsAffected()
		if err != nil || n != 1 {
			return out, ErrUnavailable
		}
		if _, err = tx.ExecContext(ctx, `UPDATE functions_jobs SET state='terminal',updated_at=clock_timestamp() WHERE execution_id=$1 AND state IN ('queued','retry_wait')`, id); err != nil {
			return out, err
		}
		out, err = scan(tx.QueryRowContext(ctx, `UPDATE functions_executions SET state='canceled',cancel_requested_at=coalesce(cancel_requested_at,clock_timestamp()),terminal_at=clock_timestamp(),updated_at=clock_timestamp() WHERE id=$1 RETURNING `+columns, id))
		if err != nil {
			return out, err
		}
	} else if out.State == "leased" || out.State == "running" || out.State == "queued" || out.State == "retry_wait" {
		out, err = scan(tx.QueryRowContext(ctx, `UPDATE functions_executions SET cancel_requested_at=coalesce(cancel_requested_at,clock_timestamp()),updated_at=clock_timestamp() WHERE id=$1 RETURNING `+columns, id))
		if err != nil {
			return out, err
		}
	}
	if err = record(ctx, tx, p, operation, key, out.FunctionID, id, hash, 202, out); err != nil {
		return out, err
	}
	return out, tx.Commit()
}

// Result is intentionally absent: encrypted output resolution, retention/error
// projection and actual fenced worker completion must be integrated first.
