package migrations

import (
	_ "embed"
	coremigrations "superso.io/core/internal/migrations"
)

//go:embed 008_analytics_events.sql
var analyticsEvents string

// AnalyticsExtension preserves the additive extension identity. Registration in
// All follows scoped independent review; deployment remains separately gated.
var AnalyticsExtension = coremigrations.Migration{Name: "functions_008_analytics_events", SQL: analyticsEvents}
