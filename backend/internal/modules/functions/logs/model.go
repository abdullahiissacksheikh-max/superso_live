// Package logs reads native immutable log indices and verified private content.
// It provides no writer, worker endpoint, credentials or default custody adapter.
package logs

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/cursor"
)

var ErrInvalid = errors.New("invalid functions log request")
var ErrNotFound = errors.New("functions log resource not found")
var ErrUnavailable = errors.New("verified functions logs unavailable")

type Principal struct{ ProjectID, DeveloperID uuid.UUID }
type Options struct {
	Limit         int
	Cursor        string
	AfterSequence *int64
}
type Item struct {
	Sequence  int64     `json:"sequence"`
	Timestamp time.Time `json:"timestamp"`
	Source    string    `json:"source"`
	Severity  string    `json:"severity"`
	Message   string    `json:"message"`
}
type Page struct {
	Items      []Item  `json:"items"`
	NextCursor *string `json:"next_cursor"`
	Complete   bool    `json:"complete"`
	Truncated  bool    `json:"truncated"`
}

// Scope is verified native ownership and physical provenance, never guest data.
type Scope struct {
	Principal                                        Principal
	Environment, Kind                                string
	FunctionID, ResourceID, JobID, LeaseID, WorkerID uuid.UUID
	Generation                                       int64
}

// Reader must verify current custody/revocation and full authenticated content.
// It MUST use the supplied tx authority for SQL-dependent checks and MUST NOT
// reacquire its caller's project/quota/object locks on another DB connection.
// No engineering/host credential or default plaintext filesystem reader exists.
type Reader interface {
	Read(context.Context, *sql.Tx, Scope, accounting.Object) ([]byte, error)
}
type Store struct {
	DB      *sql.DB
	Cursors *cursor.Signer
	Reader  Reader
}

const maxHistory = 10000 // bounded metadata safety; overflow is unavailable, not empty
const maxChunk = 64 << 10
const maxStream = 1 << 20
const maxSafeSequence = int64(1<<53 - 1)

type position struct {
	Valid      bool
	JobTime    time.Time
	JobID      uuid.UUID
	Generation int64
	LeaseID    uuid.UUID
	Sequence   int64
	ChunkID    uuid.UUID
}
type bookmark struct {
	Purpose                            string
	Owner, Project, Function, Resource uuid.UUID
	Environment, Kind                  string
	AfterSequence                      *int64
	AnchorJob, AnchorLease             uuid.UUID
	Snapshot                           time.Time
	Position                           position
	Poll                               bool
}
type job struct {
	id                            uuid.UUID
	created                       time.Time
	state                         string
	generation                    int64
	attempts                      int
	worker, currentLease, attempt uuid.NullUUID
	expiry                        sql.NullTime
}
type lease struct {
	id, job, worker  uuid.UUID
	generation       int64
	state            string
	leased           time.Time
	finished, closed sql.NullTime
	incomplete       sql.NullBool
	attempt          uuid.NullUUID
}
type chunk struct {
	id, object, lease uuid.UUID
	created           time.Time
	sequence          int64
	sha               string
	truncated         bool
	pos               position
}
type history struct {
	jobs               map[uuid.UUID]job
	leases             map[uuid.UUID]lease
	closed, incomplete bool
}
