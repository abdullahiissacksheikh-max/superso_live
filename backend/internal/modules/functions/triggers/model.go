package triggers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/cursor"
	"superso.io/core/internal/modules/functions/execution"
	"time"
)

var ErrInvalid = errors.New("invalid functions trigger request")
var ErrNotFound = errors.New("functions trigger resource not found")
var ErrConflict = errors.New("functions trigger state conflict")
var ErrUnavailable = errors.New("functions trigger capability unavailable")

type Principal struct{ ProjectID, DeveloperID uuid.UUID }
type Trigger struct {
	ID                  uuid.UUID       `json:"id"`
	ProjectID           uuid.UUID       `json:"project_id"`
	Environment         string          `json:"environment"`
	CreatedAt           time.Time       `json:"created_at"`
	FunctionID          uuid.UUID       `json:"function_id"`
	Revision            int64           `json:"revision"`
	Name                string          `json:"name"`
	Type                string          `json:"type"`
	Enabled             bool            `json:"enabled"`
	EventType           *string         `json:"event_type,omitempty"`
	ResourceFilter      *string         `json:"resource_filter,omitempty"`
	InputTemplate       json.RawMessage `json:"input_template,omitempty"`
	HTTPSecretVersionID *uuid.UUID      `json:"http_secret_version_id,omitempty"`
}
type Create struct {
	Name                string          `json:"name"`
	Type                string          `json:"type"`
	Enabled             bool            `json:"enabled"`
	EventType           *string         `json:"event_type,omitempty"`
	ResourceFilter      *string         `json:"resource_filter,omitempty"`
	InputTemplate       json.RawMessage `json:"input_template,omitempty"`
	HTTPSecretVersionID *uuid.UUID      `json:"http_secret_version_id,omitempty"`
}
type Update struct {
	ExpectedRevision    int64           `json:"expected_revision"`
	Enabled             *bool           `json:"enabled,omitempty"`
	ResourceFilter      *string         `json:"resource_filter,omitempty"`
	InputTemplate       json.RawMessage `json:"input_template,omitempty"`
	HTTPSecretVersionID *uuid.UUID      `json:"http_secret_version_id,omitempty"`
}
type SchedulePut struct {
	Cron             string `json:"cron"`
	Timezone         string `json:"timezone"`
	Overlap          string `json:"overlap"`
	Misfire          string `json:"misfire"`
	ExpectedRevision int64  `json:"expected_revision"`
}
type Schedule struct {
	ID          uuid.UUID `json:"id"`
	ProjectID   uuid.UUID `json:"project_id"`
	Environment string    `json:"environment"`
	CreatedAt   time.Time `json:"created_at"`
	TriggerID   uuid.UUID `json:"trigger_id"`
	Cron        string    `json:"cron"`
	Timezone    string    `json:"timezone"`
	Overlap     string    `json:"overlap"`
	Misfire     string    `json:"misfire"`
	NextDueAt   time.Time `json:"next_due_at"`
	Revision    int64     `json:"revision"`
}
type Ack struct {
	Accepted bool `json:"accepted"`
}
type Event struct {
	EventID                                        uuid.UUID
	Type                                           string
	ResourceID, PayloadObjectID, OriginExecutionID *uuid.UUID
	SchemaVersion, Depth                           int
	OccurredAt                                     time.Time
}

// Qualification is mandatory for enablement and admission. It must verify the
// actual producer contract, secret version/rotation policy, current deployment,
// signed execution identity and complete limits; no default issuer exists here.
type Qualification interface {
	Check(context.Context, *sql.Tx, Trigger, *Schedule, *Event) error
}
type AdmissionRequest struct {
	Trigger     Trigger
	DeliveryID  uuid.UUID
	Event       Event
	ScheduledAt *time.Time
}

// Admission must use the native execution service's full current admission in
// this same tx. No concrete adapter exists until that service exposes its trusted
// transactional seam; invoking Store.Admit from here would deadlock/reduce atomicity.
type Admission interface {
	Admit(context.Context, *sql.Tx, AdmissionRequest) (execution.Execution, error)
}
type Store struct {
	DB        *sql.DB
	Cursors   *cursor.Signer
	Qualifier Qualification
	Admission Admission
}
