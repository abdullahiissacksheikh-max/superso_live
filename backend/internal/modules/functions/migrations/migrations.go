// Package migrations owns the additive native Functions schema. Registration in
// the API assembly is a separate integration gate: startup applies migrations.
package migrations

import (
	_ "embed"

	coremigrations "superso.io/core/internal/migrations"
)

//go:embed 001_native_schema.sql
var schema string

//go:embed 002_worker_request_rate.sql
var workerRequestRate string

//go:embed 003_claim_fairness_indexes.sql
var claimFairnessIndexes string

//go:embed 004_object_storage_accounting.sql
var objectStorageAccounting string

//go:embed 005_usage_rollups.sql
var usageRollups string

//go:embed 006_readiness_profile.sql
var readinessProfile string

//go:embed 007_lease_log_closure.sql
var leaseLogClosure string

//go:embed 009_broker_response_holds.sql
var brokerResponseHolds string

//go:embed 010_version_signed_identity.sql
var versionSignedIdentity string

// All follows project/admin migrations and uses a module-specific identifier.
// The SQL deliberately has no transaction control: Runner owns the transaction.
var All = []coremigrations.Migration{
	{Name: "functions_001_native_schema", SQL: schema},
	{Name: "functions_002_worker_request_rate", SQL: workerRequestRate},
	{Name: "functions_003_claim_fairness_indexes", SQL: claimFairnessIndexes},
	{Name: "functions_004_object_storage_accounting", SQL: objectStorageAccounting},
	{Name: "functions_005_usage_rollups", SQL: usageRollups},
	{Name: "functions_006_readiness_profile", SQL: readinessProfile},
	{Name: "functions_007_lease_log_closure", SQL: leaseLogClosure},
	AnalyticsExtension,
	{Name: "functions_009_broker_response_holds", SQL: brokerResponseHolds},
	{Name: "functions_010_version_signed_identity", SQL: versionSignedIdentity},
}
