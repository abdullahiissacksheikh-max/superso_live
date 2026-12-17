// Package application implements the four ordinary SDK Functions HTTP routes.
// Native authentication and encrypted custody are injected, never replaced here.
package application

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/execution"
	"time"
)

var ErrUnauthenticated = errors.New("application authentication required")
var ErrActorContext = errors.New("verified application subject required")
var ErrUnavailable = errors.New("qualified application capability unavailable")
var ErrPending = errors.New("function result not ready")
var ErrExpired = errors.New("function result expired")
var ErrInvalid = errors.New("invalid application request")

// ActorResolver must use native verified JWT/API-key state, exact+legacy scopes,
// current project/environment, browser-origin policy and native real subject (or
// qualified trusted-server allowlist). Operation is one of A01,A02,A03,A04.
// Owner sessions are not an application actor; no credentials come from JSON.
type ActorResolver interface {
	Resolve(*fiber.Ctx, string) (execution.Principal, error)
}
type Service interface {
	Admit(context.Context, execution.Principal, execution.Admission) (execution.Accepted, error)
	Status(context.Context, execution.Principal, uuid.UUID) (execution.Execution, error)
	InvocationStatus(context.Context, execution.Principal, uuid.UUID) (execution.Execution, error)
	Cancel(context.Context, execution.Principal, uuid.UUID, uuid.UUID, string) (execution.Execution, error)
}

// InputCustody is retained for Go assembly compatibility only; A01 never calls it.
// Native A01 requires TransactionalAdmission and Store.InputPublisher.
// InputCustody historically verifies current tenant/function ancestry and invocation policy
// before private encrypted writes, stores finite <=256KiB JSON and returns its
// verified immutable object. It must bind canonical content to actor/function/key,
// deduplicate retries and reconcile orphan uploads when admission is rejected.
// No host file, inline database payload or unauthenticated plaintext store qualifies.
type TransactionalAdmission interface {
	AdmitWithInput(context.Context, execution.Principal, execution.InputAdmission) (execution.Accepted, error)
}

type InputCustody interface {
	PutInput(context.Context, execution.Principal, uuid.UUID, uuid.UUID, json.RawMessage) (uuid.UUID, error)
}
type ResultError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
type Result struct {
	ExecutionID uuid.UUID       `json:"execution_id"`
	ExpiresAt   time.Time       `json:"expires_at"`
	State       string          `json:"state"`
	Output      json.RawMessage `json:"output,omitempty"`
	Error       *ResultError    `json:"error,omitempty"`
}

// ResultReader authenticates encrypted object/terminal failure custody, retained
// payload expiry and public error redaction. It must revalidate the supplied
// principal and physical result binding, not trust an old execution snapshot.
// Operation A01 requires invocation authority; A03 requires read-execution.
type ResultReader interface {
	Read(context.Context, execution.Principal, execution.Execution, string) (Result, error)
}

// Waiter waits for durable state change only, respects its <=20second context,
// and never executes a handler. Its private status rechecks use InvocationStatus,
// never A02/A03 read authority. Handler independently rereads actor-visible SQL
// state and qualified result before returning completed. ErrPending is a hint.
type Waiter interface {
	Wait(context.Context, execution.Principal, uuid.UUID) error
}
type Handler struct {
	Service Service
	Actors  ActorResolver
	Inputs  InputCustody
	Results ResultReader
	Waiter  Waiter
}
type Outcome struct {
	Kind      string              `json:"kind"`
	Execution execution.Execution `json:"execution"`
	Result    *Result             `json:"result,omitempty"`
}
