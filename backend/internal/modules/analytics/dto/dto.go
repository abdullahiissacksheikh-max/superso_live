// Package dto defines the Analytics API response shapes.
package dto

// RangeInfo echoes the validated window.
type RangeInfo struct {
	From             string `json:"from"` // RFC 3339, inclusive
	To               string `json:"to"`   // RFC 3339, exclusive
	Timezone         string `json:"timezone"`
	TimezoneFallback bool   `json:"timezone_fallback"` // project timezone invalid → UTC
	Bucket           string `json:"bucket"`            // hour | day
}

// ProjectInfo is the project context of the response.
type ProjectInfo struct {
	Environment string `json:"environment"`
	Timezone    string `json:"timezone"`
}

// KPIs are the overview totals. Every field is null when it cannot be
// measured for the selection — no readable source (total_events), or no
// readable outcome-tracked source (successes, failures, outcome_tracked_events,
// failure_rate), or the end-user query failed — never a fabricated zero.
type KPIs struct {
	TotalEvents          *int64   `json:"total_events"`
	OutcomeTrackedEvents *int64   `json:"outcome_tracked_events"`
	Successes            *int64   `json:"successes"`
	Failures             *int64   `json:"failures"`
	FailureRate          *float64 `json:"failure_rate"` // failures / (successes + failures); null when that is 0
	ActiveEndUsers       *int64   `json:"active_end_users"`
	NewEndUsers          *int64   `json:"new_end_users"`
	EndUsersStatus       string   `json:"end_users_status"` // ok | error | not_requested
}

// ServiceStat is one service's totals and source description.
type ServiceStat struct {
	Service           string `json:"service"`
	Label             string `json:"label"`
	Status            string `json:"status"` // ok | error | unavailable
	Source            string `json:"source,omitempty"`
	Events            *int64 `json:"events"`
	Successes         *int64 `json:"successes"`
	Failures          *int64 `json:"failures"`
	OutcomeTracked    bool   `json:"outcome_tracked"`
	Description       string `json:"description,omitempty"`
	OutcomeNote       string `json:"outcome_note,omitempty"`
	UnavailableReason string `json:"unavailable_reason,omitempty"`
	Error             string `json:"error,omitempty"`
}

// SeriesPoint is one time bucket across the included services.
type SeriesPoint struct {
	BucketStart string           `json:"bucket_start"`
	Events      int64            `json:"events"`
	Successes   int64            `json:"successes"`
	Failures    int64            `json:"failures"`
	ByService   map[string]int64 `json:"by_service"`
}

// OverviewResponse is GET /analytics/overview.
type OverviewResponse struct {
	Range       RangeInfo     `json:"range"`
	Project     ProjectInfo   `json:"project"`
	Partial     bool          `json:"partial"`
	KPIs        KPIs          `json:"kpis"`
	Services    []ServiceStat `json:"services"`
	Series      []SeriesPoint `json:"series"`
	GeneratedAt string        `json:"generated_at"`
}

// ActivityItem is one safe activity record. It never carries actor
// identifiers, IP addresses, user agents, payloads, messages or error text.
type ActivityItem struct {
	ID         string `json:"id"`
	OccurredAt string `json:"occurred_at"`
	Service    string `json:"service"`
	Action     string `json:"action"`
	Detail     string `json:"detail"`
	Outcome    string `json:"outcome"` // success | failure | other | not_tracked
}

// SourceStatus reports per-service status for an activity page.
type SourceStatus struct {
	Service string `json:"service"`
	Status  string `json:"status"` // ok | error | unavailable | excluded
	Reason  string `json:"reason,omitempty"`
}

// ActivityResponse is GET /analytics/activity.
type ActivityResponse struct {
	Range   RangeInfo      `json:"range"`
	Items   []ActivityItem `json:"items"`
	Limit   int            `json:"limit"`
	Offset  int            `json:"offset"`
	HasMore bool           `json:"has_more"`
	Partial bool           `json:"partial"`
	Sources []SourceStatus `json:"sources"`
}
