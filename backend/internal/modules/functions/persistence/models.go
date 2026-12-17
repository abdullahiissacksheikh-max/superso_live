package persistence

import (
	"github.com/google/uuid"
	"time"
)

// Deployment is the canonical public deployment projection, not an internal job.
type Deployment struct {
	ID              uuid.UUID `json:"id"`
	ProjectID       uuid.UUID `json:"project_id"`
	Environment     string    `json:"environment"`
	CreatedAt       time.Time `json:"created_at"`
	FunctionID      uuid.UUID `json:"function_id"`
	VersionID       uuid.UUID `json:"version_id"`
	ConfigurationID uuid.UUID `json:"configuration_id"`
	State           string    `json:"state"`
	CancelRequested bool      `json:"cancel_requested"`
}

type Function struct {
	ID                 uuid.UUID  `json:"id"`
	ProjectID          uuid.UUID  `json:"project_id"`
	Environment        string     `json:"environment"`
	Name               string     `json:"name"`
	Description        string     `json:"description"`
	RuntimeID          string     `json:"runtime_id"`
	Enabled            bool       `json:"enabled"`
	State              string     `json:"state"`
	Generation         int64      `json:"generation"`
	ActiveDeploymentID *uuid.UUID `json:"active_deployment_id"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}
