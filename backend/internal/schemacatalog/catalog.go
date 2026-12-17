package schemacatalog

import (
	"superso.io/core/internal/authz"
	"superso.io/core/internal/dashboardmanagement"
	"superso.io/core/internal/management"
	"superso.io/core/internal/managementauth"
	"superso.io/core/internal/migrations"
	adminMigrations "superso.io/core/internal/modules/admin/migrations"
	aiMigrations "superso.io/core/internal/modules/ai/migrations"
	apiKeyMigrations "superso.io/core/internal/modules/apikey/migrations"
	authMigrations "superso.io/core/internal/modules/auth/migrations"
	dbMigrations "superso.io/core/internal/modules/database/migrations"
	extauthMigrations "superso.io/core/internal/modules/extauth/migrations"
	functionsMigrations "superso.io/core/internal/modules/functions/migrations"
	mediaMigrations "superso.io/core/internal/modules/media/migrations"
	notificationMigrations "superso.io/core/internal/modules/notification/migrations"
	paymentMigrations "superso.io/core/internal/modules/payment/migrations"
	projectMigrations "superso.io/core/internal/modules/project/migrations"
	rtMigrations "superso.io/core/internal/modules/realtime/migrations"
	storageMigrations "superso.io/core/internal/modules/storage/migrations"
	stripeMigrations "superso.io/core/internal/modules/stripe/migrations"
)

// Application is the single ordered catalog for normal startup and
// nonproduction read-only preflight. Module slices remain their source of truth.
// Coordinated feature integrations add migrations here, preserving FK order.
func Application() []migrations.Migration {
	// Dependency order: admin → project → apikey → auth (FK chain).
	allMigrations := make([]migrations.Migration, 0)
	allMigrations = append(allMigrations, adminMigrations.All...)
	allMigrations = append(allMigrations, projectMigrations.All...)
	allMigrations = append(allMigrations, apiKeyMigrations.All...)
	// auth_005+ alter auth_otps, which extauth_004 creates: on a fresh
	// database extauth must be applied between auth_004 and auth_005. The
	// runner skips applied migrations, so existing databases are unaffected.
	allMigrations = append(allMigrations, authMigrations.All[:4]...)
	allMigrations = append(allMigrations, extauthMigrations.All...)
	allMigrations = append(allMigrations, authMigrations.All[4:]...)
	allMigrations = append(allMigrations, dbMigrations.All...)
	allMigrations = append(allMigrations, rtMigrations.All...)
	allMigrations = append(allMigrations, mediaMigrations.All...)
	allMigrations = append(allMigrations, storageMigrations.All...)
	allMigrations = append(allMigrations, notificationMigrations.All...)
	allMigrations = append(allMigrations, paymentMigrations.All...)
	allMigrations = append(allMigrations, stripeMigrations.All...)
	allMigrations = append(allMigrations, aiMigrations.All...)
	// Project policies and enforcement modes (ARCH-08); needs projects.
	allMigrations = append(allMigrations, authz.Migrations...)
	allMigrations = append(allMigrations, managementauth.Migrations...)
	allMigrations = append(allMigrations, management.Migrations...)
	// Owner intents reference both purpose-bound grants and canonical plans/operations.
	allMigrations = append(allMigrations, dashboardmanagement.Migrations...)

	return allMigrations
}

// Preflight and startup must inspect the same ordered schema, including opt-ins.
func For(enabled bool) []migrations.Migration {
	catalog := Application()
	if enabled {
		return append(catalog, functionsMigrations.All...)
	}
	return catalog
}
