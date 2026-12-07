package dto

import (
	"github.com/google/uuid"
	"time"
)

// UsageResponse holds aggregated authentication usage metrics for a project.
type UsageResponse struct {
	TotalUsers        int            `json:"total_users"`
	ActiveUsers       int            `json:"active_users"` // not disabled, not deleted
	VerifiedUsers     int            `json:"verified_users"`
	DisabledUsers     int            `json:"disabled_users"`
	ProviderBreakdown map[string]int `json:"provider_breakdown"` // provider → count
	RecentSignups     int            `json:"recent_signups"`     // last 30 days
	TotalSessions     int            `json:"total_sessions"`     // non-expired sessions
}

// CreditUsageResponse is a project-scoped view of the local prepaid ledger.
// It deliberately omits account-wide balance when an account serves multiple
// projects, and never claims that Hormuud live delivery is configured.
type CreditUsageResponse struct {
	Configured bool                 `json:"configured"`
	Provider   string               `json:"provider"`
	SendReady  bool                 `json:"send_ready"`
	Accounts   []ProjectCreditUsage `json:"accounts"`
}

type ProjectCreditUsage struct {
	AccountID               uuid.UUID  `json:"account_id"`
	Currency                string     `json:"currency"`
	Enabled                 bool       `json:"enabled"`
	SharedAccount           bool       `json:"shared_account"`
	ProjectConfirmedCredits int64      `json:"project_confirmed_credits"`
	ProjectReservedCredits  int64      `json:"project_reserved_credits"`
	ProjectUncertainCredits int64      `json:"project_uncertain_credits"`
	ProjectReleasedCredits  int64      `json:"project_released_credits"`
	ProjectDailyCap         *int64     `json:"project_daily_cap,omitempty"`
	ProjectDailyUsedCredits int64      `json:"project_daily_used_credits"`
	NextExpiry              *time.Time `json:"next_expiry,omitempty"`
}

// UsageMetricsResponse is a privacy-safe aggregate of delivery and OTP results.
type UsageMetricsResponse struct {
	Period string       `json:"period"`
	From   time.Time    `json:"from"`
	To     time.Time    `json:"to"`
	Sends  []SendMetric `json:"sends"`
	OTP    []OTPMetric  `json:"otp"`
}

type SendMetric struct {
	Channel   string `json:"channel"`
	Provider  string `json:"provider"`
	Accepted  int64  `json:"accepted"`
	Blocked   int64  `json:"blocked"`
	Failed    int64  `json:"failed"`
	Uncertain int64  `json:"uncertain"`
	// ProviderBalanceFailed counts failed sends the provider refused for its
	// own balance (Hormuud 204/205): top up the provider account.
	ProviderBalanceFailed int64 `json:"provider_balance_failed"`
}

type OTPMetric struct {
	Channel           string `json:"channel"`
	Issued            int64  `json:"issued"`
	Verified          int64  `json:"verified"`
	Superseded        int64  `json:"superseded"`
	ExpiredUnverified int64  `json:"expired_unverified"`
	Pending           int64  `json:"pending"`
	FailedAttempts    int64  `json:"failed_attempts"`
}
