package migrations

import (
	_ "embed"

	coremigrations "superso.io/core/internal/migrations"
)

//go:embed 001_create_projects_table.sql
var createProjectsTable string

// All is the ordered list of migrations for the project module.
// main.go appends this slice to allMigrations before running the runner.
var All = []coremigrations.Migration{
	{Name: "project_001_create_projects_table", SQL: createProjectsTable},
}
