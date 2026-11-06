package migrations

import (
	_ "embed"

	coremigrations "superso.io/core/internal/migrations"
)

//go:embed 001_create_api_keys_table.sql
var createAPIKeysTable string

//go:embed 002_encrypt_api_key_secrets.sql
var encryptAPIKeySecrets string

// All contains every migration for the apikey module in dependency order.
var All = []coremigrations.Migration{
	{Name: "apikey_001_create_api_keys_table", SQL: createAPIKeysTable},
	{Name: "apikey_002_encrypt_api_key_secrets", SQL: encryptAPIKeySecrets},
}
