package httpingress

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

const (
	attemptOperation = "internal_http_ingress_attempt_rate"
	attemptSchema    = "superso.functions.http-ingress-attempt/1"
	attemptKey       = "d22090bc-9bb1-4ccb-a146-610b27172f5e"
	attemptWindow    = time.Minute
)

var ErrAttemptUnavailable = errors.New("HTTP attempt counter unavailable")

type attemptBucket struct {
	Schema   string  `json:"schema"`
	Cap      int     `json:"cap"`
	Attempts []int64 `json:"attempts"`
}

func attemptHash(domain string) string {
	digest := sha256.Sum256([]byte(attemptSchema + "/" + domain))
	return hex.EncodeToString(digest[:])
}

func decodeAttempts(raw []byte, now, expiry, updated time.Time) (attemptBucket, error) {
	var b attemptBucket
	var fields map[string]json.RawMessage
	if len(raw) > 32768 || json.Unmarshal(raw, &fields) != nil || len(fields) != 3 || fields["schema"] == nil || fields["cap"] == nil || fields["attempts"] == nil ||
		json.Unmarshal(raw, &b) != nil || b.Schema != attemptSchema || b.Cap < 1 || b.Cap > 1000 || len(b.Attempts) == 0 || len(b.Attempts) > b.Cap {
		return b, ErrAttemptUnavailable
	}
	var prev int64
	for _, us := range b.Attempts {
		if us <= 0 || us < prev || us > now.UnixMicro() {
			return b, ErrAttemptUnavailable
		}
		prev = us
	}
	if !updated.Equal(time.UnixMicro(prev)) || !expiry.Equal(updated.Add(attemptWindow)) {
		return b, ErrAttemptUnavailable
	}
	return b, nil
}

// ConsumeAttempt commits a project-wide rolling budget before key use. Call once
// outside the admission transaction. Only (0, nil) permits authentication.
// Unknown and inactive triggers share the unauthenticated response.
func ConsumeAttempt(ctx context.Context, db *sql.DB, trigger uuid.UUID, cap int) (time.Duration, error) {
	if ctx == nil || db == nil || cap < 1 || cap > 1000 {
		return 0, ErrAttemptUnavailable
	}
	if trigger == uuid.Nil {
		return 0, ErrUnauthenticated
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return 0, ErrAttemptUnavailable
	}
	defer tx.Rollback()
	var project uuid.UUID
	var env string
	err = tx.QueryRowContext(ctx, `SELECT p.id,p.environment FROM projects p JOIN functions_triggers t ON t.project_id=p.id
 WHERE t.id=$1 AND t.type='signed_http' AND t.deleted_at IS NULL AND t.enabled
 AND p.status='active' AND NOT p.is_archived AND t.environment=p.environment::text FOR UPDATE OF p`, trigger).Scan(&project, &env)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrUnauthenticated
	}
	if err != nil || project == uuid.Nil || (env != "development" && env != "production") {
		return 0, ErrAttemptUnavailable
	}
	// Read again after acquiring the project lock. The earlier snapshot may
	// predate a committed project deletion fence or trigger change.
	var active bool
	if tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM functions_triggers WHERE id=$1 AND project_id=$2 AND environment=$3 AND type='signed_http' AND enabled AND deleted_at IS NULL)
 AND NOT EXISTS (SELECT 1 FROM functions_operations WHERE project_id=$2 AND kind='internal_project_delete')`, trigger, project, env).Scan(&active) != nil {
		return 0, ErrAttemptUnavailable
	}
	if !active {
		return 0, ErrUnauthenticated
	}
	actor := attemptHash("server")
	request := attemptHash(project.String())
	rows, err := tx.QueryContext(ctx, `SELECT id,operation=$2 AND actor_hash=$3 AND request_hash=$4 AND key=$5 AND function_id IS NULL AND response_status IS NULL AND created_at<=updated_at,
 CASE WHEN octet_length(response_metadata::text)<=32768 THEN response_metadata END,expires_at,updated_at
 FROM functions_idempotency WHERE project_id=$1 AND (operation=$2 OR actor_hash=$3) LIMIT 2 FOR UPDATE`, project, attemptOperation, actor, request, attemptKey)
	if err != nil {
		return 0, ErrAttemptUnavailable
	}
	defer rows.Close()
	var id uuid.UUID
	var raw []byte
	var expiry, updated, now time.Time
	exists := rows.Next()
	if exists {
		var valid bool
		if rows.Scan(&id, &valid, &raw, &expiry, &updated) != nil || !valid || id == uuid.Nil || rows.Next() {
			return 0, ErrAttemptUnavailable
		}
	}
	if rows.Err() != nil || rows.Close() != nil || tx.QueryRowContext(ctx, "SELECT clock_timestamp()").Scan(&now) != nil || now.UnixMicro() <= 0 {
		return 0, ErrAttemptUnavailable
	}
	b := attemptBucket{Schema: attemptSchema, Cap: cap}
	if exists {
		b, err = decodeAttempts(raw, now, expiry, updated)
		if err != nil {
			return 0, err
		}
		for len(b.Attempts) > 0 && b.Attempts[0] <= now.Add(-attemptWindow).UnixMicro() {
			b.Attempts = b.Attempts[1:]
		}
		// A conflicting operator configuration cannot reopen an active window.
		if len(b.Attempts) > 0 && cap != b.Cap {
			return 0, ErrAttemptUnavailable
		}
		if len(b.Attempts) >= cap {
			return time.UnixMicro(b.Attempts[0]).Add(attemptWindow).Sub(now), nil
		}
	}
	b.Cap = cap
	b.Attempts = append(b.Attempts, now.UnixMicro())
	raw, err = json.Marshal(b)
	if err != nil || len(raw) > 32768 {
		return 0, ErrAttemptUnavailable
	}
	var result sql.Result
	if exists {
		result, err = tx.ExecContext(ctx, `UPDATE functions_idempotency SET environment=$2,response_metadata=$3,updated_at=$4,expires_at=$5 WHERE id=$1`, id, env, raw, now, now.Add(attemptWindow))
	} else {
		result, err = tx.ExecContext(ctx, `INSERT INTO functions_idempotency(project_id,environment,actor_hash,operation,key,request_hash,response_metadata,created_at,updated_at,expires_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$8,$9)`, project, env, actor, attemptOperation, attemptKey, request, raw, now, now.Add(attemptWindow))
	}
	if err != nil {
		return 0, ErrAttemptUnavailable
	}
	if n, e := result.RowsAffected(); e != nil || n != 1 || tx.Commit() != nil {
		return 0, ErrAttemptUnavailable
	}
	return 0, nil
}
