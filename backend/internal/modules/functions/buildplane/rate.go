package buildplane

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"time"

	"github.com/google/uuid"
)

var ErrRate = errors.New("functions project build rate exceeded")

type RateError struct{ RetryAfterSeconds int }

func (e *RateError) Error() string        { return ErrRate.Error() }
func (e *RateError) Is(target error) bool { return target == ErrRate }

// One bounded private row per project survives function deletion/owner transfer
// and environment relabel. The caller holds global admission then project locks.
// Successful replay skips this helper; cancel never refunds admission history.
func consumeBuildRate(ctx context.Context, tx *sql.Tx, p Principal, env string) error {
	now, e := dbNow(ctx, tx)
	if e != nil {
		return e
	}
	actor := digest([]byte("superso.functions.build-rate/1"))
	key := uuid.NewSHA1(uuid.NameSpaceOID, []byte("superso.functions.build-rate/1"))
	var id uuid.UUID
	var raw []byte
	var valid bool
	e = tx.QueryRowContext(ctx, `SELECT id,response_metadata,coalesce(function_id IS NULL AND response_status=200 AND request_hash=$4 AND environment IN ('development','production') AND created_at<=clock_timestamp() AND updated_at<=clock_timestamp(),false) FROM functions_idempotency WHERE project_id=$1 AND actor_hash=$2 AND operation='internal_build_rate' AND key=$3 FOR UPDATE`, p.ProjectID, actor, key, digest([]byte("superso.functions.build-rate/1"))).Scan(&id, &raw, &valid)
	var history []time.Time
	if e == nil {
		var copies int
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM functions_idempotency WHERE project_id=$1 AND actor_hash=$2 AND operation='internal_build_rate' AND key=$3`, p.ProjectID, actor, key).Scan(&copies); err != nil {
			return err
		}
		if !valid || copies != 1 || json.Unmarshal(raw, &history) != nil || len(history) < 1 || len(history) > 5 {
			return ErrUnavailable
		}
	} else if !errors.Is(e, sql.ErrNoRows) {
		return e
	}
	active := make([]time.Time, 0, 5)
	for i, t := range history {
		if t.IsZero() || t.After(now) || (i > 0 && t.Before(history[i-1])) {
			return ErrUnavailable
		}
		if t.After(now.Add(-time.Minute)) {
			active = append(active, t)
		}
	}
	if len(active) >= 5 {
		return &RateError{RetryAfterSeconds: int(math.Ceil(active[0].Add(time.Minute).Sub(now).Seconds()))}
	}
	active = append(active, now)
	encoded, _ := json.Marshal(active)
	if id != uuid.Nil {
		_, e = tx.ExecContext(ctx, `UPDATE functions_idempotency SET environment=$2,response_metadata=$3,expires_at=$4,updated_at=clock_timestamp() WHERE id=$1`, id, env, encoded, now.Add(time.Minute))
	} else {
		_, e = tx.ExecContext(ctx, `INSERT INTO functions_idempotency(project_id,environment,actor_hash,operation,key,request_hash,response_status,response_metadata,expires_at,created_at,updated_at) VALUES($1,$2,$3,'internal_build_rate',$4,$5,200,$6,$7,clock_timestamp(),clock_timestamp())`, p.ProjectID, env, actor, key, digest([]byte("superso.functions.build-rate/1")), encoded, now.Add(time.Minute))
	}
	return e
}
