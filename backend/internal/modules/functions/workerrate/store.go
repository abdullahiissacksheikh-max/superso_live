// Package workerrate supplies durable private-worker request admission only.
// The caller must first verify real mTLS; no credential or auth issuer is here.
package workerrate

import (
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"time"

	"github.com/google/uuid"
)

var ErrUnauthorized = errors.New("worker rate identity denied")
var ErrUnavailable = errors.New("worker rate accounting unavailable")
var ErrRate = errors.New("worker request rate exceeded")

type RateError struct{ RetryAfterSeconds int }

func (e *RateError) Error() string        { return ErrRate.Error() }
func (e *RateError) Is(target error) bool { return target == ErrRate }

type Identity struct {
	WorkerID                     uuid.UUID
	Pool, CertificateFingerprint string
}
type Store struct{ DB *sql.DB }

// Consume commits short request accounting before the downstream operation.
// A claim rejected by its one-second interval still consumes the request budget;
// a request rejected by the rolling 600 ceiling does not extend the window.
// Every claim request is limited, including empty polls and exact claim replays.
func (s Store) Consume(ctx context.Context, id Identity, claim bool) error {
	if s.DB == nil {
		return ErrUnavailable
	}
	cert, e := hex.DecodeString(id.CertificateFingerprint)
	if id.WorkerID == uuid.Nil || e != nil || len(cert) != 32 || hex.EncodeToString(cert) != id.CertificateFingerprint || (id.Pool != "build" && id.Pool != "execution" && id.Pool != "readiness") {
		return ErrUnauthorized
	}
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return ErrUnavailable
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, `SET LOCAL lock_timeout='11s'`); e != nil {
		return ErrUnavailable
	}
	var stored []byte
	var last sql.NullTime
	var authorized bool
	e = tx.QueryRowContext(ctx, `SELECT to_json(request_rate_timestamps)::text,last_claim_admitted_at,state='active' AND revoked_at IS NULL AND pool=$2 AND certificate_fingerprint=$3 FROM functions_workers WHERE id=$1 FOR UPDATE`, id.WorkerID, id.Pool, id.CertificateFingerprint).Scan(&stored, &last, &authorized)
	if errors.Is(e, sql.ErrNoRows) {
		return ErrUnauthorized
	}
	if e != nil {
		return ErrUnavailable
	}
	if !authorized {
		return ErrUnauthorized
	}
	// Read the DB clock after acquiring the lock, never transaction-start now().
	var now time.Time
	if e = tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&now); e != nil {
		return ErrUnavailable
	}
	var history []time.Time
	if json.Unmarshal(stored, &history) != nil || history == nil || len(history) > 600 {
		return ErrUnavailable
	}
	active := make([]time.Time, 0, 600)
	for i, t := range history {
		if t.IsZero() || t.After(now) || t.Nanosecond()%1000 != 0 || (i > 0 && t.Before(history[i-1])) {
			return ErrUnavailable
		}
		if t.After(now.Add(-time.Minute)) {
			active = append(active, t)
		}
	}
	if last.Valid && (last.Time.IsZero() || last.Time.After(now) || last.Time.Nanosecond()%1000 != 0) {
		return ErrUnavailable
	}
	if len(active) >= 600 {
		return retry(active[0].Add(time.Minute).Sub(now))
	}
	var denied error
	if claim && last.Valid && last.Time.Add(time.Second).After(now) {
		denied = retry(last.Time.Add(time.Second).Sub(now))
	}
	active = append(active, now)
	encoded, e := json.Marshal(active)
	if e != nil {
		return ErrUnavailable
	}
	var next any
	if last.Valid {
		next = last.Time
	}
	if claim && denied == nil {
		next = now
	}
	if _, e = tx.ExecContext(ctx, `UPDATE functions_workers SET request_rate_timestamps=ARRAY(SELECT value::timestamptz FROM jsonb_array_elements_text($2::jsonb)),last_claim_admitted_at=$3,updated_at=clock_timestamp() WHERE id=$1`, id.WorkerID, encoded, next); e != nil {
		return ErrUnavailable
	}
	if e = tx.Commit(); e != nil {
		return ErrUnavailable
	}
	return denied
}
func retry(d time.Duration) error {
	n := int(math.Ceil(d.Seconds()))
	if n < 1 {
		n = 1
	}
	return &RateError{RetryAfterSeconds: n}
}
