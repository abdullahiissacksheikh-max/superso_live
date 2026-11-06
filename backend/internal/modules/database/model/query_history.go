package model

import (
	"time"

	"github.com/google/uuid"
)

// QueryHistoryEntry is an automatically-recorded log entry for a query
// executed from the admin dashboard's Query Engine screen — see
// handler/query_handler.go's ExecuteQuery, the only write path into this
// table. Admin-dashboard-only, deliberately: the SDK/REST (API-key)
// surface's sdk_query_handler.go does NOT record here, since external-app
// query traffic can be far higher-frequency than a developer manually
// running queries in the dashboard, and recording it would both bloat this
// table and expose external-app query patterns the developer never
// explicitly ran themselves. This is distinct from db_audit_logs (§16),
// which DOES record every query from every surface for compliance/security
// purposes — Query History is a developer-convenience "what did I just
// run, and can I run it again" feature, not an audit trail.
type QueryHistoryEntry struct {
	ID          uuid.UUID      `json:"id"`
	ProjectID   uuid.UUID      `json:"project_id"`
	Collection  string         `json:"collection"`
	Body        SavedQueryBody `json:"query"`
	ResultCount int            `json:"result_count"`
	ExecutionMs int64          `json:"execution_ms"`
	ExecutedBy  *string        `json:"executed_by,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}
