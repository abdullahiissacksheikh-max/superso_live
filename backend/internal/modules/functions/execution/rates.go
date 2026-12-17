package execution

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"math"
	"time"
)

var rateKey = uuid.MustParse("3c2168b2-95a7-49ee-a8fb-5295f24b8661")

type bucket struct {
	Schema    string    `json:"schema"`
	Tokens    float64   `json:"tokens"`
	UpdatedAt time.Time `json:"updated_at"`
	PerMinute int       `json:"per_minute"`
	Capacity  int       `json:"capacity"`
}

func rates(ctx context.Context, tx *sql.Tx, p Principal, function uuid.UUID, maxMinute int) error {
	if maxMinute < 1 || maxMinute > 60 {
		return ErrUnavailable
	}
	var minute, subjectMinute, functionMinute int
	err := tx.QueryRowContext(ctx, `SELECT count(*),count(*) FILTER(WHERE subject_id IS NOT DISTINCT FROM nullif($2,'') AND ($2!='' OR actor_key_id IS NOT DISTINCT FROM $3::uuid)),count(*) FILTER(WHERE function_id=$4) FROM functions_executions WHERE project_id=$1 AND created_at>clock_timestamp()-interval '60 seconds'`, p.ProjectID, p.SubjectID, func() any {
		if owner(p) {
			return nil
		}
		return p.KeyID
	}(), function).Scan(&minute, &subjectMinute, &functionMinute)
	if err != nil {
		return err
	}
	if minute >= 60 || subjectMinute >= 10 || functionMinute >= maxMinute {
		return ErrRate
	}
	var now time.Time
	if err = tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&now); err != nil {
		return err
	}
	subject := "subject:" + p.SubjectID
	if p.SubjectID == "" {
		subject = "key:" + p.KeyID.String()
	}
	if owner(p) {
		subject = "owner:" + p.OwnerID.String()
	}
	functionBurst := maxMinute
	if functionBurst > 10 {
		functionBurst = 10
	}
	for _, limit := range []struct {
		identity            string
		perMinute, capacity int
		function            any
	}{{"project", 60, 10, nil}, {subject, 10, 3, nil}, {"function:" + function.String(), maxMinute, functionBurst, function}} {
		if err = consumeBucket(ctx, tx, p, limit.identity, limit.perMinute, limit.capacity, limit.function, now); err != nil {
			return err
		}
	}
	return nil
}

// Internal buckets are safe non-secret metadata, distinct from public 24h
// request replay operations. The project row lock serializes refill/consume.
func consumeBucket(ctx context.Context, tx *sql.Tx, p Principal, identity string, perMinute, capacity int, function any, now time.Time) error {
	return consumeBucketFor(ctx, tx, p.ProjectID, p.Environment, identity, perMinute, capacity, function, now)
}

func consumeBucketFor(ctx context.Context, tx *sql.Tx, project uuid.UUID, environment, identity string, perMinute, capacity int, function any, now time.Time) error {
	bucketActor := digest([]byte("superso.functions.rate/1:" + identity))
	if _, err := tx.ExecContext(ctx, `DELETE FROM functions_idempotency WHERE project_id=$1 AND actor_hash=$2 AND operation='internal_rate_bucket' AND key=$3 AND expires_at<=$4`, project, bucketActor, rateKey, now); err != nil {
		return err
	}
	state := bucket{Schema: "superso.functions.rate-bucket/1", Tokens: float64(capacity), UpdatedAt: now, PerMinute: perMinute, Capacity: capacity}
	var stored []byte
	var rowID uuid.UUID
	var storedEnvironment string
	err := tx.QueryRowContext(ctx, `SELECT id,environment,response_metadata FROM functions_idempotency WHERE project_id=$1 AND actor_hash=$2 AND operation='internal_rate_bucket' AND key=$3 FOR UPDATE`, project, bucketActor, rateKey).Scan(&rowID, &storedEnvironment, &stored)
	if err == nil {
		// Retag the single private bucket while preserving its prior token budget.
		// A project relabel never creates a fresh project/subject allowance.
		var copies int
		if e := tx.QueryRowContext(ctx, `SELECT count(*) FROM functions_idempotency WHERE project_id=$1 AND actor_hash=$2 AND operation='internal_rate_bucket' AND key=$3`, project, bucketActor, rateKey).Scan(&copies); e != nil {
			return e
		}
		if copies != 1 {
			return ErrUnavailable
		}
		if storedEnvironment != environment {
			if _, e := tx.ExecContext(ctx, `UPDATE functions_idempotency SET environment=$2 WHERE id=$1`, rowID, environment); e != nil {
				return ErrUnavailable
			}
		}
		var prior bucket
		if json.Unmarshal(stored, &prior) != nil || prior.Schema != state.Schema || prior.PerMinute < 1 || prior.PerMinute > 60 || prior.Capacity < 1 || prior.Capacity > 10 || math.IsNaN(prior.Tokens) || math.IsInf(prior.Tokens, 0) || prior.Tokens < 0 || prior.Tokens > float64(prior.Capacity) || prior.UpdatedAt.IsZero() || now.Before(prior.UpdatedAt) {
			return ErrUnavailable
		}
		state.Tokens = math.Min(float64(capacity), prior.Tokens+now.Sub(prior.UpdatedAt).Seconds()*float64(prior.PerMinute)/60)
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if state.Tokens < 1 {
		return ErrRate
	}
	state.Tokens--
	encoded, err := json.Marshal(state)
	if err != nil {
		return ErrUnavailable
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO functions_idempotency(project_id,environment,actor_hash,operation,function_id,key,request_hash,response_metadata,expires_at) VALUES($1,$2,$3,'internal_rate_bucket',$4,$5,$6,$7,$8) ON CONFLICT(project_id,environment,actor_hash,operation,key) DO UPDATE SET response_metadata=EXCLUDED.response_metadata,expires_at=EXCLUDED.expires_at,updated_at=clock_timestamp()`, project, environment, bucketActor, function, rateKey, digest([]byte(state.Schema)), encoded, now.Add(time.Minute))
	return err
}
