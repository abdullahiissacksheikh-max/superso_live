package broker

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"github.com/google/uuid"
	"io"
	"superso.io/core/internal/modules/functions/security"
	rtservice "superso.io/core/internal/modules/realtime/service"
	"time"
)

const realtimeRateOperation = "internal_realtime_publish_rate"
const realtimeRateSchema = "superso.functions.realtime-rate/1"

var realtimeRateKey = uuid.MustParse("cb6ecfa2-c9f8-4ccf-b39a-6386bb83de75")

func realtimeRateHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

var realtimeRateActor = realtimeRateHash("superso.functions.internal-realtime-rate-actor/1")
var realtimeRateRequest = realtimeRateHash(realtimeRateSchema)

type realtimeWindow struct {
	Schema     string  `json:"schema"`
	Limit      int     `json:"limit"`
	Admissions []int64 `json:"admissions"`
}

// reserveRate uses the native project lock and the existing internal idempotency
// pattern, not a fabricated user/key or an unbounded in-memory map. Committed
// admissions are conservative: no refund for queue-full/cancel/unknown effects.
func (s Realtime) reserveRate(ctx context.Context, project uuid.UUID) (rtservice.FunctionsPolicy, error) {
	var empty rtservice.FunctionsPolicy
	db := s.Publisher.RealtimeDatabase()
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		return empty, security.ErrUnavailable
	}
	defer tx.Rollback()
	for _, q := range []string{`SET LOCAL lock_timeout='500ms'`, `SET LOCAL statement_timeout='1s'`} {
		if _, e = tx.ExecContext(ctx, q); e != nil {
			return empty, security.ErrUnavailable
		}
	}
	var env string
	var active bool
	e = tx.QueryRowContext(ctx, `SELECT environment::text,status='active' AND NOT is_archived AND NOT EXISTS(SELECT 1 FROM functions_operations o WHERE o.project_id=p.id AND kind='internal_project_delete') FROM projects p WHERE id=$1 FOR UPDATE`, project).Scan(&env, &active)
	if e != nil || !active || (env != "development" && env != "production") {
		return empty, security.ErrUnavailable
	}
	policy, e := s.Publisher.ReadFunctionsPolicy(ctx, tx, project)
	if e != nil || !s.policyValid(policy, project) || policy.Environment != env {
		return empty, security.ErrUnavailable
	}
	limit := s.MaxPerSecond
	if policy.RatePerSecond > 0 && policy.RatePerSecond < limit {
		limit = policy.RatePerSecond
	}
	var id uuid.UUID
	var stored []byte
	var storedEnv, request string
	var function uuid.NullUUID
	var status sql.NullInt64
	var expiry time.Time
	rows, e := tx.QueryContext(ctx, `SELECT id,environment,CASE WHEN octet_length(response_metadata::text)<=32768 THEN response_metadata::text ELSE NULL END,request_hash,function_id,response_status,expires_at FROM functions_idempotency WHERE project_id=$1 AND actor_hash=$2 AND operation=$3 AND key=$4 ORDER BY id LIMIT 2 FOR UPDATE`, project, realtimeRateActor, realtimeRateOperation, realtimeRateKey)
	if e != nil {
		return empty, security.ErrUnavailable
	}
	count := 0
	for rows.Next() {
		count++
		if e = rows.Scan(&id, &storedEnv, &stored, &request, &function, &status, &expiry); e != nil {
			rows.Close()
			return empty, security.ErrUnavailable
		}
	}
	e = rows.Err()
	rows.Close()
	if e != nil || count > 1 {
		return empty, security.ErrUnavailable
	}
	var now time.Time
	if e = tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
		return empty, security.ErrUnavailable
	}
	state := realtimeWindow{Schema: realtimeRateSchema, Limit: limit, Admissions: []int64{}}
	if count == 1 {
		if (storedEnv != "development" && storedEnv != "production") || request != realtimeRateRequest || function.Valid || status.Valid || len(stored) > 32<<10 {
			return empty, security.ErrUnavailable
		}
		dec := json.NewDecoder(bytes.NewReader(stored))
		dec.DisallowUnknownFields()
		if dec.Decode(&state) != nil || state.Schema != realtimeRateSchema || state.Limit < 1 || state.Limit > 1000 || state.Admissions == nil || len(state.Admissions) > state.Limit {
			return empty, security.ErrUnavailable
		}
		var extra any
		if dec.Decode(&extra) != io.EOF {
			return empty, security.ErrUnavailable
		}
		if len(state.Admissions) == 0 || !expiry.Equal(time.UnixMicro(state.Admissions[len(state.Admissions)-1]+1000000)) {
			return empty, security.ErrUnavailable
		}
	}
	live := make([]int64, 0, limit)
	var previous int64
	for _, at := range state.Admissions {
		if at <= 0 || at < previous || at > now.UnixMicro() {
			return empty, security.ErrUnavailable
		}
		previous = at
		if at > now.UnixMicro()-1000000 {
			live = append(live, at)
		}
	}
	if len(live) >= limit {
		return empty, ErrRealtimeRate
	}
	live = append(live, now.UnixMicro())
	state.Limit = limit
	state.Admissions = live
	encoded, e := json.Marshal(state)
	if e != nil || len(encoded) > 32<<10 {
		return empty, security.ErrUnavailable
	}
	expires := time.UnixMicro(live[len(live)-1] + 1000000).UTC()
	if count == 0 {
		_, e = tx.ExecContext(ctx, `INSERT INTO functions_idempotency(project_id,environment,actor_hash,operation,function_id,key,request_hash,response_status,response_metadata,expires_at) VALUES($1,$2,$3,$4,NULL,$5,$6,NULL,$7,$8)`, project, env, realtimeRateActor, realtimeRateOperation, realtimeRateKey, realtimeRateRequest, encoded, expires)
	} else {
		_, e = tx.ExecContext(ctx, `UPDATE functions_idempotency SET environment=$2,response_metadata=$3,expires_at=$4,updated_at=clock_timestamp() WHERE id=$1`, id, env, encoded, expires)
	}
	if e != nil {
		return empty, security.ErrUnavailable
	}
	if e = tx.Commit(); e != nil {
		return empty, security.ErrUnavailable
	}
	return policy, nil
}
