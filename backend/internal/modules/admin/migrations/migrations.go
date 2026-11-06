// Package migrations contains the ordered set of database migrations
// for the admin module. SQL files are embedded into the binary at compile
// time so no external files are needed at runtime.
//
// Adding a new admin migration:
//  1. Create the next SQL file:  <NNN>_<description>.sql
//  2. Add an //go:embed directive and append a Migration entry to All.
//     Never reorder or remove existing entries — the runner skips applied
//     migrations by name, so ordering only matters for new ones.
package migrations

import (
	_ "embed"

	coremigrations "superso.io/core/internal/migrations"
)

//go:embed 001_create_admins_table.sql
var createAdminsTable string

//go:embed 002_developer_access.sql
var developerAccess string

//go:embed 003_developer_login_policy.sql
var developerLoginPolicy string

//go:embed 004_website_login_settings.sql
var websiteLoginSettings string

// All is the ordered list of migrations for the admin module.
// main.go appends this to the global migration list passed to Runner.Run.
var All = []coremigrations.Migration{

	{
		Name: "admin_001_create_admins_table",
		SQL:  createAdminsTable,
	},
	{Name: "admin_002_developer_access", SQL: developerAccess},
	{Name: "admin_003_developer_login_policy", SQL: developerLoginPolicy},
	{Name: "admin_004_website_login_settings", SQL: websiteLoginSettings},
}
