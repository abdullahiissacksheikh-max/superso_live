// Package ownerrate bounds authenticated dashboard Functions requests across API
// replicas. Its two private rows per project are platform accounting, not user
// resource mutations or public idempotency replies. Even GET consumes accounting.
package ownerrate

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalid     = errors.New("invalid Functions owner rate request")
	ErrNotFound    = errors.New("Functions owner project not found")
	ErrConflict    = errors.New("Functions owner project is not writable or its environment changed")
	ErrUnavailable = errors.New("Functions owner rate accounting unavailable")
	ErrLimited     = errors.New("Functions owner request rate exhausted")
)

// Action is a fixed discriminator; arbitrary operation names are never accepted.
type Action uint8

const (
	Read Action = iota + 1
	Mutation
)

// Principal must come from the existing verified dashboard identity, never a
// request body. An optional expected project environment is checked before any
// accounting row access. Empty means resolve the current label from PostgreSQL.
type Principal struct {
	ProjectID, DeveloperID uuid.UUID
	Environment            string
}

// Decision describes the committed request accounting. RetryAt and the ceiling
// RetryAfterSeconds are populated only when capacity is exhausted. Availability
// at RetryAt is not guaranteed if another authorized request consumes it first.
type Decision struct {
	Limit, Remaining, RetryAfterSeconds int
	ObservedAt, RetryAt                 time.Time
}

// LimitedError retains an exact DB-clock retry boundary for trusted HTTP wiring.
type LimitedError struct{ Decision Decision }

func (e *LimitedError) Error() string        { return ErrLimited.Error() }
func (e *LimitedError) Is(target error) bool { return target == ErrLimited }

// Store uses its own short transaction. Consume MUST finish before a downstream
// handler opens a transaction or acquires admission's global advisory lock.
type Store struct{ DB *sql.DB }

const (
	readOperation     = "internal_owner_rate_read"
	mutationOperation = "internal_owner_rate_mutation"
	schema            = "superso.functions.owner-rate/1"
	windowMicros      = int64(time.Minute / time.Microsecond)
)

var accountingKey = uuid.MustParse("c68ab8e4-47e9-48fd-8149-a03646962465")
var actorHash = hash("superso.functions.internal-owner-rate-actor/1")

func hash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

type window struct {
	Schema     string  `json:"schema"`
	Limit      int     `json:"limit"`
	Admissions []int64 `json:"admissions"`
}

func specification(action Action) (string, int, error) {
	switch action {
	case Read:
		return readOperation, 120, nil
	case Mutation:
		return mutationOperation, 30, nil
	default:
		return "", 0, ErrInvalid
	}
}
func unavailable(err error) error {
	if err == nil {
		return ErrUnavailable
	}
	return errors.Join(ErrUnavailable, err)
}

// Consume atomically records one authorized project request in a bounded rolling
// minute. It stores no payload, credential, secret, request body or user replay
// key. Denials and failures roll back every write. Successful accounting remains
// committed even if the later domain handler rejects the underlying request.
//
// Lock order is project FOR UPDATE, then private counter FOR UPDATE. All cleanup
// of these rows must follow that same order. Archived/deleting projects may be
// read; mutations require active, nonarchived and no durable deletion fence.
// Final native project deletion must remove these private rows atomically under
// its project lock because legitimate owner reads can recreate them after drain.
func (s *Store) Consume(parent context.Context, p Principal, action Action) (Decision, error) {
	operation, limit, err := specification(action)
	if err != nil {
		return Decision{}, err
	}
	decision := Decision{Limit: limit}
	if p.ProjectID == uuid.Nil || p.DeveloperID == uuid.Nil {
		return decision, ErrNotFound
	}
	if p.Environment != "" && p.Environment != "development" && p.Environment != "production" {
		return decision, ErrInvalid
	}
	if s == nil || s.DB == nil {
		return decision, ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return decision, unavailable(err)
	}
	defer tx.Rollback()
	for _, statement := range []string{`SET LOCAL statement_timeout='3s'`, `SET LOCAL lock_timeout='1s'`} {
		if _, err = tx.ExecContext(ctx, statement); err != nil {
			return decision, unavailable(err)
		}
	}
	var environment, status string
	var archived bool
	err = tx.QueryRowContext(ctx, `SELECT environment::text,status::text,is_archived FROM projects WHERE id=$1 AND developer_id=$2 FOR UPDATE`, p.ProjectID, p.DeveloperID).Scan(&environment, &status, &archived)
	if errors.Is(err, sql.ErrNoRows) {
		return decision, ErrNotFound
	}
	if err != nil {
		return decision, unavailable(err)
	}
	if environment != "development" && environment != "production" || p.Environment != "" && p.Environment != environment {
		return decision, ErrConflict
	}
	if action == Mutation {
		if archived || status != "active" {
			return decision, ErrConflict
		}
		var deleting bool
		if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_operations WHERE project_id=$1 AND kind='internal_project_delete')`, p.ProjectID).Scan(&deleting); err != nil {
			return decision, unavailable(err)
		}
		if deleting {
			return decision, ErrConflict
		}
	}
	// Find the single project/action row across labels. Logical environment relabel
	// must neither create a second bucket nor reset a project's shared allowance.
	rows, err := tx.QueryContext(ctx, `SELECT id,environment,response_metadata,request_hash,function_id,response_status FROM functions_idempotency WHERE project_id=$1 AND actor_hash=$2 AND operation=$3 AND key=$4 FOR UPDATE`, p.ProjectID, actorHash, operation, accountingKey)
	if err != nil {
		return decision, unavailable(err)
	}
	var id uuid.UUID
	var oldEnvironment string
	var stored []byte
	count := 0
	expectedHash := hash(schema + ":" + operation)
	for rows.Next() {
		count++
		var requestHash string
		var function uuid.NullUUID
		var responseStatus sql.NullInt64
		if err = rows.Scan(&id, &oldEnvironment, &stored, &requestHash, &function, &responseStatus); err != nil {
			rows.Close()
			return decision, unavailable(err)
		}
		if count > 1 || requestHash != expectedHash || function.Valid || responseStatus.Valid || (oldEnvironment != "development" && oldEnvironment != "production") {
			rows.Close()
			return decision, ErrUnavailable
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return decision, unavailable(err)
	}
	var now time.Time
	if err = tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&now); err != nil {
		return decision, unavailable(err)
	}
	now = now.UTC()
	decision.ObservedAt = now
	state := window{Schema: schema, Limit: limit, Admissions: []int64{}}
	if count == 1 {
		state = window{}
		decoder := json.NewDecoder(bytes.NewReader(stored))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&state) != nil || state.Schema != schema || state.Limit != limit || state.Admissions == nil || len(state.Admissions) > limit {
			return decision, ErrUnavailable
		}
		var extra any
		if decoder.Decode(&extra) != io.EOF {
			return decision, ErrUnavailable
		}
	}
	cutoff := now.UnixMicro() - windowMicros
	live := make([]int64, 0, limit)
	var previous int64
	for _, at := range state.Admissions {
		if at <= 0 || at < previous || at > now.UnixMicro() {
			return decision, ErrUnavailable
		}
		previous = at
		if at > cutoff {
			live = append(live, at)
		}
	}
	if len(live) >= limit {
		decision.RetryAt = time.UnixMicro(live[0] + windowMicros).UTC()
		wait := decision.RetryAt.Sub(now)
		decision.RetryAfterSeconds = int((wait + time.Second - 1) / time.Second)
		if decision.RetryAfterSeconds < 1 {
			decision.RetryAfterSeconds = 1
		}
		return decision, &LimitedError{Decision: decision}
	}
	live = append(live, now.UnixMicro())
	state.Admissions = live
	encoded, err := json.Marshal(state)
	if err != nil {
		return decision, unavailable(err)
	}
	expiry := time.UnixMicro(live[len(live)-1] + windowMicros).UTC()
	if count == 0 {
		_, err = tx.ExecContext(ctx, `INSERT INTO functions_idempotency(project_id,environment,actor_hash,operation,function_id,key,request_hash,response_status,response_metadata,expires_at) VALUES($1,$2,$3,$4,NULL,$5,$6,NULL,$7,$8)`, p.ProjectID, environment, actorHash, operation, accountingKey, expectedHash, encoded, expiry)
	} else {
		_, err = tx.ExecContext(ctx, `UPDATE functions_idempotency SET environment=$2,response_metadata=$3,expires_at=$4,updated_at=clock_timestamp() WHERE id=$1`, id, environment, encoded, expiry)
	}
	if err != nil {
		return decision, unavailable(err)
	}
	if err = tx.Commit(); err != nil {
		return decision, unavailable(err)
	}
	decision.Remaining = limit - len(live)
	return decision, nil
}
