package storagemigrations

import (
	_ "embed"

	"superso.io/core/internal/migrations"
)

//go:embed 001_storage_schema.sql
var schema001 string

//go:embed 002_resumable.sql
var resumable string

//go:embed 003_upload_intents.sql
var intents string

// All contains every storage migration in execution order.
var All = []migrations.Migration{
	{
		Name: "storage_001_schema",
		SQL:  schema001,
	},
	{Name: "storage_002_resumable", SQL: resumable},
	{Name: "storage_003_upload_intents", SQL: intents},
}
