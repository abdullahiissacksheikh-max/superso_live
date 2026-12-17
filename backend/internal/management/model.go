// Package management coordinates approved infrastructure commands. Resource
// adapters belong to Core modules; this package never evaluates application rules.
package management

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

type Fault struct {
	Status  int
	Code    string
	Message string
}

func (e *Fault) Error() string            { return e.Code }
func (e *Fault) HTTPStatus() int          { return e.Status }
func (e *Fault) ErrorCode() string        { return e.Code }
func fault(status int, code string) error { return &Fault{status, code, code} }

var ErrNotFound = fault(404, "RESOURCE_NOT_FOUND")

type Actor struct {
	DashboardIntentID *uuid.UUID `json:"dashboard_intent_id,omitempty"`
	GrantID           uuid.UUID  `json:"grant_id"`
	ProjectID         uuid.UUID  `json:"project_id"`
	ActorID           uuid.UUID  `json:"actor_id"`
	PrincipalID       *uuid.UUID `json:"principal_id,omitempty"`
	Scopes            []string   `json:"scopes"`
	ExpiresAt         time.Time  `json:"expires_at"`
}

func (a Actor) Has(scope string) bool {
	for _, s := range a.Scopes {
		if s == scope {
			return true
		}
	}
	return false
}
func (a Actor) check(project uuid.UUID, scopes ...string) error {
	if a.GrantID == uuid.Nil || a.ActorID == uuid.Nil {
		return fault(401, "MANAGEMENT_UNAUTHENTICATED")
	}
	if !time.Now().Before(a.ExpiresAt) {
		return fault(401, "MANAGEMENT_EXPIRED")
	}
	if a.ProjectID != project {
		return fault(403, "PROJECT_SCOPE_DENIED")
	}
	for _, s := range scopes {
		if !a.Has(s) {
			return fault(403, "INSUFFICIENT_SCOPE")
		}
	}
	return nil
}

type Command struct {
	ID               string          `json:"id"`
	Method           string          `json:"method"`
	Route            string          `json:"route"`
	Spec             json.RawMessage `json:"spec"`
	ExpectedRevision string          `json:"expected_revision,omitempty"`
	Dependencies     []string        `json:"dependencies"`
	RequiredScopes   []string        `json:"required_scopes"`
	Risk             string          `json:"risk"`
}
type PlanInput struct {
	Configuration       json.RawMessage `json:"configuration,omitempty"`
	Commands            []Command       `json:"commands,omitempty"`
	BaseRevision        string          `json:"base_revision"`
	RecoveryOperationID *uuid.UUID      `json:"recovery_operation_id,omitempty"`
}
type Plan struct {
	DashboardIntentID   *uuid.UUID     `json:"dashboard_intent_id,omitempty"`
	ID                  uuid.UUID      `json:"id"`
	ProjectID           uuid.UUID      `json:"project_id"`
	GrantID             uuid.UUID      `json:"grant_id"`
	ActorID             uuid.UUID      `json:"actor_id"`
	Digest              string         `json:"digest"`
	BaseRevision        string         `json:"base_revision"`
	Commands            []Command      `json:"commands"`
	Impact              map[string]any `json:"impact"`
	ExpiresAt           time.Time      `json:"expires_at"`
	Status              string         `json:"status"`
	RecoveryOperationID *uuid.UUID     `json:"recovery_operation_id,omitempty"`
}
type Approval struct {
	ID             uuid.UUID `json:"id"`
	PlanID         uuid.UUID `json:"plan_id"`
	Digest         string    `json:"digest"`
	ActorID        uuid.UUID `json:"actor"`
	ApprovedScopes []string  `json:"approved_scopes"`
	ExpiresAt      time.Time `json:"expires_at"`
	ReceiptID      uuid.UUID `json:"receipt_id"`
}
type Step struct {
	ID         string `json:"id"`
	State      string `json:"state"`
	ResourceID string `json:"resource_id,omitempty"`
	Revision   string `json:"revision,omitempty"`
	SafeError  string `json:"safe_error,omitempty"`
}
type Operation struct {
	ID                uuid.UUID  `json:"id"`
	PlanID            uuid.UUID  `json:"plan_id"`
	ProjectID         uuid.UUID  `json:"project_id"`
	State             string     `json:"state"`
	Phase             string     `json:"phase,omitempty"`
	Steps             []Step     `json:"steps"`
	ResidualResources []string   `json:"residual_resources"`
	StartedAt         *time.Time `json:"started_at,omitempty"`
	CompletedAt       *time.Time `json:"completed_at,omitempty"`
	ProjectRevision   string     `json:"project_revision"`
}
type Snapshot struct {
	Schema          string          `json:"schema"`
	ProjectID       uuid.UUID       `json:"project_id"`
	ProjectRevision string          `json:"project_revision"`
	Digest          string          `json:"digest"`
	Configuration   json.RawMessage `json:"configuration"`
	Capabilities    map[string]any  `json:"capabilities"`
}
type Validation struct {
	Valid           bool         `json:"valid"`
	Normalized      any          `json:"normalized,omitempty"`
	Digest          string       `json:"digest,omitempty"`
	ProjectRevision string       `json:"project_revision"`
	Errors          []Diagnostic `json:"errors"`
	Warnings        []Diagnostic `json:"warnings"`
	Dependencies    []string     `json:"dependencies"`
}
type Diagnostic struct {
	Path string `json:"path"`
	Code string `json:"code"`
}

// Adapter is implemented by existing Core modules. All metadata writes must use
// tx so rule heads, policies, audit and project revision commit together. It must
// not call a remote provider or execute slow DDL within this transaction.
type Adapter interface {
	Snapshot(context.Context, *sql.Tx, uuid.UUID) (json.RawMessage, map[string]any, error)
	Plan(context.Context, *sql.Tx, uuid.UUID, json.RawMessage) ([]Command, error)
	Validate(context.Context, *sql.Tx, uuid.UUID, []Command) (map[string]any, error)
	Apply(context.Context, *sql.Tx, uuid.UUID, Command) (Step, error)
}

// PreparedAdapter separates durable resource intent from slow physical work.
// Stage and Activate share the coordinator transaction; Prepare/Retire/Abort
// must never execute DDL through that transaction. Finalize verifies retirement
// and refreshes resource revisions before a terminal operation is recorded.
type PreparedAdapter interface {
	Adapter
	RequiresPreparation([]Command) bool
	Stage(context.Context, *sql.Tx, uuid.UUID, uuid.UUID, []Command) ([]Step, error)
	Prepare(context.Context, uuid.UUID, uuid.UUID) error
	Activate(context.Context, *sql.Tx, uuid.UUID, uuid.UUID, []Command, []Step) ([]Step, error)
	Retire(context.Context, uuid.UUID, uuid.UUID) error
	Abort(context.Context, uuid.UUID, uuid.UUID) error
	Finalize(context.Context, *sql.Tx, uuid.UUID, uuid.UUID, []Command, []Step) ([]Step, error)
}
type Authorize func(context.Context, Actor) error

func canonical(raw []byte) ([]byte, error) {
	var value any
	if err := decodeStrict(raw, &value); err != nil {
		return nil, err
	}
	return json.Marshal(value)
}
func digest(v any) (string, error) {
	b, e := json.Marshal(v)
	if e != nil {
		return "", e
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:]), nil
}
func safeError(err error) string {
	if fault, ok := classifiedFault(err); ok {
		return fault.Code
	}
	return "MANAGEMENT_UNAVAILABLE"
}
func classifiedFault(err error) (*Fault, bool) {
	var e *Fault
	if errors.As(err, &e) {
		return e, true
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch pg.Code {
		case "40001", "40P01":
			return &Fault{Status: 409, Code: "VERSION_CONFLICT", Message: "configuration changed concurrently; inspect current state"}, true
		case "55P03":
			return &Fault{Status: 409, Code: "PROJECT_BUSY", Message: "project configuration is busy"}, true
		}
	}
	return nil, false
}
func revision(v int64) string { return fmt.Sprint(v) }
