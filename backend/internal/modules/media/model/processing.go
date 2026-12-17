package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// RecordingConsentState is the lifecycle state of a participant's recording consent.
type RecordingConsentState string

const (
	ConsentPending   RecordingConsentState = "pending"
	ConsentGranted   RecordingConsentState = "granted"
	ConsentDenied    RecordingConsentState = "denied"
	ConsentWithdrawn RecordingConsentState = "withdrawn"
)

// LiveRecordingConsent tracks whether a session participant has consented to
// recording and what scope (audio, video, screen) is covered.
type LiveRecordingConsent struct {
	ID            uuid.UUID             `db:"id"             json:"id"`
	SessionID     uuid.UUID             `db:"session_id"     json:"session_id"`
	ProjectID     uuid.UUID             `db:"project_id"     json:"project_id"`
	ParticipantID *uuid.UUID            `db:"participant_id" json:"participant_id,omitempty"`
	UserID        *uuid.UUID            `db:"user_id"        json:"user_id,omitempty"`
	ConsentState  RecordingConsentState `db:"consent_state"  json:"consent_state"`
	Scope         json.RawMessage       `db:"scope"          json:"scope"`
	CreatedAt     time.Time             `db:"created_at"     json:"created_at"`
	UpdatedAt     time.Time             `db:"updated_at"     json:"updated_at"`
}

// JobType is the category of processing work.
type JobType string

const (
	JobTypeRecordComposite   JobType = "record_composite"
	JobTypeRecordIndividual  JobType = "record_individual"
	JobTypeTranscode         JobType = "transcode"
	JobTypeThumbnail         JobType = "thumbnail"
	JobTypeCaption           JobType = "caption"
	JobTypePackageHLS        JobType = "package_hls"
)

// JobState is the lifecycle state of a processing job.
type JobState string

const (
	JobStatePending   JobState = "pending"
	JobStateClaimed   JobState = "claimed"
	JobStateRunning   JobState = "running"
	JobStateDone      JobState = "done"
	JobStateFailed    JobState = "failed"
	JobStateCancelled JobState = "cancelled"
)

func (s JobState) IsTerminal() bool {
	return s == JobStateDone || s == JobStateFailed || s == JobStateCancelled
}

// LiveProcessingJob is a unit of async media work (recording, encoding, packaging).
type LiveProcessingJob struct {
	ID            uuid.UUID       `db:"id"             json:"id"`
	SessionID     uuid.UUID       `db:"session_id"     json:"session_id"`
	ProjectID     uuid.UUID       `db:"project_id"     json:"project_id"`
	JobType       JobType         `db:"job_type"       json:"job_type"`
	State         JobState        `db:"state"          json:"state"`
	SourceRef     json.RawMessage `db:"source_ref"     json:"source_ref"`
	OutputProfile json.RawMessage `db:"output_profile" json:"output_profile"`
	WorkerID      *string         `db:"worker_id"      json:"worker_id,omitempty"`
	ClaimedAt     *time.Time      `db:"claimed_at"     json:"claimed_at,omitempty"`
	ProgressPct   *int16          `db:"progress_pct"   json:"progress_pct,omitempty"`
	ResultRef     json.RawMessage `db:"result_ref"     json:"result_ref,omitempty"`
	ErrorMessage  *string         `db:"error_message"  json:"error_message,omitempty"`
	RetryCount    int16           `db:"retry_count"    json:"retry_count"`
	MaxRetries    int16           `db:"max_retries"    json:"max_retries"`
	CreatedAt     time.Time       `db:"created_at"     json:"created_at"`
	UpdatedAt     time.Time       `db:"updated_at"     json:"updated_at"`
	StartedAt     *time.Time      `db:"started_at"     json:"started_at,omitempty"`
	FinishedAt    *time.Time      `db:"finished_at"    json:"finished_at,omitempty"`
	DeletedAt     *time.Time      `db:"deleted_at"     json:"deleted_at,omitempty"`
}
