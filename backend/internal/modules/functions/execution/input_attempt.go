package execution

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"time"

	"github.com/google/uuid"
)

const inputAttemptOperation = "internal_input_attempt_bucket"
const inputAttemptSchema = "superso.functions.input-attempt/1"

type attemptBucket struct {
	bucket
	Recent []time.Time `json:"recent"`
}

// Independent committed request-attempt accounting. Successful admissions still
// consume their ORIGINAL admission buckets once; these same-ceiling buckets do
// not halve accepted quota, but publication failures cannot erase every limit.
func inputAttempts(ctx context.Context, tx *sql.Tx, p Principal, f uuid.UUID, maxMinute int) error {
	if maxMinute < 1 || maxMinute > 60 {
		return ErrUnavailable
	}
	clock, e := nowInput(ctx, tx)
	if e != nil {
		return e
	}
	subject := "subject:" + p.SubjectID
	if p.SubjectID == "" {
		subject = "key:" + p.KeyID.String()
	}
	if owner(p) {
		subject = "owner:" + p.OwnerID.String()
	}
	burst := maxMinute
	if burst > 10 {
		burst = 10
	}
	for _, v := range []struct {
		id            string
		minute, burst int
		function      any
	}{{"project", 60, 10, nil}, {subject, 10, 3, nil}, {"function:" + f.String(), maxMinute, burst, f}} {
		if e = consumeInputAttempt(ctx, tx, p, v.id, v.minute, v.burst, v.function, clock); e != nil {
			return e
		}
	}
	return nil
}
func nowInput(ctx context.Context, tx *sql.Tx) (time.Time, error) {
	var t time.Time
	e := tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&t)
	return t, e
}
func consumeInputAttempt(ctx context.Context, tx *sql.Tx, p Principal, id string, minute, capacity int, function any, clock time.Time) error {
	identity := digest([]byte(inputAttemptSchema + ":" + id))
	if _, e := tx.ExecContext(ctx, `DELETE FROM functions_idempotency WHERE project_id=$1 AND actor_hash=$2 AND operation='internal_input_attempt_bucket' AND key=$3 AND expires_at<=$4`, p.ProjectID, identity, rateKey, clock); e != nil {
		return e
	}
	state := attemptBucket{bucket: bucket{Schema: inputAttemptSchema, Tokens: float64(capacity), UpdatedAt: clock, PerMinute: minute, Capacity: capacity}, Recent: []time.Time{}}
	var raw []byte
	var row uuid.UUID
	var env string
	e := tx.QueryRowContext(ctx, `SELECT id,environment,response_metadata FROM functions_idempotency WHERE project_id=$1 AND actor_hash=$2 AND operation='internal_input_attempt_bucket' AND key=$3 FOR UPDATE`, p.ProjectID, identity, rateKey).Scan(&row, &env, &raw)
	if e == nil {
		var copies int
		if tx.QueryRowContext(ctx, `SELECT count(*) FROM functions_idempotency WHERE project_id=$1 AND actor_hash=$2 AND operation='internal_input_attempt_bucket' AND key=$3`, p.ProjectID, identity, rateKey).Scan(&copies) != nil || copies != 1 {
			return ErrUnavailable
		}
		var prior attemptBucket
		if exactInputJSON(raw, &prior, []string{"schema", "tokens", "updated_at", "per_minute", "capacity", "recent"}) != nil || prior.Schema != inputAttemptSchema || prior.PerMinute < 1 || prior.PerMinute > 60 || prior.Capacity < 1 || prior.Capacity > 10 || math.IsNaN(prior.Tokens) || math.IsInf(prior.Tokens, 0) || prior.Tokens < 0 || prior.Tokens > float64(prior.Capacity) || prior.UpdatedAt.IsZero() || clock.Before(prior.UpdatedAt) || len(prior.Recent) > 60 {
			return ErrUnavailable
		}
		state.Tokens = math.Min(float64(capacity), prior.Tokens+clock.Sub(prior.UpdatedAt).Seconds()*float64(prior.PerMinute)/60)
		var last time.Time
		for _, at := range prior.Recent {
			if at.IsZero() || at.Before(last) || at.After(clock) {
				return ErrUnavailable
			}
			last = at
			if at.After(clock.Add(-time.Minute)) {
				state.Recent = append(state.Recent, at)
			}
		}
		if env != p.Environment {
			if _, e = tx.ExecContext(ctx, `UPDATE functions_idempotency SET environment=$2 WHERE id=$1`, row, p.Environment); e != nil {
				return e
			}
		}
	} else if !errors.Is(e, sql.ErrNoRows) {
		return e
	}
	if len(state.Recent) >= minute || state.Tokens < 1 {
		return ErrRate
	}
	state.Tokens--
	state.Recent = append(state.Recent, clock)
	encoded, _ := json.Marshal(state)
	_, e = tx.ExecContext(ctx, `INSERT INTO functions_idempotency(project_id,environment,actor_hash,operation,function_id,key,request_hash,response_metadata,expires_at,created_at,updated_at) VALUES($1,$2,$3,'internal_input_attempt_bucket',$4,$5,$6,$7,$8,clock_timestamp(),clock_timestamp()) ON CONFLICT(project_id,environment,actor_hash,operation,key) DO UPDATE SET response_metadata=EXCLUDED.response_metadata,expires_at=EXCLUDED.expires_at,updated_at=clock_timestamp()`, p.ProjectID, p.Environment, identity, function, rateKey, digest([]byte(inputAttemptSchema)), encoded, clock.Add(time.Minute))
	return e
}
