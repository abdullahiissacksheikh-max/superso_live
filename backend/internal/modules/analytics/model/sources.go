// Package model defines the Analytics module's data sources and results.
//
// Analytics owns no tables. Every metric is computed read-only from the
// per-event tables that the other platform services already write. Each
// Source below documents exactly which table a service's activity comes
// from, what one row means, and whether that table records outcomes
// (success/failure) reliably. A service without a reliable per-event table is
// declared Unavailable — it is reported as "no data source", never as zero.
//
// All SQL fragments in this file are constants written by hand; no request
// input is ever interpolated into them.
package model

// Service identifiers (stable API values).
const (
	ServiceAuth          = "auth"
	ServiceDatabase      = "database"
	ServiceRealtime      = "realtime"
	ServiceMedia         = "media"
	ServiceStorage       = "storage"
	ServiceNotifications = "notifications"
	ServicePayments      = "payments"
	ServiceAI            = "ai"
	ServiceAPIKeys       = "api_keys"
)

// Source describes how one service's activity is read.
type Source struct {
	Service string
	Label   string

	// Table is the per-event source table. Empty means the service has no
	// reliable per-event source (see UnavailableReason).
	Table string
	// Filter is an extra constant SQL predicate applied to every query.
	Filter string
	// ActionExpr yields the event/action name of a row.
	ActionExpr string
	// DetailExpr yields a short, non-sensitive context string, or "" for none.
	DetailExpr string
	// SuccessExpr / FailureExpr classify a row's outcome. Both empty means the
	// table does not record outcomes reliably (outcome "not_tracked").
	SuccessExpr string
	FailureExpr string

	// Description says what one counted event is.
	Description string
	// OutcomeNote explains outcome coverage limits.
	OutcomeNote string
	// UnavailableReason explains why there is no source (Table == "").
	UnavailableReason string
}

// Available reports whether the service has a per-event source table.
func (s Source) Available() bool { return s.Table != "" }

// OutcomeTracked reports whether the source records success/failure.
func (s Source) OutcomeTracked() bool { return s.SuccessExpr != "" && s.FailureExpr != "" }

// DefaultSources is the evidence-based source map (see
// docs/internal/ANALYTICS.md for the investigation behind each entry).
func DefaultSources() []Source {
	return []Source{
		{
			Service: ServiceAuth, Label: "Authentication",
			Table: "auth_activity", ActionExpr: "event_type",
			Description: "End-user authentication events (register, login, token refresh, OTP/email verification, password reset, device changes).",
			OutcomeNote: "Only successful events are recorded; failed sign-ins are not stored, so no failure rate is shown.",
		},
		{
			Service: ServiceDatabase, Label: "Database",
			Table: "db_audit_logs", ActionExpr: "operation", DetailExpr: "collection",
			Description: "Document and collection operations recorded in the database audit log.",
			OutcomeNote: "The audit log stores successful operations only, so no failure rate is shown.",
		},
		{
			Service: ServiceRealtime, Label: "Realtime",
			Table:       "rt_audit",
			Filter:      "event_type <> 'MESSAGE_DELIVERED'",
			ActionExpr:  "event_type",
			SuccessExpr: "result = 'success'", FailureExpr: "result IN ('failure','denied')",
			Description: "Realtime hub events: connections, subscriptions, publishes, presence. Per-recipient deliveries are excluded so a publish is counted once.",
			OutcomeNote: "Failures are recorded only for subscription denials and dispatcher errors.",
		},
		{
			Service: ServiceMedia, Label: "Media",
			Table: "live_session_events", ActionExpr: "event_type",
			Description: "Media session timeline events: sessions created/started/ended, participants joined/left, tracks, connection loss/recovery.",
			OutcomeNote: "Session events have no success/failure result. Events of purged sessions are removed with them.",
		},
		{
			Service: ServiceStorage, Label: "Storage",
			Table: "storage_activity_logs", ActionExpr: "action",
			Description: "File uploads and deletions.",
			OutcomeNote: "Only successful uploads and deletions are recorded; downloads are not logged.",
		},
		{
			Service: ServiceNotifications, Label: "Notifications",
			Table: "notification_logs", ActionExpr: "'delivery'", DetailExpr: "channel",
			SuccessExpr: "status IN ('sent','delivered')", FailureExpr: "status IN ('failed','bounced')",
			Description: "Notification delivery attempts (one per message, and one per device for push).",
			OutcomeNote: "Queued, sending, skipped and unsubscribed deliveries are neither successes nor failures.",
		},
		{
			Service: ServicePayments, Label: "Payment Gateways",
			Table: "payment_logs", ActionExpr: "operation", DetailExpr: "gateway",
			SuccessExpr: "status = 'success'", FailureExpr: "status = 'error'",
			Description: "Calls made to the WaafiPay gateway API.",
			OutcomeNote: "Outcome is the gateway API call result, not the payment's business result. Stripe has no per-call log and is not included.",
		},
		{
			Service: ServiceAI, Label: "AI Gateway",
			Table: "ai_usage_logs", ActionExpr: "'chat'", DetailExpr: "provider || ' / ' || model",
			SuccessExpr: "success", FailureExpr: "NOT success",
			Description: "AI provider chat calls.",
			OutcomeNote: "Requests rejected before reaching a provider (validation, limits) are not recorded.",
		},
		{
			Service: ServiceAPIKeys, Label: "API Keys",
			UnavailableReason: "API keys store only their most recent use time; there is no per-request history to count.",
		},
	}
}

// KnownService reports whether name is a service identifier.
func KnownService(sources []Source, name string) bool {
	for _, s := range sources {
		if s.Service == name {
			return true
		}
	}
	return false
}
