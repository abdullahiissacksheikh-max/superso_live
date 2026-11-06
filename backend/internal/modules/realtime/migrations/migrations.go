// Package migrations registers all realtime module SQL migrations.
package migrations

import (
	_ "embed"

	"superso.io/core/internal/migrations"
)

//go:embed 001_realtime_core.sql
var m001 string

//go:embed 003_realtime_channels.sql
var m003 string

// All contains every realtime module migration in dependency order.
var All = []migrations.Migration{
	{Name: "realtime_001", SQL: m001},
	{Name: "realtime_003_channels", SQL: m003},
}
