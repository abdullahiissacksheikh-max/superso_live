// Package workerlogs appends redaction-approved chunks under native physical
// lease authority. Custody and redaction are mandatory injected trust boundaries.
package workerlogs

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/workerengine"
)

var ErrInvalid = workerengine.ErrInvalid
var ErrConflict = workerengine.ErrConflict
var ErrUnavailable = workerengine.ErrUnavailable
var ErrQuota = workerengine.ErrQuota

// Scope contains only the original admitted authority supplied by the native
// engine after current worker/lease/epoch checks, never caller-supplied ancestry.
type Scope struct {
	Job   workerengine.Job
	Lease workerengine.Lease
}

// Publisher must verify current gateway custody, exact scope, encrypted bytes,
// digest and receipt before returning. It uses this transaction and may not
// commit or acquire the caller's locks through another connection. A new object
// must be inserted through Ledger.InsertUncharged; an exact charged dedup may be
// returned. No default plaintext or simulated implementation is supplied.
type Publisher interface {
	Database() *sql.DB
	PublishLog(context.Context, *sql.Tx, Scope, []byte) (accounting.Object, error)
	VerifyLog(context.Context, *sql.Tx, Scope, accounting.Object) error
}

// Redactor verifies that this exact chunk is already safe to persist under the
// original execution's current secret/redaction policy. It must reject unsafe or
// indeterminate content. It must not emit raw data into errors or logs. Nil denies.
type Redactor interface {
	Validate(context.Context, *sql.Tx, Scope, []byte) error
}

type Append struct {
	LeaseToken string    `json:"lease_token"`
	Generation int64     `json:"generation"`
	Sequence   int64     `json:"sequence"`
	SHA256     string    `json:"sha256"`
	Content    string    `json:"content"`
	LeaseID    uuid.UUID `json:"lease_id"`
}
type Ack struct {
	Accepted bool `json:"accepted"`
}
type Service interface {
	Append(context.Context, workerengine.Peer, uuid.UUID, Append) (Ack, error)
}
type Store struct {
	DB        *sql.DB
	Engine    *workerengine.Store
	Publisher Publisher
	Redactor  Redactor
}

// RateError is a lower-bound hint; the next request still checks live authority.
type RateError struct{ After time.Duration }

func (e *RateError) Error() string        { return "physical log byte rate limited" }
func (e *RateError) Is(target error) bool { return errors.Is(target, ErrQuota) }

// LogBuildID is the build that owns the log stream. An execution also carries
// a build ID for artifact verification, but its logs belong to the attempt.
func LogBuildID(j workerengine.Job) *uuid.UUID {
	if j.Kind == "build" {
		return j.BuildID
	}
	return nil
}
