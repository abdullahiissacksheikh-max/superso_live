package migrations

import (
	_ "embed"

	coremigrations "superso.io/core/internal/migrations"
)

//go:embed 004_extauth.sql
var addExtAuth string

// All contains all external-auth migrations in dependency order.
// Must run after auth module migrations (which create auth_users, auth_sessions, projects).
var All = []coremigrations.Migration{
	{Name: "extauth_004_auth_otps", SQL: addExtAuth},
}
