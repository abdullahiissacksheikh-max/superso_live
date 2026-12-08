package migrations

import (
	_ "embed"

	coremigrations "superso.io/core/internal/migrations"
)

//go:embed 001_create_api_keys_table.sql
var createAPIKeysTable string

//go:embed 002_encrypt_api_key_secrets.sql
var encryptAPIKeySecrets string

//go:embed 003_trusted_server.sql
var trustedServer string

// All contains every migration for the apikey module in dependency order.
var All = []coremigrations.Migration{
	{Name: "apikey_001_create_api_keys_table", SQL: createAPIKeysTable},
	{Name: "apikey_002_encrypt_api_key_secrets", SQL: encryptAPIKeySecrets},
	{Name: "apikey_003_trusted_server", SQL: trustedServer},
}
