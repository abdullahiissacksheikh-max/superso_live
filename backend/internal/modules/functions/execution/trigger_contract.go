package execution

import (
	"context"
	"database/sql"
	"github.com/google/uuid"
	"time"
)

// TriggerRequest is private scheduler metadata, never an owner/API-key identity.
// Snapshot and Event contain exact pinned native JSON, not executable templates.
type TriggerRequest struct {
	ProjectID, FunctionID, TriggerID, DeliveryID, EventID uuid.UUID
	Environment, Snapshot, Event                          string
	Revision                                              int64
	ScheduledAt                                           time.Time
}

// TriggerIdentity is a value snapshot of current native delivery authority.
// The qualified producer must remain usable through DeadlineAt; no end-user is inferred.
type TriggerIdentity struct {
	Request                       TriggerRequest
	DeploymentID, ConfigurationID uuid.UUID
	PolicyEpoch                   int64
	SnapshotSHA256, PayloadSHA256 string
	DeadlineAt                    time.Time
}

// TriggerAuthority must qualify the actual scheduler/producer, current project,
// signed artifact/readiness/runtime/host, grants and secret policy. Core checks
// use this transaction. No installed default or owner-authority fallback exists.
type TriggerAuthority interface {
	QualifyTrigger(context.Context, *sql.Tx, TriggerIdentity, DeploymentAuthority) error
}

type TriggerInputPlan struct {
	ObjectID                   uuid.UUID
	SHA256, Fingerprint, KeyID string
	PlaintextBytes             int
	NewBytes                   int64
}

// TriggerInputs is native encrypted custody, never guest rendering. Implementors
// must recheck current delivery/key policy before and after IO, returning no plaintext.
type TriggerInputs interface {
	Database() *sql.DB
	PlanTrigger(context.Context, *sql.Tx, TriggerIdentity) (TriggerInputPlan, error)
	PublishTrigger(context.Context, *sql.Tx, TriggerIdentity, TriggerInputPlan) (uuid.UUID, error)
}

type TriggerStore struct {
	DB        *sql.DB
	Authority TriggerAuthority
	Inputs    TriggerInputs
}
