// Package migrations registers all database module SQL migrations.
package migrations

import (
	_ "embed"

	"superso.io/core/internal/migrations"
)

//go:embed 001_database_core.sql
var m001 string

//go:embed 002_audit_write_bytes.sql
var m002 string

//go:embed 003_saved_queries.sql
var m003 string

//go:embed 004_query_history.sql
var m004 string

// All contains every database module migration in dependency order.
var All = []migrations.Migration{
	{Name: "database_001", SQL: m001},
	{Name: "database_002", SQL: m002},
	{Name: "database_003", SQL: m003},
	{Name: "database_004", SQL: m004},
}
