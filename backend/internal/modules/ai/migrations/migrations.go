// Package aimigrations registers all AI module migrations.
package aimigrations

import (
	_ "embed"

	"superso.io/core/internal/migrations"
)

//go:embed 001_ai_schema.sql
var migration001 string

// All contains every AI module migration in dependency order.
var All = []migrations.Migration{
	{Name: "ai_001_ai_schema", SQL: migration001},
}
