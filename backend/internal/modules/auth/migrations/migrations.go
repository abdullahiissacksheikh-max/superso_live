package migrations

import (
	_ "embed"

	coremigrations "superso.io/core/internal/migrations"
)

//go:embed 001_create_auth_tables.sql
var createAuthTables string

//go:embed 002_auth_integrations.sql
var addAuthIntegrations string

//go:embed 003_messaging.sql
var addMessaging string

//go:embed 004_fix_template_types.sql
var fixTemplateTypes string

//go:embed 005_verification_method.sql
var addVerificationMethod string

//go:embed 006_tracking.sql
var addTracking string

//go:embed 007_device_enrichment.sql
var addDeviceEnrichment string

//go:embed 008_device_trust.sql
var addDeviceTrust string

//go:embed 009_security_policy.sql
var addSecurityPolicy string

//go:embed 010_policy_engine.sql
var addPolicyEngine string

//go:embed 011_fix_phone_change_sms_type.sql
var fixPhoneChangeSMSType string

//go:embed 012_access_token_expiry_mode.sql
var addAccessTokenExpiryMode string

//go:embed 013_unlimited_session_lifetime.sql
var addUnlimitedSessionLifetime string

//go:embed 014_session_idle_timeout.sql
var addSessionIdleTimeout string

//go:embed 015_otp_admission_indexes.sql
var addOTPAdmissionIndexes string

//go:embed 016_sms_credit_ledger.sql
var addSMSCreditLedger string

//go:embed 017_identity_fields.sql
var addIdentityFields string

//go:embed 018_email_otp_policy.sql
var addEmailOTPPolicy string

//go:embed 019_phone_identity_key.sql
var addPhoneIdentityKey string

//go:embed 020_oauth_flow.sql
var addOAuthFlow string

//go:embed 022_login_protection.sql
var addLoginProtection string

//go:embed 023_sms_dispatch_limits.sql
var addSMSDispatchLimits string

//go:embed 021_sms_ledger_survives_project_deletion.sql
var retainSMSLedger string

// All contains all auth module migrations in dependency order.
var All = []coremigrations.Migration{
	{Name: "auth_001_create_auth_tables", SQL: createAuthTables},
	{Name: "auth_002_auth_integrations", SQL: addAuthIntegrations},
	{Name: "auth_003_messaging", SQL: addMessaging},
	{Name: "auth_004_fix_template_types", SQL: fixTemplateTypes},
	{Name: "auth_005_verification_method", SQL: addVerificationMethod},
	{Name: "auth_006_tracking", SQL: addTracking},
	{Name: "auth_007_device_enrichment", SQL: addDeviceEnrichment},
	{Name: "auth_008_device_trust", SQL: addDeviceTrust},
	{Name: "auth_009_security_policy", SQL: addSecurityPolicy},
	{Name: "auth_010_policy_engine", SQL: addPolicyEngine},
	{Name: "auth_011_fix_phone_change_sms_type", SQL: fixPhoneChangeSMSType},
	{Name: "auth_012_access_token_expiry_mode", SQL: addAccessTokenExpiryMode},
	{Name: "auth_013_unlimited_session_lifetime", SQL: addUnlimitedSessionLifetime},
	{Name: "auth_014_session_idle_timeout", SQL: addSessionIdleTimeout},
	{Name: "auth_015_otp_admission_indexes", SQL: addOTPAdmissionIndexes},
	{Name: "auth_016_sms_credit_ledger", SQL: addSMSCreditLedger},
	{Name: "auth_017_identity_fields", SQL: addIdentityFields},
	{Name: "auth_018_email_otp_policy", SQL: addEmailOTPPolicy},
	{Name: "auth_019_phone_identity_key", SQL: addPhoneIdentityKey},
	{Name: "auth_020_oauth_flow", SQL: addOAuthFlow},
	{Name: "auth_021_sms_ledger_survives_project_deletion", SQL: retainSMSLedger},
	{Name: "auth_022_login_protection", SQL: addLoginProtection},
	{Name: "auth_023_sms_dispatch_limits", SQL: addSMSDispatchLimits},
}
