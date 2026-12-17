package main

import (
	"os"
	"superso.io/core/internal/migrations"
	"superso.io/core/internal/schemacatalog"
)

func functionsControlEnabled() bool                         { return os.Getenv("FUNCTIONS_CONTROL_PLANE_ENABLED") == "true" }
func applicationMigrations() []migrations.Migration         { return schemacatalog.Application() }
func startupMigrations(enabled bool) []migrations.Migration { return schemacatalog.For(enabled) }
