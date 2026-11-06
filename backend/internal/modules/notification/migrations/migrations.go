// Package notificationmigrations registers all notification engine SQL migrations.
package notificationmigrations

import (
	_ "embed"

	"superso.io/core/internal/migrations"
)

//go:embed 001_notification_schema.sql
var schema001 string

//go:embed 002_notification_push_providers.sql
var schema002 string

//go:embed 003_notification_email_settings.sql
var schema003 string

//go:embed 004_notification_event_templates.sql
var schema004 string

//go:embed 005_notification_schedule_timezone.sql
var schema005 string

//go:embed 006_notification_variable_collections.sql
var schema006 string

//go:embed 007_notification_queue_enterprise.sql
var schema007 string

//go:embed 008_notification_preferences_enterprise.sql
var schema008 string

//go:embed 009_notification_logs_skipped_status.sql
var schema009 string

// Note: 010_notification_inapp_enterprise.sql is superseded by 011 and must NOT
// be registered. It referenced a table named notification_inapp; the correct
// canonical table is notification_inbox (created / migrated by 011).

//go:embed 011_notification_inbox.sql
var schema011 string

//go:embed 012_notification_schedule_recipient_types.sql
var schema012 string

// All contains every notification migration in execution order.
var All = []migrations.Migration{
	{
		Name: "notification_001_schema",
		SQL:  schema001,
	},
	{
		Name: "notification_002_push_providers",
		SQL:  schema002,
	},
	{
		Name: "notification_003_email_settings",
		SQL:  schema003,
	},
	{
		Name: "notification_004_event_templates",
		SQL:  schema004,
	},
	{
		Name: "notification_005_schedule_timezone",
		SQL:  schema005,
	},
	{
		Name: "notification_006_variable_collections",
		SQL:  schema006,
	},
	{
		Name: "notification_007_queue_enterprise",
		SQL:  schema007,
	},
	{
		Name: "notification_008_preferences_enterprise",
		SQL:  schema008,
	},
	{
		Name: "notification_009_logs_skipped_status",
		SQL:  schema009,
	},
	{
		Name: "notification_011_inbox",
		SQL:  schema011,
	},
	{
		Name: "notification_012_schedule_recipient_types",
		SQL:  schema012,
	},
}
