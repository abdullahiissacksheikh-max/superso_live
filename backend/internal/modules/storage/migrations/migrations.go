package storagemigrations

import (
	_ "embed"

	"superso.io/core/internal/migrations"
)

//go:embed 001_storage_schema.sql
var schema001 string

// All contains every storage migration in execution order.
var All = []migrations.Migration{
	{
		Name: "storage_001_schema",
		SQL: schema001,
	},
}
