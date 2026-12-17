// Package management implements owner-scoped immutable configurations and
// write-only tenant secret management. It has no public route registration.
package management

import (
	"github.com/google/uuid"
	"time"
)

type Principal struct{ ProjectID, DeveloperID uuid.UUID }
type Secret struct {
	ID              uuid.UUID  `json:"id"`
	ProjectID       uuid.UUID  `json:"project_id"`
	Environment     string     `json:"environment"`
	CreatedAt       time.Time  `json:"created_at"`
	Name            string     `json:"name"`
	ActiveVersionID *uuid.UUID `json:"active_version_id,omitempty"`
	Revoked         bool       `json:"revoked"`
}
type SecretVersion struct {
	ID          uuid.UUID  `json:"id"`
	ProjectID   uuid.UUID  `json:"project_id"`
	Environment string     `json:"environment"`
	CreatedAt   time.Time  `json:"created_at"`
	SecretID    uuid.UUID  `json:"secret_id"`
	Number      int64      `json:"number"`
	Revoked     bool       `json:"revoked"`
	PurgedAt    *time.Time `json:"purged_at"`
}
type Operation struct {
	ID          uuid.UUID `json:"id"`
	ProjectID   uuid.UUID `json:"project_id"`
	Environment string    `json:"environment"`
	CreatedAt   time.Time `json:"created_at"`
	Kind        string    `json:"kind"`
	ResourceID  uuid.UUID `json:"resource_id"`
	State       string    `json:"state"`
}
type Ack struct {
	Accepted bool `json:"accepted"`
}
type SecretBinding struct {
	Name      string    `json:"name"`
	SecretID  uuid.UUID `json:"secret_id"`
	VersionID uuid.UUID `json:"version_id"`
}
type ResourceLimits struct {
	MemoryMiB       int `json:"memory_mib"`
	CPUMillis       int `json:"cpu_millis"`
	DeadlineSeconds int `json:"deadline_seconds"`
	TmpMiB          int `json:"tmp_mib"`
}
type GrantLimits struct {
	MaxBytes int `json:"max_bytes"`
}
type Grant struct {
	Service   string      `json:"service"`
	Actions   []string    `json:"actions"`
	Resources []string    `json:"resources"`
	Mode      string      `json:"mode"`
	MaxCalls  int         `json:"max_calls"`
	Limits    GrantLimits `json:"limits"`
}
type InvocationPolicy struct {
	Mode          string      `json:"mode"`
	AllowedKeyIDs []uuid.UUID `json:"allowed_key_ids"`
	MaxPerMinute  int         `json:"max_per_minute"`
}
type RetryPolicy struct {
	Mode        string `json:"mode"`
	MaxAttempts int    `json:"max_attempts"`
	SideEffects string `json:"side_effects"`
}
type ConfigurationCreate struct {
	EnvironmentVariables map[string]string `json:"environment_variables"`
	Secrets              []SecretBinding   `json:"secrets"`
	Grants               []Grant           `json:"grants"`
	Limits               ResourceLimits    `json:"limits"`
	InvocationPolicy     InvocationPolicy  `json:"invocation_policy"`
	RetryPolicy          RetryPolicy       `json:"retry_policy"`
}
type Configuration struct {
	ID          uuid.UUID `json:"id"`
	ProjectID   uuid.UUID `json:"project_id"`
	Environment string    `json:"environment"`
	CreatedAt   time.Time `json:"created_at"`
	FunctionID  uuid.UUID `json:"function_id"`
	Revision    int64     `json:"revision"`
	ConfigurationCreate
}
type PageInfo struct {
	NextCursor *string `json:"next_cursor"`
	HasMore    bool    `json:"has_more"`
}
type Page[T any] struct {
	Items []T      `json:"items"`
	Page  PageInfo `json:"page"`
}
type ListOptions struct {
	Limit                                     int
	Cursor, Status, Search, Sort, Environment string
}
