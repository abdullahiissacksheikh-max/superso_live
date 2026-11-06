package dto

// UsageResponse holds aggregated authentication usage metrics for a project.
type UsageResponse struct {
	TotalUsers       int            `json:"total_users"`
	ActiveUsers      int            `json:"active_users"`   // not disabled, not deleted
	VerifiedUsers    int            `json:"verified_users"`
	DisabledUsers    int            `json:"disabled_users"`
	ProviderBreakdown map[string]int `json:"provider_breakdown"` // provider → count
	RecentSignups    int            `json:"recent_signups"`     // last 30 days
	TotalSessions    int            `json:"total_sessions"`     // non-expired sessions
}
