package workerlogs

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"time"

	"superso.io/core/internal/modules/functions/workerengine"
)

const rateOperation = "internal_worker_log_rate"
const creditPerByte int64 = 1000000
const capacity int64 = (64 << 10) * creditPerByte
const refill int64 = 16 << 10 // microbytes per microsecond = bytes per second

type bucket struct {
	Schema string    `json:"schema"`
	Credit int64     `json:"credit"`
	At     time.Time `json:"at"`
	Next   int64     `json:"next_sequence"`
	Bytes  int64     `json:"stream_bytes"`
}

func consume(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease, worker uuid.UUID, n int, sequence, total int64) error {
	var clock time.Time
	if e := tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&clock); e != nil {
		return ErrUnavailable
	}
	var raw []byte
	var exact bool
	e := tx.QueryRowContext(ctx, `SELECT response_metadata,actor_hash=$4 AND function_id=$5 AND environment=$6 AND response_status=200 AND request_hash='superso.functions.log-rate/1' AND expires_at>clock_timestamp() FROM functions_idempotency WHERE project_id=$1 AND operation=$2 AND key=$3 FOR UPDATE`, j.ProjectID, rateOperation, l.LeaseID, worker.String(), j.FunctionID, j.Environment).Scan(&raw, &exact)
	b := bucket{Schema: "superso.functions.log-rate/1", Credit: capacity, At: clock}
	fresh := errors.Is(e, sql.ErrNoRows)
	if e != nil && !fresh {
		return ErrUnavailable
	}
	if fresh && (sequence != 0 || total != 0) {
		return ErrUnavailable
	} // deletion must not reset the budget
	if !fresh {
		var fields map[string]json.RawMessage
		if !exact || json.Unmarshal(raw, &fields) != nil || len(fields) != 5 || fields["schema"] == nil || fields["credit"] == nil || fields["at"] == nil || fields["next_sequence"] == nil || fields["stream_bytes"] == nil || bytes.Equal(fields["next_sequence"], []byte("null")) || bytes.Equal(fields["stream_bytes"], []byte("null")) || bytes.Equal(fields["credit"], []byte("null")) || json.Unmarshal(raw, &b) != nil || b.Schema != "superso.functions.log-rate/1" || b.Credit < 0 || b.Credit > capacity || b.At.IsZero() || b.At.After(clock) || b.Next != sequence || b.Bytes != total || b.Bytes < 0 || b.Bytes > 1<<20 {
			return ErrUnavailable
		}
		elapsed := clock.Sub(b.At).Microseconds()
		if elapsed >= capacity/refill {
			b.Credit = capacity
		} else {
			b.Credit += elapsed * refill
			if b.Credit > capacity {
				b.Credit = capacity
			}
		}
	}
	needed := int64(n) * creditPerByte
	if b.Credit < needed {
		missing := needed - b.Credit
		return &RateError{After: time.Duration((missing+refill-1)/refill) * time.Microsecond}
	}
	b.Credit -= needed
	b.Next++
	b.Bytes += int64(n)
	b.At = clock
	raw, e = json.Marshal(b)
	if e != nil {
		return ErrUnavailable
	}
	if fresh {
		_, e = tx.ExecContext(ctx, `INSERT INTO functions_idempotency(project_id,environment,actor_hash,operation,function_id,key,request_hash,response_status,response_metadata,expires_at,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,'superso.functions.log-rate/1',200,$7,clock_timestamp()+interval '7 days',clock_timestamp(),clock_timestamp())`, j.ProjectID, j.Environment, worker.String(), rateOperation, j.FunctionID, l.LeaseID, raw)
	} else {
		_, e = tx.ExecContext(ctx, `UPDATE functions_idempotency SET response_metadata=$4,expires_at=clock_timestamp()+interval '7 days',updated_at=clock_timestamp() WHERE project_id=$1 AND operation=$2 AND key=$3`, j.ProjectID, rateOperation, l.LeaseID, raw)
	}
	if e != nil {
		return ErrUnavailable
	}
	return nil
}
