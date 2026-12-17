package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// AIPurpose is the category of AI analysis requested.
type AIPurpose string

const (
	AIPurposeTranscription AIPurpose = "transcription"
	AIPurposeModeration    AIPurpose = "moderation"
	AIPurposeSentiment     AIPurpose = "sentiment"
	AIPurposeSummary       AIPurpose = "summary"
)

// AIJobState is the lifecycle state of an AI pipeline job.
type AIJobState string

const (
	AIJobStatePending   AIJobState = "pending"
	AIJobStateRunning   AIJobState = "running"
	AIJobStateCompleted AIJobState = "completed"
	AIJobStateFailed    AIJobState = "failed"
	AIJobStateCancelled AIJobState = "cancelled"
)

// LiveAIJob is an AI pipeline processing request for a session.
type LiveAIJob struct {
	ID           uuid.UUID       `db:"id"            json:"id"`
	SessionID    uuid.UUID       `db:"session_id"    json:"session_id"`
	ProjectID    uuid.UUID       `db:"project_id"    json:"project_id"`
	Purpose      AIPurpose       `db:"purpose"       json:"purpose"`
	Provider     string          `db:"provider"      json:"provider"`
	State        AIJobState      `db:"state"         json:"state"`
	ResultRef    json.RawMessage `db:"result_ref"    json:"result_ref,omitempty"`
	ErrorMessage *string         `db:"error_message" json:"error_message,omitempty"`
	StartedAt    *time.Time      `db:"started_at"    json:"started_at,omitempty"`
	FinishedAt   *time.Time      `db:"finished_at"   json:"finished_at,omitempty"`
	Metadata     json.RawMessage `db:"metadata"      json:"metadata"`
	CreatedAt    time.Time       `db:"created_at"    json:"created_at"`
	UpdatedAt    time.Time       `db:"updated_at"    json:"updated_at"`
}
