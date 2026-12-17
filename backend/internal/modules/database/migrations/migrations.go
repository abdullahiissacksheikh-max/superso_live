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

//go:embed 005_rule_revisions.sql
var m005 string

//go:embed 006_managed_collections.sql
var m006 string

//go:embed 007_physical_indexes.sql
var m007 string

//go:embed 008_project_index_maintenance.sql
var m008 string

// All contains every database module migration in dependency order.
var All = []migrations.Migration{
	{Name: "database_001", SQL: m001},
	{Name: "database_002", SQL: m002},
	{Name: "database_003", SQL: m003},
	{Name: "database_004", SQL: m004},
	{Name: "database_005_rule_revisions", SQL: m005},
	{Name: "database_006_managed_collections", SQL: m006},
	{Name: "database_007_physical_indexes", SQL: m007},
	{Name: "database_008_project_index_maintenance", SQL: m008},
}
